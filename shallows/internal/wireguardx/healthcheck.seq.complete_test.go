package wireguardx

import (
	"errors"
	"testing"
	"time"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestHealthcheckSeqComplete(t *testing.T) {
	t.Run("a failure is counted and the entry is pushed back", func(t *testing.T) {
		seq := healthcheckseq{bitmap: roaring.New()}
		next := time.Now().Add(time.Minute)

		require.Equal(t, uint64(1), seq.complete(&healthcheckentry{id: 3, next: next}, errors.New("unhealthy")))
		require.Len(t, seq.heap, 1)
		require.Equal(t, next, seq.next())
	})

	t.Run("a pass after a failure clears the count", func(t *testing.T) {
		seq := healthcheckseq{bitmap: roaring.New()}

		require.Equal(t, uint64(1), seq.complete(&healthcheckentry{id: 3}, errors.New("unhealthy")))
		require.Equal(t, uint64(0), seq.complete(&healthcheckentry{id: 3}, nil))
	})

	t.Run("the same entry failing repeatedly is counted once", func(t *testing.T) {
		seq := healthcheckseq{bitmap: roaring.New()}

		require.Equal(t, uint64(1), seq.complete(&healthcheckentry{id: 3}, errors.New("unhealthy")))
		require.Equal(t, uint64(1), seq.complete(&healthcheckentry{id: 3}, errors.New("unhealthy")))
	})

	t.Run("distinct failing entries are each counted", func(t *testing.T) {
		seq := healthcheckseq{bitmap: roaring.New()}

		require.Equal(t, uint64(1), seq.complete(&healthcheckentry{id: 1}, errors.New("first")))
		require.Equal(t, uint64(2), seq.complete(&healthcheckentry{id: 2}, errors.New("second")))
		require.Equal(t, uint64(2), seq.complete(&healthcheckentry{id: 3}, nil))
	})
}
