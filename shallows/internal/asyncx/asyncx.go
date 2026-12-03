package asyncx

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
)

const (
	ErrWakeupClosed = errorsx.String("wakeup closed")
)

// Periodic wakes async on the backoff schedule until the context is cancelled.
func Periodic(ctx context.Context, async *Wakeup, b backoffx.Strategy, msg string) {
	for _, delay := range backoffx.Iter(b) {
		async.Broadcast()
		log.Println(msg, delay)

		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}

// Wakeup wakes every Run waiting on it. broadcasts are counted rather than
// fire-and-forget, so one that arrives while a runner is busy (not waiting) still
// wakes it once it finishes; broadcasts arriving during the same run coalesce.
type Wakeup struct {
	ctx    context.Context
	m      sync.Mutex
	cond   *sync.Cond
	gen    uint64
	closed bool
}

func NewWakeup(ctx context.Context) *Wakeup {
	w := &Wakeup{ctx: ctx}
	w.cond = sync.NewCond(&w.m)
	context.AfterFunc(ctx, w.notify)
	return w
}

// Broadcast wakes every runner, it never blocks.
func (t *Wakeup) Broadcast() {
	t.m.Lock()
	defer t.m.Unlock()
	t.gen++
	t.cond.Broadcast()
}

// Close stops every runner, Run returns ErrWakeupClosed.
func (t *Wakeup) Close() error {
	t.m.Lock()
	defer t.m.Unlock()
	t.closed = true
	t.cond.Broadcast()
	return nil
}

// notify wakes the waiters without counting as a broadcast, used when a context is cancelled.
// state checked by waiters changes before notify runs and the lock is held while waking,
// so the wakeup cannot be missed.
func (t *Wakeup) notify() {
	t.m.Lock()
	defer t.m.Unlock()
	t.cond.Broadcast()
}

// Run invokes do immediately and then again after each broadcast, until do fails,
// the wakeup is closed, or either the wakeup's or the given context is cancelled.
func Run(ctx context.Context, w *Wakeup, do func(context.Context) error) error {
	defer context.AfterFunc(ctx, w.notify)()

	for {
		w.m.Lock()
		seen := w.gen
		w.m.Unlock()

		if err := do(ctx); err != nil {
			return err
		}

		w.m.Lock()
		for w.gen == seen && !w.closed && ctx.Err() == nil && w.ctx.Err() == nil {
			w.cond.Wait()
		}
		closed := w.closed
		w.m.Unlock()

		switch {
		case ctx.Err() != nil:
			return errorsx.Ignore(context.Cause(ctx), context.Canceled)
		case w.ctx.Err() != nil:
			return errorsx.Ignore(context.Cause(w.ctx), context.Canceled)
		case closed:
			return ErrWakeupClosed
		}
	}
}

// Same as run but in a goroutine that logs any error that occurs.
func Background(ctx context.Context, w *Wakeup, do func(context.Context) error) {
	go func() {
		errorsx.Log(Run(ctx, w, do))
	}()
}
