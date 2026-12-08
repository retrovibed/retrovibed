package netx

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/atomicx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/ratex"
	"golang.org/x/time/rate"
)

const (
	// connections that die this soon after being established are treated as killed by the network,
	// the vpn resetting us, instead of an ordinary peer disconnect.
	pacedYoungConn = 30 * time.Second
	// how long a contacted address is remembered, an address is forgotten after between 1 and 2 of these.
	pacedFlowTTL = 5 * time.Minute
	// sizing of each generation of the flow filter.
	pacedFlowCapacity      = 1 << 16
	pacedFlowFalsePositive = 0.01
)

// Paced paces the establishment of outbound connections, and feeds the outcomes it can observe back
// into the limiter so the pace follows what the network tolerates.
//
// Establishing is a Dialer.DialContext, or for connectionless sockets the first WriteTo to an address.
// A dial waits on the limiter until its context ends, a first packet is refused at once when the limiter has no
// token. Afterwards the connections are observed (see pressured) and kills,
// resets right after connecting or replies drying up, lower the limit.
type Paced struct {
	limit       *ratex.Dynamic
	mu          sync.RWMutex // guards flows and the silence of every socket wrapped by Listener.
	flows       *flows
	established atomic.Uint64 // new flows, dials and first packets to an address, that passed the limiter.
	refused     atomic.Uint64 // new flows the limiter refused.
	packetsin   atomic.Uint64 // packets read from the paced packet sockets.
	packetsout  atomic.Uint64 // packets written to the paced packet sockets, the refused ones are not.

	ratemu   sync.Mutex // guards the previous sample of PacketRates.
	ratefrom time.Time
	ratein   uint64
	rateout  uint64

	dialed *atomic.Int64 // unix nanoseconds of the last dial that connected, or of creation before any has, the network is a blackhole when it goes stale.
}

// blackholed is whether a dial failing with err looks like the network silently dropping us, as opposed to a dead peer.
// A single dial timeout is the common case, but dials timing out while none have connected for a while
// is the signature of a dead tunnel, which never produces a reset.
//
// Dialers bound their dials with a context deadline, so a dial into a blackhole ends with the deadline of ctx.
// That is the network not answering, only a cancelled ctx is us ending it.
func (t *Paced) blackholed(ctx context.Context, err error) bool {
	if errors.Is(ctx.Err(), context.Canceled) {
		return false // we ended it.
	}

	if ne, ok := errors.AsType[net.Error](err); !ok || !ne.Timeout() {
		return false
	}

	return time.Since(time.Unix(0, t.dialed.Load())) > pacedYoungConn
}

// NewPaced paces with l.
func NewPaced(l *ratex.Dynamic) *Paced {
	return &Paced{
		limit:    l,
		flows:    newFlows(pacedFlowCapacity, pacedFlowFalsePositive, pacedFlowTTL),
		ratefrom: time.Now(),
		// the network is untested until a dial connects, a tunnel that is dead from the start, ie. rebuilt
		// while down, never connects one, so the dials timing out are measured from here.
		dialed: atomicx.Int64(time.Now().UnixNano()),
	}
}

// pending is the error admit returns when the limiter admits the flow, but only after a delay.
// The key is not remembered, the caller either waits, which establishes it, or cancels. Both settle the counts.
type pending struct {
	p   *Paced
	key []byte
	r   *rate.Reservation
}

func (pending) Error() string { return "paced: the limiter has no token yet" }

// wait sleeps out the delay of the reservation and establishes the flow, or is refused and gives
// the reservation back when ctx ends first.
func (t pending) wait(ctx context.Context) error {
	timer := time.NewTimer(t.r.Delay())
	defer timer.Stop()

	select {
	case <-timer.C:
		t.p.establish(t.key)
		return nil
	case <-ctx.Done():
		t.cancel()
		return ctx.Err()
	}
}

// cancel gives the reservation back, the flow is refused.
func (t pending) cancel() {
	t.r.Cancel()
	t.p.refused.Add(1)
}

// errPacedBurst is the refusal of a limiter that can never admit an event.
const errPacedBurst = errorsx.String("paced: the limiter burst is too small to admit a flow")

// admit is nil when key has a recent flow (its ttl is renewed) or the limiter admits a new one at once,
// fresh is whether it was new. A new flow with a delay is the error pending, any other error is a refusal.
// A refusal or pending leaves the key unknown so a retry is judged again.
// Taking the token and remembering the key is one step, so simultaneous first contacts to one new
// address pay the limiter once.
func (t *Paced) admit(ctx context.Context, key []byte) (fresh bool, err error) {
	t.mu.RLock()
	current := t.flows.current(key)
	t.mu.RUnlock()
	if current {
		return false, nil
	}

	// not current: rotate, renew or reserve, all of which write. Recheck, another caller may have settled it.
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.flows.known(key) {
		return false, nil
	}

	if err := ctx.Err(); err != nil {
		t.refused.Add(1)
		return false, err
	}

	now := time.Now()
	r := t.limit.ReserveN(now, 1)
	if !r.OK() {
		t.refused.Add(1)
		return false, errPacedBurst
	}

	// waiting beyond the deadline can only fail, so fail now and give the token back.
	if dl, ok := ctx.Deadline(); ok && now.Add(r.DelayFrom(now)).After(dl) {
		r.CancelAt(now)
		t.refused.Add(1)
		return false, context.DeadlineExceeded
	}

	if r.Delay() > 0 {
		return false, pending{p: t, key: key, r: r}
	}

	t.established.Add(1)
	t.flows.remember(key)
	return true, nil
}

