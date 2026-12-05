package ratex

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestOnTimeout(t *testing.T) {
	base := []Option{Initial(100), Min(1), Unit(1)}

	t.Run("cuts by beta", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(1000, 1), base...)
		d.onTimeout(time.Now(), d.admit())
		require.Equal(t, uint64(70_000), d.cur)
		require.Equal(t, uint64(100_000), d.wmax)
		require.Equal(t, uint64(70_000), d.ssthresh)
		require.Equal(t, rate.Limit(70), d.Limit())
	})

	t.Run("waiters admitted before the cutback are one event", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(1000, 1), base...)
		first, second, third := d.admit(), d.admit(), d.admit()
		d.onTimeout(time.Now(), first)
		d.onTimeout(time.Now(), second)
		d.onTimeout(time.Now(), third)
		require.Equal(t, uint64(70_000), d.cur)
	})

	t.Run("waiter admitted after the cutback is a new event", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(1000, 1), base...)
		d.onTimeout(time.Now(), d.admit())
		d.onTimeout(time.Now(), d.admit())
		require.Equal(t, uint64(49_000), d.cur)
	})

	t.Run("fast convergence when the previous max was never regained", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(1000, 1), base...)
		d.onTimeout(time.Now(), d.admit())
		d.onTimeout(time.Now(), d.admit())
		require.Equal(t, uint64(59_500), d.wmax)
	})

	t.Run("floors at min", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(1000, 1), append(base, Initial(1.1), Collapse(0))...)
		d.onTimeout(time.Now(), d.admit())
		require.Equal(t, uint64(1000), d.cur)
	})

	t.Run("consecutive cutbacks collapse to min", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(1000, 1), append(base, Collapse(2))...)
		d.onTimeout(time.Now(), d.admit())
		d.onTimeout(time.Now(), d.admit())
		require.Equal(t, uint64(1000), d.cur)
		require.Equal(t, uint64(0), d.wmax)
		require.Equal(t, uint64(35_000), d.ssthresh)
	})

	t.Run("success between cutbacks resets the collapse count", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(1000, 1), append(base, Collapse(2))...)
		d.onTimeout(time.Now(), d.admit())
		d.onSuccess(time.Now(), false)
		d.onTimeout(time.Now(), d.admit())
		require.Equal(t, uint64(49_000), d.cur)
	})
}
