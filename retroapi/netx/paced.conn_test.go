package netx

import (
	"io"
	"net"
	"syscall"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ratex"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

type failingConn struct {
	net.Conn
	err error
}

func (t failingConn) Read(b []byte) (int, error)  { return 0, t.err }
func (t failingConn) Write(b []byte) (int, error) { return 0, t.err }

func TestPacedConn(t *testing.T) {
	t.Run("a reset on a young conn lowers the limit", func(t *testing.T) {
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		require.NoError(t, l.Wait(t.Context()))
		c := &pacedConn{Conn: failingConn{err: syscall.ECONNRESET}, p: NewPaced(l), started: time.Now()}

		_, err := c.Read(make([]byte, 1))
		require.ErrorIs(t, err, syscall.ECONNRESET)
		require.Equal(t, rate.Limit(7), l.Limit())
	})

	t.Run("a broken pipe on write lowers the limit", func(t *testing.T) {
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		require.NoError(t, l.Wait(t.Context()))
		c := &pacedConn{Conn: failingConn{err: syscall.EPIPE}, p: NewPaced(l), started: time.Now()}

		_, err := c.Write([]byte("x"))
		require.ErrorIs(t, err, syscall.EPIPE)
		require.Equal(t, rate.Limit(7), l.Limit())
	})

	t.Run("a clean close by the peer does not lower the limit", func(t *testing.T) {
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		require.NoError(t, l.Wait(t.Context()))
		before := l.Limit()
		c := &pacedConn{Conn: failingConn{err: io.EOF}, p: NewPaced(l), started: time.Now()}

		_, err := c.Read(make([]byte, 1))
		require.ErrorIs(t, err, io.EOF)
		require.Equal(t, before, l.Limit())
	})

	t.Run("an error after we closed does not lower the limit", func(t *testing.T) {
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		require.NoError(t, l.Wait(t.Context()))
		before := l.Limit()
		a, b := net.Pipe()
		defer b.Close()
		c := &pacedConn{Conn: a, p: NewPaced(l), started: time.Now()}
		c.Conn = failingConn{Conn: a, err: syscall.ECONNRESET}

		require.NoError(t, c.Close())
		_, err := c.Read(make([]byte, 1))
		require.ErrorIs(t, err, syscall.ECONNRESET)
		require.Equal(t, before, l.Limit())
	})

	t.Run("a conn that outlives the young period grows the limit once", func(t *testing.T) {
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		require.NoError(t, l.Wait(t.Context()))
		before := l.Limit()
		a, b := net.Pipe()
		defer a.Close()
		defer b.Close()
		c := &pacedConn{Conn: a, p: NewPaced(l), started: time.Now().Add(-2 * pacedYoungConn)}

		go b.Write([]byte("xx"))
		buf := make([]byte, 1)
		_, err := c.Read(buf)
		require.NoError(t, err)
		grown := l.Limit()
		require.Greater(t, grown, before)

		_, err = c.Read(buf)
		require.NoError(t, err)
		require.Equal(t, grown, l.Limit())
	})
}
