package wireguardx

import (
	"container/heap"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestHealthcheckHeap(t *testing.T) {
	t.Run("pops entries ordered by next", func(t *testing.T) {
		now := time.Now()
		h := healthcheckheap{}
		for _, d := range []time.Duration{time.Hour, time.Second, time.Minute} {
			heap.Push(&h, healthcheckentry{next: now.Add(d)})
		}

		require.Equal(t, 3, h.Len())
		for _, d := range []time.Duration{time.Second, time.Minute, time.Hour} {
			require.Equal(t, now.Add(d), heap.Pop(&h).(healthcheckentry).next)
		}
		require.Zero(t, h.Len())
	})
}
