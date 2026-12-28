package searchplugin

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/egdaemon/wasinet/wasinet/wnetruntime"
	"github.com/egdaemon/wasinet/wazeronet"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/internal/langx"
	"github.com/retrovibed/retrovibed/retroapi/internal/stringsx"
	"github.com/retrovibed/retrovibed/retroapi/iterx"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"
	"github.com/tetratelabs/wazero/sys"
)

// mode discriminates which subcommand a workload invokes: modeSearch runs
// the query-driven "search" subcommand, modeRecommend runs the query-less
// "recommendations" subcommand a plugin exposes independent of any search
// term (see retroapi/examples/searchplugin-noop's recommendationsCmd).
type mode uint8

const (
	modeSearch mode = iota
	modeRecommend
)

// command is the literal argv[1] Registry invokes a plugin with for this mode.
func (m mode) command() string {
	if m == modeRecommend {
		return "recommendations"
	}
	return "search"
}

// guestSSLCertDir is where each plugin invocation's TLS trust store is
// mounted inside the guest — matched by the SSL_CERT_DIR env var so the
// guest's crypto/x509 can find it.
const guestSSLCertDir = "/etc/ssl/certs"

// guestPluginConfigDir and guestPluginCacheDir are where each plugin
// invocation's per-plugin config/cache directories are mounted inside the
// guest — matched by the CONFIGURATION_DIRECTORY/CACHE_DIRECTORY env vars
// (systemd's ConfigurationDirectory=/CacheDirectory= convention) so the
// plugin can find them without hardcoding the mount point.
const guestPluginConfigDir = "/plugin/config.d"
const guestPluginCacheDir = "/plugin/cache.d"

// Search runs every loaded plugin as a WASI command with
// --mimetype mimetypes[0] [--mimetype mimetypes[1] ...] --query query
// [--adult] [--public], decoding each line of its stdout as a
// *ddiscapi.Import and yielding it. --adult/--public are only ever appended
// when true (see runSearchJob) so a plugin built before either flag existed
// keeps working for ordinary (adult=false, public=false) searches. public
// asks a plugin backed by a private tracker to return zero results instead
// of ignoring the request; a plugin already public treats it as a no-op.
// One plugin's failure is logged and skipped, not fatal to the whole
// sequence. ctx alone governs how long this may run — wrap it with
// context.WithTimeout for a deadline.
//
// WithGenres appends a repeatable [--genre uuid] per genre, again only when
// there are any, so a plugin predating the flag still works for an unfiltered search.
func (r *Registry) Search(ctx context.Context, mimetypes []string, query string, adult, public bool, options ...SearchOption) iterx.Seq[*ddiscapi.Import] {
	seq := langx.Clone(pluginSeq{r: r, mode: modeSearch, mimetypes: mimetypes, query: query, adult: adult, public: public}, options...)
	return &seq
}

// SearchOption customizes a Search.
type SearchOption func(*pluginSeq)

// WithGenres restricts a search to the genres, passed to each plugin as --genre.
func WithGenres(genres ...ddiscapi.Genre) SearchOption {
	return func(t *pluginSeq) {
		t.genres = append(t.genres, genres...)
	}
}

// Recommend runs every loaded plugin as a WASI command with
// --mimetype mimetypes[0] [--mimetype mimetypes[1] ...] [--limit limit]
// [--lang lang] [--adult] [--public], decoding each line of its stdout as a
// *ddiscapi.Import and yielding it. Unlike Search this is query-less - it invokes the
// "recommendations" subcommand, which a plugin exposes independent of any
// search term (see retroapi/examples/searchplugin-noop's
// recommendationsCmd). limit of 0 omits --limit entirely, and lang blank
// omits --lang entirely, letting a plugin fall back to its own default,
// same convention Search uses for --adult/--public. One plugin's failure is
// logged and skipped, not fatal to the whole sequence.
func (r *Registry) Recommend(ctx context.Context, mimetypes []string, limit uint, lang string, adult, public bool) iterx.Seq[*ddiscapi.Import] {
	return &pluginSeq{r: r, mode: modeRecommend, mimetypes: mimetypes, limit: limit, lang: lang, adult: adult, public: public}
}

