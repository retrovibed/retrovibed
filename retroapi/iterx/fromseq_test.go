package iterx_test

import (
	"context"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/iterx"
	"github.com/stretchr/testify/require"
)

func TestFromSeq(t *testing.T) {
	t.Run("yields the values of the wrapped sequence and reports no error", func(t *testing.T) {
		seq := iterx.FromSeq(iterx.From(1, 2, 3))

		var got []int
		for v := range seq.Each(context.Background()) {
			got = append(got, v)
		}

		require.Equal(t, []int{1, 2, 3}, got)
		require.NoError(t, seq.Err())
	})

	t.Run("composes with Take", func(t *testing.T) {
		seq := iterx.Take(iterx.FromSeq(iterx.From(1, 2, 3)), 2)

		var got []int
		for v := range seq.Each(context.Background()) {
			got = append(got, v)
		}

		require.Equal(t, []int{1, 2}, got)
	})
}
