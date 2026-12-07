package ratex

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestDynamic(t *testing.T) {
	base := []Option{Initial(10), Min(1), Unit(1)}

	t.Run("satisfies the torrent limiter interface", func(t *testing.T) {
		var _ interface {
			Allow() bool
			Burst() int
			ReserveN(t time.Time, n int) *rate.Reservation
			Wait(ctx context.Context) error
		} = NewDynamic(rate.NewLimiter(100, 1))
	})

	t.Run("applies the initial limit", func(t *testing.T) {
		require.Equal(t, rate.Limit(10), NewDynamic(rate.NewLimiter(100, 1), base...).Limit())
	})

	t.Run("starts at min and takes max from the limiter", func(t *testing.T) {
		l := rate.NewLimiter(50, 1)
		d := NewDynamic(l, Min(2))
		require.Equal(t, rate.Limit(2), d.Limit())
		require.Equal(t, rate.Limit(2), l.Limit())
		require.Equal(t, uint64(50_000), d.max)
	})

	t.Run("inf limiter has no ceiling", func(t *testing.T) {
		l := rate.NewLimiter(rate.Inf, 1)
		d := NewDynamic(l, Min(2))
		require.Equal(t, uint64(math.MaxUint64), d.max)
		require.Equal(t, rate.Limit(2), l.Limit())

		d.onSuccess(time.Now(), true)
		require.Equal(t, rate.Limit(3), d.Limit())

		d.onTimeout(time.Now(), d.admit())
		require.Equal(t, rate.Limit(2.1), d.Limit())
	})

	t.Run("saturating at the top does not overflow", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(rate.Inf, 1), Initial(rate.Limit(1<<63)))
		d.onSuccess(time.Now(), true)
		d.onTimeout(time.Now(), d.admit())
		require.Equal(t, scale(math.MaxUint64, betaNum, betaDen), d.cur)
	})

	t.Run("slow starts toward the ceiling", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(50, 1), Min(2))
		d.onSuccess(time.Now(), true)
		require.Equal(t, rate.Limit(3), d.Limit())
	})

	t.Run("keeps the limiter's burst", func(t *testing.T) {
		l := rate.NewLimiter(50, 7)
		NewDynamic(l)
		require.Equal(t, 7, l.Burst())
	})

	t.Run("deadline that cannot be met does not lower the limit", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), base...)
		require.NoError(t, d.Wait(context.Background()))
		before := d.Limit()

		ctx, done := context.WithTimeout(context.Background(), 10*time.Millisecond)
		defer done()
		require.Error(t, d.Wait(ctx))
		require.Equal(t, before, d.Limit())
	})

	t.Run("cancellation does not lower the limit", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), base...)
		require.NoError(t, d.Wait(context.Background()))

		ctx, done := context.WithCancel(context.Background())
		time.AfterFunc(10*time.Millisecond, done)
		require.ErrorIs(t, d.Wait(ctx), context.Canceled)
		require.Equal(t, rate.Limit(10), d.Limit())
	})

	t.Run("already done context is returned without admission", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), base...)
		ctx, done := context.WithCancel(context.Background())
		done()
		require.ErrorIs(t, d.Wait(ctx), context.Canceled)
		require.Equal(t, uint64(0), d.seq)
	})

	t.Run("pressure error lowers the limit", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), base...)
		require.NoError(t, d.Wait(context.Background()))
		d.Pressure(errors.New("connection reset"))
		require.Equal(t, rate.Limit(7), d.Limit())
	})

	t.Run("pressure errors from one admitted wave lower the limit once", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), base...)
		require.NoError(t, d.Wait(context.Background()))
		d.Pressure(errors.New("connection reset"))
		d.Pressure(errors.New("connection reset"))
		d.Pressure(errors.New("connection reset"))
		require.Equal(t, rate.Limit(7), d.Limit())
	})

	t.Run("pressure errors after new admissions lower the limit again", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), base...)
		require.NoError(t, d.Wait(context.Background()))
		d.Pressure(errors.New("connection reset"))
		require.NoError(t, d.Wait(context.Background()))
		d.Pressure(errors.New("connection reset"))
		require.InDelta(t, 4.9, float64(d.Limit()), 0.01)
	})

	t.Run("repeated pressure collapses to min", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), Initial(10), Min(1), Unit(1), Collapse(2))
		for range 2 {
			d.admit()
			d.Pressure(errors.New("connection reset"))
		}
		require.Equal(t, rate.Limit(1), d.Limit())
	})

	t.Run("pressure without error grows the limit when saturated", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), base...)
		require.NoError(t, d.Wait(context.Background()))
		d.Pressure(nil)
		require.Equal(t, rate.Limit(11), d.Limit())
	})

	t.Run("pressure without error does not grow an idle limiter", func(t *testing.T) {
		d := NewDynamic(rate.NewLimiter(100, 1), base...)
		d.Pressure(nil)
		require.Equal(t, rate.Limit(10), d.Limit())
	})
}
