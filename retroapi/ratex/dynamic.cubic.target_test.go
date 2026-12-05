package ratex

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCubicTarget(t *testing.T) {
	// unit 1024 and k 1024 gives a delta of exactly 410 at the start of the cycle.
	tests := []struct {
		name     string
		origin   uint64
		k        uint32
		elapsed  time.Duration
		expected uint64
	}{
		{"start of cycle", 10000, 1024, 0, 9590},
		{"reaches origin at k", 10000, 1024, time.Second, 10000},
		{"probes beyond origin", 10000, 1024, 2 * time.Second, 10410},
		{"never negative", 100, 1024, 0, 0},
		{"saturates", math.MaxUint64 - 5, 0, time.Hour, math.MaxUint64},
		{"negative elapsed is the start of the cycle", 10000, 1024, -time.Second, 9590},
		{"offset capped for long idle", 10000, 1024, 24 * time.Hour, 10000 + 410*(1<<51)*1024>>40},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, cubicTarget(tc.origin, tc.k, tc.elapsed, 1024))
		})
	}
}
