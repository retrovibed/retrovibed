package eqx_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/shallows/internal/eqtestx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/stretchr/testify/require"
)

func TestConsume(t *testing.T) {
	t.Run("creates the topic and delivers to the handler through the channel", func(t *testing.T) {
		b, err := eqx.New(t.TempDir())
		require.NoError(t, err)
		defer b.Close()

		first, second := eqtestx.NewHandler(), eqtestx.NewHandler()
		require.NoError(t, eqx.Consume(t.Context(), b, "test", "first", first))
		require.NoError(t, eqx.Consume(t.Context(), b, "test", "second", second))

		q, err := eqx.NewTopic(t.Context(), b, "test")
		require.NoError(t, err)
		require.NoError(t, q.Enqueue(t.Context(), []byte("event")))

		// every channel of a topic receives every message.
		require.Eventually(t, func() bool { return first.Count() == 1 && second.Count() == 1 }, 5*time.Second, 10*time.Millisecond)
	})

	t.Run("can be called many times on a topic which already has a publisher", func(t *testing.T) {
		b, err := eqx.New(t.TempDir())
		require.NoError(t, err)
		defer b.Close()

		q, err := eqx.NewTopic(t.Context(), b, "test")
		require.NoError(t, err)

		handlers := []*eqtestx.Handler{eqtestx.NewHandler(), eqtestx.NewHandler(), eqtestx.NewHandler()}
		for i, h := range handlers {
			require.NoError(t, eqx.Consume(t.Context(), b, "test", fmt.Sprintf("channel.%d", i), h))
		}

		require.NoError(t, q.Enqueue(t.Context(), []byte("one")))
		require.NoError(t, q.Enqueue(t.Context(), []byte("two")))

		for _, h := range handlers {
			require.Eventually(t, func() bool { return h.Count() == 2 }, 5*time.Second, 10*time.Millisecond)
		}
	})
}
