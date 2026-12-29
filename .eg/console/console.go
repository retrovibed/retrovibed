package console

import (
	"context"
	"eg/compute/tarballs"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egdaemon/eg/runtime/wasi/eg"
	"github.com/egdaemon/eg/runtime/wasi/egenv"
	"github.com/egdaemon/eg/runtime/wasi/shell"
	"github.com/egdaemon/eg/runtime/x/wasi/egarch"
	"github.com/egdaemon/eg/runtime/x/wasi/eggolang"
	"github.com/egdaemon/eg/runtime/x/wasi/egtarball"
)

// ID is the application identifier shared by every store listing of the console:
// the android applicationId and the iOS bundle identifier.
const ID = "space.retrovibe.retrovibed"

func flutterRuntimev2(v shell.Command) shell.Command {
	return v.
		Directory(egenv.DirectoryWorking("console")).
		Environ("CI", egenv.String("", "CI")).
		EnvironFrom(eggolang.Env()...).
		Environ("GOTMPDIR", egenv.DirectoryWorkload(".eg", "golang")).
		Environ("PUB_CACHE", egenv.DirectoryCache(".eg", "dart")).
		Environ("RETROVIBED_SHARED_NATIVE_LIBS_DIRECTORY", egenv.DirectoryWorkload("native.libs")).
		Environ("NIX_RETROVIBED_SHARED_NATIVE_LIBS", egenv.DirectoryWorkload("native.libs", "example.so"))
}

// flutterDevRuntime is flutterRuntimev2 with the native libraries of local development.
func flutterDevRuntime(v shell.Command) shell.Command {
	return flutterRuntimev2(v).
		Environ("RETROVIBED_SHARED_NATIVE_LIBS_DIRECTORY", egenv.DirectoryCache("dev.native.libs")).
		Environ("NIX_RETROVIBED_SHARED_NATIVE_LIBS", egenv.DirectoryCache("dev.native.libs", "example.so"))
}

func Tests(ctx context.Context, _ eg.Op) error {
	runtime := flutterDevRuntime(shell.Runtime())
	return shell.Run(
		ctx,
		runtime.New("mkdir -p ${GOTMPDIR}"),
		runtime.New("flutter test --reporter failures-only").Timeout(10*time.Minute),
	)
}

func Linting(ctx context.Context, _ eg.Op) error {
	runtime := flutterRuntimev2(shell.Runtime())
	return shell.Run(
		ctx,
		runtime.New("mkdir -p ${GOTMPDIR}"),
		runtime.New("flutter analyze"),
	)
}

func GenerateTestBinding(ctx context.Context, _ eg.Op) error {
	runtime := flutterDevRuntime(shell.Runtime())
	return shell.Run(
		ctx,
		runtime.New("go -C retrovibedbind build -buildmode=c-shared -buildvcs=true --tags duckdb_use_lib -o ${RETROVIBED_SHARED_NATIVE_LIBS_DIRECTORY}/libretrovibed.so ./...").
			Timeout(egenv.TTL()),
		runtime.New("dart run ffigen --config ffigen.yaml"),
	)
}

func GenerateDevBinding(runtime shell.Command, outdir string, staticdirs ...string) eg.OpFn {
	return func(ctx context.Context, _ eg.Op) error {
		var cgoFlags strings.Builder

		// rpath so libretrovibed.so loads the dev libduckdb.so built alongside it rather than
		// whatever libduckdb.so the system happens to provide.
		for _, dir := range staticdirs {
			fmt.Fprintf(&cgoFlags, " -L%s -Wl,-rpath,%s", dir, dir)
		}

		// hide libgcc's unwinder so predicttext's rust backtraces don't bind to flutter's
		// partial libunwind export (flutter/flutter#197043).
		fmt.Fprintf(&cgoFlags, " -static-libgcc -Wl,--exclude-libs,libgcc.a:libgcc_eh.a")

		runtime := flutterRuntimev2(runtime)
		return shell.Run(
			ctx,
			runtime.New("go -C retrovibedbind build -buildmode=c-shared -buildvcs=true --tags duckdb_use_lib,localdev,retrovibed,neural,ffmpeg_disabled -o ${OUTDIR}/libretrovibed.so ./...").
				Timeout(egenv.TTL()).
				Environ("OUTDIR", outdir).
				Environ("CGO_LDFLAGS", strings.TrimSpace(cgoFlags.String())),
			runtime.New("dart run ffigen --config ffigen.yaml"),
		)
	}
}

