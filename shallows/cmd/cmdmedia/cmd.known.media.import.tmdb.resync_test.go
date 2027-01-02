package cmdmedia

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/stretchr/testify/require"
)

func TestTmdbResync(t *testing.T) {
	t.Run("refetches a marked movie and clears its mark", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		var movie, unmarked library.Known
		require.NoError(t, testx.Fake(&movie, library.KnownOptionTestDefaults))
		movie.Source, movie.ID = "tmdb", "1"
		movie.UID = ddiscapi.ImportedMediaUintID("tmdb", 1, ddiscapi.KindMovie)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, movie).Scan(&movie))
		require.NoError(t, testx.Fake(&unmarked, library.KnownOptionTestDefaults))
		unmarked.Source, unmarked.ID = "tmdb", "2"
		unmarked.UID = ddiscapi.ImportedMediaUintID("tmdb", 2, ddiscapi.KindMovie)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, unmarked).Scan(&unmarked))
		_, err := db.ExecContext(ctx, "UPDATE cache.library_known_media SET resync = true WHERE uid = ?", movie.UID)
		require.NoError(t, err)

		var language string
		routes := mux.NewRouter()
		routes.HandleFunc("/movie/1", func(w http.ResponseWriter, r *http.Request) {
			language = r.URL.Query().Get("language")
			errorsx.Zero(fmt.Fprint(w, `{"id":1,"title":"New Title","overview":"New overview","poster_path":"/poster.jpg","release_date":"2020-01-02"}`))
		})
		srv := httptest.NewServer(routes)
		defer srv.Close()

		var out bytes.Buffer
		require.NoError(t, tmdbresync{URL: "https://img", Lang: "en-US", Attempts: 1, Concurrency: 1}.run(ctx, db, newTmdbTestClient(t, srv), &out))

		var got []library.Known
		for v := range jsonl.Iter[library.Known](jsonl.NewDecoder(&out)).Each(ctx) {
			got = append(got, v)
		}
		require.Len(t, got, 1)
		require.Equal(t, movie.UID, got[0].UID)
		require.Equal(t, "New Title", got[0].Title)
		require.Equal(t, "New overview", got[0].Overview)
		require.Equal(t, "https://img/poster.jpg", got[0].PosterPath)
		require.NotEqual(t, movie.Md5, got[0].Md5)
		require.Equal(t, "en-US", language)

		marked, err := sqlx.Count(ctx, db, "SELECT COUNT(*) FROM cache.library_known_media WHERE resync")
		require.NoError(t, err)
		require.Equal(t, 0, marked)
	})

	t.Run("refetches a marked series", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		var series library.Known
		require.NoError(t, testx.Fake(&series, library.KnownOptionTestDefaults))
		series.Source, series.ID = "tmdb", "1"
		series.UID = ddiscapi.ImportedMediaUintID("tmdb", 1, ddiscapi.KindSeries)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, series).Scan(&series))
		_, err := db.ExecContext(ctx, "UPDATE cache.library_known_media SET resync = true")
		require.NoError(t, err)

		routes := mux.NewRouter()
		routes.HandleFunc("/tv/1", func(w http.ResponseWriter, r *http.Request) {
			errorsx.Zero(fmt.Fprint(w, `{"id":1,"name":"New Name","overview":"New overview"}`))
		})
		srv := httptest.NewServer(routes)
		defer srv.Close()

		var out bytes.Buffer
		require.NoError(t, tmdbresync{Attempts: 1, Concurrency: 1}.run(ctx, db, newTmdbTestClient(t, srv), &out))

		var got []library.Known
		for v := range jsonl.Iter[library.Known](jsonl.NewDecoder(&out)).Each(ctx) {
			got = append(got, v)
		}
		require.Len(t, got, 1)
		require.Equal(t, "New Name", got[0].Title)
		require.Equal(t, "New overview", got[0].Overview)
	})

	t.Run("requests a season once for all of its marked episodes", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		var series, first, second library.Known
		require.NoError(t, testx.Fake(&series, library.KnownOptionTestDefaults))
		series.Source, series.ID = "tmdb", "1"
		series.UID = ddiscapi.ImportedMediaUintID("tmdb", 1, ddiscapi.KindSeries)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, series).Scan(&series))
		require.NoError(t, testx.Fake(&first, library.KnownOptionTestDefaults))
		first.Source, first.ID, first.ParentUID = "tmdb", "10", series.UID
		first.UID = ddiscapi.ImportedMediaUintID("tmdb", 10, ddiscapi.KindEpisode, series.UID)
		first.Collation = library.KnownCollationEpisode(2, 1)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, first).Scan(&first))
		require.NoError(t, testx.Fake(&second, library.KnownOptionTestDefaults))
		second.Source, second.ID, second.ParentUID = "tmdb", "11", series.UID
		second.UID = ddiscapi.ImportedMediaUintID("tmdb", 11, ddiscapi.KindEpisode, series.UID)
		second.Collation = library.KnownCollationEpisode(2, 2)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, second).Scan(&second))
		_, err := db.ExecContext(ctx, "UPDATE cache.library_known_media SET resync = true WHERE uid != ?", series.UID)
		require.NoError(t, err)

		var requests atomic.Int64
		routes := mux.NewRouter()
		routes.HandleFunc("/tv/1/season/2", func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			errorsx.Zero(fmt.Fprint(w, `{"episodes":[{"id":10,"name":"One","overview":"first"},{"id":11,"name":"Two","overview":"second"},{"id":12,"name":"Unmarked"}]}`))
		})
		srv := httptest.NewServer(routes)
		defer srv.Close()

		var out bytes.Buffer
		require.NoError(t, tmdbresync{Attempts: 1, Concurrency: 1}.run(ctx, db, newTmdbTestClient(t, srv), &out))

		var got []string
		for v := range jsonl.Iter[library.Known](jsonl.NewDecoder(&out)).Each(ctx) {
			require.Equal(t, series.Title, v.Title)
			got = append(got, v.UID+" "+v.Subtitle+" "+v.Overview)
		}
		require.ElementsMatch(t, []string{first.UID + " One first", second.UID + " Two second"}, got)
		require.Equal(t, int64(1), requests.Load())

		marked, err := sqlx.Count(ctx, db, "SELECT COUNT(*) FROM cache.library_known_media WHERE resync")
		require.NoError(t, err)
		require.Equal(t, 0, marked)
	})

	t.Run("requests specials as season zero and leaves unlisted episodes marked", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		var series, episode library.Known
		require.NoError(t, testx.Fake(&series, library.KnownOptionTestDefaults))
		series.Source, series.ID = "tmdb", "1"
		series.UID = ddiscapi.ImportedMediaUintID("tmdb", 1, ddiscapi.KindSeries)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, series).Scan(&series))
		require.NoError(t, testx.Fake(&episode, library.KnownOptionTestDefaults))
		episode.Source, episode.ID, episode.ParentUID = "tmdb", "10", series.UID
		episode.UID = ddiscapi.ImportedMediaUintID("tmdb", 10, ddiscapi.KindEpisode, series.UID)
		episode.Collation = library.KnownCollationEpisode(0, 1)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, episode).Scan(&episode))
		_, err := db.ExecContext(ctx, "UPDATE cache.library_known_media SET resync = true WHERE uid = ?", episode.UID)
		require.NoError(t, err)

		var requests atomic.Int64
		routes := mux.NewRouter()
		routes.HandleFunc("/tv/1/season/0", func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			errorsx.Zero(fmt.Fprint(w, `{"episodes":[]}`))
		})
		srv := httptest.NewServer(routes)
		defer srv.Close()

		var out bytes.Buffer
		require.NoError(t, tmdbresync{Attempts: 1, Concurrency: 1}.run(ctx, db, newTmdbTestClient(t, srv), &out))
		require.Equal(t, 0, out.Len())
		require.Equal(t, int64(1), requests.Load())

		marked, err := sqlx.Count(ctx, db, "SELECT COUNT(*) FROM cache.library_known_media WHERE resync")
		require.NoError(t, err)
		require.Equal(t, 1, marked)
	})

	t.Run("writes nothing for an unchanged record but clears its mark", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		var movie library.Known
		require.NoError(t, testx.Fake(&movie, library.KnownOptionTestDefaults))
		movie.Source, movie.ID = "tmdb", "1"
		movie.UID = ddiscapi.ImportedMediaUintID("tmdb", 1, ddiscapi.KindMovie)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, movie).Scan(&movie))
		_, err := db.ExecContext(ctx, "UPDATE cache.library_known_media SET resync = true")
		require.NoError(t, err)

		routes := mux.NewRouter()
		routes.HandleFunc("/movie/1", func(w http.ResponseWriter, r *http.Request) {
			errorsx.Zero(fmt.Fprint(w, `{"id":1,"title":"Same"}`))
		})
		srv := httptest.NewServer(routes)
		defer srv.Close()

		// the first pass records the hash of the payload, the second sees it again.
		var out bytes.Buffer
		require.NoError(t, tmdbresync{Attempts: 1, Concurrency: 1}.run(ctx, db, newTmdbTestClient(t, srv), &out))
		require.NoError(t, knownimport{}.run(ctx, db, &out))
		_, err = db.ExecContext(ctx, "UPDATE cache.library_known_media SET resync = true")
		require.NoError(t, err)

		out.Reset()
		require.NoError(t, tmdbresync{Attempts: 1, Concurrency: 1}.run(ctx, db, newTmdbTestClient(t, srv), &out))
		require.Equal(t, 0, out.Len())

		marked, err := sqlx.Count(ctx, db, "SELECT COUNT(*) FROM cache.library_known_media WHERE resync")
		require.NoError(t, err)
		require.Equal(t, 0, marked)
	})

	t.Run("leaves records tmdb cannot resolve marked", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		var missing, unknownkind, orphan library.Known
		require.NoError(t, testx.Fake(&missing, library.KnownOptionTestDefaults))
		missing.Source, missing.ID = "tmdb", "1"
		missing.UID = ddiscapi.ImportedMediaUintID("tmdb", 1, ddiscapi.KindMovie)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, missing).Scan(&missing))
		require.NoError(t, testx.Fake(&unknownkind, library.KnownOptionTestDefaults))
		unknownkind.Source, unknownkind.ID = "tmdb", "2"
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, unknownkind).Scan(&unknownkind))
		require.NoError(t, testx.Fake(&orphan, library.KnownOptionTestDefaults))
		orphan.Source, orphan.ID = "tmdb", "3"
		orphan.ParentUID = ddiscapi.ImportedMediaUintID("tmdb", 4, ddiscapi.KindSeries)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, orphan).Scan(&orphan))
		_, err := db.ExecContext(ctx, "UPDATE cache.library_known_media SET resync = true")
		require.NoError(t, err)

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			errorsx.Zero(fmt.Fprint(w, `{"status_code":34,"status_message":"The resource you requested could not be found.","success":false}`))
		}))
		defer srv.Close()

		var out bytes.Buffer
		require.NoError(t, tmdbresync{Attempts: 5, Concurrency: 1}.run(ctx, db, newTmdbTestClient(t, srv), &out))
		require.Equal(t, 0, out.Len())

		marked, err := sqlx.Count(ctx, db, "SELECT COUNT(*) FROM cache.library_known_media WHERE resync")
		require.NoError(t, err)
		require.Equal(t, 3, marked)
	})

	t.Run("ignores marked records from other sources", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		var other library.Known
		require.NoError(t, testx.Fake(&other, library.KnownOptionTestDefaults))
		other.Source = "tvdb"
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, other).Scan(&other))
		_, err := db.ExecContext(ctx, "UPDATE cache.library_known_media SET resync = true")
		require.NoError(t, err)

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Errorf("unexpected request: %s", r.URL.Path)
		}))
		defer srv.Close()

		var out bytes.Buffer
		require.NoError(t, tmdbresync{Attempts: 1, Concurrency: 1}.run(ctx, db, newTmdbTestClient(t, srv), &out))
		require.Equal(t, 0, out.Len())
	})

	t.Run("fails and keeps the mark when tmdb keeps erroring", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		var movie library.Known
		require.NoError(t, testx.Fake(&movie, library.KnownOptionTestDefaults))
		movie.Source, movie.ID = "tmdb", "1"
		movie.UID = ddiscapi.ImportedMediaUintID("tmdb", 1, ddiscapi.KindMovie)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, db, movie).Scan(&movie))
		_, err := db.ExecContext(ctx, "UPDATE cache.library_known_media SET resync = true")
		require.NoError(t, err)

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			errorsx.Zero(fmt.Fprint(w, `{"status_code":11,"status_message":"Internal error.","success":false}`))
		}))
		defer srv.Close()

		var out bytes.Buffer
		require.Error(t, tmdbresync{Attempts: 1, Concurrency: 1}.run(ctx, db, newTmdbTestClient(t, srv), &out))

		marked, err := sqlx.Count(ctx, db, "SELECT COUNT(*) FROM cache.library_known_media WHERE resync")
		require.NoError(t, err)
		require.Equal(t, 1, marked)
	})
}
