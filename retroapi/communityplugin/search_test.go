package communityplugin

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/egdaemon/wasinet/wasinet/wnetruntime"
	"github.com/stretchr/testify/require"
)

func TestSearch(t *testing.T) {
	echo := filepath.Join(t.TempDir(), "echo.wasm")
	build := exec.Command("go", "build", "-o", echo, "./.fixtures/echoplugin")
	build.Env = append(build.Environ(), "GOOS=wasip1", "GOARCH=wasm")
	out, err := build.CombinedOutput()
	require.NoError(t, err, string(out))
	cachedir := t.TempDir() // compiling is slow, share it.

	// each environment installs a plugin.
	setup := func(t *testing.T, environments ...string) *Registry {
		t.Helper()
		r, err := newRegistry(t.Context(), wnetruntime.Unrestricted(), OptionConfigDir(t.TempDir()), OptionCacheDir(cachedir))
		require.NoError(t, err)

		dir := t.TempDir()
		for i, environment := range environments {
			wasm := filepath.Join(dir, string(rune('a'+i))+".wasm")
			require.NoError(t, os.Symlink(echo, wasm))
			require.NoError(t, os.WriteFile(EnvPath(wasm), []byte(environment), 0600))
			require.NoError(t, r.Load(t.Context(), wasm))
		}

		return r
	}

	search := func(t *testing.T, r *Registry, timeout time.Duration, query string) (urls []string, err error) {
		t.Helper()
		ctx, done := context.WithTimeout(t.Context(), timeout)
		defer done()

		seq := r.Search(ctx, query)
		for c := range seq.Each(ctx) {
			require.Equal(t, query, c.Description)
			require.EqualValues(t, 60, c.CacheTtl)
			urls = append(urls, c.Url)
		}

		return urls, seq.Err()
	}

	t.Run("yields the results of every plugin, even when one fails", func(t *testing.T) {
		urls, err := search(t, setup(t, "ECHO_NAME=1", "ECHO_NAME=2\nECHO_MODE=fail"), time.Minute, "-planet money")
		require.NoError(t, err)
		require.ElementsMatch(t, []string{"https://example.com/1.xml", "https://example.com/2.xml"}, urls)
	})

	t.Run("a plugin which hangs is stopped and doesn't prevent the others", func(t *testing.T) {
		started := time.Now()
		urls, err := search(t, setup(t, "ECHO_NAME=1", "ECHO_NAME=2\nECHO_MODE=hang"), 2*time.Second, "example")
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.Contains(t, urls, "https://example.com/1.xml")
		require.Less(t, time.Since(started), 30*time.Second)
	})

	t.Run("plugins waiting on the network at the same time don't affect each other", func(t *testing.T) {
		li, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		defer li.Close()
		go func() {
			for {
				conn, err := li.Accept()
				if err != nil {
					return
				}
				time.AfterFunc(500*time.Millisecond, func() { conn.Close() })
			}
		}()

		var environments, expected []string
		for i := range 8 {
			environments = append(environments, fmt.Sprintf("ECHO_NAME=%d\nECHO_MODE=read\nECHO_ADDRESS=%s", i, li.Addr()))
			expected = append(expected, fmt.Sprintf("https://example.com/%d.xml", i), fmt.Sprintf("https://example.com/%d.read.xml", i))
		}

		urls, err := search(t, setup(t, environments...), 30*time.Second, "example")
		require.NoError(t, err)
		require.ElementsMatch(t, expected, urls)
	})

	t.Run("nothing without plugins", func(t *testing.T) {
		urls, err := search(t, setup(t), time.Minute, "example")
		require.NoError(t, err)
		require.Empty(t, urls)
	})
}
