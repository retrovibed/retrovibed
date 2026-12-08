package netx

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ratex"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestPacedBlackholed(t *testing.T) {
	t.Run("a dial timing out on its deadline while no dial connected for a while is a blackhole", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1)))
		p.dialed.Store(time.Now().Add(-time.Minute).UnixNano())

		ctx, done := context.WithTimeout(t.Context(), time.Nanosecond)
		defer done()
		<-ctx.Done()

		require.True(t, p.blackholed(ctx, context.DeadlineExceeded))
	})

	t.Run("a dial timing out on a live context while no dial connected for a while is a blackhole", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1)))
		p.dialed.Store(time.Now().Add(-time.Minute).UnixNano())

		require.True(t, p.blackholed(t.Context(), &net.OpError{Op: "dial", Err: context.DeadlineExceeded}))
	})

	t.Run("a new pacer that never connected a dial treats timeouts as a blackhole once its young period passed", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1)))

		require.False(t, p.blackholed(t.Context(), context.DeadlineExceeded))

		p.dialed.Store(time.Now().Add(-pacedYoungConn - time.Second).UnixNano())
		require.True(t, p.blackholed(t.Context(), context.DeadlineExceeded))
	})

	t.Run("a cancelled context is us ending the dial", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1)))
		p.dialed.Store(time.Now().Add(-time.Minute).UnixNano())

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		require.False(t, p.blackholed(ctx, context.DeadlineExceeded))
	})

	t.Run("a timeout shortly after a dial connected is a slow peer", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1)))
		p.dialed.Store(time.Now().UnixNano())

		require.False(t, p.blackholed(t.Context(), context.DeadlineExceeded))
	})

	t.Run("an error that is not a timeout is a dead peer", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1)))
		p.dialed.Store(time.Now().Add(-time.Minute).UnixNano())

		require.False(t, p.blackholed(t.Context(), net.ErrClosed))
	})
}