// pluginSeq is the shared iterx.Seq implementation backing both Search and
// Recommend - mode picks which subcommand/flag set Each's per-plugin
// workload ends up running.
type pluginSeq struct {
	r         *Registry
	mode      mode
	mimetypes []string
	query     string
	limit     uint
	lang      string
	adult     bool
	public    bool
	genres    []ddiscapi.Genre
	err       error
}

// workload is one plugin invocation dispatched onto the registry's shared
// asynccompute pool. results is unbuffered and shared by every job belonging
// to a single pluginSeq.Each call; wg lets the dispatcher know when it is
// safe to close that channel.
type workload struct {
	path      string
	compiled  wazero.CompiledModule
	mode      mode
	mimetypes []string
	query     string
	limit     uint
	lang      string
	adult     bool
	public    bool
	genres    []ddiscapi.Genre
	results   chan<- *ddiscapi.Import
	wg        *sync.WaitGroup
}

// runSearchJob instantiates a single plugin, decodes its stdout as jsonl,
// and streams the results onto j.results. Stdout is piped rather than
// buffered in full so a plugin emitting a large result set never holds its
// entire output resident in memory: the module runs on its own goroutine
// while this one scans and decodes concurrently off the pipe's reader end.
// A plugin failing (non-zero exit, bad jsonl) is logged and skipped, never
// fatal to the job. The only error returned is ctx cancellation while
// blocked handing a result to the dispatcher.
func (r *Registry) runSearchJob(ctx context.Context, j workload) error {
	defer j.wg.Done()

	id := strings.TrimSuffix(filepath.Base(j.path), ".wasm")
	stdoutr, stdoutw := io.Pipe()
	// argv[0] is the conventional program-name slot every CLI parser
	// (including kong.Parse, via os.Args[1:]) discards - the subcommand name
	// must come after it to be seen as the subcommand.
	args := []string{j.path, j.mode.command()}
	if stringsx.Present(j.query) {
		args = append(args, "--query", j.query)
	}
	for _, m := range j.mimetypes {
		args = append(args, "--mimetype", m)
	}
	if j.limit > 0 {
		args = append(args, "--limit", strconv.FormatUint(uint64(j.limit), 10))
	}
	if stringsx.Present(j.lang) {
		args = append(args, "--lang", j.lang)
	}
	// only ever appended when true - see Search's doc comment for why an
	// explicit --adult=false/--public=false is never emitted.
	if j.adult {
		args = append(args, "--adult")
	}
	if j.public {
		args = append(args, "--public")
	}
	// plugins must ignore flags they don't recognise, see retroapi/examples/searchplugin-noop.
	for _, g := range j.genres {
		args = append(args, "--genre", string(g))
	}

	cfg, err := r.sandbox(j.path, args...)
	if err != nil {
		return err
	}
	cfg = cfg.WithName(j.path).WithStdout(stdoutw)

	log.Println("running search plugin", j.path)

	go func() {
		// guests must not share an instance of wasinet, it hands them addresses in their own memory.
		host, err := wazeronet.Module(r.runtime, r.sock).Compile(ctx)
		if err != nil {
			stdoutw.CloseWithError(errorsx.Wrap(err, "unable to compile wasinet"))
			return
		}
		defer host.Close(ctx)

		wasinet, err := r.runtime.InstantiateModule(ctx, host, wazero.NewModuleConfig().WithName(""))
		if err != nil {
			stdoutw.CloseWithError(errorsx.Wrap(err, "unable to instantiate wasinet"))
			return
		}
		defer wasinet.Close(ctx)

		ctx := experimental.WithImportResolver(ctx, func(name string) api.Module {
			if name == wnetruntime.Namespace {
				return wasinet
			}
			return nil
		})

		mod, err := r.runtime.InstantiateModule(ctx, j.compiled, cfg)
		if mod != nil {
			errorsx.Log(mod.Close(ctx))
		}
		// propagates the module's outcome through the pipe itself: a
		// scan already in progress observes it as the read error once
		// buffered output is drained, instead of a side channel.
		stdoutw.CloseWithError(err)
	}()

	cause := scanResults(ctx, id, stdoutr, j)

	// unblocks the writer goroutine if the module is still running so it
	// can observe the failed write and exit instead of leaking; a no-op if
	// the module already finished and closed stdoutw itself.
	errorsx.Log(stdoutr.CloseWithError(cause))

	if exit, ok := errors.AsType[*sys.ExitError](cause); ok {
		if exit.ExitCode() != 0 {
			log.Println("search plugin failed", j.path, cause)
		}
		return nil
	}

	return cause
}

