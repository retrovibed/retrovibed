package ratex

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestOnSuccess(t *testing.T) {
	base := []Option{Initial(100), Min(1), Unit(1)}
	now := time.Now()

	t.Run("slow start adds a unit per saturated success", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(1000, 1), base...)
		d.onSuccess(now, true)
		d.onSuccess(now, true)
		require.Equal(t, uint64(102_000), d.cur)
		require.Equal(t, rate.Limit(102), d.Limit())
	})

	t.Run("does not grow when not saturated", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(1000, 1), base...)
		d.onSuccess(now, false)
		require.Equal(t, uint64(100_000), d.cur)
	})

	t.Run("not saturated freezes the cubic cycle", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(1000, 1), base...)
		d.onTimeout(now, d.admit())
		d.onSuccess(now, true)
		require.False(t, d.epoch.IsZero())
		d.onSuccess(now, false)
		require.True(t, d.epoch.IsZero())
	})

	t.Run("stops at max", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(1000, 1), append(base, Initial(999.5))...)
		d.onSuccess(now, true)
		d.onSuccess(now, true)
		require.Equal(t, uint64(1_000_000), d.cur)
	})

	t.Run("cubic recovers toward the previous max then probes beyond it", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(10_000, 1), base...)
		d.onTimeout(now, d.admit())
		require.Equal(t, uint64(70_000), d.cur)

		d.onSuccess(now, true)
		require.GreaterOrEqual(t, d.cur, uint64(70_000))
		require.Less(t, d.cur, uint64(100_000))

		d.onSuccess(now.Add(2*time.Second), true)
		require.Less(t, d.cur, uint64(100_000))

		for i := 1; i <= 10; i++ {
			d.onSuccess(now.Add(time.Duration(i)*time.Second), true)
		}
		require.Greater(t, d.cur, uint64(100_000))
	})
}
