package main

import (
	"context"
	"log"

	"eg/compute/console"

	"github.com/egdaemon/eg/runtime/wasi/eg"
	"github.com/egdaemon/eg/runtime/wasi/egenv"
	"github.com/egdaemon/eg/runtime/wasi/eggit"
)

func main() {
	ctx, done := context.WithTimeout(context.Background(), egenv.TTL())
	defer done()

	err := eg.Perform(
		ctx,
		eggit.AutoClone,
		console.Generate,
		console.GenerateTestBinding,
		console.Tests,
	)

	if err != nil {
		log.Fatalln(err)
	}
}
