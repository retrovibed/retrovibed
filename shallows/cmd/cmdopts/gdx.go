package cmdopts

import (
	"context"
	"log"
	"os"

	"github.com/egdaemon/gdx"
)

// GDX controls the gdx debug socket. its opt-in and only started by commands that ask for it
// (see Serve), short lived commands and commands that exec would otherwise leak sockets.
type GDX struct {
	Enabled bool   `flag:"" name:"gdx" help:"serve the gdx debug socket (goroutines, profiles, traces)" default:"false" env:"${env_gdx}"`
	Socket  string `flag:"" name:"gdx-socket" hidden:"" default:"${vars_gdx_socket}"`
}

// Serve starts the debug socket when enabled, the returned function stops it and removes the socket.
func (t GDX) Serve(ctx context.Context) (stop func()) {
	if !t.Enabled {
		return func() {}
	}

	log.Printf("gdx debug command: retrovibed gdx goroutines --socket %s\n", t.Socket)
	go gdx.UnixServe(ctx, t.Socket, gdx.Options().FromEnv()...)

	return func() {
		_ = os.Remove(t.Socket)
	}
}
