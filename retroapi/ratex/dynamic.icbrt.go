package ratex

import "math/bits"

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
