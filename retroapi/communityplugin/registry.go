//go:build !wasip1

// Package communityplugin loads and runs sandboxed WASM community plugins.
// They find communities hosted elsewhere, e.g. podcasts, the same way search
// plugins (retroapi/searchplugin) find content - see search.go for the protocol.
package communityplugin

import (
	"context"
	"maps"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egdaemon/wasinet/wasinet/wnetruntime"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/fsx"
	"github.com/retrovibed/retrovibed/retroapi/internal/langx"
	"github.com/retrovibed/retrovibed/retroapi/userx"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// Registry loads and holds compiled community-plugin wasm modules, keeping
// them resident so repeated runs never re-read or re-compile from disk
// - that only happens once per plugin, when the directory watcher reports
// it.
type Registry struct {
	runtime wazero.Runtime
	// sock is the network of every plugin invocation.
	sock wnetruntime.Socket
	// sslCertDir is the host's real (symlink-resolved) TLS trust store
	// directory, mounted read-only into every plugin invocation so guest
	// TLS verification (system cert lookup via SSL_CERT_DIR) works -
	// wasip1 has no trust store of its own.
	sslCertDir string

	// configdir is the config root (e.g. userx.DefaultConfigDir(...)) this
	// registry's plugins read per-plugin config from
	// (PluginConfigDir(configdir, name), under CommunityPluginDir(configdir)).
	configdir string
	// cachedir is the cache root (e.g. userx.DefaultCacheDirectory(...))
	// this registry's plugins write per-plugin cache state to
	// (PluginCacheDir(cachedir, name), under CommunityPluginDir(cachedir)).
	cachedir string

	mu      sync.RWMutex
	modules map[string]wazero.CompiledModule
}

// Option customizes a Registry built by NewRegistry/NewRegistryWithSocket.
type Option func(*Registry)

// OptionConfigDir overrides the config root a Registry's plugins read
// per-plugin config from (default: userx.DefaultConfigDir(userx.DefaultRelRoot())).
// Also where the community.d plugin directory itself is watched from.
func OptionConfigDir(dir string) Option {
	return func(r *Registry) { r.configdir = dir }
}

// OptionCacheDir overrides the cache root a Registry's plugins write
// per-plugin cache state to (default: userx.DefaultCacheDirectory(userx.DefaultRelRoot())).
func OptionCacheDir(dir string) Option {
	return func(r *Registry) { r.cachedir = dir }
}

// NewRegistry builds a Registry using wasinet's default Virtual socket
// (public addresses only - plugins never open real kernel sockets, every
// dial/lookup goes through the host's *net.Dialer/*net.Resolver instead).
// See NewRegistryWithSocket to substitute a different wnetruntime.Socket.
func NewRegistry(ctx context.Context, options ...Option) (*Registry, error) {
	return NewRegistryWithSocket(ctx, defaultSocket(), options...)
}

// NewRegistryWithSocket builds a Registry using sock for wasinet's guest
// networking instead of the default Virtual/PublicFirewall socket - e.g. to
// route plugin traffic through a different Dialer/Resolver (wireguard,
// dnscache, a test double) - and starts watching the well-known community.d
// plugin directory (CommunityPluginDir(${vars_user_configuration_directory}))
// for changes. Pass OptionConfigDir/OptionCacheDir to point a Registry at
// different roots (e.g. a t.TempDir() in tests) instead of the real,
// hardcoded userx directories.
func NewRegistryWithSocket(ctx context.Context, sock wnetruntime.Socket, options ...Option) (*Registry, error) {
	r, err := newRegistry(ctx, sock, options...)
	if err != nil {
		return nil, err
	}

	if err := watch(ctx, r, CommunityPluginDir(r.configdir)); err != nil {
		return nil, err
	}

	return r, nil
}

func defaultSocket() wnetruntime.Socket {
	return wnetruntime.Virtual(&net.Dialer{}, &net.ListenConfig{}, net.DefaultResolver, wnetruntime.PublicFirewall())
}

// newRegistry builds the wazero runtime + WASI wiring for sock
// without starting the community.d directory watch, so tests can Load plugins
// directly without touching the real, hardcoded plugin directory.
func newRegistry(ctx context.Context, sock wnetruntime.Socket, options ...Option) (*Registry, error) {
	r := langx.Clone(Registry{
		sock: sock,
		sslCertDir: langx.FirstNonZero(
			fsx.LocatePhysicalPath(
				"/etc/ssl/certs",
				"/etc/pki/tls/certs",
				"/usr/share/ca-certificates",
			),
			"/etc/ssl/certs",
		),
		configdir: userx.DefaultConfigDir(userx.DefaultRelRoot()),
		cachedir:  userx.DefaultCacheDirectory(userx.DefaultRelRoot()),
		modules:   map[string]wazero.CompiledModule{},
	}, options...)

	if err := fsx.MkDirs(0700, r.cachedir, r.configdir); err != nil {
		return nil, errorsx.Wrap(err, "unable to ensure registry directories exist")
	}

	// Plugins are large (tens of MB) wasm binaries; without a persistent
	// compilation cache wazero AOT-compiles every one of them from scratch
	// on every daemon start, which can add tens of seconds to startup.
	// Caching compiled code here means only new/changed plugins pay that
	// cost.
	compiledir := filepath.Join(r.cachedir, "wazero.compiled")
	if err := os.MkdirAll(compiledir, 0700); err != nil {
		return nil, errorsx.Wrap(err, "unable to create wazero compilation cache directory")
	}

	cache, err := wazero.NewCompilationCacheWithDir(compiledir)
	if err != nil {
		return nil, errorsx.Wrap(err, "unable to open wazero compilation cache")
	}

	// closing on context done stops plugins which are still running when the search is over.
	runtime := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithCompilationCache(cache).WithCloseOnContextDone(true))

	if _, err := wasi_snapshot_preview1.Instantiate(ctx, runtime); err != nil {
		return nil, errorsx.Wrap(err, "unable to instantiate wasi")
	}

	r.runtime = runtime

	return &r, nil
}

