package asynccompute_test

import (
	"context"
	"errors"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/asynccompute"
	"github.com/stretchr/testify/require"
)

func TestPoolCloseWithError(t *testing.T) {
	t.Run("reports the error when no workload failed", func(t *testing.T) {
		cause := errors.New("feeding failed")
		pool := asynccompute.New(func(ctx context.Context, n int) error { return nil }, asynccompute.Workers[int](1))

		require.NoError(t, pool.Run(t.Context(), 1))
		require.ErrorIs(t, pool.CloseWithError(cause), cause)
	})

	t.Run("a workload failure that came first wins", func(t *testing.T) {
		first, second := errors.New("first"), errors.New("second")
		started := make(chan struct{})
		release := make(chan struct{})
		pool := asynccompute.New(func(ctx context.Context, n int) error {
			if n == 1 {
				return first
			}

			// a single worker records the first failure before it picks up this workload.
			close(started)
			<-release
			return nil
		}, asynccompute.Workers[int](1))

		require.NoError(t, pool.Run(t.Context(), 1))
		require.NoError(t, pool.Run(t.Context(), 2))
		<-started
		close(release)
		require.ErrorIs(t, pool.CloseWithError(second), first)
	})
}
