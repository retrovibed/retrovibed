package downloads

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	cmdtestx "github.com/retrovibed/retrovibed/shallows/cmd/cmdtestx/v2"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/media"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

// TestDirectoryDownload covers sending a torrent found in the directory to the daemon that is the download target.
func TestDirectoryDownload(t *testing.T) {
	type upload struct {
		method        string
		path          string
		authorization string
		contenttype   string
		filename      string
		content       []byte
	}

	t.Run("should upload the torrent to the download daemon", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		// the client signs in with the key at the default location.
		configdir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", configdir)
		keypath := filepath.Join(configdir, "retrovibed", "id")
		require.NoError(t, os.MkdirAll(filepath.Dir(keypath), 0700))

		q := sqltestx.Metadatabase(t)
		cmdtestx.Admin(t, ctx, q, keypath)

		uploads := make(chan upload, 4)
		routes := mux.NewRouter()
		routes.Path("/d/").Methods(http.MethodPost).HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var got = upload{
				method:        r.Method,
				path:          r.URL.Path,
				authorization: r.Header.Get("Authorization"),
				contenttype:   r.Header.Get("Content-Type"),
			}

			if err := r.ParseMultipartForm(32 * bytesx.MiB); err == nil {
				if f, h, err := r.FormFile("content"); err == nil {
					got.filename = h.Filename
					got.content, _ = io.ReadAll(f)
					f.Close()
				}
			}
			uploads <- got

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

		path := filepath.Join(t.TempDir(), "found"+tracking.TorrentSuffix)
		require.NoError(t, os.WriteFile(path, []byte("the contents of the torrent"), 0600))

		d := Directory{c: &tls.Config{RootCAs: roots}, q: q}
		require.NoError(t, d.download(ctx, path))

		select {
		case got := <-uploads:
			require.Equal(t, http.MethodPost, got.method)
			require.Equal(t, "/d/", got.path)
			require.NotEmpty(t, got.authorization, "the request must be authenticated")
			require.Contains(t, got.contenttype, "multipart/form-data")
			require.Equal(t, "found"+tracking.TorrentSuffix, got.filename, "the torrent is sent under the name of the file, not its path")
			require.Equal(t, []byte("the contents of the torrent"), got.content)
		default:
			require.FailNow(t, "the torrent was never uploaded")
		}
	})

	t.Run("should fail when there is no download daemon", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		path := filepath.Join(t.TempDir(), "found"+tracking.TorrentSuffix)
		require.NoError(t, os.WriteFile(path, []byte("torrent"), 0600))

		// a daemon that is not the download target.
		var lib meta.Daemon
		require.NoError(t, testx.Fake(&lib, meta.DaemonOptionTestDefaults, meta.DaemonOptionMaybeID))
		require.NoError(t, meta.DaemonInsertWithDefaults(ctx, q, lib).Scan(&lib))

		d := Directory{c: &tls.Config{}, q: q}
		err := d.download(ctx, path)
		require.Error(t, err)
		require.ErrorContains(t, err, "failed to lookup the library to send downloads to")
	})

	t.Run("should fail when the download daemon rejects the torrent", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		configdir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", configdir)
		keypath := filepath.Join(configdir, "retrovibed", "id")
		require.NoError(t, os.MkdirAll(filepath.Dir(keypath), 0700))

		q := sqltestx.Metadatabase(t)
		cmdtestx.Admin(t, ctx, q, keypath)

		var attempts atomic.Int64
		routes := mux.NewRouter()
		routes.Path("/d/").Methods(http.MethodPost).HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			http.Error(w, "unable to accept the torrent", http.StatusInternalServerError)
		})
		srv := cmdtestx.NewTLSServer(t, q, routes)

		var lib meta.Daemon
		require.NoError(t, testx.Fake(&lib, meta.DaemonOptionTestDefaults, meta.DaemonOptionMaybeID, meta.DaemonOptionDownload, func(d *meta.Daemon) {
			d.Hostname = srv.Listener.Addr().String()
		}))
		require.NoError(t, meta.DaemonInsertWithDefaults(ctx, q, lib).Scan(&lib))

		roots := x509.NewCertPool()
		roots.AddCert(srv.Certificate())

		path := filepath.Join(t.TempDir(), "found"+tracking.TorrentSuffix)
		require.NoError(t, os.WriteFile(path, []byte("torrent"), 0600))

		d := Directory{c: &tls.Config{RootCAs: roots}, q: q}
		err := d.download(ctx, path)
		require.Error(t, err)
		require.ErrorContains(t, err, "http request failed")
		require.EqualValues(t, 1, attempts.Load())
	})

	t.Run("should fail when the torrent cannot be read", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		configdir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", configdir)
		keypath := filepath.Join(configdir, "retrovibed", "id")
		require.NoError(t, os.MkdirAll(filepath.Dir(keypath), 0700))

		q := sqltestx.Metadatabase(t)
		cmdtestx.Admin(t, ctx, q, keypath)

		routes := mux.NewRouter()
		routes.Path("/d/").Methods(http.MethodPost).HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

		d := Directory{c: &tls.Config{RootCAs: roots}, q: q}
		err := d.download(ctx, filepath.Join(t.TempDir(), "missing"+tracking.TorrentSuffix))
		require.Error(t, err)
		require.ErrorContains(t, err, "unable to read")
	})
}
