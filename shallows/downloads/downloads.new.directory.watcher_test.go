package downloads

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	cmdtestx "github.com/retrovibed/retrovibed/shallows/cmd/cmdtestx/v2"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/media"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestNewDirectoryWatcher(t *testing.T) {
	t.Run("should only accept torrents", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		d, err := NewDirectoryWatcher(ctx, &tls.Config{}, sqltestx.Metadatabase(t))
		require.NoError(t, err)
		defer d.w.Close()
		defer func() { errorsx.Log(d.pool.Close()) }()

		require.False(t, d.ignore("found"+tracking.TorrentSuffix))
		require.False(t, d.ignore(filepath.Join("sub", "found"+tracking.TorrentSuffix)))
		require.True(t, d.ignore("notes.txt"))
		require.True(t, d.ignore("found.torrent.part"))
		require.True(t, d.ignore("torrent"))
	})

	t.Run("should upload the torrents in the directory and the ones added later to the download daemon", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		configdir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", configdir)
		keypath := filepath.Join(configdir, "retrovibed", "id")
		require.NoError(t, os.MkdirAll(filepath.Dir(keypath), 0700))

		q := sqltestx.Metadatabase(t)
		cmdtestx.Admin(t, ctx, q, keypath)

		uploads := make(chan string, 8)
		routes := mux.NewRouter()
		routes.Path("/d/").Methods(http.MethodPost).HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var filename string
			if err := r.ParseMultipartForm(32 * bytesx.MiB); err == nil {
				if f, h, err := r.FormFile("content"); err == nil {
					filename = h.Filename
					_, _ = io.Copy(io.Discard, f)
					f.Close()
				}
			}
			uploads <- filename

			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(media.MediaUploadResponse{}))
		})
		srv := cmdtestx.NewTLSServer(t, q, routes)

		var lib meta.Daemon
		require.NoError(t, testx.Fake(&lib, meta.DaemonOptionTestDefaults, meta.DaemonOptionMaybeID, meta.DaemonOptionDownload, func(d *meta.Daemon) {
			d.Hostname = srv.Listener.Addr().String()
		}))
		require.NoError(t, meta.DaemonInsertWithDefaults(ctx, q, lib).Scan(&lib))

		roots := x509.NewCertPool()
		roots.AddCert(srv.Certificate())

		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "existing"+tracking.TorrentSuffix), []byte("torrent"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("not a torrent"), 0600))

		d, err := NewDirectoryWatcher(ctx, &tls.Config{RootCAs: roots}, q)
		require.NoError(t, err)
		defer d.w.Close()
		defer func() { errorsx.Log(d.pool.Close()) }()
		require.NoError(t, d.Add(dir))

		select {
		case got := <-uploads:
			require.Equal(t, "existing"+tracking.TorrentSuffix, got)
		case <-time.After(10 * time.Second):
			require.FailNow(t, "the torrent already in the directory was never uploaded")
		}

		require.NoError(t, os.WriteFile(filepath.Join(dir, "added"+tracking.TorrentSuffix), []byte("torrent"), 0600))

		select {
		case got := <-uploads:
			require.Equal(t, "added"+tracking.TorrentSuffix, got)
		case <-time.After(10 * time.Second):
			require.FailNow(t, "the torrent added to the directory was never uploaded")
		}

		select {
		case got := <-uploads:
			require.FailNow(t, "unexpected upload", got)
		case <-time.After(1500 * time.Millisecond):
		}
	})
}
