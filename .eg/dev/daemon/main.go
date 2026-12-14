// Package main run the retrovibed daemon with the unit3d search plugin pointed at the dev/unit3d instance.
package main

import (
	"context"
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
			shallows.NeuralsBuild(),
			shallows.DevDaemonBuild,
			shallows.DevDaemonPlugins,
			shallows.DevDaemonServe,
		),
	)

	if err != nil {
		log.Fatalln(err)
	}
}
