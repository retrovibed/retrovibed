package ratex

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScale(t *testing.T) {
	require.Equal(t, uint64(70_000), scale(100_000, 7, 10))
	require.Equal(t, uint64(59_500), scale(70_000, 17, 20))
	require.Equal(t, uint64(0), scale(0, 7, 10))
	// 0.7 of MaxUint64 without overflowing the intermediate product.
	require.Equal(t, uint64(12912720851596686130), scale(math.MaxUint64, 7, 10))
}