// CommunityPluginDir is the well-known community.d directory nested under root -
// the config-rooted form (root = userx.DefaultConfigDir(userx.DefaultRelRoot()))
// is where plugin .wasm/.env files live; the cache-rooted form
// (root = userx.DefaultCacheDirectory(userx.DefaultRelRoot())) is its
// cache-side analogue.
func CommunityPluginDir(root string) string {
	return filepath.Join(root, "community.d")
}

// EnvPath is the .env sidecar belonging to the plugin installed at wasm - a
// sibling file with the .wasm suffix swapped for .env. Every consumer of a
// plugin's configuration resolves it through here so the rule cannot drift
// between them. Because it is derived from the path rather
// than the file's contents, each symlink to a shared module gets its own
// configuration.
func EnvPath(wasm string) string {
	return strings.TrimSuffix(wasm, ".wasm") + ".env"
}

// PluginConfigDir is the well-known per-plugin configuration directory,
// nested under root's community.d: {root}/community.d/{name}.config.d.
func PluginConfigDir(root string, name string) string {
	return filepath.Join(CommunityPluginDir(root), name+".config.d")
}

// PluginCacheDir is the well-known per-plugin cache directory, nested under
// root's community.d: {root}/community.d/{name}.cache.d.
func PluginCacheDir(root string, name string) string {
	return filepath.Join(CommunityPluginDir(root), name+".cache.d")
}

// PluginConfigDir returns this registry's per-plugin config directory for name.
func (r *Registry) PluginConfigDir(name string) string {
	return PluginConfigDir(r.configdir, name)
}

// PluginCacheDir returns this registry's per-plugin cache directory for name.
func (r *Registry) PluginCacheDir(name string) string {
	return PluginCacheDir(r.cachedir, name)
}

// Load compiles path (a .wasm file) and adds it to the registry. Compiling
// is the only disk IO this package performs after startup, and happens
// exactly once per plugin file.
func (r *Registry) Load(ctx context.Context, path string) error {
	bin, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	compiled, err := r.runtime.CompileModule(ctx, bin)
	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.modules[path] = compiled

	return nil
}

// Unload removes a previously loaded plugin.
func (r *Registry) Unload(path string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.modules, path)
}

// compiled returns a copy of the loaded plugins by path.
func (r *Registry) compiled() map[string]wazero.CompiledModule {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return maps.Clone(r.modules)
}
