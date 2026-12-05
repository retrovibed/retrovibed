package ratex

import (
	"math"
	"math/bits"
	"time"
)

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
