package ratex

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInitial(t *testing.T) {
	var c config
	Initial(4)(&c)
	require.EqualValues(t, 4, c.initial)
}
