package ddisc

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/stretchr/testify/require"
)

func TestFetchHTTPInto(t *testing.T) {
	payload := make([]byte, 64*bytesx.KiB)
	for i := range payload {
		payload[i] = byte(i * 7)
	}
	half := len(payload) / 2

	t.Run("should copy the downloaded bytes into dst", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/track.mp3", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(payload)
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		dst := bytes.NewBuffer(nil)

		lmd, err := fetchHTTP(t.Context(), q, http.DefaultClient, fsx.DirVirtual(t.TempDir()), srv.URL+"/track.mp3", dst)
		require.NoError(t, err)
		require.Equal(t, md5x.FormatUUID(md5x.Digest(payload)), lmd.ID)
		require.Equal(t, payload, dst.Bytes())
	})

	t.Run("should continue a failed download from where it stopped when the server supports ranges", func(t *testing.T) {
		var ranges []string
		mux := http.NewServeMux()
		mux.HandleFunc("/track.mp3", func(w http.ResponseWriter, r *http.Request) {
			ranges = append(ranges, r.Header.Get("Range"))
			w.Header().Set("ETag", `"v1"`)

			if len(ranges) > 1 {
				http.ServeContent(w, r, "track.mp3", time.Time{}, bytes.NewReader(payload))
				return
			}

			// first attempt: promise everything, send half, drop the connection.
			w.Header().Set("Accept-Ranges", "bytes")
			w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
			_, _ = w.Write(payload[:half])
			w.(http.Flusher).Flush()
			conn, _, err := w.(http.Hijacker).Hijack()
			require.NoError(t, err)
			_ = conn.Close()
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		storage := fsx.DirVirtual(t.TempDir())

		_, err := fetchHTTP(t.Context(), q, http.DefaultClient, storage, srv.URL+"/track.mp3", &bytes.Buffer{})
		require.Error(t, err)

		entries, err := os.ReadDir(storage.Path())
		require.NoError(t, err)
		require.NotEmpty(t, entries, "the partial download is kept so it can be continued")

		dst := bytes.NewBuffer(nil)
		lmd, err := fetchHTTP(t.Context(), q, http.DefaultClient, storage, srv.URL+"/track.mp3", dst)
		require.NoError(t, err)

		require.Equal(t, []string{"", fmt.Sprintf("bytes=%d-", half)}, ranges)
		require.Equal(t, payload[half:], dst.Bytes(), "only what was missing is transferred")
		require.Equal(t, md5x.FormatUUID(md5x.Digest(payload)), lmd.ID, "the identity covers the bytes from both attempts")
		require.EqualValues(t, len(payload), lmd.Bytes)

		entries, err = os.ReadDir(storage.Path())
		require.NoError(t, err)
		require.Len(t, entries, 1, "only the media remains, no partial download or validator")
		require.Equal(t, lmd.ID, entries[0].Name())
	})

	t.Run("should start over when the server ignores the range request", func(t *testing.T) {
		attempts := 0
		mux := http.NewServeMux()
		mux.HandleFunc("/track.mp3", func(w http.ResponseWriter, r *http.Request) {
			attempts++
			w.Header().Set("Accept-Ranges", "bytes")
			w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
			if attempts > 1 {
				_, _ = w.Write(payload)
				return
			}

			_, _ = w.Write(payload[:half])
			w.(http.Flusher).Flush()
			conn, _, err := w.(http.Hijacker).Hijack()
			require.NoError(t, err)
			_ = conn.Close()
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		storage := fsx.DirVirtual(t.TempDir())

		_, err := fetchHTTP(t.Context(), q, http.DefaultClient, storage, srv.URL+"/track.mp3", &bytes.Buffer{})
		require.Error(t, err)

		dst := bytes.NewBuffer(nil)
		lmd, err := fetchHTTP(t.Context(), q, http.DefaultClient, storage, srv.URL+"/track.mp3", dst)
		require.NoError(t, err)
		require.Equal(t, payload, dst.Bytes())
		require.Equal(t, md5x.FormatUUID(md5x.Digest(payload)), lmd.ID, "the discarded partial download must not leak into the result")
		require.EqualValues(t, len(payload), lmd.Bytes)
	})
}
