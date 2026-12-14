package shallows

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egdaemon/eg/runtime/wasi/eg"
	"github.com/egdaemon/eg/runtime/wasi/egenv"
	"github.com/egdaemon/eg/runtime/wasi/shell"
)

const (
	// the dev/unit3d workload (deeppool repository) serves on this port of the host.
	devUnit3dPort = 8090

	// ids seeded by UNIT3D's CategorySeeder, see deeppool/.eg/unit3d.
	devUnit3dCategoryMovies = 1
	devUnit3dCategoryTV     = 2
)

// DevUnit3dAPIKey the api key of the dev/unit3d owner account, must match deeppool's unit3d.APIKey.
func DevUnit3dAPIKey() string {
	return egenv.String("retrovibed-dev-unit3d-apikey", "UNIT3D_APIKEY")
}

// DevUnit3dDomain where the dev/unit3d instance is reachable from this workload,
// it is served by the host so we go through the container host alias.
func DevUnit3dDomain() string {
	return egenv.String(fmt.Sprintf("http://host.containers.internal:%d", devUnit3dPort), "UNIT3D_DOMAIN")
}

// DevPluginRepository the repository of the search plugins, a local directory or git url.
func DevPluginRepository() string {
	return egenv.String("git@git.sr.ht:~jatone/retroscaped", "RETROVIBED_DEV_PLUGIN_REPOSITORY")
}

// devdir the isolated config and data directory of the dev daemon, keeps it away from the user's real library.
func devdir(rel ...string) string {
	return egenv.DirectoryCache(append([]string{"dev.daemon"}, rel...)...)
}

func devruntime() shell.Command {
	return shellruntime().
		Environ("XDG_CONFIG_HOME", devdir("config")).
		Environ("XDG_DATA_HOME", devdir("data")).
		Environ("XDG_CACHE_HOME", devdir("cache"))
}

func devbinary() string {
	return filepath.Join(devdir("bin"), "retrovibed")
}

// DevDaemonBuild compiles the daemon into the cache directory.
func DevDaemonBuild(ctx context.Context, _ eg.Op) error {
	gruntime := shellruntime()
	return shell.Run(
		ctx,
		gruntime.Newf("mkdir -p %s", filepath.Dir(devbinary())),
		gruntime.Newf("go build -tags %s -o %s ./cmd/retrovibe", strings.Join(buildTags, ","), devbinary()),
	)
}

// DevDaemonPlugins installs the search plugins as documented in the README, the unit3d plugin
// is pointed at the dev/unit3d instance. unit3d without meilisearch needs UNIT3D_DRIVER=sql.
func DevDaemonPlugins(ctx context.Context, _ eg.Op) error {
	gruntime := devruntime()
	return shell.Run(
		ctx,
		gruntime.Newf("%s ddisc search plugin install %s --package ./piratebay --name piratebay", devbinary(), DevPluginRepository()),
		gruntime.Newf("%s ddisc search plugin install %s --package ./leetx --name leetx", devbinary(), DevPluginRepository()),
		gruntime.Newf(
			"%s ddisc search plugin install %s --package ./unit3d --name unit3d -e UNIT3D_DOMAIN=%s -e UNIT3D_DRIVER=sql -b main.categoryMovies=%d -b main.categoryTV=%d -b \"main.apiKey=%s\"",
			devbinary(), DevPluginRepository(), DevUnit3dDomain(), devUnit3dCategoryMovies, devUnit3dCategoryTV, DevUnit3dAPIKey(),
		),
	)
}

// DevDaemonServe runs the daemon for the duration of the ttl. search plugins are blocked from
// private networks by default, the dev/unit3d instance is served through the container host
// alias so the private ranges are explicitly allowed.
func DevDaemonServe(ctx context.Context, _ eg.Op) error {
	gruntime := devruntime()
	return shell.Run(
		ctx,
		gruntime.Newf(
			"%s daemon --search-firewall-allow 127.0.0.1/32 --search-firewall-allow 10.0.0.0/8 --search-firewall-allow 169.254.0.0/16 --search-firewall-allow 172.16.0.0/12 --search-firewall-allow 192.168.0.0/16",
			devbinary(),
		).Timeout(egenv.TTL()),
	)
}
