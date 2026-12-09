package downloads

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/retrovibed/retrovibed/retroapi/asynccompute"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

// TestDirectoryBackground covers the changes made to a watched directory after it was added. events are
// batched for a second before the paths are enqueued, so waiting for nothing to happen takes longer than that.
func TestDirectoryBackground(t *testing.T) {
	const (
		// the events are flushed every second.
		flushed = 5 * time.Second
		// longer than a flush, nothing was enqueued within it.
		quiet = 2500 * time.Millisecond
	)

	t.Run("should enqueue a torrent created in the directory", func(t *testing.T) {
		t.Parallel()

		ctx, done := context.WithCancel(t.Context())
		defer done()

		dir := t.TempDir()
		w, err := fsnotify.NewWatcher()
		require.NoError(t, err)
		defer w.Close()

		enqueued := make(chan string, 8)
		pool := asynccompute.New(func(ctx context.Context, path string) error {
			enqueued <- path
			return nil
		})
		defer func() { errorsx.Log(pool.Close()) }()

		d := Directory{
			w:    w,
			pool: pool,
			ignore: func(s string) bool {
				return !strings.HasSuffix(s, tracking.TorrentSuffix)
			},
		}.background(ctx)
		require.NoError(t, d.Add(dir))

		path := filepath.Join(dir, "created"+tracking.TorrentSuffix)
		require.NoError(t, os.WriteFile(path, []byte("torrent"), 0600))

		select {
		case got := <-enqueued:
			require.Equal(t, path, got)
		case <-time.After(flushed):
			require.FailNow(t, "the torrent created in the directory was never enqueued")
		}
	})

	t.Run("should ignore files that are not torrents", func(t *testing.T) {
		t.Parallel()

		ctx, done := context.WithCancel(t.Context())
		defer done()

		dir := t.TempDir()
		w, err := fsnotify.NewWatcher()
		require.NoError(t, err)
		defer w.Close()

		enqueued := make(chan string, 8)
		pool := asynccompute.New(func(ctx context.Context, path string) error {
			enqueued <- path
			return nil
		})
		defer func() { errorsx.Log(pool.Close()) }()

		d := Directory{
			w:    w,
			pool: pool,
			ignore: func(s string) bool {
				return !strings.HasSuffix(s, tracking.TorrentSuffix)
			},
		}.background(ctx)
		require.NoError(t, d.Add(dir))

		require.NoError(t, os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("not a torrent"), 0600))
		// created after the notes, once it is enqueued the notes would have been as well.
		path := filepath.Join(dir, "created"+tracking.TorrentSuffix)
		require.NoError(t, os.WriteFile(path, []byte("torrent"), 0600))

		select {
		case got := <-enqueued:
			require.Equal(t, path, got, "only the torrent is enqueued")
		case <-time.After(flushed):
			require.FailNow(t, "the torrent created in the directory was never enqueued")
		}

		select {
		case got := <-enqueued:
			require.FailNow(t, "unexpected file enqueued", got)
		case <-time.After(quiet):
		}
	})

	t.Run("should enqueue a path once when several events arrive before a flush", func(t *testing.T) {
		t.Parallel()

		ctx, done := context.WithCancel(t.Context())
		defer done()

		dir := t.TempDir()
		w, err := fsnotify.NewWatcher()
		require.NoError(t, err)
		defer w.Close()

		enqueued := make(chan string, 8)
		pool := asynccompute.New(func(ctx context.Context, path string) error {
			enqueued <- path
			return nil
		})
		defer func() { errorsx.Log(pool.Close()) }()

		d := Directory{
			w:    w,
			pool: pool,
			ignore: func(s string) bool {
				return !strings.HasSuffix(s, tracking.TorrentSuffix)
			},
		}.background(ctx)
		require.NoError(t, d.Add(dir))

		// a create, a chmod and a write of the same path.
		path := filepath.Join(dir, "created"+tracking.TorrentSuffix)
		require.NoError(t, os.WriteFile(path, []byte("torrent"), 0600))
		require.NoError(t, os.Chmod(path, 0644))
		require.NoError(t, os.WriteFile(path, []byte("torrent again"), 0644))

		select {
		case got := <-enqueued:
			require.Equal(t, path, got)
		case <-time.After(flushed):
			require.FailNow(t, "the torrent created in the directory was never enqueued")
		}

		select {
		case got := <-enqueued:
			require.FailNow(t, "the path was enqueued more than once", got)
		case <-time.After(quiet):
		}
	})

	t.Run("should not enqueue a torrent again when it is written to", func(t *testing.T) {
		t.Parallel()

		ctx, done := context.WithCancel(t.Context())
		defer done()

		dir := t.TempDir()
		w, err := fsnotify.NewWatcher()
		require.NoError(t, err)
		defer w.Close()

		enqueued := make(chan string, 8)
		pool := asynccompute.New(func(ctx context.Context, path string) error {
			enqueued <- path
			return nil
		})
		defer func() { errorsx.Log(pool.Close()) }()

		d := Directory{
			w:    w,
			pool: pool,
			ignore: func(s string) bool {
				return !strings.HasSuffix(s, tracking.TorrentSuffix)
			},
		}.background(ctx)
		require.NoError(t, d.Add(dir))

		path := filepath.Join(dir, "created"+tracking.TorrentSuffix)
		require.NoError(t, os.WriteFile(path, []byte("torrent"), 0600))

		select {
		case <-enqueued:
		case <-time.After(flushed):
			require.FailNow(t, "the torrent created in the directory was never enqueued")
		}

		// writes are explicitly ignored, they are the noise of a file still being copied in.
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0600)
		require.NoError(t, err)
		_, err = f.WriteString("more of the torrent")
		require.NoError(t, err)
		require.NoError(t, f.Close())

		select {
		case got := <-enqueued:
			require.FailNow(t, "a write enqueued the torrent again", got)
		case <-time.After(quiet):
		}
	})

	t.Run("should not enqueue a torrent that was removed", func(t *testing.T) {
		t.Parallel()

		ctx, done := context.WithCancel(t.Context())
		defer done()

		dir := t.TempDir()
		path := filepath.Join(dir, "existing"+tracking.TorrentSuffix)
		require.NoError(t, os.WriteFile(path, []byte("torrent"), 0600))

		w, err := fsnotify.NewWatcher()
		require.NoError(t, err)
		defer w.Close()

		enqueued := make(chan string, 8)
		pool := asynccompute.New(func(ctx context.Context, path string) error {
			enqueued <- path
			return nil
		})
		defer func() { errorsx.Log(pool.Close()) }()

		d := Directory{
			w:    w,
			pool: pool,
			ignore: func(s string) bool {
				return !strings.HasSuffix(s, tracking.TorrentSuffix)
			},
		}.background(ctx)
		require.NoError(t, d.Add(dir))

		select {
		case <-enqueued: // the torrent that was already there.
		case <-time.After(flushed):
			require.FailNow(t, "the torrent already in the directory was never enqueued")
		}

		require.NoError(t, os.Remove(path))

		select {
		case got := <-enqueued:
			require.FailNow(t, "a removal enqueued the torrent", got)
		case <-time.After(quiet):
		}
	})

	t.Run("should stop watching when the context is cancelled", func(t *testing.T) {
		t.Parallel()

		ctx, done := context.WithCancel(t.Context())

		dir := t.TempDir()
		w, err := fsnotify.NewWatcher()
		require.NoError(t, err)
		defer w.Close()

		enqueued := make(chan string, 8)
		pool := asynccompute.New(func(ctx context.Context, path string) error {
			enqueued <- path
			return nil
		})
		defer func() { errorsx.Log(pool.Close()) }()

		d := Directory{
			w:    w,
			pool: pool,
			ignore: func(s string) bool {
				return !strings.HasSuffix(s, tracking.TorrentSuffix)
			},
		}.background(ctx)
		require.NoError(t, d.Add(dir))

		done()
		// the loop reads the cancellation between the events it handles.
		time.Sleep(100 * time.Millisecond)

		require.NoError(t, os.WriteFile(filepath.Join(dir, "created"+tracking.TorrentSuffix), []byte("torrent"), 0600))

		select {
		case got := <-enqueued:
			require.FailNow(t, "a torrent was enqueued after the context was cancelled", got)
		case <-time.After(quiet):
		}
	})
}
