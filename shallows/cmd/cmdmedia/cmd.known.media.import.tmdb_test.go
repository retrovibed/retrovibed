package cmdmedia_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/alecthomas/kong"
	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdmedia"
	cmdtestx "github.com/retrovibed/retrovibed/shallows/cmd/cmdtestx/v2"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/stretchr/testify/require"
)

func TestTmdbImportRun(t *testing.T) {
	t.Run("a movie, a show, and an episode sharing the same tmdb numeric id never collide into the same UID", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		// TMDB movie ids, tv show ids, and tv episode ids are independent
		// numeric sequences - real-world example: tmdb movie 4271 is "Life
		// Is a Long Quiet River" while tmdb tv show 4271 is Farscape. Using
		// the same id (4271) for all three here reproduces that collision.
		routes := mux.NewRouter()
		routes.HandleFunc("/discover/movie", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"page":1,"total_results":1,"total_pages":1,"results":[{"id":4271,"title":"Life Is a Long Quiet River"}]}`))
		})
		routes.HandleFunc("/discover/tv", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"page":1,"total_results":1,"total_pages":1,"results":[{"id":4271,"name":"Farscape"}]}`))
		})
		routes.HandleFunc("/tv/4271", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"id":4271,"seasons":[{"season_number":1}]}`))
		})
		routes.HandleFunc("/tv/4271/season/1", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"episodes":[{"id":4271,"season_number":1,"episode_number":1,"name":"Mind the Baby"}]}`))
		})
		srv := httptest.NewServer(routes)
		defer srv.Close()

		var buf bytes.Buffer
		require.NoError(t, cmdtestx.New(t, &cmdmedia.Commands{}).Options(cmdtestx.Standard(t), kong.Writers(&buf, nil), kong.Vars{"vars_cores": strconv.Itoa(runtime.GOMAXPROCS(0)), "vars_media_directory": t.TempDir(), "vars_date_started": time.Now().UTC().Format(time.DateOnly)}).Run("known", "tmdb",
			"--apikey", "test-key",
			"--tmdb-endpoint", srv.URL,
			"--start", "2020-01-01",
			"--end", "2020-01-01",
			"--attempts", "1"))

		uids := make(map[string]string, 3)
		for v := range jsonl.Iter[library.Known](jsonl.NewDecoder(&buf)).Each(ctx) {
			// episodes carry their show's title, the episode name is the subtitle.
			uids[v.Title+"|"+v.Subtitle] = v.UID
		}

		movieUID, showUID, episodeUID := uids["Life Is a Long Quiet River|"], uids["Farscape|"], uids["Farscape|Mind the Baby"]
		require.NotEmpty(t, movieUID)
		require.NotEmpty(t, showUID)
		require.NotEmpty(t, episodeUID)

		require.NotEqual(t, movieUID, showUID, "a movie and a tv show sharing the same tmdb id must not collide")
		require.NotEqual(t, movieUID, episodeUID, "a movie and a tv episode sharing the same tmdb id must not collide")
		require.NotEqual(t, showUID, episodeUID, "a tv show and a tv episode sharing the same tmdb id must not collide")
	})

	t.Run("still processes series when the movie count exceeds the limit", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		routes := mux.NewRouter()
		routes.HandleFunc("/discover/movie", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"page":1,"total_results":3,"total_pages":1,"results":[{"id":1,"title":"Movie One"},{"id":2,"title":"Movie Two"},{"id":3,"title":"Movie Three"}]}`))
		})
		routes.HandleFunc("/discover/tv", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"page":1,"total_results":1,"total_pages":1,"results":[{"id":10,"name":"Show One"}]}`))
		})
		routes.HandleFunc("/tv/10", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"id":10,"seasons":[{"season_number":1}]}`))
		})
		routes.HandleFunc("/tv/10/season/1", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"episodes":[{"id":100,"season_number":1,"episode_number":1,"name":"Pilot"}]}`))
		})
		srv := httptest.NewServer(routes)
		defer srv.Close()

		var buf bytes.Buffer
		require.NoError(t, cmdtestx.New(t, &cmdmedia.Commands{}).Options(cmdtestx.Standard(t), kong.Writers(&buf, nil), kong.Vars{"vars_cores": strconv.Itoa(runtime.GOMAXPROCS(0)), "vars_media_directory": t.TempDir(), "vars_date_started": time.Now().UTC().Format(time.DateOnly)}).Run("known", "tmdb",
			"--apikey", "test-key",
			"--tmdb-endpoint", srv.URL,
			"--start", "2020-01-01",
			"--end", "2020-01-01",
			"--attempts", "1",
			"--limit", "2"))

		var titles []string
		for v := range jsonl.Iter[library.Known](jsonl.NewDecoder(&buf)).Each(ctx) {
			titles = append(titles, v.Title)
		}

		require.Contains(t, titles, "Show One", "series must still be processed after the movies hit the limit")
		require.Len(t, titles, 4, "2 movies (capped at the limit) + the show and its episode")
	})

	t.Run("caps series at the limit independently of movies", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		routes := mux.NewRouter()
		routes.HandleFunc("/discover/movie", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"page":1,"total_results":1,"total_pages":1,"results":[{"id":1,"title":"Movie One"}]}`))
		})
		routes.HandleFunc("/discover/tv", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"page":1,"total_results":3,"total_pages":1,"results":[{"id":10,"name":"Show One"},{"id":11,"name":"Show Two"},{"id":12,"name":"Show Three"}]}`))
		})
		routes.HandleFunc("/tv/{id}", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"seasons":[]}`))
		})
		srv := httptest.NewServer(routes)
		defer srv.Close()

		var buf bytes.Buffer
		require.NoError(t, cmdtestx.New(t, &cmdmedia.Commands{}).Options(cmdtestx.Standard(t), kong.Writers(&buf, nil), kong.Vars{"vars_cores": strconv.Itoa(runtime.GOMAXPROCS(0)), "vars_media_directory": t.TempDir(), "vars_date_started": time.Now().UTC().Format(time.DateOnly)}).Run("known", "tmdb",
			"--apikey", "test-key",
			"--tmdb-endpoint", srv.URL,
			"--start", "2020-01-01",
			"--end", "2020-01-01",
			"--attempts", "1",
			"--limit", "2"))

		var count int
		for range jsonl.Iter[library.Known](jsonl.NewDecoder(&buf)).Each(ctx) {
			count++
		}

		require.Equal(t, 3, count, "1 movie + series capped at the limit of 2")
	})

	t.Run("a limit of zero emits everything", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		routes := mux.NewRouter()
		routes.HandleFunc("/discover/movie", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"page":1,"total_results":3,"total_pages":1,"results":[{"id":1,"title":"Movie One"},{"id":2,"title":"Movie Two"},{"id":3,"title":"Movie Three"}]}`))
		})
		routes.HandleFunc("/discover/tv", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"page":1,"total_results":3,"total_pages":1,"results":[{"id":10,"name":"Show One"},{"id":11,"name":"Show Two"},{"id":12,"name":"Show Three"}]}`))
		})
		routes.HandleFunc("/tv/{id}", func(w http.ResponseWriter, r *http.Request) {
			_ = errorsx.Zero(fmt.Fprint(w, `{"seasons":[]}`))
		})
		srv := httptest.NewServer(routes)
		defer srv.Close()

		var buf bytes.Buffer
		require.NoError(t, cmdtestx.New(t, &cmdmedia.Commands{}).Options(cmdtestx.Standard(t), kong.Writers(&buf, nil), kong.Vars{"vars_cores": strconv.Itoa(runtime.GOMAXPROCS(0)), "vars_media_directory": t.TempDir(), "vars_date_started": time.Now().UTC().Format(time.DateOnly)}).Run("known", "tmdb",
			"--apikey", "test-key",
			"--tmdb-endpoint", srv.URL,
			"--start", "2020-01-01",
			"--end", "2020-01-01",
			"--attempts", "1",
			"--limit", "0"))

		var count int
		for range jsonl.Iter[library.Known](jsonl.NewDecoder(&buf)).Each(ctx) {
			count++
		}

		require.Equal(t, 6, count)
	})
}