func GenerateDevStaticBinding(rt shell.Command, outdir string, staticdirs ...string) eg.OpFn {
	return func(ctx context.Context, _ eg.Op) error {
		var cgoFlags strings.Builder

		for _, dir := range staticdirs {
			fmt.Fprintf(&cgoFlags, " -L%s", dir)
		}

		// 1. Link to the clean dynamic libduckdb.so to drop duplicate symbol issues
		// 2. Explicitly bind libpredicttext.a statically so its Rust code is baked inside
		// duckdb is an absolute disaster to statically link
		fmt.Fprintf(&cgoFlags, " -static-libstdc++ -Wl,-z,max-page-size=16384")

		runtime := flutterRuntimev2(rt)
		return shell.Run(
			ctx,
			runtime.Newf(
				"go -C retrovibedbind build -trimpath -buildmode=c-shared -buildvcs=true --tags duckdb_use_static_lib,localdev,retrovibed,neural -o ${OUTDIR}/libretrovibed.so .",
			).
				Environ("OUTDIR", outdir).
				Environ("CGO_LDFLAGS", strings.TrimSpace(cgoFlags.String())),
		)
	}
}

// GenerateStaticBinding links the go static binding, searching staticdirs
// for duckdb/predicttext's .a (and any .so byproduct) via CGO_LDFLAGS -L,
// but writing the resulting libretrovibed.so to outdir. These are
// deliberately separate: outdir is the jniLibs-visible directory gradle
// packages every .so it finds in — duckdb and predicttext are statically
// linked into the output (verify with `readelf -d libretrovibed.so`: no
// libduckdb.so/libpredicttext.so NEEDED entries), so their intermediate
// build artifacts must live in staticdirs instead, never in outdir.
func GenerateStaticBinding(outdir string, rt shell.Command, staticdirs ...string) eg.OpFn {
	return func(ctx context.Context, _ eg.Op) error {
		var cgoFlags strings.Builder
		for _, dir := range staticdirs {
			fmt.Fprintf(&cgoFlags, "-L%s ", dir)
		}
		fmt.Fprintf(&cgoFlags, "-static-libstdc++ -Wl,-z,max-page-size=16384")

		runtime := flutterRuntimev2(rt)
		return shell.Run(
			ctx,
			runtime.Newf(
				"go -C retrovibedbind build -trimpath -buildmode=c-shared -buildvcs=true --tags duckdb_use_static_lib,retrovibed,neural -o %s/libretrovibed.so .",
				outdir,
			).Environ("CGO_LDFLAGS", strings.TrimSpace(cgoFlags.String())),
		)
	}
}

func AndroidRuntime(target string) shell.Command {
	return shell.Runtime().
		Environ("GOOS", "android").
		Environ("CGO_ENABLED", "1").
		Environ("GRADLE_USER_HOME", egenv.DirectoryCache("gradle")).
		Environ("CC", fmt.Sprintf("/opt/android-sdk/ndk/27.0.12077973/toolchains/llvm/prebuilt/linux-x86_64/bin/clang --sysroot=/opt/android-sdk/ndk/27.0.12077973/toolchains/llvm/prebuilt/linux-x86_64/sysroot -target %s", target)).
		Environ("CXX", fmt.Sprintf("/opt/android-sdk/ndk/27.0.12077973/toolchains/llvm/prebuilt/linux-x86_64/bin/clang++ --sysroot=/opt/android-sdk/ndk/27.0.12077973/toolchains/llvm/prebuilt/linux-x86_64/sysroot -target %s", target))
}

func Generate(ctx context.Context, op eg.Op) error {
	return eg.Sequential(
		GenerateFlutter,
		GenerateProtocol,
	)(ctx, op)
}

