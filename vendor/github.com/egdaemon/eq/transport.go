package eq

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
)

// Listener accepts streams, each stream is an independent session with the broker.
type Listener interface {
	Accept(ctx context.Context) (io.ReadWriteCloser, error)
	Close() error
}

// Dialer opens streams to a broker, each stream is an independent session.
type Dialer interface {
	Dial(ctx context.Context) (io.ReadWriteCloser, error)
}

// DialerFunc adapts a function to a Dialer.
type DialerFunc func(ctx context.Context) (io.ReadWriteCloser, error)

func (t DialerFunc) Dial(ctx context.Context) (io.ReadWriteCloser, error) {
	return t(ctx)
}

type netlistener struct {
	net.Listener
}

func (t netlistener) Accept(ctx context.Context) (io.ReadWriteCloser, error) {
	return t.Listener.Accept()
}

// NetListener adapts a net.Listener, every connection is a session.
func NetListener(l net.Listener) Listener {
	return netlistener{Listener: l}
}

// NetDialer connects to the address, every connection is a session.
func NetDialer(network, address string) Dialer {
	return DialerFunc(func(ctx context.Context) (io.ReadWriteCloser, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, address)
	})
}

// ListenUnix on the unix socket at path.
func ListenUnix(path string) (Listener, error) {
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}

	return NetListener(l), nil
}

// DialUnix connects to the unix socket at path.
func DialUnix(path string) Dialer {
	return NetDialer("unix", path)
}

// NewUnix client of the broker listening on the unix socket at path.
func NewUnix(path string) *Client {
	return NewClient(DialUnix(path))
}

// pipeconn is one end of a duplex stream built from two io.Pipes.
type pipeconn struct {
	*io.PipeReader
	*io.PipeWriter
}

// Close both directions, the peer's reads see io.EOF and its writes io.ErrClosedPipe.
func (t pipeconn) Close() error {
	return errors.Join(t.PipeReader.Close(), t.PipeWriter.Close())
}

// Pipe creates a synchronous, in memory, duplex stream from two io.Pipes. writes to one end block
// until the other end reads them.
func Pipe() (io.ReadWriteCloser, io.ReadWriteCloser) {
	ar, bw := io.Pipe()
	br, aw := io.Pipe()
	return pipeconn{PipeReader: ar, PipeWriter: aw}, pipeconn{PipeReader: br, PipeWriter: bw}
}

// NewMemory client of the broker connected in process through io.Pipes, see Pipe.
func NewMemory(b *Broker) *Client {
	return NewClient(DialerFunc(b.pipe))
}

// pipe serves one end of an in memory pipe and returns the other.
func (b *Broker) pipe(ctx context.Context) (io.ReadWriteCloser, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if b.closed {
		return nil, ErrTopicClosed
	}

	client, server := Pipe()
	b.sessions.Go(func() {
		_ = b.ServeConn(b.ctx, server)
	})

	return client, nil
}

// Serve sessions accepted by the listener until the context is done or the listener fails.
// the listener is closed when Serve returns.
func (b *Broker) Serve(ctx context.Context, l Listener) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var once sync.Once
	closel := func() { once.Do(func() { l.Close() }) }
	defer closel()
	stop := context.AfterFunc(ctx, closel)
	defer stop()
	stopb := context.AfterFunc(b.ctx, cancel)
	defer stopb()

	var wg sync.WaitGroup
	defer wg.Wait()

	for {
		conn, err := l.Accept(ctx)
		if ctx.Err() != nil {
			if conn != nil {
				conn.Close()
			}
			return nil
		}
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			return err
		}

		wg.Go(func() {
			_ = b.ServeConn(ctx, conn)
		})
	}
}
