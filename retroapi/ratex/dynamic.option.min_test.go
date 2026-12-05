package ratex

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMin(t *testing.T) {
	var c config
	Min(5)(&c)
	require.EqualValues(t, 5, c.min)
}
