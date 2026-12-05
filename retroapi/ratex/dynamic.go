// Package ratex provides adaptive rate limiters layered on golang.org/x/time/rate.
package ratex

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// QUIC's constants, see quic-go internal/congestion/cubic.go.
const (
	betaNum    = 7 // multiplier applied on a cutback, 0.7.
	betaDen    = 10
	lastMaxNum = 17 // fast convergence, 0.85.
	lastMaxDen = 20
)

// Dynamic lowers its limit when Wait times out and recovers it following the
// CUBIC curve used by QUIC congestion control. It spawns no goroutines;
// the limit is only adjusted from within Wait.
//
// Internally rates are uint64 milli-events/sec, the public API uses rate.Limit.
type Dynamic struct {
	l        *rate.Limiter
	min      uint64
	max      uint64
	unit     uint64
	collapse uint

	mu       sync.Mutex
	seq      uint64    // admission counter, incremented by every Wait.
	cutback  uint64    // value of seq at the last cutback; earlier admissions are part of that event.
	cuts     uint      // cutbacks since the last success.
	cur      uint64    // current limit in milli-events/sec.
	wmax     uint64    // limit just before the last cutback.
	ssthresh uint64    // below this the limit grows exponentially (slow start).
	epoch    time.Time // start of the current cubic cycle, zero when frozen.
	origin   uint64    // plateau of the current cubic cycle.
	k        uint32    // time to reach origin, in 2^-10 seconds.
}

// NewDynamic adapts the limit of l, which it takes ownership of: callers must
// not change its limit afterwards. The burst is whatever l was built with.
// l's limit must be finite, it is the ceiling the limit never grows above.
// The limit starts low, at min, and slow starts upward.
// Other defaults: min 1/s, unit 1/s, collapse after 4 consecutive cutbacks.
func NewDynamic(l *rate.Limiter, options ...Option) *Dynamic {
	c := config{min: 1, unit: 1, collapse: 4}
	for _, opt := range options {
		opt(&c)
	}
	if c.initial == 0 {
		c.initial = c.min
	}

	d := &Dynamic{
		l:        l,
		min:      milli(c.min),
		max:      milli(l.Limit()), // the limiter's limit is the ceiling.
		unit:     milli(c.unit),
		collapse: c.collapse,
		ssthresh: math.MaxUint64,
	}
	d.set(milli(c.initial))
	return d
}

// Limit returns the current limit.
func (t *Dynamic) Limit() rate.Limit {
	return t.l.Limit()
}

// Wait blocks until the limiter allows an event or ctx ends.
// ctx cancellation is ignored for adjustments; running out of time
// (including a wait that cannot complete before the deadline) is a congestion signal.
func (t *Dynamic) Wait(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	saturated := t.l.TokensAt(time.Now()) < 1
	seq := t.admit()

	err := t.l.Wait(ctx)
	switch {
	case err == nil:
		t.onSuccess(time.Now(), saturated)
	case errors.Is(ctx.Err(), context.Canceled):
	default:
		t.onTimeout(time.Now(), seq)
	}

	return err
}
