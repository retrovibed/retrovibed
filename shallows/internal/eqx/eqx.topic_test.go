package eqx_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/shallows/internal/eqtestx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/stretchr/testify/require"
)

func TestTopic(t *testing.T) {
	t.Run("delivers messages in order", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		b, err := eqx.New(t.TempDir())
		require.NoError(t, err)
		defer b.Close()

		q, err := eqx.NewTopic(ctx, b, "test")
		require.NoError(t, err)

		h := eqtestx.NewHandler()
		require.NoError(t, q.Enqueue(ctx, []byte("first")))
		require.NoError(t, q.Enqueue(ctx, []byte("second")))
		require.NoError(t, q.Consume(ctx, h))

		require.Eventually(t, func() bool { return h.Count() == 2 }, 5*time.Second, 10*time.Millisecond)
		require.Equal(t, [][]byte{[]byte("first"), []byte("second")}, h.Snapshot())
	})

	t.Run("continues after the handler fails without redelivering", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		b, err := eqx.New(t.TempDir())
		require.NoError(t, err)
		defer b.Close()

		q, err := eqx.NewTopic(ctx, b, "test")
		require.NoError(t, err)

		h := eqtestx.NewHandler(eqtestx.HandlerOptionErrorAt(0, errors.New("boom")))
		require.NoError(t, q.Enqueue(ctx, []byte("bad")))
		require.NoError(t, q.Enqueue(ctx, []byte("good")))
		require.NoError(t, q.Consume(ctx, h))

		require.Eventually(t, func() bool { return h.Count() == 2 }, 5*time.Second, 10*time.Millisecond)
		require.Never(t, func() bool { return h.Count() > 2 }, 500*time.Millisecond, 50*time.Millisecond)
		require.Equal(t, [][]byte{[]byte("bad"), []byte("good")}, h.Snapshot())
	})
}
