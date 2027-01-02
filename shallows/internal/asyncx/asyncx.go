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

// Waiter is what Run waits on between invocations, see Wakeup.
type Waiter interface {
	// Generation counts the broadcasts so far.
	Generation() uint64
	// Wait blocks until there has been a broadcast since generation seen. an error means
	// there won't be another.
	Wait(ctx context.Context, seen uint64) error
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

// Generation counts the broadcasts so far.
func (t *Wakeup) Generation() uint64 {
	t.m.Lock()
	defer t.m.Unlock()
	return t.gen
}

// Wait blocks until there has been a broadcast since generation seen. it fails once the wakeup
// is closed, or either the wakeup's or the given context is cancelled.
func (t *Wakeup) Wait(ctx context.Context, seen uint64) error {
	defer context.AfterFunc(ctx, t.notify)()

	t.m.Lock()
	for t.gen == seen && !t.closed && ctx.Err() == nil && t.ctx.Err() == nil {
		t.cond.Wait()
	}
	closed := t.closed
	t.m.Unlock()

	switch {
	case ctx.Err() != nil:
		return context.Cause(ctx)
	case t.ctx.Err() != nil:
		return context.Cause(t.ctx)
	case closed:
		return ErrWakeupClosed
	}

	return nil
}

// Run invokes do immediately and then again after each broadcast, until do fails or
// w stops waiting. a cancelled context is not an error.
func Run(ctx context.Context, w Waiter, do func(context.Context) error) error {
	for {
		seen := w.Generation()

		if err := do(ctx); err != nil {
			return err
		}

		if err := w.Wait(ctx, seen); err != nil {
			return errorsx.Ignore(err, context.Canceled)
		}
	}
}

// Same as run but in a goroutine that logs any error that occurs.
func Background(ctx context.Context, w Waiter, do func(context.Context) error) {
	go func() {
		errorsx.Log(Run(ctx, w, do))
	}()
}
