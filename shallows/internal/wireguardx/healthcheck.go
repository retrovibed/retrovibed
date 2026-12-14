package wireguardx

import (
	"container/heap"
	"context"
	"iter"
	"log"
	"sync/atomic"
	"time"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/retrovibed/retrovibed/retroapi/asynccompute"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

type healthcheckentry struct {
	id uint8
	healthcheck
	next time.Time // earliest time the healthcheck may be done again.
}

// healthcheckheap is a min-heap on next, the root is the healthcheck that is available soonest.
type healthcheckheap []healthcheckentry

func (t healthcheckheap) Len() int           { return len(t) }
func (t healthcheckheap) Less(i, j int) bool { return t[i].next.Before(t[j].next) }
func (t healthcheckheap) Swap(i, j int)      { t[i], t[j] = t[j], t[i] }
func (t *healthcheckheap) Push(x any)        { *t = append(*t, x.(healthcheckentry)) }
func (t *healthcheckheap) Pop() any {
	old := *t
	n := len(old)
	x := old[n-1]
	*t = old[:n-1]
	return x
}

func healthchecks(ctx context.Context, v *atomic.Int64, checks ...healthcheck) {
	// temporary delay to give the network a chance to start up.
	time.Sleep(30 * time.Second)
	pending := healthcheckheap(make([]healthcheckentry, 0, len(checks)))
	for idx, c := range checks {
		pending = append(pending, healthcheckentry{id: uint8(idx), healthcheck: c, next: timex.NegInf()})
	}

	heap.Init(&pending)
	bm := roaring.New()
	seq := healthcheckseq{
		heap: pending,
		pool: asynccompute.New(func(ctx context.Context, entry *healthcheckentry) error {
			if _, err := entry.healthcheck(); err != nil {
				bm.Add(uint32(entry.id))
				log.Println("healthcheck failed", err)
			} else {
				bm.Remove(uint32(entry.id))
			}

			v.Store(int64(bm.GetCardinality()))

			return nil
		}, asynccompute.Workers[*healthcheckentry](1), asynccompute.Backlog[*healthcheckentry](16)),
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(seq.next())):
		}

		for e := range seq.ready(time.Now()) {
			errorsx.Log(errorsx.Wrap(seq.pool.Run(ctx, e), "failed to run check"))
		}
	}
}

type healthcheckseq struct {
	heap healthcheckheap
	pool *asynccompute.Pool[*healthcheckentry]
}

// next returns the time the next check is due.
func (ts healthcheckseq) next() time.Time {
	// oi. nothing to do. just return forever into the future.
	if len(ts.heap) == 0 {
		return timex.Inf()
	}

	return ts.heap[0].next
}

// ready pops the next tracker whose time has passed, yields it and pushes it back once the loop body returns
// (also when the loop is left early). the body sets next from the announce result, it defaults to the minimum
// delay so a tracker is announced to at most once per round.
func (ts healthcheckseq) ready(now time.Time) iter.Seq[*healthcheckentry] {
	return func(yield func(*healthcheckentry) bool) {
		for len(ts.heap) > 0 && !ts.heap[0].next.After(now) {
			e := heap.Pop(&ts.heap).(healthcheckentry)
			ok := yield(&e)
			e.next = time.Now().Add(time.Minute)
			heap.Push(&ts.heap, e)
			if !ok {
				return
			}
		}
	}
}
