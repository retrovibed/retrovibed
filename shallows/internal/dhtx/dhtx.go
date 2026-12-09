package dhtx

import (
	"bytes"
	"context"
	"log"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/james-lawrence/torrent/dht"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

func Statistics(ds *dht.Server) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		var b = bytes.NewBuffer(nil)
		if err := dht.Dump(ds, b); err != nil {
			return err
		}

		log.Println("dht", ds.ID(ds.DynamicAddrPort()), ds.AddrPort(ds.DynamicAddrPort()), spew.Sdump(ds.Stats()))
		log.Println(b.String())
		return nil
	}
}

// log out the dht statistics every d period.
func BackgroundStatistics(ctx context.Context, d time.Duration, ds *dht.Server) {
	timex.NowAndEvery(ctx, d, Statistics(ds))
}

// RecordBootstrapNodes persists the nodes of ds to dst every d until ctx is done.
func RecordBootstrapNodes(ctx context.Context, d time.Duration, min int, ds *dht.Server, dst string) {
	errorsx.Log(timex.Every(ctx, d, func(context.Context) error {
		current := ds.Nodes()
		if len(current) < min {
			log.Println("ignoring peers", len(current))
			return nil
		}

		log.Println("saving torrent peers", len(current))
		errorsx.Log(
			errorsx.Wrap(
				dht.WriteNodesToFile(current, dst),
				"unable to persist peers",
			),
		)
		return nil
	}))

}

func WaitForMinimumNodes(ctx context.Context, min int, dhts *dht.Server, do func()) {
	b := backoffx.New(backoffx.Exponential(time.Second), backoffx.Maximum(time.Minute))
	for attempts := 0; ; attempts++ {
		if dhts.NumNodes() > 32 {
			break
		}

		log.Printf("minimum nodes not available, waiting %p %d\n", dhts, dhts.NumNodes())
		select {
		case <-ctx.Done():
			return
		case <-time.After(b.Backoff(attempts)):
		}
	}

	do()
}
