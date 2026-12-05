package ratex

import "time"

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
