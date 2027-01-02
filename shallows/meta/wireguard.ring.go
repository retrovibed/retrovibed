package meta

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"reflect"
	"sync/atomic"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/fsx"
	"github.com/retrovibed/retrovibed/retroapi/netmonx"
	retronetx "github.com/retrovibed/retrovibed/retroapi/netx"
	"github.com/retrovibed/retrovibed/retroapi/ratex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/dnscache"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/env"
	"github.com/retrovibed/retrovibed/shallows/internal/envx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/netx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/torrentx"
	"github.com/retrovibed/retrovibed/shallows/internal/wireguardx"
	"golang.org/x/time/rate"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun/netstack"
)

const (
	// how many new addresses may be contacted, and inbound connections accepted, a second, unless the
	// configuration or environment says otherwise.
	ringOutboundRate = 28
	ringInboundRate  = 128
	ringBurst        = 16
)

// Network is the state of a ring while it can be used, it is never replaced in place.
type Network struct {
	Net      *netstack.Net      // nil on the host network.
	Config   *wireguardx.Config // nil on the host network.
	Settings Wireguard          // zero without a configuration.

	Ceiling rate.Limit // of the new addresses contacted a second.
	Inbound rate.Limit // of the inbound connections accepted a second.
	Burst   int
	Limit   *ratex.Dynamic         // the current pace, at most Ceiling.
	Paced   *retronetx.Paced       // paces the sockets opened directly on the network.
	Stats   *retronetx.Diagnostics // Paced and counted, also guards the dialer of the ring.

	device  *device.Device
	release context.CancelFunc // stops the goroutines maintaining the network.
}

func (t *Network) close() {
	if t == nil {
		return
	}

	t.release()
	if t.device != nil {
		t.device.Close()
	}
}

type RingOption func(*Ring)

// RingOptionDoH is the dns over https endpoint of tunnels whose configuration doesn't have one.
func RingOptionDoH(endpoint string) RingOption {
	return func(r *Ring) {
		r.doh = endpoint
	}
}

// Ring owns a network and the tunnel it may be using. consumers hold onto Dialer and Resolver,
// which follow the network as it changes.
type Ring struct {
	Dialer   netx.DialerProxy
	Resolver *dnscache.ProxyPtr

	changed *asyncx.Wakeup
	dir     string
	ring    WireguardRing
	q       sqlx.Queryer
	doh     string
	base    netx.DialerProxy // the unguarded dialer of the current network.
	current atomic.Pointer[Network]
	traffic *wireguardx.Diagnostics
}

// NewRing puts the ring on its configured tunnel and keeps it in step with the configuration.
// while a tunnel is configured but can't be set up nothing is dialed or resolved over the ring,
// and setting it up is retried. without a configuration the ring uses the host network.
//
// the ring is usable, or blocked, by the time this returns. it is returned even with an error,
// which means changes to the configuration go unnoticed.
func NewRing(ctx context.Context, dir string, ring WireguardRing, q sqlx.Queryer, options ...RingOption) (*Ring, error) {
	base := netx.NewDialerProxy(nil)
	resolver := dnscache.AutoProxyResolver()
	resolver.Store(dnscache.ErrResolver{})

	r := langx.Clone(Ring{
		Dialer:   netx.NewDialerProxy(base),
		Resolver: resolver,
		changed:  asyncx.NewWakeup(ctx),
		dir:      dir,
		ring:     ring,
		q:        q,
		base:     base,
		traffic:  wireguardx.NewDiagnostics(),
	}, options...)
	p := &r

	go p.traffic.Sample(ctx)

	errorsx.Log(p.update(ctx))

	a := asyncx.NewWakeup(ctx)
	if err := fsx.Watch(ctx, a, dir); err != nil {
		return p, err
	}

	var (
		attempts int
		retry    *time.Timer
		delays   = backoffx.New(backoffx.Exponential(time.Second), backoffx.Maximum(5*time.Minute))
	)

	asyncx.Background(ctx, a, func(uctx context.Context) error {
		if retry != nil {
			retry.Stop()
		}

		if err := p.update(uctx); err != nil {
			delay := delays.Backoff(attempts)
			attempts++
			log.Println(errorsx.Wrapf(err, "ring %d unavailable, retrying in %s", ring, delay))
			retry = time.AfterFunc(delay, a.Broadcast)
			return nil
		}

		attempts = 0
		return nil
	})

	return p, nil
}

