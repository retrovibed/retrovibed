package wireguardx

import (
	"container/heap"
	"context"
	"encoding/binary"
	"iter"
	"sync"
	"sync/atomic"
	"time"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/retrovibed/retrovibed/retroapi/asynccompute"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

type healthcheckentry struct {
	id uint8
	healthcheck
	next time.Time // earliest time the healthcheck may be done again.
}

type healthcheckworkload struct {
	complete func(e *healthcheckentry, failed error) uint64
	*healthcheckentry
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

func healthchecks(ctx context.Context, d time.Duration, v *atomic.Uint64, checks ...healthcheck) {
	pending := healthcheckheap(make([]healthcheckentry, 0, len(checks)))
	ts := time.Now()
	for idx, c := range checks {
		pending = append(pending, healthcheckentry{id: uint8(idx), healthcheck: c, next: ts.Add(backoffx.DynamicHashDuration(d, binary.BigEndian.AppendUint64(nil, uint64(idx))))})
	}

	heap.Init(&pending)
	seq := healthcheckseq{
		wake:   make(chan struct{}, 1),
		bitmap: roaring.New(),
		heap:   pending,
		pool: asynccompute.New(func(ctx context.Context, w healthcheckworkload) error {
			ts := time.Now()
			delay, err := w.healthcheck()
			w.next = ts.Add(delay)
			errorsx.Log(errorsx.Wrapf(err, "healthcheck failed: %T", w.healthcheck))
			v.Store(w.complete(w.healthcheckentry, err))
			return nil
		}, asynccompute.Backlog[healthcheckworkload](16)),
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-seq.wake: // a completed check was pushed back, its due time may be sooner than what is being waited on.
		case <-time.After(time.Until(seq.next())):
		}

		for e := range seq.ready(time.Now()) {
			errorsx.Log(errorsx.Wrap(seq.pool.Run(ctx, healthcheckworkload{healthcheckentry: e, complete: seq.complete}), "failed to run check"))
		}
	}
}

type healthcheckseq struct {
	m      sync.RWMutex
	wake   chan struct{} // signalled when complete pushes an entry, may be nil.
	heap   healthcheckheap
	pool   *asynccompute.Pool[healthcheckworkload]
	bitmap *roaring.Bitmap
}

// complete pushes the entry back onto the heap, records whether it failed and returns the number of failing checks.
func (ts *healthcheckseq) complete(e *healthcheckentry, err error) uint64 {
	ts.m.Lock()
	defer ts.m.Unlock()

	heap.Push(&ts.heap, *e)
	if err != nil {
		ts.bitmap.Add(uint32(e.id))
	} else {
		ts.bitmap.Remove(uint32(e.id))
	}

	select {
	case ts.wake <- struct{}{}:
	default:
	}

	return ts.bitmap.GetCardinality()
}

// next returns the time the next check is due.
func (ts *healthcheckseq) next() time.Time {
	ts.m.RLock()
	defer ts.m.RUnlock()

	// oi. nothing to do. just return forever into the future.
	if len(ts.heap) == 0 {
		return timex.Inf()
	}

	return ts.heap[0].next
}

// ready pops each entry whose time has passed and yields it. entries are not pushed back, the caller
// must hand them to complete once the check has run.
func (ts *healthcheckseq) ready(now time.Time) iter.Seq[*healthcheckentry] {
	return func(yield func(*healthcheckentry) bool) {
		for {
			// only hold the lock while popping, the caller hands the entry to complete which also locks.
			ts.m.Lock()
			if len(ts.heap) == 0 || ts.heap[0].next.After(now) {
				ts.m.Unlock()
				return
			}
			e := heap.Pop(&ts.heap).(healthcheckentry)
			ts.m.Unlock()

			if !yield(&e) {
				return
			}
		}
	}
}
