package iterx_test

import (
	"context"
	"errors"
	"math/rand"
	"slices"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/iterx"
	"github.com/stretchr/testify/require"
)

func TestRandom(t *testing.T) {
	t.Run("complete each sequence", func(t *testing.T) {
		seq := iterx.Random(iterx.FromSeq(iterx.From(1, 3, 5, 7)), iterx.FromSeq(iterx.From(2, 4, 6, 8)))
		values := slices.Collect(seq.Each(t.Context()))
		require.ElementsMatch(t, []int{1, 2, 3, 4, 5, 6, 7, 8}, values)
	})

	t.Run("empty choices", func(t *testing.T) {
		seq := iterx.Random[int]()
		values := slices.Collect(seq.Each(t.Context()))
		require.Empty(t, values)
		require.NoError(t, seq.Err())
	})

	t.Run("single empty sequence", func(t *testing.T) {
		seq := iterx.Random(iterx.FromSeq(iterx.From[int]()))
		values := slices.Collect(seq.Each(t.Context()))
		require.Empty(t, values)
		require.NoError(t, seq.Err())
	})

	t.Run("early break", func(t *testing.T) {
		seq := iterx.Random(iterx.FromSeq(iterx.From(1, 3, 5, 7)), iterx.FromSeq(iterx.From(2, 4, 6, 8)))
		var values []int
		for v := range seq.Each(t.Context()) {
			values = append(values, v)
			if len(values) == 3 {
				break
			}
		}
		require.Len(t, values, 3)
		require.Subset(t, []int{1, 2, 3, 4, 5, 6, 7, 8}, values)
	})

	t.Run("deterministic source", func(t *testing.T) {
		src1 := rand.NewSource(42).(rand.Source64)
		src2 := rand.NewSource(42).(rand.Source64)

		seq1 := iterx.RandomSrc(src1, iterx.FromSeq(iterx.From(1, 3, 5)), iterx.FromSeq(iterx.From(2, 4, 6)))
		seq2 := iterx.RandomSrc(src2, iterx.FromSeq(iterx.From(1, 3, 5)), iterx.FromSeq(iterx.From(2, 4, 6)))

		v1 := slices.Collect(seq1.Each(t.Context()))
		v2 := slices.Collect(seq2.Each(t.Context()))
		require.Equal(t, v1, v2)
	})

	t.Run("propagates inner error", func(t *testing.T) {
		wantErr := errors.ErrUnsupported
		healthy := iterx.FromSeq(iterx.From(1, 2))

		seq := iterx.Random(iterx.FromFn(func(ctx context.Context, yield func(int) bool) error {
			return errors.ErrUnsupported
		}), healthy)
		values := slices.Collect(seq.Each(t.Context()))
		require.ElementsMatch(t, []int{1, 2}, values)
		require.ErrorIs(t, seq.Err(), wantErr)
	})

	t.Run("canceled context stops early", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		seq := iterx.Random(iterx.FromSeq(iterx.From(1, 2, 3)), iterx.FromSeq(iterx.From(4, 5, 6)))
		values := slices.Collect(seq.Each(ctx))
		require.Empty(t, values)
	})
}
