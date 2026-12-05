package ratex

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnit(t *testing.T) {
	var c config
	Unit(7)(&c)
	require.EqualValues(t, 7, c.unit)
}