func GenerateFlutter(ctx context.Context, _ eg.Op) error {
	runtime := flutterRuntimev2(shell.Runtime())
	return shell.Run(
		ctx,
		runtime.New("mkdir -p ${GOTMPDIR}"),
		runtime.New("flutter create --org space.retrovibe --platforms=linux,macos,ios,android .").Timeout(egenv.TTL()),
		runtime.New("flutter config --enable-native-assets"),
		// these two commands are intended to fix corrupted dart cache from package updates results in failed builds.
		// the problem presents as an OOM kill but is really just a shitty dart implementation.
		runtime.New("dart pub cache gc --force"),
		runtime.New("dart pub cache repair"),
		runtime.New("flutter pub get"),
		runtime.New("dart run flutter_launcher_icons"),
	)
}

func GenerateProtocol(ctx context.Context, _ eg.Op) error {
	runtime := shell.Runtime()
	return shell.Run(
		ctx,
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/meta/meta.daemon.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/meta/meta.profile.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/meta/meta.authz.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/meta/meta.account.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/meta/meta.authn.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/meta/meta.network.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/meta/meta.torrent.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/meta/meta.dht.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/meta/meta.discovery.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/meta/meta.search.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/billing/meta.billing.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/quotas/meta.quota.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/wireguard/meta.wireguard.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/audio/meta.audio.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/media/media.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/media/media.known.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/media/media.filesystem.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/media/media.recent.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/media/ddisc.locate.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/media/media.autoimport.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/media/content.addressable.storage.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/library/library.watch.proto"),
		// remote control command stream
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/media/media.proto .proto/media/media.remote.control.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/ddisc/ddisc.discovery.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/rss/rss.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/community/community.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/community/community.proto .proto/community/community.metrics.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/community/community.proto .proto/community/community.publish.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/community/community.proto .proto/community/community.social.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/community/community.proto .proto/ftux/ftux.proto"),
		// frontend exclusive
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/storage/storage.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/torrents/torrent.proto"),
		runtime.New("PATH=\"${PATH}:${HOME}/.pub-cache/bin\" protoc --dart_out=grpc:console/lib -I.proto .proto/ddisc/plugin/searchplugin.proto"),
	)
}

func Install() eg.OpFn {
	return func(ctx context.Context, o eg.Op) error {
		dstdir := filepath.Join(egtarball.Path(tarballs.Retrovibed()), "usr", "lib", "retrovibed")
		bundledir := egenv.DirectoryWorking("console", "build", "linux", egarch.Dart(), "release", "bundle")
		runtime := shell.Runtime().
			Environ("FLUTTER_RELEASE_BUNDLE", bundledir).
			Environ("OUTPUTDIR", dstdir)

		return eg.Sequential(
			shell.Op(
				runtime.New("rsync --mkpath -av ${FLUTTER_RELEASE_BUNDLE}/* ${OUTPUTDIR}/"),
				// flutter names the executable after the pubspec package (retrovibed); retrovibed is the cli
				// entry point which execs the console as retrovibe (see retrovibed console).
				runtime.New("mv ${OUTPUTDIR}/retrovibed ${OUTPUTDIR}/retrovibe"),
			),
		)(ctx, o)
	}
}

func runDev(cmd string, rt shell.Command, envopts ...func(shell.Command) shell.Command) eg.OpFn {
	return func(ctx context.Context, _ eg.Op) error {
		runtime := devRuntime(rt)
		for _, envopt := range envopts {
			runtime = envopt(runtime)
		}
		return shell.Run(
			ctx,
			runtime.New(cmd).Timeout(egenv.TTL()),
		)
	}
}

func RunDev(cmd string, envopts ...func(shell.Command) shell.Command) eg.OpFn {
	rt := shell.Runtime().
		// Environ("RETROVIBED_META_ENDPOINT", "localhost:8081").
		// Environ("RETROVIBED_CONSOLE_ENDPOINT", "localhost:8080")
		Environ("RETROVIBED_META_ENDPOINT", "api.retrovibe.space").
		Environ("RETROVIBED_CONSOLE_ENDPOINT", "console.retrovibe.space")
	return runDev(cmd, rt, envopts...)
}
