// Package ratex provides adaptive rate limiters layered on golang.org/x/time/rate.
package ratex

import (
	"context"
	"math"
	"math/bits"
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

// Dynamic lowers its limit when told of pressure (see Pressure) and recovers it following
// the CUBIC curve used by QUIC congestion control. It spawns no goroutines;
// the limit is only adjusted from within Wait and Pressure.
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

// Wait blocks until the limiter allows an event or ctx ends. Running out of time is not
// a congestion signal: the refusal is this limiter doing its job against more demand than
// the current rate, not the network pushing back. The limit grows from successes here,
// and is lowered by Pressure.
func (t *Dynamic) Wait(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	saturated := t.l.TokensAt(time.Now()) < 1
	t.admit()

	if err := t.l.Wait(ctx); err != nil {
		return err
	}

	t.onSuccess(time.Now(), saturated)
	return nil
}

// Pressure feeds back an outcome the limiter cannot observe itself, like a peer
// killing the connection. A non-nil err is congestion and cuts the limit back like a
// Wait timeout does; nil is a healthy outcome and may grow it. Errors arriving
// from the same admitted wave, with no Wait since the last cutback, cut back once.
func (t *Dynamic) Pressure(err error) {
	now := time.Now()
	if err == nil {
		t.onSuccess(now, t.l.TokensAt(now) < 1)
		return
	}

	t.mu.Lock()
	seq := t.seq
	t.mu.Unlock()
	t.onTimeout(now, seq)
}

// Allow reports whether an event may happen now. A refusal is not a timeout, so
// it does not feed the congestion signal. An allowed event is admitted like Wait's,
// so Pressure can attribute a later error to it.
func (t *Dynamic) Allow() bool {
	if !t.l.Allow() {
		return false
	}

	t.admit()
	return true
}

// Burst returns the burst of the wrapped limiter.
func (t *Dynamic) Burst() int {
	return t.l.Burst()
}

// ReserveN reserves n events at time at the current limit. The caller decides
// whether the delay is acceptable, so like Allow it does not feed the congestion signal.
// The events are admitted like Wait's, so Pressure can attribute a later error to them, and
// the caller waits out the reservation's delay or cancels it. Reporting events that waited
// out their delay with Pressure(nil) lets the limit grow.
func (t *Dynamic) ReserveN(at time.Time, n int) *rate.Reservation {
	t.admit()
	return t.l.ReserveN(at, n)
}

func (t *Dynamic) admit() uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.seq++
	return t.seq
}

// set clamps and applies the limit. callers must hold t.mu, except NewDynamic before sharing.
func (t *Dynamic) set(v uint64) {
	t.cur = min(max(v, t.min), t.max)
	t.l.SetLimit(rate.Limit(t.cur) / 1000)
}

// onTimeout lowers the limit. seq is the admission number of the waiter that timed out.
// Waiters admitted before the last cutback belong to that loss event and are ignored,
// the equivalent of QUIC's largestSentAtLastCutback.
func (t *Dynamic) onTimeout(_ time.Time, seq uint64) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if seq <= t.cutback {
		return
	}

	t.cuts++
	t.cutback = t.seq
	t.epoch = time.Time{}

	if t.collapse > 0 && t.cuts >= t.collapse {
		t.cuts = 0
		t.wmax = 0
		t.ssthresh = t.cur / 2
		t.set(t.min)
		return
	}

	if add(t.cur, t.unit) < t.wmax {
		// never regained the previous max, we are competing; give some back.
		t.wmax = scale(t.cur, lastMaxNum, lastMaxDen)
	} else {
		t.wmax = t.cur
	}

	t.set(scale(t.cur, betaNum, betaDen))
	t.ssthresh = t.cur
}

// onSuccess grows the limit. Growth only happens when the limiter was
// saturated, otherwise the cubic cycle is frozen like QUIC's application limited state.
func (t *Dynamic) onSuccess(now time.Time, saturated bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.cuts = 0

	if !saturated {
		t.epoch = time.Time{}
		return
	}

	if t.cur >= t.max {
		return
	}

	// slow start: one Unit per success, successes arrive proportional to the
	// limit so this is exponential growth without needing an RTT.
	if t.cur < t.ssthresh {
		t.set(add(t.cur, t.unit))
		return
	}

	if t.epoch.IsZero() {
		t.epoch = now
		if t.wmax <= t.cur {
			t.origin, t.k = t.cur, 0
		} else {
			t.origin, t.k = t.wmax, cubicK(t.wmax-t.cur, t.unit)
		}
	}

	// like quic, never grow more than half the current limit in one step.
	t.set(min(cubicTarget(t.origin, t.k, now.Sub(t.epoch), t.unit), add(t.cur, t.cur/2)))
}

