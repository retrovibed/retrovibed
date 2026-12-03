package main

import (
	"context"
	"log"
	"os"

	"github.com/retrovibed/retrovibed/shallows/cmd/cmdglobalmain"
)

func main() {
	if err := cmdglobalmain.Main(context.Background(), os.Args[1:]...); err != nil {
		log.Fatalln(err)
	}
}