// Current network of the ring, nil while a tunnel is configured but not up.
func (t *Ring) Current() *Network {
	return t.current.Load()
}

// Generation counts how many times the network has been replaced, see asyncx.Waiter.
func (t *Ring) Generation() uint64 {
	return t.changed.Generation()
}

// Wait blocks until the network is replaced after generation seen, the sockets opened on the
// previous one are stale. see asyncx.Waiter.
func (t *Ring) Wait(ctx context.Context, seen uint64) error {
	return t.changed.Wait(ctx, seen)
}

// Metered is whether the connection underneath the ring is metered.
func (t *Ring) Metered() bool {
	return netmonx.Metered()
}

// Traffic counts what crosses the tunnel of the ring.
func (t *Ring) Traffic() *wireguardx.Diagnostics {
	return t.traffic
}

// Snapshot of the tunnel, zero on the host network.
func (t *Ring) Snapshot() (wireguardx.Statistics, error) {
	if n := t.Current(); n != nil && n.device != nil {
		return wireguardx.Snapshot(n.device)
	}

	return wireguardx.Statistics{}, nil
}

// network paced and counted according to its configuration, the context ends when it is closed.
func (t *Ring) network(ctx context.Context, wg Wireguard) (*Network, context.Context) {
	ctx, release := context.WithCancel(ctx)

	// the outbound rate is the ceiling, within it the pace follows what the network tolerates. it starts at
	// half, backs off when the network pushes back and grows while it tolerates it.
	// the configuration takes precedence, then the environment, then the default.
	ceiling := rate.Limit(langx.FirstNonZero(float64(wg.RateLimitOutbound), envx.Float64(0, env.NetworkRateLimitOutbound), ringOutboundRate))
	inbound := rate.Limit(langx.FirstNonZero(float64(wg.RateLimitInbound), envx.Float64(0, env.NetworkRateLimitInbound), ringInboundRate))
	limit := ratex.NewDynamic(
		rate.NewLimiter(ceiling, ringBurst),
		ratex.Initial(ceiling/2),
		ratex.Min(rate.Every(time.Minute)),
		ratex.Unit(1),
	)
	paced := retronetx.NewPaced(limit)
	stats := retronetx.NewDiagnostics(paced, retronetx.DiagnosticsOptionRefused(paced.Refused))
	go stats.Sample(ctx)

	return &Network{
		Settings: wg,
		Ceiling:  ceiling,
		Inbound:  inbound,
		Burst:    ringBurst,
		Limit:    limit,
		Paced:    paced,
		Stats:    stats,
		release:  release,
	}, ctx
}

// replace the current network and wake anything watching for the change.
func (t *Ring) replace(n *Network) {
	// the dialer is guarded the same as the sockets opened directly on the network.
	if n != nil {
		t.Dialer.Store(n.Stats.Dialer(t.base))
	}

	t.current.Swap(n).close()
	t.changed.Broadcast()
}

// block the ring, a tunnel which is already up is kept until its replacement is.
func (t *Ring) block() {
	previous := t.Current()
	if previous != nil && previous.device != nil {
		return
	}

	t.base.Store(netx.ErrDialer{})
	t.Resolver.Store(dnscache.ErrResolver{})

	if previous != nil {
		t.replace(nil)
	}
}

