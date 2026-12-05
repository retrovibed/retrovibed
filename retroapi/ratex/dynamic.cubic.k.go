package ratex

import "math/bits"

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
