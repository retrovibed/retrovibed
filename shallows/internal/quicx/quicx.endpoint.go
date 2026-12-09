package quicx

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"sync"
	"time"

	"github.com/quic-go/quic-go"
)

const (
	handshakeTimeout = 3 * time.Second
	idleTimeout      = 30 * time.Second
	keepAlive        = 10 * time.Second
)

var errClosed = errors.New("quicx: endpoint closed")

// endpoint owns a quic transport on a packet connection. it accepts quic connections and
// dials pooled connections, every net.Conn is a stream of a pooled connection, datagrams
// (packets sent to a quic address) are carried as quic datagrams.
type endpoint struct {
	tr     *quic.Transport
	ln     *quic.Listener
	server *tls.Config
	client *tls.Config
	cfg    *quic.Config

	ctx     context.Context
	cancel  context.CancelFunc
	streams chan net.Conn
	packets chan packet

	m     sync.Mutex
	conns map[string]*pooled
}

type pooled struct {
	ready chan struct{}
	c     *quic.Conn
	err   error
}

// packet is a datagram received over a quic connection.
type packet struct {
	b    []byte
	addr net.Addr
}

func newEndpoint(pc net.PacketConn, ids *connIDs, server *tls.Config, client *tls.Config) (*endpoint, error) {
	cfg := &quic.Config{
		HandshakeIdleTimeout: handshakeTimeout,
		MaxIdleTimeout:       idleTimeout,
		KeepAlivePeriod:      keepAlive,
		EnableDatagrams:      true,
	}

	tr := &quic.Transport{Conn: pc, ConnectionIDGenerator: ids}
	ln, err := tr.Listen(server, cfg)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	t := &endpoint{
		tr:      tr,
		ln:      ln,
		server:  server,
		client:  client,
		cfg:     cfg,
		ctx:     ctx,
		cancel:  cancel,
		streams: make(chan net.Conn),
		packets: make(chan packet, 128),
		conns:   make(map[string]*pooled),
	}

	go t.acceptConns()

	return t, nil
}

func (t *endpoint) acceptConns() {
	for {
		c, err := t.ln.Accept(t.ctx)
		if err != nil {
			return
		}

		t.serve(c)
	}
}

// serve the streams and datagrams the peer opens on a connection.
func (t *endpoint) serve(c *quic.Conn) {
	go t.acceptStreams(c)
	go t.receivePackets(c)
}

func (t *endpoint) acceptStreams(c *quic.Conn) {
	defer c.CloseWithError(0, "")

	for {
		s, err := c.AcceptStream(t.ctx)
		if err != nil {
			return
		}

		select {
		case t.streams <- newStream(c, s):
		case <-t.ctx.Done():
			return
		}
	}
}

func (t *endpoint) receivePackets(c *quic.Conn) {
	for {
		b, err := c.ReceiveDatagram(t.ctx)
		if err != nil {
			return
		}

		select {
		case t.packets <- packet{b: b, addr: newAddr(c)}:
		default:
			// the receiver is behind, drop like udp would.
		}
	}
}

func (t *endpoint) accept() (net.Conn, error) {
	select {
	case c := <-t.streams:
		return c, nil
	case <-t.ctx.Done():
		return nil, errClosed
	}
}

func (t *endpoint) close() error {
	t.cancel()
	return errors.Join(t.ln.Close(), t.tr.Close())
}

func (t *endpoint) conn(ctx context.Context, address string) (*quic.Conn, error) {
	t.m.Lock()
	p, ok := t.conns[address]
	if !ok {
		p = &pooled{ready: make(chan struct{})}
		t.conns[address] = p
		go func() {
			defer close(p.ready)

			var addr *net.UDPAddr
			if addr, p.err = net.ResolveUDPAddr("udp", address); p.err == nil {
				p.c, p.err = t.tr.Dial(t.ctx, addr, t.client, t.cfg)
			}

			if p.err != nil {
				t.m.Lock()
				delete(t.conns, address)
				t.m.Unlock()
				return
			}

			// the peer may open streams and send datagrams on a connection we dialed.
			t.serve(p.c)

			go func(c *quic.Conn) {
				<-c.Context().Done()
				t.evict(address, c)
			}(p.c)
		}()
	}
	t.m.Unlock()

	select {
	case <-p.ready:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	return p.c, p.err
}

func (t *endpoint) evict(address string, c *quic.Conn) {
	t.m.Lock()
	defer t.m.Unlock()
	if p, ok := t.conns[address]; ok && p.c == c {
		delete(t.conns, address)
	}
	c.CloseWithError(0, "")
}

// dial opens a new stream on a pooled connection, a stale pooled connection is replaced once.
func (t *endpoint) dial(ctx context.Context, address string) (net.Conn, error) {
	var lasterr error
	for attempt := 0; attempt < 2; attempt++ {
		c, err := t.conn(ctx, address)
		if err != nil {
			return nil, err
		}

		s, err := c.OpenStreamSync(ctx)
		if err != nil {
			t.evict(address, c)
			lasterr = err
			continue
		}

		return newStream(c, s), nil
	}

	return nil, lasterr
}
