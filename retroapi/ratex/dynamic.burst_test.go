package ratex

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestBurst(t *testing.T) {
	require.Equal(t, 7, NewDynamic(rate.NewLimiter(10, 7)).Burst())
}
