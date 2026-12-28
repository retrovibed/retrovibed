// Package pluginx holds the mechanics both plugin install commands share -
// search plugins (retroapi/searchplugin) and publish plugins
// (retroapi/publishplugin) are installed the same way: fetch a go module,
// cross compile its main package to wasip1/wasm, drop the result in the
// registry's watched directory. Only the directory and the sidecar
// bookkeeping differ, and those stay in the commands themselves.
package pluginx

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
)

// Clone clones uri (a git URL) into a new temp directory and returns its
// path; the caller is responsible for removing it.
func Clone(ctx context.Context, uri, branch string) (dir string, err error) {
	dir, err = os.MkdirTemp("", "retrovibed-plugin-install-*")
	if err != nil {
		return "", errorsx.Wrap(err, "unable to create temp directory")
	}

	cmd := exec.CommandContext(ctx, "git", "clone", "--branch", branch, "--single-branch", "--depth", "1", uri, dir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err = cmd.Run(); err != nil {
		os.RemoveAll(dir)
		return "", errorsx.Wrapf(err, "unable to clone repository: %s", uri)
	}

	return dir, nil
}

// Compile cross-compiles pkg (relative to dir, a go module root) to a
// wasip1/wasm binary at output. Each bake entry ("main.KEY=VALUE") becomes
// a `-X` linker flag, letting an install bake install-specific defaults
// into the binary (see retroapi/examples/searchplugin-noop's source var for
// what a plugin does with a baked value).
func Compile(ctx context.Context, dir, pkg, output string, bake []string) error {
	xflags := make([]string, 0, len(bake)*2)
	for _, kv := range bake {
		xflags = append(xflags, "-X", kv)
	}

	// go stamps the build by running git, a launcher can start that git in a directory other than
	// cmd.Dir (the AppImage does, it fails with 'not a git repository'). tell git where the
	// repository is rather than relying on its working directory.
	root, err := filepath.Abs(dir)
	if err != nil {
		return errorsx.Wrapf(err, "unable to resolve plugin directory: %s", dir)
	}

	// the module can be a subdirectory of the repository.
	for d := root; d != filepath.Dir(d); d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			root = d
			break
		}
	}

	cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-ldflags", strings.Join(xflags, " "), "-o", output, pkg)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "GIT_DIR="+filepath.Join(root, ".git"), "GIT_WORK_TREE="+root)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
