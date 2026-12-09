package quicx

import (
	"crypto/tls"
	"net"

	"github.com/quic-go/quic-go"
)

// stream adapts a quic stream to a net.Conn. it also implements Handshake and
// ConnectionState so callers can verify the negotiated protocol the same way
// they do for tls connections.
type stream struct {
	*quic.Stream
	c *quic.Conn
}

func newStream(c *quic.Conn, s *quic.Stream) *stream {
	return &stream{Stream: s, c: c}
}

// Close both directions, like a tcp connection. a quic stream Close only closes the write side.
func (t *stream) Close() error {
	t.Stream.CancelRead(0)
	return t.Stream.Close()
}

func (t *stream) LocalAddr() net.Addr {
	return t.c.LocalAddr()
}

func (t *stream) RemoteAddr() net.Addr {
	return newAddr(t.c)
}

// Handshake is a noop, the quic connection handshake completes before streams exist.
func (t *stream) Handshake() error {
	return nil
}

// ConnectionState returns the tls state of the underlying quic connection.
func (t *stream) ConnectionState() tls.ConnectionState {
	return t.c.ConnectionState().TLS
}
