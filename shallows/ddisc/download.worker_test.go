package ddisc_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egdaemon/eq"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/eqtestx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestDownloadWorker(t *testing.T) {
	discovered := func(uri string) ddisc.Discovered {
		return ddisc.NewDiscoveredFromImport(
			&ddiscapi.Import{Uri: uri, Title: uri, Uritype: mimex.HTTP},
			ddisc.DiscoveredOptionTestDefaults,
		)
	}

	completed := func(ctx context.Context, q sqlx.Queryer, id string) func() bool {
		return func() bool {
			var d ddisc.Discovered
			err := ddisc.DiscoveredFindByID(ctx, q, id).Scan(&d)
			return err == nil && d.AcquisitionState == int32(ddisc.AcquisitionStateCompleted)
		}
	}

	t.Run("downloads what was queued before a restart", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("episode"))
		}))
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		dir := t.TempDir()
		d := discovered(srv.URL + "/a.mp3")

		b, err := eqx.New(dir)
		require.NoError(t, err)
		wq, err := eqx.NewTopic(t.Context(), b, "media.downloads")
		require.NoError(t, err)
		require.NoError(t, ddisc.DownloadEnqueue(t.Context(), wq, d))
		require.NoError(t, b.Close())

		b, err = eqx.New(dir)
		require.NoError(t, err)
		defer b.Close()
		wq, err = eqx.NewTopic(t.Context(), b, "media.downloads")
		require.NoError(t, err)
		require.NoError(t, wq.Consume(t.Context(), ddisc.NewDownloadWorker(q, ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())))))

		require.Eventually(t, completed(t.Context(), q, d.ID), 10*time.Second, 10*time.Millisecond)
	})

	t.Run("a slow download does not block the others", func(t *testing.T) {
		release := make(chan struct{})
		mux := http.NewServeMux()
		mux.HandleFunc("/slow.mp3", func(w http.ResponseWriter, r *http.Request) {
			<-release
			_, _ = w.Write([]byte("slow"))
		})
		mux.HandleFunc("/fast.mp3", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("fast"))
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		wq := eqtestx.NewDisk(t)
		slow, fast := discovered(srv.URL+"/slow.mp3"), discovered(srv.URL+"/fast.mp3")
		require.NoError(t, ddisc.DownloadEnqueue(t.Context(), wq, slow))
		require.NoError(t, ddisc.DownloadEnqueue(t.Context(), wq, fast))
		require.NoError(t, wq.Consume(t.Context(), ddisc.NewDownloadWorker(q, ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir()))), eq.ConsumerOptionMaxInFlight(2)))

		require.Eventually(t, completed(t.Context(), q, fast.ID), 10*time.Second, 10*time.Millisecond)
		require.False(t, completed(t.Context(), q, slow.ID)())

		close(release)
		require.Eventually(t, completed(t.Context(), q, slow.ID), 10*time.Second, 10*time.Millisecond)
	})

	t.Run("does not download completed media again", func(t *testing.T) {
		var requests atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			_, _ = w.Write([]byte(r.URL.Path))
		}))
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		wq := eqtestx.NewDisk(t)
		d, last := discovered(srv.URL+"/a.mp3"), discovered(srv.URL+"/b.mp3")
		require.NoError(t, ddisc.DownloadEnqueue(t.Context(), wq, d))
		require.NoError(t, wq.Consume(t.Context(), ddisc.NewDownloadWorker(q, ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())))))
		require.Eventually(t, completed(t.Context(), q, d.ID), 10*time.Second, 10*time.Millisecond)

		require.NoError(t, ddisc.DownloadEnqueue(t.Context(), wq, d))
		require.NoError(t, ddisc.DownloadEnqueue(t.Context(), wq, last))
		require.Eventually(t, completed(t.Context(), q, last.ID), 10*time.Second, 10*time.Millisecond)
		require.Never(t, func() bool { return requests.Load() > 2 }, 250*time.Millisecond, 10*time.Millisecond)
	})

	t.Run("completes media once its torrent has", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)
		d := ddisc.NewDiscoveredFromImport(
			&ddiscapi.Import{Uri: "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33&dn=example", Title: "example", Uritype: mimex.Bittorrent},
			ddisc.DiscoveredOptionTestDefaults,
		)
		wq := eqtestx.NewQueue()
		require.NoError(t, ddisc.DownloadEnqueue(t.Context(), wq, d))
		w := ddisc.NewDownloadWorker(q, ddisc.DownloadTorrent(tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir()))))

		require.NoError(t, w.Message(t.Context(), wq.Snapshot()[0]))
		require.NoError(t, w.Message(t.Context(), wq.Snapshot()[0]))
		require.False(t, completed(t.Context(), q, d.ID)(), "still downloading")

		md, err := sqlx.ScanOne(tracking.MetadataSearch(t.Context(), q, tracking.MetadataSearchBuilder()))
		require.NoError(t, err)
		require.NoError(t, tracking.MetadataCompleteByID(t.Context(), q, md.ID, 0, 1, 1, 1).Scan(&md))
		require.NoError(t, w.Message(t.Context(), wq.Snapshot()[0]))
		require.True(t, completed(t.Context(), q, d.ID)())
	})

	t.Run("resumes only the downloads which haven't completed", func(t *testing.T) {
		q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
		store := func(name string, state ddisc.AcquisitionState, tombstoned time.Time) string {
			d := discovered("https://example.com/" + name)
			d.AcquisitionState, d.TombstonedAt = int32(state), tombstoned
			require.NoError(t, ddisc.DiscoveredInsertWithDefaults(t.Context(), q, d).Scan(&d))
			return d.ID
		}

		downloading := store("downloading.mp3", ddisc.AcquisitionStateDownloading, timex.Inf())
		store("ephemeral.mp3", ddisc.AcquisitionStateEphemeral, timex.Inf())
		store("available.mp3", ddisc.AcquisitionStateAvailable, timex.Inf())
		store("completed.mp3", ddisc.AcquisitionStateCompleted, timex.Inf())
		store("removed.mp3", ddisc.AcquisitionStateDownloading, time.Now().Add(-time.Minute))

		require.NoError(t, ddisc.DownloadResume(t.Context(), q, wq))
		require.Equal(t, 1, wq.Len())
		var d ddisc.Discovered
		require.NoError(t, jsonx.Unmarshal(wq.Snapshot()[0], &d))
		require.Equal(t, downloading, d.ID)
	})

	t.Run("follows the running transfer when delivered again", func(t *testing.T) {
		var requests atomic.Int32
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			<-release
			_, _ = w.Write([]byte("episode"))
		}))
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		d := discovered(srv.URL + "/a.mp3")
		w := ddisc.NewDownloadWorker(q, ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())))
		wq := eqtestx.NewQueue()
		require.NoError(t, ddisc.DownloadEnqueue(t.Context(), wq, d))

		results := make(chan error, 2)
		go func() { results <- w.Message(t.Context(), wq.Snapshot()[0]) }()
		require.Eventually(t, func() bool { return requests.Load() == 1 }, 10*time.Second, 10*time.Millisecond)
		go func() { results <- w.Message(t.Context(), wq.Snapshot()[0]) }()

		require.Never(t, func() bool { return len(results) > 0 }, 250*time.Millisecond, 10*time.Millisecond)
		close(release)
		require.NoError(t, <-results)
		require.NoError(t, <-results)
		require.True(t, completed(t.Context(), q, d.ID)())
		require.EqualValues(t, 1, requests.Load())
	})

	t.Run("expires the media counting from when the download finished", func(t *testing.T) {
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			<-release
			_, _ = w.Write([]byte("episode"))
		}))
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		wq := eqtestx.NewDisk(t)
		cached := discovered(srv.URL + "/cached.mp3")
		cached.CacheTTL = time.Hour
		require.NoError(t, ddisc.DownloadEnqueue(t.Context(), wq, cached))
		require.NoError(t, wq.Consume(t.Context(), ddisc.NewDownloadWorker(q, ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())))))

		time.Sleep(100 * time.Millisecond)
		finished := time.Now()
		close(release)
		require.Eventually(t, completed(t.Context(), q, cached.ID), 10*time.Second, 10*time.Millisecond)

		md, err := sqlx.ScanOne(library.MetadataSearch(t.Context(), q, library.MetadataSearchBuilder().Limit(1)))
		require.NoError(t, err)
		// the database keeps microseconds.
		require.False(t, md.TombstonedAt.Before(finished.Add(time.Hour).Truncate(time.Microsecond)))
		require.WithinDuration(t, finished.Add(time.Hour), md.TombstonedAt, time.Minute)
	})

	t.Run("expires the media when resumed by a client that does not know the ttl", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("episode"))
		}))
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		requested := discovered(srv.URL + "/resumed.mp3")
		interrupted := requested
		interrupted.CacheTTL = time.Hour
		require.NoError(t, ddisc.DiscoveredInsertWithDefaults(t.Context(), q, interrupted).Scan(&interrupted))
		require.Equal(t, time.Hour, interrupted.CacheTTL)

		_, err := ddisc.DownloadInto(t.Context(), q, ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())), io.Discard, requested, ddisc.AcquisitionStateDownloading)
		require.NoError(t, err)

		md, err := sqlx.ScanOne(library.MetadataSearch(t.Context(), q, library.MetadataSearchBuilder().Limit(1)))
		require.NoError(t, err)
		require.WithinDuration(t, time.Now().Add(time.Hour), md.TombstonedAt, time.Minute)
	})

	t.Run("keeps the media until deleted without a ttl", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("episode"))
		}))
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		wq := eqtestx.NewDisk(t)
		d := discovered(srv.URL + "/kept.mp3")
		require.NoError(t, ddisc.DownloadEnqueue(t.Context(), wq, d))
		require.NoError(t, wq.Consume(t.Context(), ddisc.NewDownloadWorker(q, ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())))))
		require.Eventually(t, completed(t.Context(), q, d.ID), 10*time.Second, 10*time.Millisecond)

		md, err := sqlx.ScanOne(library.MetadataSearch(t.Context(), q, library.MetadataSearchBuilder().Limit(1)))
		require.NoError(t, err)
		require.True(t, timex.Inf().Equal(md.TombstonedAt))
	})
}
