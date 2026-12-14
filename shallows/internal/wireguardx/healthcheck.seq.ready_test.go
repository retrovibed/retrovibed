package wireguardx

import (
	"container/heap"
	"testing"
	"time"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestHealthcheckSeqReady(t *testing.T) {
	t.Run("yields nothing for an empty heap", func(t *testing.T) {
		var seq healthcheckseq
		for range seq.ready(time.Now()) {
			t.Fatal("unexpected entry")
		}
	})

	t.Run("yields only entries that are due, soonest first", func(t *testing.T) {
		now := time.Now()
		seq := healthcheckseq{heap: healthcheckheap{
			{next: now.Add(time.Hour)},
			{next: now.Add(-time.Second)},
			{next: now.Add(-time.Minute)},
		}}
		heap.Init(&seq.heap)

		var got []time.Time
		for e := range seq.ready(now) {
			got = append(got, e.next)
			e.next = now.Add(time.Hour)
		}

		require.Equal(t, []time.Time{now.Add(-time.Minute), now.Add(-time.Second)}, got)
	})

	t.Run("yielded entries are removed until they are completed", func(t *testing.T) {
		now := time.Now()
		seq := healthcheckseq{
			bitmap: roaring.New(),
			heap:   healthcheckheap{{id: 1, next: now.Add(-time.Second)}},
		}
		heap.Init(&seq.heap)

		for e := range seq.ready(now) {
			e.next = now.Add(time.Minute)
			require.Equal(t, uint64(0), seq.complete(e, nil))
		}

		require.Len(t, seq.heap, 1)
		require.Equal(t, now.Add(time.Minute), seq.next())
		for range seq.ready(now) {
			t.Fatal("entry should no longer be due")
		}
	})

	t.Run("breaking early leaves the remaining entries in the heap", func(t *testing.T) {
		now := time.Now()
		seq := healthcheckseq{heap: healthcheckheap{
			{next: now.Add(-time.Minute)},
			{next: now.Add(-time.Second)},
		}}
		heap.Init(&seq.heap)

		for range seq.ready(now) {
			break
		}

		require.Len(t, seq.heap, 1)
	})
}
