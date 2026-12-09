// Package main builds the linux AppImage without running the smoke test or publishing a release.
package main

import (
	"context"
	"eg/compute/console"
	"eg/compute/dist"
	"eg/compute/maintainer"
	"eg/compute/shallows"
	"log"

	"github.com/egdaemon/eg/runtime/wasi/eg"
	"github.com/egdaemon/eg/runtime/wasi/egenv"
	"github.com/egdaemon/eg/runtime/wasi/eggit"
)

func main() {
	log.SetFlags(log.Lshortfile | log.LUTC | log.Ltime)
	ctx, done := context.WithTimeout(context.Background(), egenv.TTL())
	defer done()

	deb := eg.Container(maintainer.Container)
	err := eg.Perform(
		ctx,
		eggit.AutoClone,
		eg.Build(deb.BuildFromFile(".eg/Containerfile")),
		eg.Module(
			ctx,
			deb,
			eg.Sequential(
				shallows.NeuralsBuild(),
				console.GenerateFlutter,
				console.CompileBinding,
				console.BuildLinux,
				shallows.Compile(),
				dist.Linux(),
				dist.AppImageBuild(),
			),
		),
	)

	if err != nil {
		log.Fatalln(err)
	}
}
