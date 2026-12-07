package netx

import (
	"context"
	"net"
	"syscall"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ratex"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

type recordingDialer struct {
	dials int
	err   error
}

func (t *recordingDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	t.dials++
	if t.err != nil {
		return nil, t.err
	}
	c, _ := net.Pipe()
	return c, nil
}

func TestPacedDialer(t *testing.T) {
	t.Run("a saturated limiter fails without dialing", func(t *testing.T) {
		d := &recordingDialer{}
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		p := NewPaced(l).Dialer(d)

		c, err := p.DialContext(context.Background(), "tcp", "192.0.2.1:6881")
		require.NoError(t, err)
		require.NoError(t, c.Close())

		ctx, done := context.WithTimeout(t.Context(), 10*time.Millisecond)
		defer done()
		_, err = p.DialContext(ctx, "tcp", "192.0.2.2:6881")
		require.Error(t, err)
		require.Equal(t, 1, d.dials)
		require.Less(t, l.Limit(), rate.Limit(11))
	})

	t.Run("an address with a recent flow skips the limiter", func(t *testing.T) {
		d := &recordingDialer{}
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		p := NewPaced(l).Dialer(d)

		for range 3 {
			c, err := p.DialContext(context.Background(), "tcp", "192.0.2.1:6881")
			require.NoError(t, err)
			require.NoError(t, c.Close())
		}
		require.Equal(t, 3, d.dials)
	})

	t.Run("the same address on another network is paced separately", func(t *testing.T) {
		d := &recordingDialer{}
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		p := NewPaced(l).Dialer(d)

		c, err := p.DialContext(context.Background(), "tcp", "192.0.2.1:6881")
		require.NoError(t, err)
		require.NoError(t, c.Close())

		ctx, done := context.WithTimeout(t.Context(), 10*time.Millisecond)
		defer done()
		_, err = p.DialContext(ctx, "udp", "192.0.2.1:6881")
		require.Error(t, err)
		require.Equal(t, 1, d.dials)
	})

	t.Run("a reset while dialing lowers the limit", func(t *testing.T) {
		d := &recordingDialer{err: syscall.ECONNRESET}
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		p := NewPaced(l).Dialer(d)

		_, err := p.DialContext(context.Background(), "tcp", "192.0.2.1:6881")
		require.ErrorIs(t, err, syscall.ECONNRESET)
		require.Equal(t, rate.Limit(7), l.Limit())
	})

	t.Run("a refused dial is a dead peer and does not lower the limit", func(t *testing.T) {
		d := &recordingDialer{err: syscall.ECONNREFUSED}
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		p := NewPaced(l).Dialer(d)

		_, err := p.DialContext(context.Background(), "tcp", "192.0.2.1:6881")
		require.ErrorIs(t, err, syscall.ECONNREFUSED)
		require.GreaterOrEqual(t, l.Limit(), rate.Limit(10))
	})
}
