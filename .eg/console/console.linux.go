package console

import (
	"context"
	"path/filepath"

	"github.com/egdaemon/eg/runtime/wasi/eg"
	"github.com/egdaemon/eg/runtime/wasi/egenv"
	"github.com/egdaemon/eg/runtime/wasi/shell"
)

// linuxReleaseRuntime applies flutterRuntimev2's defaults and then points the native-libs
// directory at the workload, the same way androidRuntime and darwinRuntime do. dev.native.libs
// belongs to local development: the dev console watches it and hook/build.dart bundles every
// library it finds there, so release builds must neither write to nor read from it.
func linuxReleaseRuntime(runtime shell.Command) shell.Command {
	dir := egenv.DirectoryWorkload("native.libs")
	return flutterRuntimev2(runtime).
		Environ("RETROVIBED_SHARED_NATIVE_LIBS_DIRECTORY", dir).
		Environ("NIX_RETROVIBED_SHARED_NATIVE_LIBS", filepath.Join(dir, "example.so"))
}

// CompileBinding builds the release libretrovibed.so, BuildLinuxRelease bundles it.
func CompileBinding(ctx context.Context, o eg.Op) error {
	runtime := linuxReleaseRuntime(shell.Runtime())

	return shell.Run(
		ctx,
		runtime.New("mkdir -p ${RETROVIBED_SHARED_NATIVE_LIBS_DIRECTORY} ${GOTMPDIR}"),
		runtime.New("go -C retrovibedbind build -buildmode=c-shared -buildvcs=true --tags duckdb_use_lib,retrovibed,neural -o ${RETROVIBED_SHARED_NATIVE_LIBS_DIRECTORY}/libretrovibed.so .").
			Timeout(egenv.TTL()).
			// hide libgcc's unwinder so predicttext's rust backtraces don't bind to flutter's
			// partial libunwind export (flutter/flutter#197043).
			Environ("CGO_LDFLAGS", "-L"+egenv.DirectoryCache("neurals")+" -static-libgcc -Wl,--exclude-libs,libgcc.a:libgcc_eh.a"),
	)
}

// BuildLinux builds the console against the libraries in dev.native.libs.
func BuildLinux(ctx context.Context, _ eg.Op) error {
	return buildLinux(ctx, flutterRuntimev2(shell.Runtime()))
}

// BuildLinuxRelease builds the console against the library built by CompileBinding.
func BuildLinuxRelease(ctx context.Context, _ eg.Op) error {
	return buildLinux(ctx, linuxReleaseRuntime(shell.Runtime()))
}

func buildLinux(ctx context.Context, runtime shell.Command) error {
	return shell.Run(
		ctx,
		runtime.New("flutter build linux -v --release lib/main.dart").
			Timeout(egenv.TTL()),
	)
}
