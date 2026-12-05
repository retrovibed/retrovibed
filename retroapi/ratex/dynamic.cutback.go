package ratex

import "time"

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
