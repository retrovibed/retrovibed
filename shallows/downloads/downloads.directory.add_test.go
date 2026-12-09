package downloads

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/retrovibed/retrovibed/retroapi/asynccompute"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestDirectoryAdd(t *testing.T) {
	t.Run("should enqueue the torrents already in the directory and skip other files", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "existing"+tracking.TorrentSuffix), []byte("torrent"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("not a torrent"), 0600))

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
		}

		require.NoError(t, d.Add(dir))

		select {
		case path := <-enqueued:
			require.Equal(t, filepath.Join(dir, "existing"+tracking.TorrentSuffix), path)
		case <-time.After(5 * time.Second):
			require.FailNow(t, "the torrent already in the directory was never enqueued")
		}

		select {
		case path := <-enqueued:
			require.FailNow(t, "unexpected file enqueued", path)
		case <-time.After(200 * time.Millisecond):
		}
	})

	t.Run("should ask the ignore function about the name relative to the directory", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "sub"), 0700))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "top"+tracking.TorrentSuffix), []byte("torrent"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("not a torrent"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "sub", "nested"+tracking.TorrentSuffix), []byte("torrent"), 0600))

		w, err := fsnotify.NewWatcher()
		require.NoError(t, err)
		defer w.Close()

		pool := asynccompute.New(func(ctx context.Context, path string) error { return nil })
		defer func() { errorsx.Log(pool.Close()) }()

		var asked []string
		d := Directory{
			w:    w,
			pool: pool,
			ignore: func(s string) bool {
				asked = append(asked, s)
				return false
			},
		}

		require.NoError(t, d.Add(dir))
		require.NoError(t, pool.Close())

		slices.Sort(asked)
		// the directory itself is not a candidate, and the name is never the directory being added.
		require.Equal(t, []string{"notes.txt", "sub/nested" + tracking.TorrentSuffix, "top" + tracking.TorrentSuffix}, asked)
	})

	t.Run("should enqueue the torrents in subdirectories", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "sub", "deeper"), 0700))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "top"+tracking.TorrentSuffix), []byte("torrent"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "sub", "nested"+tracking.TorrentSuffix), []byte("torrent"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "sub", "deeper", "deepest"+tracking.TorrentSuffix), []byte("torrent"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "sub", "deeper", "notes.txt"), []byte("not a torrent"), 0600))

		w, err := fsnotify.NewWatcher()
		require.NoError(t, err)
		defer w.Close()

		enqueued := make(chan string, 16)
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
		}

		require.NoError(t, d.Add(dir))
		require.NoError(t, pool.Close())
		close(enqueued)

		var got []string
		for path := range enqueued {
			got = append(got, path)
		}
		slices.Sort(got)

		require.Equal(t, []string{
			filepath.Join(dir, "sub", "deeper", "deepest"+tracking.TorrentSuffix),
			filepath.Join(dir, "sub", "nested"+tracking.TorrentSuffix),
			filepath.Join(dir, "top"+tracking.TorrentSuffix),
		}, got)
	})

	t.Run("should not enqueue a directory named like a torrent", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "looks"+tracking.TorrentSuffix), 0700))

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
		}

		require.NoError(t, d.Add(dir))
		require.NoError(t, pool.Close())
		close(enqueued)

		require.Empty(t, enqueued, "directories are not torrents")
	})

	t.Run("should succeed and enqueue nothing for an empty directory", func(t *testing.T) {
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
		}

		require.NoError(t, d.Add(dir))
		require.NoError(t, pool.Close())
		close(enqueued)

		require.Empty(t, enqueued)
	})

	t.Run("should watch the directory for changes", func(t *testing.T) {
		dir := t.TempDir()

		w, err := fsnotify.NewWatcher()
		require.NoError(t, err)
		defer w.Close()

		pool := asynccompute.New(func(ctx context.Context, path string) error { return nil })
		defer func() { errorsx.Log(pool.Close()) }()

		d := Directory{
			w:      w,
			pool:   pool,
			ignore: func(s string) bool { return false },
		}

		require.NoError(t, d.Add(dir))
		require.Contains(t, w.WatchList(), dir)
	})

	t.Run("should fail when the directory does not exist", func(t *testing.T) {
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
			w:      w,
			pool:   pool,
			ignore: func(s string) bool { return false },
		}

		missing := filepath.Join(t.TempDir(), "missing")
		err = d.Add(missing)
		require.Error(t, err)
		require.ErrorContains(t, err, "unable to watch")

		require.NoError(t, pool.Close())
		close(enqueued)
		require.Empty(t, enqueued)
	})
}
