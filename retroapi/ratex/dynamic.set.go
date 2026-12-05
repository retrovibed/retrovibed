package ratex

import "golang.org/x/time/rate"

// set clamps and applies the limit. callers must hold t.mu, except NewDynamic before sharing.
func (t *Dynamic) set(v uint64) {
	t.cur = min(max(v, t.min), t.max)
	t.l.SetLimit(rate.Limit(t.cur) / 1000)
}
