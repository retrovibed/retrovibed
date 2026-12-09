package quicx

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWrap(t *testing.T) {
	listen := func(t *testing.T, cfg *Config) (s net.PacketConn, accept func() net.Conn, dial func(addr net.Addr) net.Conn) {
		pc, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		if cfg == nil {
			t.Fatal("unreachable")
		}

		w, err := Wrap(pc, *cfg, legacyUTP)
		require.NoError(t, err)
		t.Cleanup(func() { w.Close() })
		return w,
			func() net.Conn {
				c, err := w.Accept()
				require.NoError(t, err)
				return c
			},
			func(addr net.Addr) net.Conn {
				ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
				defer done()
				c, err := w.DialContext(ctx, "udp", addr.String())
				require.NoError(t, err)
				return c
			}
	}

	t.Run("quic with negotiated alpn", func(t *testing.T) {
		cfg := &Config{ALPN: []string{"bt/2", "bt/1"}}
		a, accept, _ := listen(t, cfg)
		_, _, dial := listen(t, cfg)

		go func() {
			c := dial(a.LocalAddr())
			c.Write([]byte("hello"))
			io.Copy(io.Discard, c)
		}()

		c := accept()
		defer c.Close()
		s, ok := c.(*stream)
		require.True(t, ok, "expected a quic stream got %T", c)
		require.Equal(t, "bt/2", s.ConnectionState().NegotiatedProtocol)
		b := make([]byte, 5)
		_, err := io.ReadFull(c, b)
		require.NoError(t, err)
		require.Equal(t, "hello", string(b))
	})

	t.Run("falls back to utp when alpn does not match", func(t *testing.T) {
		a, accept, _ := listen(t, &Config{ALPN: []string{"other"}})
		_, _, dial := listen(t, &Config{ALPN: []string{"bt/1"}})

		go func() {
			c := dial(a.LocalAddr())
			c.Write([]byte("hello"))
			io.Copy(io.Discard, c)
		}()

		c := accept()
		defer c.Close()
		_, isquic := c.(*stream)
		require.False(t, isquic, "expected utp")
		b := make([]byte, 5)
		_, err := io.ReadFull(c, b)
		require.NoError(t, err)
		require.Equal(t, "hello", string(b))
	})
}

func TestWrapDatagrams(t *testing.T) {
	t.Run("dht packets use quic once a connection exists, plain udp before", func(t *testing.T) {
		pa, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		a, err := Wrap(pa, Config{}, legacyUTP)
		require.NoError(t, err)
		defer a.Close()

		pb, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		b, err := Wrap(pb, Config{}, legacyUTP)
		require.NoError(t, err)
		defer b.Close()

		dht := []byte("d1:ad2:id20:aaaaaaaaaaaaaaaaaaaae1:q4:pinge")
		buf := make([]byte, 128)

		// no connection, plain udp.
		_, err = b.WriteTo(dht, a.LocalAddr())
		require.NoError(t, err)
		a.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, from, err := a.ReadFrom(buf)
		require.NoError(t, err)
		require.Equal(t, string(dht), string(buf[:n]))
		require.Equal(t, b.LocalAddr().String(), from.String())
		require.IsType(t, &net.UDPAddr{}, from, "expected plain udp")

		ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		c, err := b.DialContext(ctx, "udp", a.LocalAddr().String())
		require.NoError(t, err)
		defer c.Close()
		_, isquic := c.(*stream)
		require.True(t, isquic)
		require.IsType(t, &Addr{}, c.RemoteAddr())

		// the dialer to the acceptor, the address of the connection selects quic.
		_, err = b.WriteTo(dht, c.RemoteAddr())
		require.NoError(t, err)
		a.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, from, err = a.ReadFrom(buf)
		require.NoError(t, err)
		require.Equal(t, string(dht), string(buf[:n]))
		require.IsType(t, &Addr{}, from, "expected quic")

		// the acceptor replies to the source of the packet, over the same connection.
		_, err = a.WriteTo(dht, from)
		require.NoError(t, err)
		b.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, from, err = b.ReadFrom(buf)
		require.NoError(t, err)
		require.Equal(t, string(dht), string(buf[:n]))
		require.Equal(t, a.LocalAddr().String(), from.String())
		require.IsType(t, &Addr{}, from, "expected quic")
	})
}