const (
	cubeScale     = 40  // fixed point shift, as quic.
	cubeCoeff     = 410 // C = 410/2^40 Unit per (2^-10 s)^3, ie. 0.4 Unit/s^3.
	cubeMaxOffset = 1 << 17
)

// cubicK returns the time, in 2^-10 seconds, for the cubic curve to climb diff milli-events/sec.
// K = cbrt(diff * 2^40 / (410 * unit)), the integer form of quic's cubeFactor.
func cubicK(diff, unit uint64) uint32 {
	hi, lo := bits.Mul64(diff, 1<<cubeScale)
	d := cubeCoeff * unit
	if hi >= d {
		return cubeMaxOffset
	}
	q, _ := bits.Div64(hi, lo, d)
	return uint32(min(icbrt(q), cubeMaxOffset))
}

// cubicTarget evaluates the cubic curve, origin +/- 410*offset^3*unit/2^40,
// where offset is the distance in 2^-10 seconds between elapsed and k.
// Below k the curve is concave and approaches origin, after k it probes beyond it.
// The result saturates at 0 and math.MaxUint64.
func cubicTarget(origin uint64, k uint32, elapsed time.Duration, unit uint64) uint64 {
	// microseconds to 2^-10 seconds, so the divide is a shift.
	e := uint64(min(max(elapsed, 0), time.Hour)/time.Microsecond) << 10 / (1000 * 1000)

	var offset uint64
	if e > uint64(k) {
		offset = e - uint64(k)
	} else {
		offset = uint64(k) - e
	}
	offset = min(offset, cubeMaxOffset)

	hi, lo := bits.Mul64(cubeCoeff*offset*offset*offset, unit)
	var delta uint64 = math.MaxUint64
	if hi < 1<<cubeScale { // result fits in 64 bits.
		delta = hi<<(64-cubeScale) | lo>>cubeScale
	}

	if e > uint64(k) {
		if delta > math.MaxUint64-origin {
			return math.MaxUint64
		}
		return origin + delta
	}

	if delta >= origin {
		return 0
	}
	return origin - delta
}

// icbrt returns floor(cbrt(n)).
func icbrt(n uint64) uint64 {
	var r uint64
	for s := 21; s >= 0; s-- {
		c := r | 1<<s
		hi, lo := bits.Mul64(c*c, c) // c < 2^22 so c*c cannot overflow.
		if hi == 0 && lo <= n {
			r = c
		}
	}
	return r
}

// add returns a+b saturating at math.MaxUint64.
func add(a, b uint64) uint64 {
	sum, carry := bits.Add64(a, b, 0)
	if carry != 0 {
		return math.MaxUint64
	}
	return sum
}

// scale returns v*num/den without intermediate overflow. requires num <= den.
func scale(v, num, den uint64) uint64 {
	hi, lo := bits.Mul64(v, num)
	q, _ := bits.Div64(hi, lo, den) // hi < den since num <= den.
	return q
}

// milli converts events/sec to milli-events/sec. Deliberately total:
// rate.Inf and anything too large saturate at math.MaxUint64 (no ceiling),
// NaN, zero and negative rates are 0. Go leaves float to uint conversion
// of out of range values implementation defined, so never rely on it.
func milli(r rate.Limit) uint64 {
	m := r * 1000
	switch {
	case m != m || m <= 0: // NaN, zero, negative.
		return 0
	case m >= 1<<64:
		return math.MaxUint64
	default:
		return uint64(m)
	}
}

// config is what Options build; rates are events/sec.
type config struct {
	initial  rate.Limit
	min      rate.Limit
	unit     rate.Limit
	collapse uint
}

// Option configures NewDynamic.
type Option func(*config)

// Collapse sets how many consecutive cutbacks, with no success between,
// drop the limit straight to Min. 0 disables.
func Collapse(n uint) Option {
	return func(c *config) { c.collapse = n }
}

// Initial sets the starting limit, defaults to Min.
func Initial(r rate.Limit) Option {
	return func(c *config) { c.initial = r }
}

// Min sets the floor the limit never drops below.
func Min(r rate.Limit) Option {
	return func(c *config) { c.min = r }
}

// Unit sets the growth quantum, the equivalent of QUIC's max datagram size.
// slow start adds one Unit per saturated success, cubic growth is 0.4 Unit/s^3.
// pick roughly the smallest meaningful change of the limit.
func Unit(r rate.Limit) Option {
	return func(c *config) { c.unit = r }
}
