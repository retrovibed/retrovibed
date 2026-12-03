package eqx_test

import (
	"testing"

	"github.com/retrovibed/retrovibed/shallows/internal/eqtestx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/stretchr/testify/require"
)

func TestEnqueue(t *testing.T) {
	t.Run("encodes the value as json", func(t *testing.T) {
		q := eqtestx.NewQueue()
		require.NoError(t, eqx.Enqueue(t.Context(), q, map[string]string{"a": "b"}))
		require.Equal(t, [][]byte{[]byte(`{"a":"b"}`)}, q.Snapshot())
	})

	t.Run("uninitialized queue fails", func(t *testing.T) {
		require.Error(t, eqx.Enqueue(t.Context(), eqx.Uninitialized(), "x"))
	})
}
