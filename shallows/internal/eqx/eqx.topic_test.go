package eqx_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egdaemon/eq"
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

	t.Run("redelivers messages interrupted by a shutdown", func(t *testing.T) {
		dir := t.TempDir()
		b, err := eqx.New(dir)
		require.NoError(t, err)
		// the topic keeps the options it was created with, shorten the wait for the redelivery.
		require.NoError(t, b.Create(t.Context(), "test", eq.TopicOptionInflightTimeout(time.Second)))
		q, err := eqx.NewTopic(t.Context(), b, "test")
		require.NoError(t, err)

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		started := make(chan struct{})
		require.NoError(t, q.Enqueue(ctx, []byte("interrupted")))
		require.NoError(t, q.Consume(ctx, interrupted{started: started}))
		<-started
		cancel()
		require.NoError(t, b.Close())

		b, err = eqx.New(dir)
		require.NoError(t, err)
		defer b.Close()
		q, err = eqx.NewTopic(t.Context(), b, "test")
		require.NoError(t, err)

		h := eqtestx.NewHandler()
		require.NoError(t, q.Consume(t.Context(), h))
		require.Eventually(t, func() bool { return h.Count() == 1 }, 5*time.Second, 10*time.Millisecond)
		require.Equal(t, [][]byte{[]byte("interrupted")}, h.Snapshot())
	})

	t.Run("delivers every message to each channel", func(t *testing.T) {
		b, err := eqx.New(t.TempDir())
		require.NoError(t, err)
		defer b.Close()

		first, err := eqx.NewTopic(t.Context(), b, "test", eqx.TopicOptionChannel("first"))
		require.NoError(t, err)
		second, err := eqx.NewTopic(t.Context(), b, "test", eqx.TopicOptionChannel("second"))
		require.NoError(t, err)

		h1, h2 := eqtestx.NewHandler(), eqtestx.NewHandler()
		require.NoError(t, first.Consume(t.Context(), h1))
		require.NoError(t, second.Consume(t.Context(), h2))
		require.NoError(t, first.Enqueue(t.Context(), []byte("a")))
		require.NoError(t, second.Enqueue(t.Context(), []byte("b")))

		require.Eventually(t, func() bool { return h1.Count() == 2 && h2.Count() == 2 }, 5*time.Second, 10*time.Millisecond)
		require.Equal(t, [][]byte{[]byte("a"), []byte("b")}, h1.Snapshot())
		require.Equal(t, [][]byte{[]byte("a"), []byte("b")}, h2.Snapshot())
	})
}

// interrupted runs until the context is cancelled.
type interrupted struct{ started chan struct{} }

func (t interrupted) Message(ctx context.Context, _ []byte) error {
	close(t.started)
	<-ctx.Done()
	return ctx.Err()
}
