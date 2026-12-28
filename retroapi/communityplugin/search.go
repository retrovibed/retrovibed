//go:build !wasip1

package communityplugin

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egdaemon/wasinet/wasinet/wnetruntime"
	"github.com/egdaemon/wasinet/wazeronet"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/fsx"
	"github.com/retrovibed/retrovibed/retroapi/iterx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"
	"github.com/tetratelabs/wazero/sys"
)

// guestSSLCertDir is where each plugin invocation's TLS trust store is
// mounted inside the guest - matched by the SSL_CERT_DIR env var so the
// guest's crypto/x509 can find it.
const guestSSLCertDir = "/etc/ssl/certs"

// guestPluginConfigDir and guestPluginCacheDir are where each plugin
// invocation's per-plugin config/cache directories are mounted inside the
// guest - matched by the CONFIGURATION_DIRECTORY/CACHE_DIRECTORY env vars.
const guestPluginConfigDir = "/plugin/config.d"
const guestPluginCacheDir = "/plugin/cache.d"

// T is the interface *Registry satisfies for Search - the seam every
// consumer of a community plugin registry should depend on instead of the
// concrete type, so tests can substitute a fake.
type T interface {
	Search(ctx context.Context, query string) iterx.Seq[*deeppool.Community]
}

// None is a T without any plugins.
type None struct{}

func (None) Search(ctx context.Context, query string) iterx.Seq[*deeppool.Community] {
	return iterx.FromSeq(iterx.From[*deeppool.Community]())
}

// Search runs every loaded plugin at once as:
//
//	<path> search --query=<query>
//
// decoding each line of its stdout as a json encoded *deeppool.Community and
// yielding it. Its url is the feed the content of the community comes from, the id and
// account are ignored. One plugin's failure is logged and skipped, not fatal to the
// whole sequence. ctx alone governs how long this may run - wrap it with
// context.WithTimeout for a deadline.
func (r *Registry) Search(_ context.Context, query string) iterx.Seq[*deeppool.Community] {
	return iterx.FromFn(func(ctx context.Context, yield func(*deeppool.Community) bool) error {
		var wg sync.WaitGroup
		results := make(chan *deeppool.Community)

		ctx, done := context.WithCancel(ctx)
		defer done()

		for path, compiled := range r.compiled() {
			wg.Go(func() {
				errorsx.Log(errorsx.Wrapf(r.search(ctx, path, compiled, query, results), "community plugin failed: %s", path))
			})
		}

		go func() {
			wg.Wait()
			close(results)
		}()

		for {
			select {
			case c, ok := <-results:
				if !ok || !yield(c) {
					return nil
				}
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	})
}

func (r *Registry) search(ctx context.Context, path string, compiled wazero.CompiledModule, query string, results chan<- *deeppool.Community) error {
	var stdout bytes.Buffer

	id := strings.TrimSuffix(filepath.Base(path), ".wasm")
	if err := fsx.MkDirs(0700, r.PluginConfigDir(id), r.PluginCacheDir(id)); err != nil {
		return err
	}

	// anonymous, wazero refuses to instantiate a second module under a name that is already live and
	// searches can overlap.
	cfg := wazero.NewModuleConfig().
		WithName("").
		WithArgs(path, "search", "--query="+query).
		WithEnv("SSL_CERT_DIR", guestSSLCertDir).
		WithEnv("CONFIGURATION_DIRECTORY", guestPluginConfigDir).
		WithEnv("CACHE_DIRECTORY", guestPluginCacheDir).
		WithFSConfig(wazero.NewFSConfig().
			WithDirMount(r.sslCertDir, guestSSLCertDir).
			WithDirMount(r.PluginConfigDir(id), guestPluginConfigDir).
			WithDirMount(r.PluginCacheDir(id), guestPluginCacheDir)).
		WithStdout(&stdout).
		WithStderr(os.Stderr).
		WithSysWalltime().
		WithSysNanotime().WithSysNanosleep()

	envpairs, err := readEnvFile(EnvPath(path))
	if err != nil {
		log.Println("unable to read community plugin configuration", EnvPath(path), err)
	}
	for _, kv := range envpairs {
		k, v, _ := strings.Cut(kv, "=")
		cfg = cfg.WithEnv(k, v)
	}

	log.Println("running community plugin", path)

	// guests must not share an instance of wasinet, it hands them addresses in their own memory.
	host, err := wazeronet.Module(r.runtime, r.sock).Compile(ctx)
	if err != nil {
		return errorsx.Wrap(err, "unable to compile wasinet")
	}
	defer host.Close(ctx)

	wasinet, err := r.runtime.InstantiateModule(ctx, host, wazero.NewModuleConfig().WithName(""))
	if err != nil {
		return errorsx.Wrap(err, "unable to instantiate wasinet")
	}
	defer wasinet.Close(ctx)

	ctx = experimental.WithImportResolver(ctx, func(name string) api.Module {
		if name == wnetruntime.Namespace {
			return wasinet
		}
		return nil
	})

	mod, failed := r.runtime.InstantiateModule(ctx, compiled, cfg)
	if mod != nil {
		errorsx.Log(mod.Close(ctx))
	}
	if exit, ok := errors.AsType[*sys.ExitError](failed); ok && exit.ExitCode() == 0 {
		failed = nil
	}

	// a plugin which failed can still have found something.
	for line := range bytes.Lines(stdout.Bytes()) {
		var c deeppool.Community
		if err := jsonx.Unmarshal(line, &c); err != nil {
			log.Println("community plugin emitted invalid jsonl", path, err)
			continue
		}

		select {
		case results <- &c:
		case <-ctx.Done():
			return failed
		}
	}

	return failed
}
