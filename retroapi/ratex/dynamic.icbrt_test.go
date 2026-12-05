package ratex

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIcbrt(t *testing.T) {
	tests := []struct {
		name     string
		n        uint64
		expected uint64
	}{
		{"zero", 0, 0},
		{"one", 1, 1},
		{"below first cube", 7, 1},
		{"perfect cube", 8, 2},
		{"just below perfect cube", 26, 2},
		{"perfect cube 27", 27, 3},
		{"large perfect cube", 1 << 63, 1 << 21},
		{"one below large perfect cube", 1<<63 - 1, 1<<21 - 1},
		{"max", math.MaxUint64, 2642245},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, icbrt(tc.n))
		})
	}
}
