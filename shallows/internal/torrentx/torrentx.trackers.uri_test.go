package torrentx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/retrovibed/retrovibed/shallows/internal/cachex"
	"github.com/stretchr/testify/require"
)

func TestTrackersURI(t *testing.T) {
	t.Run("merges static and fetched trackers sorted without duplicates, ignoring blanks and comments", func(t *testing.T) {
		a := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("# public trackers\nudp://b.example:80\n\n  udp://a.example:80  \nudp://static.example:80\n"))
		}))
		t.Cleanup(a.Close)

		b := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("udp://a.example:80\nudp://c.example:80"))
		}))
		t.Cleanup(b.Close)

		cached := &cachex.Ptr[[]string]{}
		pool := TrackersURI(a.URL, b.URL)
		require.NoError(t, pool.Run(context.Background(), TrackerRequest{
			Client: a.Client(),
			Static: []string{"udp://static.example:80"},
			Cached: cached,
		}))
		require.NoError(t, pool.Close())

		require.Equal(t, []string{
			"udp://a.example:80",
			"udp://b.example:80",
			"udp://c.example:80",
			"udp://static.example:80",
		}, cached.Load())
	})

	t.Run("a failing endpoint is skipped and the others still load", func(t *testing.T) {
		bad := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "nope", http.StatusInternalServerError)
		}))
		t.Cleanup(bad.Close)

		good := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("udp://good.example:80\n"))
		}))
		t.Cleanup(good.Close)

		cached := &cachex.Ptr[[]string]{}
		pool := TrackersURI(bad.URL, good.URL)
		require.NoError(t, pool.Run(context.Background(), TrackerRequest{Client: bad.Client(), Cached: cached}))
		require.NoError(t, pool.Close())

		require.Equal(t, []string{"udp://good.example:80"}, cached.Load())
	})

	t.Run("cached falls back to the static trackers when every endpoint fails", func(t *testing.T) {
		bad := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "nope", http.StatusBadGateway)
		}))
		t.Cleanup(bad.Close)

		cached := &cachex.Ptr[[]string]{}

		pool := TrackersURI(bad.URL)
		require.NoError(t, pool.Run(context.Background(), TrackerRequest{Client: bad.Client(), Static: []string{"udp://static.example:80"}, Cached: cached}))
		require.NoError(t, pool.Close())

		require.Equal(t, []string{"udp://static.example:80"}, cached.Load())
	})

	t.Run("trackers removed from an endpoint are dropped on the next run", func(t *testing.T) {
		body := "udp://one.example:80\nudp://two.example:80\n"
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(body))
		}))
		t.Cleanup(srv.Close)

		cached := &cachex.Ptr[[]string]{}
		pool := TrackersURI(srv.URL)
		req := TrackerRequest{Client: srv.Client(), Static: []string{"udp://static.example:80"}, Cached: cached}

		require.NoError(t, pool.Run(context.Background(), req))
		require.Eventually(t, func() bool { return len(cached.Load()) == 3 }, 5e9, 1e7)

		body = "udp://one.example:80\n"
		require.NoError(t, pool.Run(context.Background(), req))
		require.Eventually(t, func() bool { return len(cached.Load()) == 2 }, 5e9, 1e7)
		require.NoError(t, pool.Close())

		require.Equal(t, []string{"udp://one.example:80", "udp://static.example:80"}, cached.Load())
	})
}

func TestTrackersURIHTTPSOnly(t *testing.T) {
	t.Run("plain http endpoints are ignored", func(t *testing.T) {
		insecure := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("udp://insecure.example:80\n"))
		}))
		t.Cleanup(insecure.Close)

		cached := &cachex.Ptr[[]string]{}
		pool := TrackersURI(insecure.URL)
		require.NoError(t, pool.Run(context.Background(), TrackerRequest{Client: insecure.Client(), Static: []string{"udp://static.example:80"}, Cached: cached}))
		require.NoError(t, pool.Close())

		require.Equal(t, []string{"udp://static.example:80"}, cached.Load())
	})
}
