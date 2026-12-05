package ratex

import "math/bits"

// scale returns v*num/den without intermediate overflow. requires num <= den.
func scale(v, num, den uint64) uint64 {
	hi, lo := bits.Mul64(v, num)
	q, _ := bits.Div64(hi, lo, den) // hi < den since num <= den.
	return q
}
