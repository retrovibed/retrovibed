package quicx

import (
	"net"
	"os"
	"time"
)

// received is a datagram from either the quic endpoint or the legacy socket.
type received struct {
	b    []byte
	addr net.Addr
	err  error
}

// pumpLegacy forwards datagrams read from the legacy socket, the path for peers without quic.
func (t *Socket) pumpLegacy() {
	buf := make([]byte, 65536)
	for {
		n, addr, err := t.legacy.ReadFrom(buf)
		if err != nil {
			select {
			case <-t.done:
			case t.reads <- received{err: err}:
			}
			return
		}

		select {
		case t.reads <- received{b: append([]byte(nil), buf[:n]...), addr: addr}:
		case <-t.done:
			return
		}
	}
}

// pumpQUIC forwards datagrams received over quic connections.
func (t *Socket) pumpQUIC() {
	for {
		select {
		case p := <-t.e.packets:
			select {
			case t.reads <- received{b: p.b, addr: p.addr}:
			case <-t.done:
				return
			}
		case <-t.done:
			return
		}
	}
}

// ReadFrom reads a datagram, from quic connections as well as the legacy socket.
func (t *Socket) ReadFrom(b []byte) (int, net.Addr, error) {
	t.rm.Lock()
	dl := t.rdl
	t.rm.Unlock()

	var expired <-chan time.Time
	if !dl.IsZero() {
		timer := time.NewTimer(time.Until(dl))
		defer timer.Stop()
		expired = timer.C
	}

	select {
	case p := <-t.reads:
		if p.err != nil {
			return 0, nil, p.err
		}
		return copy(b, p.b), p.addr, nil
	case <-expired:
		return 0, nil, os.ErrDeadlineExceeded
	case <-t.done:
		return 0, nil, net.ErrClosed
	}
}

// WriteTo writes a datagram. a quic address (the source of a datagram received over quic or the
// RemoteAddr of a quic stream) is written over its connection, every other address is written to the legacy socket.
func (t *Socket) WriteTo(b []byte, addr net.Addr) (int, error) {
	qa, ok := addr.(*Addr)
	if !ok {
		return t.legacy.WriteTo(b, addr)
	}

	if err := qa.c.SendDatagram(b); err == nil {
		return len(b), nil
	}

	// the connection is gone or the packet exceeds the datagram size, the peer is still reachable through the legacy socket.
	return t.legacy.WriteTo(b, qa.UDPAddr)
}

func (t *Socket) SetReadDeadline(dl time.Time) error {
	t.rm.Lock()
	defer t.rm.Unlock()
	t.rdl = dl
	return nil
}

func (t *Socket) SetDeadline(dl time.Time) error {
	if err := t.SetReadDeadline(dl); err != nil {
		return err
	}

	return t.legacy.SetWriteDeadline(dl)
}
