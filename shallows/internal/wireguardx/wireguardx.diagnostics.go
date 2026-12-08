package wireguardx

import (
	"context"
	"net/netip"
	"sync/atomic"
	"time"

	"golang.zx2c4.com/wireguard/tun"

	retronetx "github.com/retrovibed/retrovibed/retroapi/netx"
)

// tunflowkey identifies a remote endpoint, the way a vpn sees a flow.
type tunflowkey struct {
	proto uint8
	addr  netip.Addr
	port  uint16
}

// bytes is the key of the remote endpoint to remember.
func (t tunflowkey) bytes() []byte {
	var b [19]byte
	b[0] = t.proto
	a := t.addr.As16()
	copy(b[1:17], a[:])
	b[17], b[18] = byte(t.port>>8), byte(t.port)
	return b[:]
}

// Diagnostics wraps the tunnel device and counts what the vpn sees: every packet that crosses the tunnel,
// and the remote addresses contacted for the first time, whatever socket or protocol made them.
// Unlike the pacer it sees all of it: utp, tcp, dns and the dht. Counting only, it never refuses a packet.
type Diagnostics struct {
	tun.Device

	samples *retronetx.Sampler
	seen    *retronetx.Seen

	newout, newin         *atomic.Uint64 // remote addresses first seen being sent to, and received from.
	packetsout, packetsin *atomic.Uint64
	bytesout, bytesin     *atomic.Uint64
}

// NewDiagnostics is a counter with no device yet, Wrap gives it one.
func NewDiagnostics() *Diagnostics {
	samples := retronetx.NewSampler("Tunnel Diagnostics")

	t := &Diagnostics{
		samples: samples,
		// a remote address counts as already contacted for 5 minutes, each generation of the filter holds 1<<16 addresses with a 1% false positive rate.
		seen: retronetx.NewSeen(1<<16, 0.01, 5*time.Minute),
	}

	t.newout, t.newin = samples.Counter("New Out:"), samples.Counter("New In:")
	t.packetsout, t.packetsin = samples.Counter("Pkts Out:"), samples.Counter("Pkts In:")
	t.bytesout, t.bytesin = samples.Bytes("Bytes Out:"), samples.Bytes("Bytes In:")

	return t
}

// Wrap counts the packets of d, use the result in place of d. A nil Diagnostics returns d.
func (t *Diagnostics) Wrap(d tun.Device) tun.Device {
	if t == nil {
		return d
	}
	t.Device = d
	return t
}

// Read is the packets leaving the machine through the tunnel.
func (t *Diagnostics) Read(bufs [][]byte, sizes []int, offset int) (n int, err error) {
	if n, err = t.Device.Read(bufs, sizes, offset); err != nil {
		return n, err
	}

	for i := range n {
		t.packetsout.Add(1)
		t.bytesout.Add(uint64(sizes[i]))
		if k, ok := tunflowkeyOf(bufs[i][offset:offset+sizes[i]], true); ok && t.seen.Fresh(k.bytes()) {
			t.newout.Add(1)
		}
	}

	return n, err
}

// Write is the packets arriving from the tunnel.
func (t *Diagnostics) Write(bufs [][]byte, offset int) (int, error) {
	for _, b := range bufs {
		if len(b) < offset {
			continue
		}
		t.packetsin.Add(1)
		t.bytesin.Add(uint64(len(b) - offset))
		if k, ok := tunflowkeyOf(b[offset:], false); ok && t.seen.Fresh(k.bytes()) {
			t.newin.Add(1)
		}
	}

	return t.Device.Write(bufs, offset)
}

// tunflowkeyOf reads the remote endpoint from an ip packet, the destination of an outbound packet
// and the source of an inbound one.
func tunflowkeyOf(p []byte, outbound bool) (_ tunflowkey, ok bool) {
	if len(p) < 1 {
		return tunflowkey{}, false
	}

	var (
		proto  uint8
		src    netip.Addr
		dst    netip.Addr
		header int
	)

	switch p[0] >> 4 {
	case 4:
		if len(p) < 20 {
			return tunflowkey{}, false
		}
		// only the first fragment of a datagram has the transport header, the rest are payload and
		// belong to a flow that was counted with the first.
		if (uint16(p[6]&0x1f)<<8 | uint16(p[7])) != 0 {
			return tunflowkey{}, false
		}
		header, proto = int(p[0]&0x0f)*4, p[9]
		src, dst = netip.AddrFrom4([4]byte(p[12:16])), netip.AddrFrom4([4]byte(p[16:20]))
	case 6:
		if len(p) < 40 {
			return tunflowkey{}, false
		}
		header, proto = 40, p[6]
		src, dst = netip.AddrFrom16([16]byte(p[8:24])), netip.AddrFrom16([16]byte(p[24:40]))
	default:
		return tunflowkey{}, false
	}

	k := tunflowkey{proto: proto, addr: src}
	if outbound {
		k.addr = dst
	}

	if (proto == 6 || proto == 17) && len(p) >= header+4 {
		sport, dport := uint16(p[header])<<8|uint16(p[header+1]), uint16(p[header+2])<<8|uint16(p[header+3])
		k.port = sport
		if outbound {
			k.port = dport
		}
	}

	return k, true
}

// Sample records the counters every second until ctx is done, the history Recent reports from.
func (t *Diagnostics) Sample(ctx context.Context) {
	t.samples.Sample(ctx)
}

// Recent describes the totals and the average and peak per second rates over each of the windows, bounded by what Sample kept.
func (t *Diagnostics) Recent(windows ...time.Duration) string {
	return t.samples.Recent(windows...)
}
