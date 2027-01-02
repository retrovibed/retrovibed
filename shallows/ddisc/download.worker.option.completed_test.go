package ddisc_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/eqtestx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestDownloadWorkerOptionCompleted(t *testing.T) {
	t.Run("is called once the download completes", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("episode"))
		}))
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		d := ddisc.NewDiscoveredFromImport(
			&ddiscapi.Import{Uri: srv.URL + "/a.mp3", Title: "a.mp3", Uritype: mimex.HTTP},
			ddisc.DiscoveredOptionTestDefaults,
		)
		wq := eqtestx.NewQueue()
		require.NoError(t, ddisc.DownloadEnqueue(t.Context(), wq, d))

		var done []ddisc.Discovered
		w := ddisc.NewDownloadWorker(
			q,
			ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())),
			ddisc.DownloadWorkerOptionCompleted(func(_ context.Context, d ddisc.Discovered) error {
				done = append(done, d)
				return nil
			}),
		)

		require.NoError(t, w.Message(t.Context(), wq.Snapshot()[0]))
		require.Len(t, done, 1)
		require.Equal(t, d.ID, done[0].ID)
		require.Equal(t, int32(ddisc.AcquisitionStateCompleted), done[0].AcquisitionState)

		// redelivery of a completed download does not repeat it.
		require.NoError(t, w.Message(t.Context(), wq.Snapshot()[0]))
		require.Len(t, done, 1)
	})

	t.Run("is not called while the download is still transferring", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)
		d := ddisc.NewDiscoveredFromImport(
			&ddiscapi.Import{Uri: "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33&dn=example", Title: "example", Uritype: mimex.Bittorrent},
			ddisc.DiscoveredOptionTestDefaults,
		)
		wq := eqtestx.NewQueue()
		require.NoError(t, ddisc.DownloadEnqueue(t.Context(), wq, d))

		var calls int
		w := ddisc.NewDownloadWorker(
			q,
			ddisc.DownloadTorrent(tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir()))),
			ddisc.DownloadWorkerOptionCompleted(func(context.Context, ddisc.Discovered) error {
				calls++
				return nil
			}),
		)

		require.NoError(t, w.Message(t.Context(), wq.Snapshot()[0]))
		require.Equal(t, 0, calls)
	})
}
