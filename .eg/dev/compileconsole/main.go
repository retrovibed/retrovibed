package main

import (
	"context"
	"log"

	"eg/compute/console"
	"eg/compute/maintainer"

	"github.com/egdaemon/eg/runtime/wasi/eg"
	"github.com/egdaemon/eg/runtime/wasi/egenv"
	"github.com/egdaemon/eg/runtime/wasi/eggit"
	"github.com/egdaemon/eg/runtime/wasi/shell"
)

func main() {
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
			console.GenerateFlutter,
			console.GenerateDevBinding(
				shell.Runtime(),
				egenv.DirectoryCache("dev.native.libs"),
				egenv.DirectoryCache("dev.native.libs"),
			),
			console.BuildLinux,
		),
	)

	if err != nil {
		log.Fatalln(err)
	}
}
