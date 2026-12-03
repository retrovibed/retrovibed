package asyncx_test

import (
	"bytes"
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/stretchr/testify/require"
)

func TestWakeup(t *testing.T) {
	t.Run("wakeup when signalled", func(t *testing.T) {
		var (
			c  uint
			cc = make(chan struct{}, 1)
		)

		wakeup := asyncx.NewWakeup(t.Context())
		cc <- struct{}{}

		for range 6 {
			select {
			case <-cc:
				runtime.Gosched() // forces scheduling
				wakeup.Broadcast()
			case err := <-wakeup.C:
				require.NoError(t, err)
				c += 1
				cc <- struct{}{}
			case <-t.Context().Done():
				require.NoError(t, t.Context().Err())
			}
		}

		require.NoError(t, wakeup.Close())
		require.EqualValues(t, 3, c)
	})
}

func TestRun(t *testing.T) {
	t.Run("run to completion", func(t *testing.T) {
		var (
			c uint
		)
		ctx, done := context.WithCancelCause(t.Context())
		wakeup := asyncx.NewWakeup(ctx)
		go func() {
			for {
				if ctx.Err() != nil {
					return
				}
				wakeup.Broadcast()
			}
		}()
		require.NoError(t, asyncx.Run(ctx, wakeup, func(ctx context.Context) error {
			if c < 3 {
				c += 1
				return nil
			}

			done(nil)
			return nil
		}))

		require.NoError(t, wakeup.Close())
		require.EqualValues(t, c, uint(3))
	})
}

func TestWakeupCancelled(t *testing.T) {
	t.Run("loop exits on cancellation without a broadcast", func(t *testing.T) {
		// the loop goroutine is identified by its frame, counting goroutines is unreliable (race detector, runtime).
		running := func() bool {
			buf := make([]byte, 1<<20)
			return bytes.Contains(buf[:runtime.Stack(buf, true)], []byte("asyncx.NewWakeup.func"))
		}

		ctx, done := context.WithCancel(t.Context())
		asyncx.NewWakeup(ctx)
		require.True(t, running())
		done()

		require.Eventually(t, func() bool { return !running() }, time.Second, 10*time.Millisecond)
	})
}

func TestPeriodic(t *testing.T) {
	t.Run("returns when the context is cancelled", func(t *testing.T) {
		ctx, done := context.WithCancel(t.Context())
		wakeup := asyncx.NewWakeup(ctx)
		returned := make(chan struct{})
		go func() {
			defer close(returned)
			asyncx.Periodic(ctx, wakeup, backoffx.Constant(time.Hour), "test periodic")
		}()

		done()

		select {
		case <-returned:
		case <-time.After(time.Second):
			t.Fatal("periodic did not return after cancellation")
		}
	})
}