func (t *Ring) update(ctx context.Context) error {
	var (
		wg Wireguard
	)

	err := WireguardCurrent(ctx, t.q, uint32(t.ring)).Scan(&wg)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		t.block()
		return errorsx.Wrap(err, "failed to read wireguard configuration")
	}

	// the host network is only used when no vpn is selected.
	if errors.Is(err, sql.ErrNoRows) {
		if previous := t.Current(); previous != nil && previous.device == nil && previous.Settings == wg {
			return nil
		}

		t.Resolver.Store(dnscache.New(dnscache.System(10 * time.Minute)))
		t.base.Store(wireguardx.DefaultDialer(nil, t.Resolver))
		n, _ := t.network(ctx, wg)
		t.replace(n)
		return nil
	}

	path := fsx.DirVirtual(t.dir).Path(uuidx.FromStringOrNil(wg.ID).String())
	if !fsx.Exists(path) {
		t.block()
		return errorsx.Errorf("wireguard configuration is missing: %s", path)
	}

	// a tunnel which is already up is only rebuilt when its configuration changes, the sockets on it are
	// lost when it is.
	if previous := t.Current(); previous != nil && previous.device != nil && previous.Settings == wg {
		if wcfg, err := wireguardx.Parse(path); err == nil && reflect.DeepEqual(wcfg, previous.Config) {
			return nil
		}
	}

	t.block()

	n, err := t.connect(ctx, path, wg)
	if err != nil {
		return errorsx.Wrap(err, "failed to setup wireguard")
	}

	t.replace(n)
	log.Println("ring updated", t.ring, spew.Sdump(wg))

	return nil
}

func (t *Ring) connect(ctx context.Context, path string, wg Wireguard) (_ *Network, err error) {
	wcfg, err := wireguardx.Parse(path)
	if err != nil {
		return nil, errorsx.Wrapf(err, "unable to parse wireguard configuration: %s", path)
	}

	log.Println("loaded wireguard configuration", path)

	n, tctx := t.network(ctx, wg)
	defer func() {
		if err != nil {
			n.close()
		}
	}()

	wgnet, wgdev, err := torrentx.WireguardSocket(
		tctx,
		wcfg,
		wireguardx.WithTunnelDiagnostics(t.traffic),
		wireguardx.WithOnDead(func(s wireguardx.Statistics) {
			// the vpn blocks on how quickly new addresses are contacted, record what we were doing leading up to the drop.
			windows := []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute}
			fmt.Fprintf(os.Stderr, "=== Network Flow at Tunnel Death ===\nEndpoint:   %s\nLast Sync:  %d seconds ago\nData Sent:  %d bytes\nData Recv:  %d bytes\n", s.Endpoint, time.Now().Unix()-s.LastHandshakeSec, s.TXBytes, s.RXBytes)
			// written in one piece so other output can't land in the middle of it.
			fmt.Fprintf(os.Stderr, "%s\n%s\n", t.traffic.Recent(windows...), n.Stats.Recent(windows...))
		}),
		wireguardx.WithExpiry(time.Duration(wg.AutohealExpiry)),
		// the configuration takes precedence, then the environment, then the default of autoheal.
		wireguardx.WithMax(langx.FirstNonZero(time.Duration(wg.AutohealMax), envx.Duration(0, env.WireguardAutohealMax))),
		wireguardx.WithHealthcheck(
			wireguardx.HealthCheckDNS(t.Resolver, "google.com"),
		),
	)
	if err != nil {
		return nil, errorsx.Wrap(err, "unable to setup wireguard tunnel")
	}

	t.Resolver.Store(
		dnscache.New(
			// hostnames are resolved inside the tunnel, the configuration takes precedence over the ring's default.
			wireguardx.TunnelResolver(wgnet, wcfg, stringsx.First(wg.DNSOverHTTPS, t.doh)),
			dnscache.CacheOptionRateLimit(wg.RateLimitDNS),
		),
	)
	t.base.Store(wireguardx.DefaultDialer(wgnet, t.Resolver))

	n.Net, n.Config, n.device = wgnet, wcfg, wgdev

	return n, nil
}
