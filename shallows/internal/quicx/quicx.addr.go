package quicx

import (
	"net"
	"net/netip"

	"github.com/quic-go/quic-go"
)

// Addr is the address of a peer reached over quic. it is the RemoteAddr of the streams and the
// source of the datagrams received over a quic connection. writing a datagram to it (Socket.WriteTo)
// uses the quic connection, any other address is plain udp. the address is a plain udp address
// everywhere else.
type Addr struct {
	*net.UDPAddr
	c *quic.Conn
}

func udpaddr(a net.Addr) *net.UDPAddr {
	if u, ok := a.(*net.UDPAddr); ok {
		return u
	}

	// quic-go reports the address of the packet connection, which is a udp address unless wrapped.
	ap, _ := netip.ParseAddrPort(a.String())
	return net.UDPAddrFromAddrPort(ap)
}

func newAddr(c *quic.Conn) *Addr {
	return &Addr{UDPAddr: udpaddr(c.RemoteAddr()), c: c}
}
