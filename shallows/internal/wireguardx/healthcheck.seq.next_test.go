package wireguardx

import (
	"container/heap"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/stretchr/testify/require"
)

func TestHealthcheckSeqNext(t *testing.T) {
	t.Run("empty heap is never due", func(t *testing.T) {
		var seq healthcheckseq
		require.Equal(t, timex.Inf(), seq.next())
	})

	t.Run("returns the soonest entry", func(t *testing.T) {
		now := time.Now()
		seq := healthcheckseq{heap: healthcheckheap{
			{next: now.Add(time.Hour)},
			{next: now.Add(time.Minute)},
			{next: now.Add(time.Second)},
		}}
		heap.Init(&seq.heap)
		require.Equal(t, now.Add(time.Second), seq.next())
	})
}
