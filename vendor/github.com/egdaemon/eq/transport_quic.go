package eq

import (
	"context"
	"io"
	"net"
	"net/netip"
	"sync"
	"time"

	"golang.org/x/net/quic"
)

// quicCloseTimeout bounds how long closing a stream waits for the peer to acknowledge its data.
const quicCloseTimeout = time.Second

// quicstream adapts a QUIC stream to a session.
type quicstream struct {
	*quic.Stream
	cancel context.CancelFunc
}

func newquicstream(s *quic.Stream) *quicstream {
	ctx, cancel := context.WithCancel(context.Background())
	// writes are cancelled when the stream is closed, so close never waits on an unresponsive peer.
	s.SetWriteContext(ctx)
	return &quicstream{Stream: s, cancel: cancel}
}

func (t *quicstream) Close() error {
	timer := time.AfterFunc(quicCloseTimeout, t.cancel)
	defer timer.Stop()
	defer t.cancel()
	return t.Stream.Close()
}

// QUICListener accepts the bidirectional streams of QUIC connections, every stream is a session.
type QUICListener struct {
	ep      *quic.Endpoint
	streams chan *quic.Stream
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

// ListenQUIC on the UDP address. config must include a TLS configuration with a certificate.
func ListenQUIC(address string, config *quic.Config) (*QUICListener, error) {
	ep, err := quic.Listen("udp", address, config)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	l := &QUICListener{ep: ep, streams: make(chan *quic.Stream), ctx: ctx, cancel: cancel}
	l.wg.Go(l.conns)
	return l, nil
}

func (t *QUICListener) conns() {
	for {
		conn, err := t.ep.Accept(t.ctx)
		if err != nil {
			return
		}

		t.wg.Go(func() {
			defer conn.Abort(nil)
			for {
				s, err := conn.AcceptStream(t.ctx)
				if err != nil {
					return
				}

				select {
				case t.streams <- s:
				case <-t.ctx.Done():
					s.Reset(0)
					return
				}
			}
		})
	}
}

// Accept the next stream.
func (t *QUICListener) Accept(ctx context.Context) (io.ReadWriteCloser, error) {
	select {
	case s := <-t.streams:
		return newquicstream(s), nil
	case <-ctx.Done():
		return nil, context.Cause(ctx)
	case <-t.ctx.Done():
		return nil, net.ErrClosed
	}
}

// Addr the listener is bound to.
func (t *QUICListener) Addr() netip.AddrPort {
	return t.ep.LocalAddr()
}

// Close the listener and every connection it accepted.
func (t *QUICListener) Close() error {
	t.cancel()
	ctx, cancel := context.WithTimeout(context.Background(), quicCloseTimeout)
	defer cancel()
	err := t.ep.Close(ctx)
	t.wg.Wait()
	return err
}

// QUICDialer opens streams over a single QUIC connection to the address, the connection is
// established on first use and re-established if it fails.
type QUICDialer struct {
	address string
	config  *quic.Config

	mu   sync.Mutex
	ep   *quic.Endpoint
	conn *quic.Conn
}

// DialQUIC connects to the broker at the UDP address. config must include a TLS configuration
// that trusts the broker's certificate.
func DialQUIC(address string, config *quic.Config) *QUICDialer {
	return &QUICDialer{address: address, config: config}
}

// NewQUIC client of the broker at the UDP address, see DialQUIC.
func NewQUIC(address string, config *quic.Config) *Client {
	return NewClient(DialQUIC(address, config))
}

// Dial a new stream.
func (t *QUICDialer) Dial(ctx context.Context) (io.ReadWriteCloser, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.ep == nil {
		ep, err := quic.Listen("udp", ":0", nil)
		if err != nil {
			return nil, err
		}
		t.ep = ep
	}

	for attempt := 0; ; attempt++ {
		if t.conn == nil {
			conn, err := t.ep.Dial(ctx, "udp", t.address, t.config)
			if err != nil {
				return nil, err
			}
			t.conn = conn

			// forget the connection once it ends so the next dial establishes a new one.
			go func() {
				_ = conn.Wait(context.Background())
				t.mu.Lock()
				defer t.mu.Unlock()
				if t.conn == conn {
					t.conn = nil
				}
			}()
		}

		s, err := t.conn.NewStream(ctx)
		if err == nil {
			return newquicstream(s), nil
		}

		// the connection may have failed, retry once on a new one.
		t.conn.Abort(nil)
		t.conn = nil
		if attempt > 0 || ctx.Err() != nil {
			return nil, err
		}
	}
}

// Close the connection and every stream opened by the dialer.
func (t *QUICDialer) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.ep == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), quicCloseTimeout)
	defer cancel()
	err := t.ep.Close(ctx)
	t.ep, t.conn = nil, nil
	return err
}
