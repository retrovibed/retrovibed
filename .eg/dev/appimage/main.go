// Package main builds the linux AppImage without running the smoke test or publishing a release.
package main

import (
	"context"
	"eg/compute/console"
	"eg/compute/dist"
	"eg/compute/shallows"
	"log"

	"github.com/egdaemon/eg/runtime/wasi/eg"
	"github.com/egdaemon/eg/runtime/wasi/egenv"
	"github.com/egdaemon/eg/runtime/wasi/eggit"
	"github.com/egdaemon/eg/runtime/wasi/shell"
)

func main() {
	log.SetFlags(log.Lshortfile | log.LUTC | log.Ltime)
	ctx, done := context.WithTimeout(context.Background(), egenv.TTL())
	defer done()

	err := eg.Perform(
		ctx,
		eggit.AutoClone,
		shell.Op(
			shell.Newf("sudo chown root:root %s", egenv.DirectoryCache()),
			shell.Newf("sudo chmod 0755 %s", egenv.DirectoryCache()),
		),
		shallows.NeuralsBuild(),
		console.GenerateFlutter,
		console.CompileBinding,
		console.BuildLinuxRelease,
		shallows.Compile(),
		dist.Linux(),
		dist.AppImageBuild(),
	)

	if err != nil {
		log.Fatalln(err)
	}
}
