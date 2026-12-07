package netx

import (
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ratex"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestSilence(t *testing.T) {
	t.Run("the first window sets the baseline", func(t *testing.T) {
		now := time.Now()
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		s := newSilence(l)
		s.now = func() time.Time { return now }
		s.started = now
		s.minsends = 10

		for range 10 {
			s.sent()
		}
		for range 5 {
			s.replied()
		}
		now = now.Add(s.window)
		s.sent()
		require.Equal(t, 0.5, s.baseline)
		require.GreaterOrEqual(t, l.Limit(), rate.Limit(10))
	})

	t.Run("replies drying up after a baseline is pressure", func(t *testing.T) {
		now := time.Now()
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		s := newSilence(l)
		s.now = func() time.Time { return now }
		s.started = now
		s.minsends = 10
		s.baseline = 0.5

		require.True(t, l.Allow()) // pressure is attributed to admitted events, paced admits before it sends.
		for range 10 {
			s.sent()
		}
		now = now.Add(s.window)
		s.sent()
		require.Equal(t, rate.Limit(7), l.Limit())
		require.Equal(t, 0.5, s.baseline)
	})

	t.Run("a steadily poor ratio is not pressure", func(t *testing.T) {
		now := time.Now()
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		s := newSilence(l)
		s.now = func() time.Time { return now }
		s.started = now
		s.minsends = 10

		for range 3 {
			for range 20 {
				s.sent()
			}
			s.replied()
			now = now.Add(s.window)
			s.sent()
		}
		require.GreaterOrEqual(t, l.Limit(), rate.Limit(10))
	})

	t.Run("a window with too few first contacts says nothing", func(t *testing.T) {
		now := time.Now()
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		s := newSilence(l)
		s.now = func() time.Time { return now }
		s.started = now
		s.baseline = 0.5

		s.sent()
		now = now.Add(s.window)
		s.sent()
		require.Equal(t, rate.Limit(10), l.Limit())
		require.Equal(t, 0.5, s.baseline)
	})

	t.Run("a ratio near the baseline is healthy", func(t *testing.T) {
		now := time.Now()
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		s := newSilence(l)
		s.now = func() time.Time { return now }
		s.started = now
		s.minsends = 10
		s.baseline = 0.4

		for range 10 {
			s.sent()
		}
		for range 5 {
			s.replied()
		}
		now = now.Add(s.window)
		s.sent()
		require.InDelta(t, 0.7*0.4+0.3*0.5, s.baseline, 1e-9, "a healthy window moves the baseline")
		require.GreaterOrEqual(t, l.Limit(), rate.Limit(10))
	})
}