// sandbox builds the module config every command a plugin exposes runs
// under - search, recommendations and env alike - so they all see the same
// host TLS trust store, per-plugin config/cache directories, and .env
// sidecar variables. args must start with argv[0]; callers set the module
// name and stdout.
func (r *Registry) sandbox(path string, args ...string) (wazero.ModuleConfig, error) {
	id := strings.TrimSuffix(filepath.Base(path), ".wasm")
	hostConfigDir := r.PluginConfigDir(id)
	hostCacheDir := r.PluginCacheDir(id)
	if err := os.MkdirAll(hostConfigDir, 0700); err != nil {
		return nil, errorsx.Wrapf(err, "unable to create plugin config directory: %s", hostConfigDir)
	}
	if err := os.MkdirAll(hostCacheDir, 0700); err != nil {
		return nil, errorsx.Wrapf(err, "unable to create plugin cache directory: %s", hostCacheDir)
	}

	wazerofs := wazero.NewFSConfig().
		WithDirMount(r.sslCertDir, guestSSLCertDir).
		WithDirMount(hostConfigDir, guestPluginConfigDir).
		WithDirMount(hostCacheDir, guestPluginCacheDir)
	cfg := wazero.NewModuleConfig().
		WithArgs(args...).
		WithEnv("SSL_CERT_DIR", guestSSLCertDir).
		WithEnv("CONFIGURATION_DIRECTORY", guestPluginConfigDir).
		WithEnv("CACHE_DIRECTORY", guestPluginCacheDir).
		WithFSConfig(wazerofs).
		WithStderr(os.Stderr).
		WithSysWalltime().
		WithSysNanotime()

	envpath := strings.TrimSuffix(path, ".wasm") + ".env"
	envpairs, err := readEnvFile(envpath)
	if err != nil {
		log.Println("unable to read search plugin configuration", envpath, err)
	}
	for _, kv := range envpairs {
		k, v, _ := strings.Cut(kv, "=")
		cfg = cfg.WithEnv(k, v)
	}

	return cfg, nil
}

// scanResults decodes stdout as jsonl and streams each line onto j.results.
// A malformed line is logged and skipped. Returns non-nil only if ctx is
// done while blocked handing a result to the dispatcher.
func scanResults(ctx context.Context, id string, stdout io.Reader, j workload) (failed error) {
	scanner := bufio.NewScanner(stdout)
	defer func() {
		failed = langx.FirstNonZero(failed, scanner.Err())
	}()

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		imp := &ddiscapi.Import{
			Source: id,
		}

		if err := json.Unmarshal(line, imp); err != nil {
			log.Println("search plugin emitted invalid jsonl", j.path, err)
			continue
		}

		select {
		case j.results <- imp:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return nil
}

func (t *pluginSeq) Each(ctx context.Context) iter.Seq[*ddiscapi.Import] {
	return func(yield func(*ddiscapi.Import) bool) {
		cctx, cancel := context.WithCancel(ctx)
		defer cancel()

		results := make(chan *ddiscapi.Import)
		var wg sync.WaitGroup

		go func() {
			defer func() {
				wg.Wait()
				close(results)
			}()

			for path, compiled := range t.r.compiled() {
				select {
				case <-cctx.Done():
					t.err = cctx.Err()
					return
				default:
				}

				if Disabled(path) {
					continue
				}

				wg.Add(1)
				job := workload{
					path:      path,
					compiled:  compiled,
					mode:      t.mode,
					mimetypes: t.mimetypes,
					query:     t.query,
					limit:     t.limit,
					lang:      t.lang,
					adult:     t.adult,
					public:    t.public,
					genres:    t.genres,
					results:   results,
					wg:        &wg,
				}

				if err := t.r.pool.Run(cctx, job); err != nil {
					t.err = err
					wg.Done()
					return
				}
			}
		}()

		for imp := range results {
			if !yield(imp) {
				cancel()
				return
			}
		}
	}
}

func (t *pluginSeq) Err() error {
	return t.err
}
