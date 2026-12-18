package envx_test

import (
	"testing"

	"github.com/retrovibed/retrovibed/shallows/internal/envx"
	"github.com/stretchr/testify/require"
)

func TestMerge(t *testing.T) {
	t.Run("overrides existing key in place", func(t *testing.T) {
		got := envx.Merge([]string{"A=1", "B=2"}, "A=updated")
		require.Equal(t, []string{"A=updated", "B=2"}, got)
	})

	t.Run("appends new key in order given", func(t *testing.T) {
		got := envx.Merge([]string{"A=1"}, "B=2", "C=3")
		require.Equal(t, []string{"A=1", "B=2", "C=3"}, got)
	})

	t.Run("skips malformed updates", func(t *testing.T) {
		got := envx.Merge([]string{"A=1"}, "notapair")
		require.Equal(t, []string{"A=1"}, got)
	})

	t.Run("does not mutate existing slice", func(t *testing.T) {
		existing := []string{"A=1"}
		envx.Merge(existing, "A=updated")
		require.Equal(t, []string{"A=1"}, existing)
	})
}
