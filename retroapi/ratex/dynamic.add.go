package ratex

import (
	"math"
	"math/bits"
)

// add returns a+b saturating at math.MaxUint64.
func add(a, b uint64) uint64 {
	sum, carry := bits.Add64(a, b, 0)
	if carry != 0 {
		return math.MaxUint64
	}
	return sum
}
