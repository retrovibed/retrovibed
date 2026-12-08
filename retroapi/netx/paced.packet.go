package netx

import (
	"context"
	"errors"
	"net"
	"syscall"
	"time"

	"github.com/bits-and-blooms/bloom/v3"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/ratex"
)

// pacedPacketConn paces the first packet to an address, which is what establishes a flow on a
// connectionless socket, and watches the replies come back. It keeps the listener methods of the
// socket it wraps, like limitedPacketConnListener.
type pacedPacketConn struct {
	net.PacketConn
	listener net.Listener
	p        *Paced
	replies  *silence
}

func (c *pacedPacketConn) WriteTo(b []byte, addr net.Addr) (int, error) {
	fresh, err := c.p.admit(context.Background(), flowkey(addr.Network(), addr.String()))
	if b, ok := errors.AsType[pending](err); ok {
		b.cancel() // a packet does not wait, the caller sees a failed send it can retry.
		return 0, syscall.EAGAIN
	} else if err != nil {
		return 0, err
	}

	if fresh {
		c.p.sent(c.replies)
	}

	n, err := c.PacketConn.WriteTo(b, addr)
	if err == nil {
		c.p.packetsout.Add(1)
	}
	if pressured(err, false) {
		c.p.limit.Pressure(err)
	}
	return n, err
}

func (c *pacedPacketConn) ReadFrom(b []byte) (int, net.Addr, error) {
	n, addr, err := c.PacketConn.ReadFrom(b)
	if err == nil {
		c.p.packetsin.Add(1)
		c.p.inbound(flowkey(addr.Network(), addr.String()))
		c.p.replied(c.replies)
	}
	return n, addr, err
}

func (c *pacedPacketConn) Accept() (net.Conn, error) { return c.listener.Accept() }
func (c *pacedPacketConn) Addr() net.Addr            { return c.listener.Addr() }
func (c *pacedPacketConn) Close() error              { return c.listener.Close() }

func newFlows(n uint, fp float64, ttl time.Duration) *flows {
	return &flows{
		n:       n,
		fp:      fp,
		ttl:     ttl,
		now:     time.Now,
		rotated: time.Now(),
		cur:     bloom.NewWithEstimates(n, fp),
		prev:    bloom.NewWithEstimates(n, fp),
	}
}

// flows remembers the addresses we recently established a flow to. Udp and utp are connectionless so
// there is nothing to ask a connection, and sloppy is fine here: it is two bloom filter generations,
// rotating every ttl, so an address is forgotten after between 1 and 2 ttls. A false positive
// lets an unseen address skip the pacing, a seen address is never reported unseen within its ttl.
type flows struct {
	n       uint
	fp      float64
	ttl     time.Duration
	now     func() time.Time
	rotated time.Time
	cur     *bloom.BloomFilter
	prev    *bloom.BloomFilter
}

// current reports whether key is in the current generation with no rotation due, so there is nothing
// to rotate or renew and it only reads. Paced calls it with the read lock.
func (t *flows) current(key []byte) bool {
	return t.now().Sub(t.rotated) < t.ttl && t.cur.Test(key)
}

// known reports whether key was seen recently, a known key is kept alive for another ttl.
// Not safe for concurrent use, Paced guards it.
func (t *flows) known(key []byte) bool {
	if now := t.now(); now.Sub(t.rotated) >= 2*t.ttl { // idle long enough that everything expired.
		t.prev, t.cur = bloom.NewWithEstimates(t.n, t.fp), bloom.NewWithEstimates(t.n, t.fp)
		t.rotated = now
	} else if now.Sub(t.rotated) >= t.ttl {
		t.prev, t.cur = t.cur, bloom.NewWithEstimates(t.n, t.fp)
		t.rotated = now
	}

	if t.cur.Test(key) || t.prev.Test(key) {
		t.cur.Add(key) // keep it alive for another ttl.
		return true
	}

	return false
}

// remember records key as having a flow. Not safe for concurrent use, Paced guards it.
func (t *flows) remember(key []byte) {
	t.cur.Add(key)
}

// flowkey is the bloom filter key of an address on a network. The same address is a different
// flow over tcp, udp or utp, and each is established (and killed) independently.
func flowkey(network string, address string) []byte {
	return append(append([]byte(network), 0), address...)
}

func newSilence(limit *ratex.Dynamic) *silence {
	return &silence{
		limit:    limit,
		now:      time.Now,
		window:   30 * time.Second,
		minsends: 32,
		drop:     0.2,
		healthy:  0.5,
		started:  time.Now(),
	}
}

// silence watches first contacts against the packets received in windows. A reply ratio that falls
// sharply below the one we recently had, ie. we keep sending and nothing comes back, is what a
// network blocking the protocol looks like, and is pressure on the limiter. A steadily poor ratio is not,
// dead nodes are normal. A ratio near the baseline is healthy.
type silence struct {
	limit    *ratex.Dynamic
	now      func() time.Time
	window   time.Duration
	minsends int     // windows with fewer first contacts say nothing.
	drop     float64 // a reply ratio below this fraction of the baseline is pressure.
	healthy  float64 // a reply ratio at or above this fraction of the baseline is healthy.

	// not safe for concurrent use, Paced guards it.
	started  time.Time
	sends    int
	replies  int
	baseline float64
}

func (t *silence) sent() {
	t.roll()
	t.sends++
}

func (t *silence) replied() {
	t.roll()
	t.replies++
}

// roll closes the window when it has elapsed, and reports what it showed to the limiter.
func (t *silence) roll() {
	now := t.now()
	if now.Sub(t.started) < t.window {
		return
	}

	sends, replies := t.sends, t.replies
	t.started, t.sends, t.replies = now, 0, 0
	if sends < t.minsends {
		return
	}

	ratio := float64(replies) / float64(sends)
	switch {
	case t.baseline == 0:
		t.baseline = ratio // the first window establishes the baseline.
		if ratio > 0 {
			t.limit.Pressure(nil)
		}
	case ratio < t.baseline*t.drop:
		t.limit.Pressure(errRepliesStopped) // the baseline is kept, it is what we expect to recover to.
	case ratio >= t.baseline*t.healthy:
		t.baseline = 0.7*t.baseline + 0.3*ratio
		t.limit.Pressure(nil)
	}
}

// errRepliesStopped is the pressure reported when the replies dried up.
const errRepliesStopped = errorsx.String("replies stopped arriving")
