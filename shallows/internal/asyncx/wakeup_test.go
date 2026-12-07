package asyncx_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/stretchr/testify/require"
)

// wakes runs w until the test ends, sending on the returned channel for every
// wakeup after the initial run. it returns once the initial run completed.
func wakes(t *testing.T, w *asyncx.Wakeup) <-chan struct{} {
	var (
		c       = make(chan struct{})
		first   = make(chan struct{})
		initial = true
	)

	go func() {
		errorsx.Log(asyncx.Run(t.Context(), w, func(ctx context.Context) error {
			if initial {
				initial = false
				close(first)
				return nil
			}

			select {
			case c <- struct{}{}:
			case <-ctx.Done():
			}
			return nil
		}))
	}()

	<-first
	return c
}

func awoken(t *testing.T, c <-chan struct{}) {
	t.Helper()
	select {
	case <-c:
	case <-time.After(5 * time.Second):
		require.Fail(t, "wakeup was not triggered")
	}
}

func notawoken(t *testing.T, c <-chan struct{}) {
	t.Helper()
	select {
	case <-c:
		require.Fail(t, "unexpected wakeup")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestWakeup(t *testing.T) {
	t.Run("each broadcast wakes the runner", func(t *testing.T) {
		wakeup := asyncx.NewWakeup(t.Context())
		woke := wakes(t, wakeup)

		for range 3 {
			wakeup.Broadcast()
			awoken(t, woke)
		}
		notawoken(t, woke)
	})

	t.Run("broadcast wakes every runner", func(t *testing.T) {
		wakeup := asyncx.NewWakeup(t.Context())
		a, b := wakes(t, wakeup), wakes(t, wakeup)

		wakeup.Broadcast()
		awoken(t, a)
		awoken(t, b)
	})

	t.Run("broadcast while the runner is busy is not lost", func(t *testing.T) {
		var (
			runs    atomic.Int32
			running = make(chan struct{})
			release = make(chan struct{})
		)

		wakeup := asyncx.NewWakeup(t.Context())
		go func() {
			errorsx.Log(asyncx.Run(t.Context(), wakeup, func(ctx context.Context) error {
				if runs.Add(1) == 1 {
					close(running)
					<-release
				}
				return nil
			}))
		}()

		<-running
		wakeup.Broadcast() // nothing is waiting at this point.
		close(release)

		require.Eventually(t, func() bool { return runs.Load() == 2 }, 5*time.Second, 10*time.Millisecond)
	})

	t.Run("broadcasts during a run coalesce", func(t *testing.T) {
		var (
			runs    atomic.Int32
			running = make(chan struct{})
			release = make(chan struct{})
		)

		wakeup := asyncx.NewWakeup(t.Context())
		go func() {
			errorsx.Log(asyncx.Run(t.Context(), wakeup, func(ctx context.Context) error {
				if runs.Add(1) == 1 {
					close(running)
					<-release
				}
				return nil
			}))
		}()

		<-running
		for range 10 {
			wakeup.Broadcast()
		}
		close(release)

		require.Eventually(t, func() bool { return runs.Load() == 2 }, 5*time.Second, 10*time.Millisecond)
		time.Sleep(100 * time.Millisecond)
		require.EqualValues(t, 2, runs.Load())
	})

	t.Run("close stops every runner", func(t *testing.T) {
		wakeup := asyncx.NewWakeup(t.Context())
		results := make(chan error, 2)
		for range 2 {
			go func() {
				results <- asyncx.Run(t.Context(), wakeup, func(ctx context.Context) error { return nil })
			}()
		}

		require.NoError(t, wakeup.Close())
		for range 2 {
			require.ErrorIs(t, <-results, asyncx.ErrWakeupClosed)
		}
	})

	t.Run("cancelling the wakeup's context stops runners", func(t *testing.T) {
		ctx, done := context.WithCancel(t.Context())
		wakeup := asyncx.NewWakeup(ctx)
		result := make(chan error, 1)
		go func() {
			result <- asyncx.Run(t.Context(), wakeup, func(ctx context.Context) error { return nil })
		}()

		done()
		select {
		case err := <-result:
			require.NoError(t, err)
		case <-time.After(5 * time.Second):
			require.Fail(t, "run did not return")
		}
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

	t.Run("returns when its context is cancelled while waiting", func(t *testing.T) {
		ctx, done := context.WithCancel(t.Context())
		wakeup := asyncx.NewWakeup(t.Context())
		result := make(chan error, 1)
		go func() {
			result <- asyncx.Run(ctx, wakeup, func(ctx context.Context) error { return nil })
		}()

		done()
		select {
		case err := <-result:
			require.NoError(t, err)
		case <-time.After(5 * time.Second):
			require.Fail(t, "run did not return")
		}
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
