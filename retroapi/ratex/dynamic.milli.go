package ratex

import (
	"math"

	"golang.org/x/time/rate"
)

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
