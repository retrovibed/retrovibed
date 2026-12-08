package timex

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestEvery(t *testing.T) {
	t.Run("does not execute before the first duration", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()

		calls := 0
		err := Every(ctx, time.Hour, func(context.Context) error {
			calls++
			return nil
		})

		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.Equal(t, 0, calls)
	})

	t.Run("executes every duration until the context is done", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		calls := 0
		err := Every(ctx, time.Millisecond, func(context.Context) error {
			if calls++; calls == 3 {
				cancel()
			}
			return nil
		})

		require.ErrorIs(t, err, context.Canceled)
		require.Equal(t, 3, calls)
	})

	t.Run("returns the error of the function", func(t *testing.T) {
		failed := errors.New("failed")

		err := Every(t.Context(), time.Millisecond, func(context.Context) error {
			return failed
		})

		require.ErrorIs(t, err, failed)
	})
}
