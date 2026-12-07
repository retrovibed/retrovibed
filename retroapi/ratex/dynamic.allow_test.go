package ratex

import (
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestAllow(t *testing.T) {
	d := NewDynamic(rate.NewLimiter(10, 1))
	require.True(t, d.Allow())
	require.False(t, d.Allow())
	require.Equal(t, rate.Limit(1), d.Limit(), "a refusal must not change the limit")

	t.Run("an allowed event is admitted so pressure cuts back", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), Initial(10), Min(1), Unit(1))
		require.True(t, d.Allow())
		d.Pressure(syscall.ECONNRESET)
		require.Equal(t, rate.Limit(7), d.Limit())
	})

	t.Run("a refused event is not admitted so pressure is ignored", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), Initial(10), Min(1), Unit(1))
		require.True(t, d.Allow())
		require.False(t, d.Allow())
		d.Pressure(syscall.ECONNRESET)
		require.Equal(t, rate.Limit(7), d.Limit())
		d.Pressure(syscall.ECONNRESET) // same wave, already cut back.
		require.Equal(t, rate.Limit(7), d.Limit())
	})
}
