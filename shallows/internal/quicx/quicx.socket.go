package quicx

import (
	"context"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/james-lawrence/torrent/sockets"
)

const (
	// the legacy dial is started this long after quic when quic has not completed, so peers without
	// quic are not delayed by the whole quic handshake timeout.
	headstart = 300 * time.Millisecond
	// how long an ip which failed to negotiate quic is dialed with the legacy socket only.
	noquicFor = 5 * time.Minute
)

// Wrap fronts the packet connection with quic. every packet which is not quic is handed to the
// legacy socket, built by legacy from the packet connection it should read and write. the result
// is a regular packet socket: the legacy socket works as it would on the bare connection,
// additionally quic connections are accepted and dialed transparently. dials prefer quic and fall back to
// the legacy socket when the peer does not complete a quic handshake.
// the socket takes ownership of pc.
func Wrap(pc net.PacketConn, cfg Config, legacy func(net.PacketConn) (sockets.PacketSocket, error)) (sockets.PacketSocket, error) {
	server, client, err := cfg.tls()
	if err != nil {
		return nil, err
	}

	ids, err := newConnIDs()
	if err != nil {
		return nil, err
	}

	qpc, lpc := Demux(pc, ids)
	e, err := newEndpoint(qpc, ids, server, client)
	if err != nil {
		lpc.Close()
		return nil, err
	}

	l, err := legacy(lpc)
	if err != nil {
		e.close()
		lpc.Close()
		return nil, err
	}

	t := &Socket{
		legacy:  l,
		e:       e,
		accepts: make(chan accepted),
		reads:   make(chan received, 128),
		done:    make(chan struct{}),
		noquic:  make(map[netip.Addr]time.Time),
	}

	go t.pump(e.accept)
	go t.pump(l.Accept)
	go t.pumpLegacy()
	go t.pumpQUIC()

	return t, nil
}

type accepted struct {
	c   net.Conn
	err error
}

// Socket is a packet socket which speaks quic in addition to the legacy socket it fronts.
type Socket struct {
	legacy sockets.PacketSocket
	e      *endpoint

	accepts chan accepted
	reads   chan received
	done    chan struct{}

	rm   sync.Mutex
	rdl  time.Time
	once sync.Once

	m      sync.Mutex
	noquic map[netip.Addr]time.Time
}

func (t *Socket) pump(next func() (net.Conn, error)) {
	for {
		c, err := next()
		select {
		case t.accepts <- accepted{c: c, err: err}:
		case <-t.done:
			if c != nil {
				c.Close()
			}
			return
		}

		if err != nil {
			return
		}
	}
}

// LocalAddr of the packet connection.
func (t *Socket) LocalAddr() net.Addr { return t.legacy.LocalAddr() }

// Addr is the address the socket is listening on.
func (t *Socket) Addr() net.Addr { return t.legacy.Addr() }

func (t *Socket) SetWriteDeadline(dl time.Time) error { return t.legacy.SetWriteDeadline(dl) }

// Accept the next legacy connection or quic stream.
func (t *Socket) Accept() (net.Conn, error) {
	select {
	case a := <-t.accepts:
		return a.c, a.err
	case <-t.done:
		return nil, net.ErrClosed
	}
}

func (t *Socket) Close() (err error) {
	t.once.Do(func() {
		close(t.done)
		// the legacy socket first, closing the endpoint closes the shared socket underneath it.
		err = t.legacy.Close()
		t.e.close()
	})
	return err
}

func (t *Socket) skipQUIC(address string) (netip.Addr, bool) {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return netip.Addr{}, true
	}

	t.m.Lock()
	defer t.m.Unlock()
	until, bad := t.noquic[ap.Addr()]
	if bad && time.Now().After(until) {
		delete(t.noquic, ap.Addr())
		bad = false
	}
	return ap.Addr(), bad
}

// DialContext prefers quic, the legacy dial is started if quic has not connected within a short head start
// or fails. the first connection wins.
func (t *Socket) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	ip, skip := t.skipQUIC(address)
	if skip {
		return t.legacy.DialContext(ctx, network, address)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type result struct {
		c    net.Conn
		err  error
		quic bool
	}

	results := make(chan result, 2)
	go func() {
		qctx, done := context.WithTimeout(ctx, handshakeTimeout)
		defer done()
		c, err := t.e.dial(qctx, address)
		results <- result{c: c, err: err, quic: true}
	}()

	var (
		started bool
		pending = 1
		lasterr error
	)

	startLegacy := func() {
		if started {
			return
		}
		started = true
		pending++
		go func() {
			c, err := t.legacy.DialContext(ctx, network, address)
			results <- result{c: c, err: err}
		}()
	}

	head := time.NewTimer(headstart)
	defer head.Stop()

	for pending > 0 {
		select {
		case <-head.C:
			startLegacy()
		case r := <-results:
			pending--
			if r.err == nil {
				// close the loser once it completes.
				go func(n int) {
					for ; n > 0; n-- {
						if l := <-results; l.c != nil {
							l.c.Close()
						}
					}
				}(pending)
				return r.c, nil
			}

			lasterr = r.err
			if r.quic {
				if ctx.Err() == nil {
					t.m.Lock()
					t.noquic[ip] = time.Now().Add(noquicFor)
					t.m.Unlock()
				}
				startLegacy()
			}
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	return nil, lasterr
}
