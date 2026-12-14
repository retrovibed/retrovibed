package cmdmedia

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	tmdb "github.com/cyruzin/golang-tmdb"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/stretchr/testify/require"
)

func newTmdbTestClient(t *testing.T, srv *httptest.Server) *tmdb.Client {
	t.Helper()
	c, err := tmdb.Init("test-key")
	require.NoError(t, err)
	c.SetCustomBaseURL(srv.URL)
	return c
}

func TestTmdbImportMovies(t *testing.T) {
	t.Run("advances past a zero-result date instead of exceeding tmdb's page limit", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		requests := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests++
			if requests > 500 {
				w.WriteHeader(http.StatusInternalServerError)
				errorsx.Zero(fmt.Fprint(w, `{"status_code":22,"status_message":"Invalid page: Pages start at 1 and max at 500. They are expected to be an integer.","success":false}`))
				return
			}
			errorsx.Zero(fmt.Fprint(w, `{"page":1,"total_results":0,"total_pages":0,"results":[]}`))
		}))
		defer srv.Close()

		day := time.Date(1946, 5, 15, 0, 0, 0, 0, time.UTC)
		tm := &tmdbimport{StartAt: day, EndAt: day, Attempts: 1}

		for range tm.movies(newTmdbTestClient(t, srv)).Each(ctx) {
			t.Fatal("expected no results for a date with zero matches")
		}

		require.NoError(t, tm.cause)
		require.Equal(t, 1, requests, "a zero-result date must advance to the next day after a single page request, not keep incrementing the page")
	})

	t.Run("paginates through multiple pages before advancing the date", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		requests := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests++
			page := r.URL.Query().Get("page")
			switch page {
			case "1":
				errorsx.Zero(fmt.Fprint(w, `{"page":1,"total_results":2,"total_pages":2,"results":[{"id":1,"title":"Movie One"}]}`))
			case "2":
				errorsx.Zero(fmt.Fprint(w, `{"page":2,"total_results":2,"total_pages":2,"results":[{"id":2,"title":"Movie Two"}]}`))
			default:
				t.Fatalf("unexpected page requested: %s", page)
			}
		}))
		defer srv.Close()

		day := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		tm := &tmdbimport{StartAt: day, EndAt: day, Attempts: 1}

		var titles []string
		for v := range tm.movies(newTmdbTestClient(t, srv)).Each(ctx) {
			titles = append(titles, v.Title)
		}

		require.NoError(t, tm.cause)
		require.ElementsMatch(t, []string{"Movie One", "Movie Two"}, titles)
		require.Equal(t, 2, requests)
	})

	t.Run("maps movie fields onto the known record", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			errorsx.Zero(fmt.Fprint(w, `{"page":1,"total_results":1,"total_pages":1,"results":[{
				"id": 7,
				"title": "The Great Heist",
				"original_title": "The Great Heist Original",
				"original_language": "en",
				"overview": "A daring crew pulls off the impossible.",
				"release_date": "1946-05-15",
				"poster_path": "/poster.jpg",
				"backdrop_path": "/backdrop.jpg",
				"popularity": 8.25,
				"adult": false
			}]}`))
		}))
		defer srv.Close()

		day := time.Date(1946, 5, 15, 0, 0, 0, 0, time.UTC)
		tm := &tmdbimport{Source: "tmdb", URL: "https://image.tmdb.org/t/p/original", StartAt: day, EndAt: day, Attempts: 1}

		var results []library.Known
		for v := range tm.movies(newTmdbTestClient(t, srv)).Each(ctx) {
			results = append(results, v)
		}

		require.NoError(t, tm.cause)
		require.Len(t, results, 1)
		got := results[0]
		require.Equal(t, "7", got.ID)
		require.Equal(t, "tmdb", got.Source)
		require.Equal(t, "The Great Heist", got.Title)
		require.Equal(t, "The Great Heist Original", got.OriginalTitle)
		require.Equal(t, "en", got.OriginalLanguage)
		require.Equal(t, "A daring crew pulls off the impossible.", got.Overview)
		require.Equal(t, "https://image.tmdb.org/t/p/original/poster.jpg", got.PosterPath)
		require.Equal(t, "https://image.tmdb.org/t/p/original/backdrop.jpg", got.BackdropPath)
		require.Equal(t, 8.25, got.Popularity)
		require.False(t, got.Adult)
		require.Equal(t, mimex.Video, got.Mimetype)
		require.Equal(t, day, got.Released)
		require.NotEmpty(t, got.UID)
		require.NotEmpty(t, got.Md5)
		// parent_uid is a NOT NULL UUID column; a movie is never anyone's
		// child, so this must be the nil UUID, not Go's zero-value "".
		require.Equal(t, uuidx.Nil().String(), got.ParentUID)
	})

	t.Run("records the cause and stops once tmdb persistently errors", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			errorsx.Zero(fmt.Fprint(w, `{"status_code":34,"status_message":"The resource you requested could not be found.","success":false}`))
		}))
		defer srv.Close()

		day := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		tm := &tmdbimport{StartAt: day, EndAt: day, Attempts: 0}

		for range tm.movies(newTmdbTestClient(t, srv)).Each(ctx) {
			t.Fatal("expected no results once tmdb errors persistently")
		}

		require.Error(t, tm.cause)
		require.Contains(t, tm.cause.Error(), "failed to discover movies")
	})

	t.Run("requests the next page without checking whether the previous page's results were empty", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		// TMDB has junk movie entries sharing a single placeholder
		// release_date (e.g. 1700-xx-xx). Discovering one of those dates can
		// report a large total_pages up front, but the actual results dry up
		// well before that count - production saw this drive a single date
		// through 70+ page requests because nothing checks for an empty
		// results page before requesting the next one.
		var requests atomic.Int64
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			page := r.URL.Query().Get("page")
			switch page {
			case "1":
				errorsx.Zero(fmt.Fprint(w, `{"page":1,"total_results":1,"total_pages":500,"results":[{"id":1,"title":"Movie One"}]}`))
			case "2":
				errorsx.Zero(fmt.Fprint(w, `{"page":2,"total_results":1,"total_pages":500,"results":[]}`))
			default:
				t.Fatalf("unexpected page requested: %s", page)
			}
		}))
		defer srv.Close()

		day := time.Date(1700, 2, 9, 0, 0, 0, 0, time.UTC)
		tm := &tmdbimport{StartAt: day, EndAt: day, Attempts: 1}

		var titles []string
		for v := range tm.movies(newTmdbTestClient(t, srv)).Each(ctx) {
			titles = append(titles, v.Title)
		}

		require.NoError(t, tm.cause)
		require.Equal(t, []string{"Movie One"}, titles)
		require.Equal(t, int64(2), requests.Load(), "should stop at the first empty page instead of paginating all the way to a bogus total_pages")
	})
}
