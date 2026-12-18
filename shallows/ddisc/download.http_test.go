package ddisc_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/stretchr/testify/require"
)

func TestFetchHTTP(t *testing.T) {
	payload := make([]byte, bytesx.KiB)

	t.Run("should store the download keyed by the md5 of its content", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/track.mp3", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "audio/mpeg")
			_, _ = w.Write(payload)
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		storage := fsx.DirVirtual(t.TempDir())

		lmd, err := ddisc.FetchHTTP(t.Context(), q, http.DefaultClient, storage, srv.URL+"/track.mp3", library.MetadataOptionDescription("artist - track"))
		require.NoError(t, err)

		require.Equal(t, md5x.FormatUUID(md5x.Digest(payload)), lmd.ID)
		require.EqualValues(t, len(payload), lmd.Bytes)
		require.Equal(t, "audio/mpeg", lmd.Mimetype)
		require.Equal(t, "artist - track", lmd.Description)
		require.Equal(t, uuidx.Max().String(), lmd.KnownMediaID, "the library gets a chance to identify the media")

		var stored library.Metadata
		require.NoError(t, library.MetadataFindByID(t.Context(), q, lmd.ID).Scan(&stored))
		require.Equal(t, lmd.ID, stored.ID)

		// stored the same way the upload endpoint does: a directory of blocks.
		block, err := os.ReadFile(filepath.Join(storage.Path(lmd.ID), "0"))
		require.NoError(t, err)
		require.Equal(t, payload, block)
	})

	t.Run("should converge on one record when the same content is downloaded twice", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/a.mp3", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(payload)
		})
		mux.HandleFunc("/b.mp3", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(payload)
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		storage := fsx.DirVirtual(t.TempDir())

		first, err := ddisc.FetchHTTP(t.Context(), q, http.DefaultClient, storage, srv.URL+"/a.mp3")
		require.NoError(t, err)
		second, err := ddisc.FetchHTTP(t.Context(), q, http.DefaultClient, storage, srv.URL+"/b.mp3")
		require.NoError(t, err)

		require.Equal(t, first.ID, second.ID)
		require.EqualValues(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM library_metadata WHERE id = ?", first.ID))
	})

	t.Run("should let the caller options override the defaults", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/track.mp3", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(payload)
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()

		q := sqltestx.Metadatabase(t)

		lmd, err := ddisc.FetchHTTP(t.Context(), q, http.DefaultClient, fsx.DirVirtual(t.TempDir()), srv.URL+"/track.mp3", library.MetadataOptionMimetype(mimex.Binary))
		require.NoError(t, err)
		require.Equal(t, mimex.Binary, lmd.Mimetype)
	})

	t.Run("should fail and leave nothing behind when the server rejects the request", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/track.mp3", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "not allowed", http.StatusNotFound)
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		storage := fsx.DirVirtual(t.TempDir())

		_, err := ddisc.FetchHTTP(t.Context(), q, http.DefaultClient, storage, srv.URL+"/track.mp3")
		require.Error(t, err)
		require.EqualValues(t, 0, sqltestx.Count(t, q, "SELECT COUNT(*) FROM library_metadata"))

		entries, err := os.ReadDir(storage.Path())
		require.NoError(t, err)
		require.Empty(t, entries, "a failed download must not leave a temporary directory in the storage")
	})

	t.Run("should remove the partial download when the connection fails mid-transfer", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/track.mp3", func(w http.ResponseWriter, r *http.Request) {
			// promise more than is sent, then drop the connection.
			w.Header().Set("Content-Length", "1000000")
			_, _ = w.Write(payload)
			hj, ok := w.(http.Hijacker)
			require.True(t, ok)
			conn, _, err := hj.Hijack()
			require.NoError(t, err)
			_ = conn.Close()
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		storage := fsx.DirVirtual(t.TempDir())

		_, err := ddisc.FetchHTTP(t.Context(), q, http.DefaultClient, storage, srv.URL+"/track.mp3")
		require.Error(t, err)
		require.EqualValues(t, 0, sqltestx.Count(t, q, "SELECT COUNT(*) FROM library_metadata"))

		entries, err := os.ReadDir(storage.Path())
		require.NoError(t, err)
		require.Empty(t, entries)
	})
}
