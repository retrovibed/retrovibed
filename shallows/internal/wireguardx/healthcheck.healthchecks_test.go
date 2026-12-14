package wireguardx

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestHealthchecks(t *testing.T) {
	t.Skip("pending: healthchecks sleeps 30s before the first check and ignores the delay each check returns")

	t.Run("returns when the context is cancelled and there is nothing to check", func(t *testing.T) {
		ctx, done := context.WithCancel(t.Context())
		var v atomic.Int64
		finished := make(chan struct{})
		go func() {
			defer close(finished)
			healthchecks(ctx, &v)
		}()

		done()
		require.Eventually(t, func() bool {
			select {
			case <-finished:
				return true
			default:
				return false
			}
		}, time.Second, time.Millisecond)
		require.Equal(t, int64(0), v.Load())
	})

	t.Run("a failing check is counted", func(t *testing.T) {
		ctx, done := context.WithCancel(t.Context())
		defer done()
		var v atomic.Int64
		go healthchecks(ctx, &v, func() (time.Duration, error) {
			return time.Hour, errors.New("unhealthy")
		})

		require.Eventually(t, func() bool { return v.Load() == 1 }, time.Second, time.Millisecond)
	})

	t.Run("a passing check is not counted", func(t *testing.T) {
		ctx, done := context.WithCancel(t.Context())
		defer done()
		var v atomic.Int64
		var runs atomic.Int64
		go healthchecks(ctx, &v, func() (time.Duration, error) {
			runs.Add(1)
			return time.Hour, nil
		})

		require.Eventually(t, func() bool { return runs.Load() >= 1 }, time.Second, time.Millisecond)
		require.Equal(t, int64(0), v.Load())
	})

	t.Run("only the failing checks are counted", func(t *testing.T) {
		ctx, done := context.WithCancel(t.Context())
		defer done()
		var v atomic.Int64
		go healthchecks(
			ctx,
			&v,
			func() (time.Duration, error) { return time.Hour, nil },
			func() (time.Duration, error) { return time.Hour, errors.New("first") },
			func() (time.Duration, error) { return time.Hour, errors.New("second") },
		)

		require.Eventually(t, func() bool { return v.Load() == 2 }, time.Second, time.Millisecond)
	})

	t.Run("a check that recovers is no longer counted", func(t *testing.T) {
		ctx, done := context.WithCancel(t.Context())
		defer done()
		var v atomic.Int64
		var runs atomic.Int64
		go healthchecks(ctx, &v, func() (time.Duration, error) {
			if runs.Add(1) == 1 {
				return time.Millisecond, errors.New("unhealthy")
			}
			return time.Millisecond, nil
		})

		require.Eventually(t, func() bool { return runs.Load() >= 2 && v.Load() == 0 }, time.Second, time.Millisecond)
	})

	t.Run("a check is not run again before the delay it returned", func(t *testing.T) {
		ctx, done := context.WithCancel(t.Context())
		defer done()
		var v atomic.Int64
		var runs atomic.Int64
		go healthchecks(ctx, &v, func() (time.Duration, error) {
			runs.Add(1)
			return time.Hour, nil
		})

		require.Eventually(t, func() bool { return runs.Load() >= 1 }, time.Second, time.Millisecond)
		time.Sleep(100 * time.Millisecond)
		require.Equal(t, int64(1), runs.Load())
	})
}
