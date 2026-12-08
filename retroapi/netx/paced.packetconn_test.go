package netx

import (
	"net"
	"syscall"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ratex"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

type failingPacketConn struct {
	net.PacketConn
	err error
}

func (t failingPacketConn) WriteTo(b []byte, addr net.Addr) (int, error) { return 0, t.err }

func TestPacedPacketConn(t *testing.T) {
	t.Run("a new address is admitted by the limiter and a known address bypasses it", func(t *testing.T) {
		pc, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		defer pc.Close()
		peer, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		defer peer.Close()

		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		c := &pacedPacketConn{PacketConn: pc, p: NewPaced(l), replies: newSilence(l)}

		n, err := c.WriteTo([]byte("a"), peer.LocalAddr())
		require.NoError(t, err)
		require.Equal(t, 1, n)

		for range 3 { // the known address bypasses the exhausted limiter.
			_, err = c.WriteTo([]byte("a"), peer.LocalAddr())
			require.NoError(t, err)
		}

		other := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 9}
		n, err = c.WriteTo([]byte("b"), other)
		require.ErrorIs(t, err, syscall.EAGAIN)
		require.Equal(t, 0, n)
	})

	t.Run("a refused first contact is not remembered", func(t *testing.T) {
		pc, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		defer pc.Close()

		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		c := &pacedPacketConn{PacketConn: pc, p: NewPaced(l), replies: newSilence(l)}

		_, err = c.WriteTo([]byte("a"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 9})
		require.NoError(t, err)

		other := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 10}
		_, err = c.WriteTo([]byte("b"), other)
		require.ErrorIs(t, err, syscall.EAGAIN)
		_, err = c.WriteTo([]byte("b"), other) // the retry is judged by the limiter again.
		require.ErrorIs(t, err, syscall.EAGAIN)
		require.Equal(t, uint64(2), c.p.Refused())

		time.Sleep(150 * time.Millisecond) // the limiter refills, it paces at the initial 10/s.
		_, err = c.WriteTo([]byte("b"), other)
		require.NoError(t, err)
	})

	t.Run("an address that sent us a packet is answered without the limiter", func(t *testing.T) {
		pc, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		defer pc.Close()
		peer, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		defer peer.Close()

		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		c := &pacedPacketConn{PacketConn: pc, p: NewPaced(l), replies: newSilence(l)}

		// exhaust the limiter so only a known address can be written to.
		_, err = c.WriteTo([]byte("a"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 9})
		require.NoError(t, err)

		_, err = peer.WriteTo([]byte("query"), pc.LocalAddr())
		require.NoError(t, err)
		_, from, err := c.ReadFrom(make([]byte, 16))
		require.NoError(t, err)

		established := c.p.Established()
		n, err := c.WriteTo([]byte("reply"), from)
		require.NoError(t, err)
		require.Equal(t, 5, n)
		require.Equal(t, established, c.p.Established())
	})

	t.Run("the address of a read is the address of a write to the same node", func(t *testing.T) {
		pc, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		defer pc.Close()
		peer, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		defer peer.Close()

		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		c := &pacedPacketConn{PacketConn: pc, p: NewPaced(l), replies: newSilence(l)}

		_, err = c.WriteTo([]byte("a"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 9})
		require.NoError(t, err)

		_, err = peer.WriteTo([]byte("query"), pc.LocalAddr())
		require.NoError(t, err)
		_, from, err := c.ReadFrom(make([]byte, 16))
		require.NoError(t, err)

		// the dht addresses nodes with the 16 byte form of the address, see dht.NewAddr.
		udp, ok := from.(*net.UDPAddr)
		require.True(t, ok)
		wide := &net.UDPAddr{IP: udp.IP.To16(), Port: udp.Port}
		_, err = c.WriteTo([]byte("reply"), wide)
		require.NoError(t, err)
	})

	t.Run("an address that never sent us a packet is still refused", func(t *testing.T) {
		pc, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		defer pc.Close()
		peer, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		defer peer.Close()

		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		c := &pacedPacketConn{PacketConn: pc, p: NewPaced(l), replies: newSilence(l)}

		_, err = c.WriteTo([]byte("a"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 9})
		require.NoError(t, err)

		_, err = peer.WriteTo([]byte("query"), pc.LocalAddr())
		require.NoError(t, err)
		_, _, err = c.ReadFrom(make([]byte, 16))
		require.NoError(t, err)

		_, err = c.WriteTo([]byte("reply"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 10})
		require.ErrorIs(t, err, syscall.EAGAIN)
	})

	t.Run("blocking write errors lower the limit", func(t *testing.T) {
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		c := &pacedPacketConn{PacketConn: failingPacketConn{err: syscall.EPERM}, p: NewPaced(l), replies: newSilence(l)}

		_, err := c.WriteTo([]byte("a"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 9})
		require.ErrorIs(t, err, syscall.EPERM)
		require.Equal(t, rate.Limit(7), l.Limit())
	})

	t.Run("an icmp refusal is a dead node and does not lower the limit", func(t *testing.T) {
		l := ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1))
		c := &pacedPacketConn{PacketConn: failingPacketConn{err: syscall.ECONNREFUSED}, p: NewPaced(l), replies: newSilence(l)}

		_, err := c.WriteTo([]byte("a"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 9})
		require.ErrorIs(t, err, syscall.ECONNREFUSED)
		require.GreaterOrEqual(t, l.Limit(), rate.Limit(10))
	})

	t.Run("replies drying up after a baseline lowers the limit", func(t *testing.T) {
		pc, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		defer pc.Close()

		now := time.Now()
		l := ratex.NewDynamic(rate.NewLimiter(1000, 10), ratex.Initial(500), ratex.Min(1), ratex.Unit(1))
		c := &pacedPacketConn{PacketConn: pc, p: NewPaced(l), replies: newSilence(l)}
		c.replies.now = func() time.Time { return now }
		c.replies.started = now
		c.replies.minsends = 3
		c.replies.baseline = 0.5

		for i := range 3 {
			_, err = c.WriteTo([]byte("a"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 10 + i})
			require.NoError(t, err)
		}
		before := l.Limit()
		now = now.Add(c.replies.window)
		_, err = c.WriteTo([]byte("a"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 20})
		require.NoError(t, err)
		require.Less(t, l.Limit(), before)
	})
}