// inbound records that key sent us a packet. the peer established the flow, so answering it is not a new
// outbound flow: it bypasses the limiter like any known address. it takes no token and does not count as
// established, those are ours to initiate.
func (t *Paced) inbound(key []byte) {
	t.mu.RLock()
	current := t.flows.current(key)
	t.mu.RUnlock()
	if current {
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.flows.known(key) { // known renews a key that is only in the previous generation.
		t.flows.remember(key)
	}
}

// establish records the flow of a pending admission that waited out its delay. Waiting out the
// limiter says nothing about the network, so it is not a success. The limit only grows from
// connections that survive (see pacedConn.observe) and replies that arrive.
func (t *Paced) establish(key []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.established.Add(1)
	t.flows.remember(key)
}

func (t *Paced) sent(s *silence) {
	t.mu.Lock()
	defer t.mu.Unlock()
	s.sent()
}

func (t *Paced) replied(s *silence) {
	t.mu.Lock()
	defer t.mu.Unlock()
	s.replied()
}

// Dialer paces and observes the connections dialed by d.
// A nil Paced does not pace.
func (t *Paced) Dialer(d Dialer) Dialer {
	if t == nil {
		return d
	}
	return &pacedDialer{Dialer: d, p: t}
}

// Listener paces and observes the packets written through l when it is also a net.PacketConn.
// Other listeners are returned as is, accepting is not establishing an outbound connection.
// A nil Paced does not pace.
func (t *Paced) Listener(l net.Listener) net.Listener {
	if t == nil {
		return l
	}
	if pc, ok := l.(net.PacketConn); ok {
		return &pacedPacketConn{PacketConn: pc, listener: l, p: t, replies: newSilence(t.limit)}
	}
	return l
}

// Established returns how many connections have been dialed through the paced dialers and how many first packets
// to an address, which is how the dht and utp establish a flow, have been written. Those that made it past the limiter.
func (t *Paced) Established() uint64 {
	return t.established.Load()
}

// PacketRates returns the packets per second read from and written to the paced packet sockets, ie. the dht,
// since the previous call (or since the creation for the first). Packets refused by the limiter are not written.
func (t *Paced) PacketRates() (in float64, out float64) {
	t.ratemu.Lock()
	defer t.ratemu.Unlock()

	now, pin, pout := time.Now(), t.packetsin.Load(), t.packetsout.Load()
	if elapsed := now.Sub(t.ratefrom).Seconds(); elapsed > 0 {
		in, out = float64(pin-t.ratein)/elapsed, float64(pout-t.rateout)/elapsed
	}
	t.ratefrom, t.ratein, t.rateout = now, pin, pout

	return in, out
}

// Refused returns how many dials and first packets to an address were refused by the limiter.
func (t *Paced) Refused() uint64 {
	return t.refused.Load()
}

type pacedDialer struct {
	Dialer
	p *Paced
}

func (d *pacedDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	// an address with a recent flow on this network is not a new connection establishment as far as pacing is concerned.
	// the token is taken while admitting and waited for after, so waiting does not hold up other flows.
	key := flowkey(network, address)
	if _, err := d.p.admit(ctx, key); err != nil {
		b, ok := errors.AsType[pending](err)
		if !ok {
			return nil, err
		}

		if err := b.wait(ctx); err != nil {
			return nil, err
		}
	}

	conn, err := d.Dialer.DialContext(ctx, network, address)
	if err != nil {
		if pressured(err, false) || d.p.blackholed(ctx, err) {
			d.p.limit.Pressure(err)
		}
		return nil, err
	}

	d.p.dialed.Store(time.Now().UnixNano())

	return &pacedConn{Conn: conn, p: d.p, started: time.Now()}, nil
}

// pacedConn observes a dialed connection. Errors that look like the network killing it lower the
// limit, a connection that survives its young period shows the pace is tolerated.
type pacedConn struct {
	net.Conn
	p       *Paced
	started time.Time
	closed  atomic.Bool
	healthy sync.Once
}

func (c *pacedConn) observe(err error) {
	if c.closed.Load() {
		return
	}

	young := time.Since(c.started) < pacedYoungConn
	if err == nil {
		if !young {
			c.healthy.Do(func() { c.p.limit.Pressure(nil) })
		}
		return
	}

	if pressured(err, young) {
		c.p.limit.Pressure(err)
	}
}

func (c *pacedConn) Read(b []byte) (n int, err error) {
	n, err = c.Conn.Read(b)
	c.observe(err)
	return n, err
}

func (c *pacedConn) Write(b []byte) (n int, err error) {
	n, err = c.Conn.Write(b)
	c.observe(err)
	return n, err
}

func (c *pacedConn) Close() error {
	c.closed.Store(true)
	return c.Conn.Close()
}

// pressured reports whether err is the network pushing back on us, as opposed to an ordinary
// peer going away. young is whether the connection was established recently, a reset right
// after connecting is the signature of a vpn killing it.
//
// ECONNREFUSED is not pressure, a peer that does not listen is the common case. A plain io.EOF is not
// either, it is a clean close by the peer.
func pressured(err error, young bool) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, context.Canceled), errors.Is(err, net.ErrClosed):
		return false // we ended it.
	case errors.Is(err, syscall.ECONNRESET), errors.Is(err, syscall.EPIPE), errors.Is(err, syscall.EPERM), errors.Is(err, syscall.ENETUNREACH):
		return true
	case errors.Is(err, io.ErrUnexpectedEOF), errors.Is(err, syscall.ETIMEDOUT):
		return young
	default:
		return false
	}
}
