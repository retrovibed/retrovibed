package main

import (
	"context"
	"eg/compute/console"
	"eg/compute/dist"
	"eg/compute/release"
	"eg/compute/shallows"
	"eg/compute/tarballs"
	"log"

	"github.com/egdaemon/eg/runtime/wasi/eg"
	"github.com/egdaemon/eg/runtime/wasi/egenv"
	"github.com/egdaemon/eg/runtime/wasi/eggit"
	"github.com/egdaemon/eg/runtime/wasi/shell"
)

func main() {
	ctx, done := context.WithTimeout(context.Background(), egenv.TTL())
	defer done()

	err := eg.Perform(
		ctx,
		shell.Op(
			shell.Newf("sudo chown root:root %s", egenv.DirectoryCache()),
			shell.Newf("sudo chmod 0755 %s", egenv.DirectoryCache()),
		),
		eggit.AutoClone,
		shallows.NeuralsBuild(),
		console.GenerateFlutter,
		console.CompileBinding,
		console.BuildLinuxRelease,
		shallows.Compile(),
		dist.Linux(),
		eg.Parallel(
			dist.AppImageBuild(),
			tarballs.Tarchive,
		),
		release.SmokeTest(),
		release.Release(),
	)

	if err != nil {
		log.Fatalln(err)
	}
}
