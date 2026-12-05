package ratex

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdd(t *testing.T) {
	require.Equal(t, uint64(5), add(2, 3))
	require.Equal(t, uint64(math.MaxUint64), add(math.MaxUint64, 1))
	require.Equal(t, uint64(math.MaxUint64), add(math.MaxUint64-1, math.MaxUint64))
}
