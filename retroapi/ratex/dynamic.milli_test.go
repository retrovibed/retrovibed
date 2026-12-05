package ratex

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestMilli(t *testing.T) {
	tests := []struct {
		name     string
		in       rate.Limit
		expected uint64
	}{
		{"whole", 32, 32_000},
		{"fractional", 1.5, 1_500},
		{"inf", rate.Inf, math.MaxUint64},
		{"just past the range", 1 << 60, math.MaxUint64},
		{"nan", rate.Limit(math.NaN()), 0},
		{"negative", -5, 0},
		{"negative inf", rate.Limit(math.Inf(-1)), 0},
		{"zero", 0, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, milli(tc.in))
		})
	}
}
