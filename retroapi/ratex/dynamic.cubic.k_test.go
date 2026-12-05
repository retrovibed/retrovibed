package ratex

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCubicK(t *testing.T) {
	t.Run("no distance", func(t *testing.T) {
		require.Equal(t, uint32(0), cubicK(0, 1024))
	})

	t.Run("one second", func(t *testing.T) {
		// 410*1024^3*1024>>40 == 410 so climbing 410 with a unit of 1024 takes 1024 (one second).
		require.Equal(t, uint32(1024), cubicK(410, 1024))
	})

	t.Run("saturates", func(t *testing.T) {
		require.Equal(t, uint32(cubeMaxOffset), cubicK(math.MaxUint64, 1))
	})
}
