package quicx

import (
	"encoding/binary"
	"net"
	"os"
	"sync"
	"time"
)

const (
	versionQUICv1 = 0x00000001
	versionQUICv2 = 0x6b3343cf
)

// quicInitial reports whether the packet is a quic long header with a known version. the legacy protocols
// carried on the socket never have both of the top two bits set in their first byte.
func quicInitial(b []byte) bool {
	if len(b) < 5 || b[0]&0xC0 != 0xC0 {
		return false
	}

	v := binary.BigEndian.Uint32(b[1:5])
	return v == versionQUICv1 || v == versionQUICv2
}

// Demux splits a packet connection into a quic side and a legacy side. a packet is quic
// when it is a long header with a known version, or a short header addressed to a connection id issued by
// ids. everything else is legacy. no state is kept and no packet is delivered to both sides.
// outbound packets go straight to the socket, closing either side closes the packet connection.
func Demux(pc net.PacketConn, ids *connIDs) (quic net.PacketConn, legacy net.PacketConn) {
	d := &demux{pc: pc, ids: ids, done: make(chan struct{})}
	d.quic = &side{d: d, in: make(chan inbound, 512)}
	d.legacy = &side{d: d, in: make(chan inbound, 512)}
	go d.run()
	return buffered{side: d.quic}, d.legacy
}

// buffered is the quic side, it forwards buffer sizing to the packet connection so the quic
// implementation can enlarge the socket buffers. the legacy side deliberately does not expose
// them (or the raw socket) so nothing reads the packet connection around the demux.
type buffered struct {
	*side
}

func (t buffered) SetReadBuffer(n int) error {
	if c, ok := t.d.pc.(interface{ SetReadBuffer(int) error }); ok {
		return c.SetReadBuffer(n)
	}

	return nil
}

func (t buffered) SetWriteBuffer(n int) error {
	if c, ok := t.d.pc.(interface{ SetWriteBuffer(int) error }); ok {
		return c.SetWriteBuffer(n)
	}

	return nil
}

type inbound struct {
	b    []byte
	addr net.Addr
}

type demux struct {
	pc     net.PacketConn
	ids    *connIDs
	quic   *side
	legacy *side
	done   chan struct{}
	once   sync.Once
}

func (t *demux) run() {
	buf := make([]byte, 65536)
	for {
		n, addr, err := t.pc.ReadFrom(buf)
		if err != nil {
			t.close()
			return
		}

		if n == 0 {
			continue
		}

		dst := t.legacy
		if quicInitial(buf[:n]) || t.ids.ours(buf[:n]) {
			dst = t.quic
		}

		dst.deliver(inbound{b: append([]byte(nil), buf[:n]...), addr: addr})
	}
}

func (t *demux) close() error {
	var err error
	t.once.Do(func() {
		close(t.done)
		err = t.pc.Close()
	})
	return err
}

type side struct {
	d  *demux
	in chan inbound

	m  sync.Mutex
	dl time.Time
}

func (t *side) deliver(p inbound) {
	select {
	case t.in <- p:
	default:
		// receiver is behind, drop like the kernel would.
	}
}

func (t *side) ReadFrom(b []byte) (int, net.Addr, error) {
	t.m.Lock()
	dl := t.dl
	t.m.Unlock()

	var expired <-chan time.Time
	if !dl.IsZero() {
		timer := time.NewTimer(time.Until(dl))
		defer timer.Stop()
		expired = timer.C
	}

	select {
	case p := <-t.in:
		return copy(b, p.b), p.addr, nil
	case <-expired:
		return 0, nil, os.ErrDeadlineExceeded
	case <-t.d.done:
		return 0, nil, net.ErrClosed
	}
}

func (t *side) WriteTo(b []byte, addr net.Addr) (int, error) {
	return t.d.pc.WriteTo(b, addr)
}

func (t *side) Close() error                        { return t.d.close() }
func (t *side) LocalAddr() net.Addr                 { return t.d.pc.LocalAddr() }
func (t *side) SetWriteDeadline(dl time.Time) error { return t.d.pc.SetWriteDeadline(dl) }
func (t *side) SetDeadline(dl time.Time) error      { return t.SetReadDeadline(dl) }

func (t *side) SetReadDeadline(dl time.Time) error {
	t.m.Lock()
	defer t.m.Unlock()
	t.dl = dl
	return nil
}
