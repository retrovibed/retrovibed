package ratex

import (
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestReserveN(t *testing.T) {
	d := NewDynamic(rate.NewLimiter(10, 4))
	now := time.Now()

	t.Run("within burst is immediate", func(t *testing.T) {
		r := d.ReserveN(now, 4)
		require.True(t, r.OK())
		require.Zero(t, r.DelayFrom(now))
	})

	t.Run("beyond burst is delayed by the current limit", func(t *testing.T) {
		r := d.ReserveN(now, 1)
		require.True(t, r.OK())
		require.Equal(t, time.Second, r.DelayFrom(now), "limit starts at min, 1/s")
	})

	t.Run("does not change the limit", func(t *testing.T) {
		require.Equal(t, rate.Limit(1), d.Limit())
	})

	t.Run("a cancelled reservation gives the tokens back", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), Initial(1), Min(1), Unit(1))
		d.ReserveN(time.Now(), 1)
		r := d.ReserveN(time.Now(), 1) // delayed by a second.

		r.Cancel()
		require.Greater(t, d.l.TokensAt(time.Now()), -0.5)
	})

	t.Run("a reservation is admitted so pressure cuts back", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), Initial(10), Min(1), Unit(1))
		d.ReserveN(time.Now(), 1)
		d.Pressure(syscall.ECONNRESET)
		require.Equal(t, rate.Limit(7), d.Limit())
	})
}
