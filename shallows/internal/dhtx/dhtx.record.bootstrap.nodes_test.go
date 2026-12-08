package dhtx

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRecordBootstrapNodes(t *testing.T) {
	t.Run("returns when the context is done", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		returned := make(chan struct{})

		go func() {
			// the interval is long enough that the server is never consulted.
			RecordBootstrapNodes(ctx, time.Hour, 1, nil, "")
			close(returned)
		}()

		cancel()

		select {
		case <-returned:
		case <-time.After(5 * time.Second):
			require.Fail(t, "RecordBootstrapNodes did not return after its context was cancelled")
		}
	})
}
