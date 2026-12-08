package netx

import (
	"context"
	"net"
	"sync/atomic"
	"time"
)

// Diagnostics counts the stream connections of the client, dialed and accepted, and the bytes they carry, and changes
// nothing about them. It is a Guard: it wraps the guard it is given, ie. Paced, passing everything through to it, so it
// sees the dials the inner guard refuses or delays. Packets are not counted, the tunnel they cross counts them.
// Counts are per second rates over a window (see Recent).
type Diagnostics struct {
	inner   Guard
	samples *Sampler
	refused func() uint64

	accepted            *atomic.Uint64 // stream connections accepted.
	dialed              *atomic.Uint64 // dial attempts, including the ones the inner guard refuses or delays.
	connected           *atomic.Uint64 // dials that connected.
	streamout, streamin *atomic.Uint64 // bytes written and read on stream connections, accepted and dialed.
}

// DiagnosticsOption configures Diagnostics.
type DiagnosticsOption func(*Diagnostics)

// DiagnosticsOptionRefused reports what the guard being wrapped refused, which Diagnostics can't see since
// it only sees what the guard lets through. ie. Paced.Refused.
func DiagnosticsOptionRefused(read func() uint64) DiagnosticsOption {
	return func(t *Diagnostics) {
		t.refused = read
	}
}

// NewDiagnostics counts the sockets guarded by inner, which may be nil to only count.
func NewDiagnostics(inner Guard, options ...DiagnosticsOption) *Diagnostics {
	t := &Diagnostics{
		inner:   inner,
		samples: NewSampler("Socket Diagnostics"),
	}

	for _, opt := range options {
		opt(t)
	}

	t.accepted = t.samples.Counter("Accepted:")
	t.dialed, t.connected = t.samples.Counter("Dial Attempts:"), t.samples.Counter("Dial Connected:")
	if t.refused != nil {
		t.samples.Source("Refused:", t.refused)
	}
	t.streamout, t.streamin = t.samples.Bytes("Stream Out:"), t.samples.Bytes("Stream In:")

	return t
}

// Sample records the counters every second until ctx is done, the history Recent reports from.
func (t *Diagnostics) Sample(ctx context.Context) {
	t.samples.Sample(ctx)
}

// Recent describes the totals and the average and peak per second rates over each of the windows, bounded by what Sample kept.
func (t *Diagnostics) Recent(windows ...time.Duration) string {
	return t.samples.Recent(windows...)
}

// Listener passes l through the inner guard and counts the connections it accepts.
// Packet sockets are passed through, they have no connections to count.
func (t *Diagnostics) Listener(l net.Listener) net.Listener {
	if t.inner != nil {
		l = t.inner.Listener(l)
	}

	if _, ok := l.(net.PacketConn); ok {
		return l
	}

	return &statsListener{Listener: l, g: t}
}

// Dialer passes d through the inner guard and counts the connections dialed.
func (t *Diagnostics) Dialer(d Dialer) Dialer {
	if t.inner != nil {
		d = t.inner.Dialer(d)
	}
	return &statsDialer{Dialer: d, g: t}
}

type statsListener struct {
	net.Listener
	g *Diagnostics
}

func (l *statsListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}

	l.g.accepted.Add(1)
	return &statsConn{Conn: c, g: l.g}, nil
}

type statsDialer struct {
	Dialer
	g *Diagnostics
}

func (d *statsDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	d.g.dialed.Add(1)
	c, err := d.Dialer.DialContext(ctx, network, address)
	if err != nil {
		return nil, err
	}

	d.g.connected.Add(1)
	return &statsConn{Conn: c, g: d.g}, nil
}

type statsConn struct {
	net.Conn
	g *Diagnostics
}

func (c *statsConn) Read(b []byte) (n int, err error) {
	n, err = c.Conn.Read(b)
	c.g.streamin.Add(uint64(n))
	return n, err
}

func (c *statsConn) Write(b []byte) (n int, err error) {
	n, err = c.Conn.Write(b)
	c.g.streamout.Add(uint64(n))
	return n, err
}
