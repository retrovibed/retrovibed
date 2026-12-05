package ratex

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCollapse(t *testing.T) {
	var c config
	Collapse(8)(&c)
	require.Equal(t, uint(8), c.collapse)
}
