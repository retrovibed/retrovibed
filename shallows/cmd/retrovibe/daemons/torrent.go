package daemons

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"net/netip"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/bep0051"
	"github.com/james-lawrence/torrent/connections"
	"github.com/james-lawrence/torrent/dht"
	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/dht/krpc"
	"github.com/james-lawrence/torrent/storage"
	"github.com/retrovibed/retrovibed/retroapi/asynccompute"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/retroapi/debugx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/fsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/netmonx"
	retronetx "github.com/retrovibed/retrovibed/retroapi/netx"
	"github.com/retrovibed/retrovibed/retroapi/ratex"
	"github.com/retrovibed/retrovibed/retroapi/searchplugin"
	"github.com/retrovibed/retrovibed/retroapi/userx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/ddisc/ddisctorrent"
	"github.com/retrovibed/retrovibed/shallows/dnscache"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/cachex"
	"github.com/retrovibed/retrovibed/shallows/internal/contextx"
	"github.com/retrovibed/retrovibed/shallows/internal/cryptox"
	"github.com/retrovibed/retrovibed/shallows/internal/dhtx"
	"github.com/retrovibed/retrovibed/shallows/internal/env"
	"github.com/retrovibed/retrovibed/shallows/internal/envx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/netx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/internal/torrentx"
	"github.com/retrovibed/retrovibed/shallows/internal/wireguardx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"golang.org/x/crypto/ssh"
	"golang.org/x/time/rate"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun/netstack"
	"google.golang.org/protobuf/proto"
)

func AutoTorrentSettings(defaults *TorrentSettings, options ...func(*TorrentSettings)) *TorrentSettings {
	// highly conservative settings for vpn providers like protonvpn.
	return new(langx.Clone(TorrentSettings{
		Seed:            defaults.Seed,
		Pex:             defaults.Pex,
		Log:             defaults.Log,
		Debug:           defaults.Debug,
		MaximumRequests: defaults.MaximumRequests,
		Ip4:             defaults.Ip4,
		Ip6:             defaults.Ip6,
		Resumable:       defaults.Resumable,
		Firewalled:      defaults.Firewalled,
		Port:            defaults.Port,
		AutoLocateMedia: defaults.AutoLocateMedia,
		Trackers:        defaults.Trackers,
		Peers:           &Peers{Min: 16, Max: 64},
		Upload:          &Limit{Rate: 128 * bytesx.MiB, Burst: 128 * bytesx.MiB},
		Download:        &Limit{Rate: 128 * bytesx.MiB, Burst: 128 * bytesx.MiB},
		Outbound:        &Limit{Rate: 28, Burst: 16},
		Inbound:         &Limit{Rate: math.MaxUint32, Burst: math.MaxUint32},
	}, options...))
}

func newTorrenting(
	db *sql.DB,
	id ssh.Signer,
	root, media, tvfs fsx.Virtual,
	mc library.QueryCleaner,
	tstore storage.ClientImpl,
	socks5 net.Listener,
	pub *asyncx.Wakeup,
	locate *asyncx.Wakeup,
	resume *asyncx.Wakeup,
	plugins searchplugin.T,
	peertube ddisc.DiscoverStrategy,
	dialer netx.DialerProxy,
	dnscacheResolver *dnscache.ProxyPtr,
	tpool *asynccompute.Pool[torrentx.TrackerRequest],
) _torrenting {
	return _torrenting{
		pub:              pub,
		locate:           locate,
		resume:           resume,
		cond:             sync.NewCond(&sync.Mutex{}),
		cfgpath:          userx.DefaultConfigDir(userx.DefaultRelRoot(), "torrent.cfg"),
		dhtcfgpath:       userx.DefaultConfigDir(userx.DefaultRelRoot(), "dht.cfg"),
		discoverycfgpath: userx.DefaultConfigDir(userx.DefaultRelRoot(), "discovery.cfg"),
		ddiscidpath:      userx.DefaultConfigDir(userx.DefaultRelRoot(), "ddisc.id"),
		peercachepath:    userx.DefaultCacheDirectory(userx.DefaultRelRoot(), "torrent.peers"),
		samplecachepath:  userx.DefaultCacheDirectory(userx.DefaultRelRoot(), "torrent.bep51.samples"),
		machineid:        cmdopts.MachineID(),
		wgconfigdir:      wireguardx.ConfigDirectory(),
		db:               db,
		id:               id,
		rootstore:        root,
		mediastore:       media,
		tvfs:             tvfs,
		tstore:           tstore,
		socks5:           socks5,
		mc:               mc,
		plugins:          plugins,
		peertube:         peertube,
		_tclient:         &atomic.Pointer[torrent.Client]{},
		_trackers:        &cachex.Ptr[[]string]{},
		_trackerpool:     tpool,
		_dnscache:        dnscacheResolver,
		_wgdev:           &atomic.Pointer[device.Device]{},
		_dhts:            &atomic.Pointer[dht.Server]{},
		_discovery:       &atomic.Pointer[ddisc.Snapshot]{},
		_dialer:          dialer,
	}
}

type _torrenting struct {
	pub              *asyncx.Wakeup
	locate           *asyncx.Wakeup
	resume           *asyncx.Wakeup
	cfgpath          string
	dhtcfgpath       string
	discoverycfgpath string
	ddiscidpath      string
	peercachepath    string
	samplecachepath  string
	machineid        string
	wgconfigdir      string
	db               *sql.DB
	id               ssh.Signer
	rootstore        fsx.Virtual
	mediastore       fsx.Virtual
	tvfs             fsx.Virtual
	mc               library.QueryCleaner
	tstore           storage.ClientImpl
	socks5           net.Listener
	plugins          searchplugin.T
	peertube         ddisc.DiscoverStrategy
	_tclient         *atomic.Pointer[torrent.Client]
	_trackers        *cachex.Ptr[[]string]
	_dnscache        *dnscache.ProxyPtr
	_wgdev           *atomic.Pointer[device.Device]
	_dhts            *atomic.Pointer[dht.Server]
	_discovery       *atomic.Pointer[ddisc.Snapshot]
	_dialer          netx.DialerProxy
	_trackerpool     *asynccompute.Pool[torrentx.TrackerRequest]
	cond             *sync.Cond
	_reloadStopped   chan struct{}
}

// PublicTrackers returns the trackers to add to public torrents from the active torrent settings.
// empty until the settings are loaded.
func (t _torrenting) PublicTrackers() []string {
	return t._trackers.Load()
}

func (t _torrenting) loadcfg(path string, v proto.Message) error {
	encoded, err := fsx.AutoCached(path, func() ([]byte, error) {
		return jsonx.Marshal(v)
	})
	if err != nil {
		return err
	}

	var (
		d = proto.Clone(v)
	)

	if err = jsonx.Unmarshal(encoded, d); err != nil {
		return err
	}

	proto.Merge(v, d)

	return nil
}

// resetPrevious tears down whatever the previous Init generation left
// running before a new one is built.
func (t *_torrenting) resetPrevious() {
	if c := t._tclient.Load(); c != nil {
		errorsx.Log(errorsx.Wrap(c.Close(), "failed to close previous client"))
	}

	if dev := t._wgdev.Load(); dev != nil {
		dev.Close()
		<-dev.Wait()
	}

	if d := t._dhts.Load(); d != nil {
		errorsx.Log(errorsx.Wrap(d.Close(), "failed to close previous dht"))
	}
}

func (t *_torrenting) WireguardSnapshot() (wireguardx.Statistics, error) {
	if dev := t._wgdev.Load(); dev != nil {
		return wireguardx.Snapshot(dev)
	}
	return wireguardx.Statistics{}, nil
}

func (t *_torrenting) DHTSnapshot() (dht.ServerStats, error) {
	if d := t._dhts.Load(); d != nil {
		return d.Stats(), nil
	}
	return dht.ServerStats{}, nil
}

func (t *_torrenting) DiscoverySnapshot() (ddisc.Snapshot, error) {
	if d := t._discovery.Load(); d != nil {
		return *d, nil
	}
	return ddisc.Snapshot{}, nil
}

func (t *_torrenting) Reload(ctx context.Context, cfg *TorrentSettings, dhtcfg *DHTSettings, disc *DiscoverySettings) error {
	t._reloadStopped = make(chan struct{})

	// wake the blocked cond.Wait() below when ctx is cancelled, so the
	// loop's existing ctx.Done() check (after Wait returns) can fire.
	go func() {
		<-ctx.Done()
		t.cond.Broadcast()
	}()

	// cond.Broadcast is lossy: it only wakes goroutines already blocked in Wait.
	// Events arriving while the loop is inside Init (or re-reading config) would be
	// dropped, so latch them into a buffered channel the loop consumes.
	reload := make(chan struct{}, 1)
	go func() {
		for {
			t.cond.L.Lock()
			t.cond.Wait()
			t.cond.L.Unlock()

			if ctx.Err() != nil {
				return
			}

			select {
			case reload <- struct{}{}:
			default:
			}
		}
	}()

	go func() {
		defer close(t._reloadStopped)
		// release the client, its sockets, the dht and wireguard on shutdown, otherwise an
		// in-process restart (console logout/login) fails to rebind the torrent port.
		defer t.resetPrevious()
		limiter := rate.NewLimiter(rate.Every(5*time.Second), 1)
		for {
			var (
				mcfg  = proto.CloneOf(cfg)
				mdht  = proto.CloneOf(dhtcfg)
				mdisc = proto.CloneOf(disc)
			)

			log.Println("torrent settings initiated", spew.Sdump(mcfg))
			if err := t.loadcfg(t.cfgpath, mcfg); err != nil {
				errorsx.Log(errorsx.Wrap(err, "failed to read torrent config"))
				if err := limiter.Wait(ctx); err != nil {
					return
				}
				continue
			}
			log.Println("torrent settings completed", spew.Sdump(mcfg))

			log.Println("dht settings initiated", spew.Sdump(mdht))
			if err := t.loadcfg(t.dhtcfgpath, mdht); err != nil {
				errorsx.Log(errorsx.Wrap(err, "failed to read dht config"))
				if err := limiter.Wait(ctx); err != nil {
					return
				}
				continue
			}
			log.Println("dht settings completed", spew.Sdump(mdht))

			log.Println("discovery settings initiated", spew.Sdump(mdisc))
			if err := t.loadcfg(t.discoverycfgpath, mdisc); err != nil {
				errorsx.Log(errorsx.Wrap(err, "failed to read discovery config"))
				if err := limiter.Wait(ctx); err != nil {
					return
				}
				continue
			}
			log.Println("discovery settings completed", spew.Sdump(mdisc))

			if metered := netmonx.Metered(); metered {
				log.Println("applying metered settings to configuration")
				mcfg.Inbound.Rate = 0         // block inbound connections.
				mcfg.Upload.Rate = bytesx.KiB // dramatically slow down distribution to peers
				mcfg.Seed = false             // dont seed
				mcfg.Resumable = false        // dont attempt to resume downloads
				mcfg.AutoLocateMedia = false  // dont attempt to index the swarm
				mdisc.Enabled = false         // dont attempt to discover content from the swarm
			}

			_ctx, _done := context.WithCancelCause(ctx)
			log.Println("torrent settings", spew.Sdump(mcfg))
			log.Println("dht settings", spew.Sdump(mdht))
			log.Println("discovery settings", spew.Sdump(mdisc))
			asyncfailure := func(cause error) {
				defer t.cond.Broadcast()
				errorsx.Log(errorsx.Wrap(cause, "async failure"))
				_done(contextx.IgnoreCancelled(cause))
			}

			if err := t.Init(_ctx, asyncfailure, mcfg, mdht, mdisc); err != nil {
				_done(err)
				errorsx.Log(errorsx.Wrap(err, "reloading torrent failed"))
				if err := limiter.Wait(ctx); err != nil {
					return
				}
				continue
			}

			log.Println("torrent client initialized, waiting for reload signal")
			select {
			case <-reload:
				log.Println("reload signal received")
				_done(nil)
			case <-ctx.Done():
				_done(nil)
				errorsx.Log(context.Cause(ctx))
				return
			}

			log.Println("reloading torrent client")
		}
	}()

	return nil
}

// Stopped reports when the reload loop goroutine has exited (e.g. after
// the context passed to Reload is cancelled). Callers that need
// deterministic shutdown — tests in particular — should wait on it.
func (t *_torrenting) Stopped() <-chan struct{} {
	return t._reloadStopped
}

func (t *_torrenting) Broadcast() {
	t.cond.Broadcast()
}

func (t *_torrenting) Watch(ctx context.Context, paths ...string) error {
	if err := t.loadcfg(t.cfgpath, &TorrentSettings{}); err != nil {
		return err
	}

	if err := t.loadcfg(t.dhtcfgpath, &DHTSettings{}); err != nil {
		return err
	}

	if err := t.loadcfg(t.discoverycfgpath, &DiscoverySettings{}); err != nil {
		return err
	}

	if err := fsx.Touch(0600, paths...); err != nil {
		return err
	}

	watch := make([]string, 0, len(paths)+4)
	watch = append(watch, paths...)
	watch = append(watch, t.cfgpath, t.dhtcfgpath, t.discoverycfgpath, t.wgconfigdir)

	if err := fsx.Watch(ctx, t.cond, watch...); err != nil {
		return err
	}

	return nil
}

func (t *_torrenting) Init(dctx context.Context, asyncfailure context.CancelCauseFunc, cfg *TorrentSettings, dhtcfg *DHTSettings, disc *DiscoverySettings) (err error) {
	const (
		dhtk        = 16 // 20 is standard for mainline dht
		dhtminpeers = dhtk / 4
	)

	var (
		tnetwork     torrent.Gateway
		wgnet        *netstack.Net
		firewall     torrent.ClientConfigOption
		wgcfg        meta.Wireguard
		dhts         *dht.Server
		peerid                  = int160.New(ssh.FingerprintSHA256(t.id.PublicKey()))
		torrentpeers            = t.peercachepath
		bootstrap    dht.Option = dht.OptionNoop
		info                    = torrent.ClientConfigInfoLogger(torrent.LogDiscard())
		debug                   = torrent.ClientConfigDebugLogger(torrent.LogDiscard())
		dhtinfo                 = dht.OptionLogger(torrent.LogDiscard())
		dhtdebug                = dht.OptionDebugLogger(torrent.LogDiscard())
	)

	ddisckey, err := fsx.AutoCached(t.ddiscidpath, func() (_ []byte, _ error) {
		return md5x.Digest(t.machineid).Sum(nil), nil
	})
	if err != nil {
		return errorsx.Wrap(err, "unable to generate ddisc key")
	}

	partitions := ddisc.Partitions(uint16(disc.Partitions), cryptox.NewChaCha8(disc.Seed))
	localpartition := partitions.Max(ddisckey)
	t._discovery.Store(&ddisc.Snapshot{
		Enabled:        disc.Enabled,
		Ratio:          disc.Ratio,
		Partitions:     disc.Partitions,
		Workloads:      disc.Workloads,
		LocalPartition: localpartition.String(),
	})

	log.Println("dht peer id", peerid.String())
	log.Println("ddisc partitions digest", disc.Partitions, disc.Seed, "->", ddisc.PartitionsDigest(partitions).String())
	log.Println("ddisc partition", localpartition)

	t.resetPrevious()

	log.Println("------------------------------------------------------- initiated torrent initialization -------------------------------------------------------")
	defer log.Println("------------------------------------------------------- completed torrent initialization -------------------------------------------------------")

	if cfg.Log {
		info = torrent.ClientConfigInfoLogger(log.New(os.Stderr, "[torrent] ", log.Flags()))
	}

	if cfg.Debug {
		debug = torrent.ClientConfigDebugLogger(log.New(os.Stderr, "[torrent - debug] ", log.Flags()))
	}

	if dhtcfg.Log {
		dhtinfo = dht.OptionLogger(log.New(os.Stderr, "[dht] ", log.Flags()))
	}

	if dhtcfg.Debug {
		dhtdebug = dht.OptionDebugLogger(log.New(os.Stderr, "[dht - debug] ", log.Flags()))
	}

	if fsx.IsRegularFile(torrentpeers) {
		log.Println("file cache bootstrap enabled", torrentpeers)
		bootstrap = dht.OptionBootstrapPeerFile(torrentpeers)
	}

	if dhtcfg.AutoBootstrap {
		log.Println("public bootstrap enabled")
		bootstrap = langx.Compose(bootstrap, dht.OptionBootstrapGlobal)
	}

	if err = meta.WireguardCurrent(dctx, t.db, uint32(meta.WireguardRingDistribution)).Scan(&wgcfg); errorsx.Ignore(err, sql.ErrNoRows) != nil {
		return errorsx.Wrap(err, "failed to read wireguard config")
	}

	// the outbound rate is the ceiling, within it the pace of dials and dht contacts follows what the network tolerates.
	ceiling := rate.Limit(langx.FirstNonZero(wgcfg.RateLimitOutbound, cfg.Outbound.Rate, 8))
	limit := ratex.NewDynamic(
		rate.NewLimiter(
			ceiling,
			int(langx.FirstNonZero(cfg.Outbound.Burst, 16)),
		),
		// start at half the ceiling, the pace backs off when the network pushes back and grows while it tolerates it.
		ratex.Initial(ceiling/2),
		ratex.Min(rate.Every(time.Minute)),
		ratex.Unit(1),
	)
	paced := retronetx.NewPaced(limit)
	// traversals pace their queries with a limiter of their own, the paced socket spends a token on each first contact.
	traversal := ratex.NewDynamic(
		rate.NewLimiter(
			ceiling,
			int(langx.FirstNonZero(cfg.Outbound.Burst, 16)),
		),
		ratex.Initial(ceiling/2),
		ratex.Min(rate.Every(time.Minute)),
		ratex.Unit(1),
	)
	// the pacer declines the first packet to a new address with EAGAIN, nothing is wrong with the node so it
	// does not use up one of the attempts of a send.
	retrypaced := dht.OptionRetryOn(func(err error) bool { return errors.Is(err, syscall.EAGAIN) })

	tmux := dht.DefaultMuxer().
		Method(bep0051.Query, bep0051.NewEndpoint(NewSampler(t.db, time.Duration(bep0051.TTLMax)*time.Second, t.samplecachepath))).
		Method(ddisctorrent.MethodMeta, ddisctorrent.NewMeta(localpartition)).
		Method(ddisctorrent.MethodSearch, ddisctorrent.NewSearch(t.db)).
		Method(ddisctorrent.MethodSync, ddisctorrent.NewSync(t.db)).
		Method(ddisctorrent.MethodDisc, ddisctorrent.NewDiscovered(t.db, partitions)).
		Method(ddisctorrent.MethodMedia, ddisctorrent.NewMediaRecorder(t.db))

	// the guard of the sockets and dialers, and the options of the tunnel. when debugging they count what the sockets
	// do and what crosses the tunnel, the pacer only sees what it paces.
	var (
		guard     retronetx.Guard = paced
		wgdiag    *wireguardx.Diagnostics
		netreport = func(...time.Duration) string { return "" }
	)

	if dhtcfg.Debug {
		stats := retronetx.NewDiagnostics(paced, retronetx.DiagnosticsOptionRefused(paced.Refused))
		wgdiag = wireguardx.NewDiagnostics()
		guard = stats

		// netreport is the tunnel and the sockets over each window as one block, written in one piece
		// so other output can't land in the middle of it.
		netreport = func(windows ...time.Duration) string {
			return fmt.Sprintf("%s\n%s\n", wgdiag.Recent(windows...), stats.Recent(windows...))
		}

		netflow := func(context.Context) error {
			fmt.Fprintf(os.Stderr, "=== Network Flow Diagnostics (%s) ===\n%s", time.Now().Format(time.TimeOnly), netreport(time.Minute, 10*time.Minute))
			return nil
		}

		go wgdiag.Sample(dctx)
		go stats.Sample(dctx)
		go timex.NowAndEvery(dctx, time.Minute, netflow)
		go debugx.OnSignal(dctx, netflow, syscall.SIGUSR1)
	}

	if path := fsx.DirVirtual(t.wgconfigdir).Path(uuidx.FromStringOrNil(wgcfg.ID).String()); fsx.Exists(path) {
		wcfg, err := wireguardx.Parse(path)
		if err != nil {
			return errorsx.Wrapf(err, "unable to parse wireguard configuration: %s", path)
		}

		log.Println("loaded wireguard configuration", path)

		var wgdev *device.Device
		if wgnet, wgdev, err = torrentx.WireguardSocket(
			dctx,
			wcfg,
			wireguardx.WithTunnelDiagnostics(wgdiag),
			wireguardx.WithOnDead(func(s wireguardx.Statistics) {
				// the vpn blocks on how quickly new addresses are contacted, record what we were doing leading up to the drop.
				// the death is always logged, the traffic leading up to it only when debugging.
				fmt.Fprintf(os.Stderr, "=== Network Flow at Tunnel Death ===\nEndpoint:   %s\nLast Sync:  %d seconds ago\nData Sent:  %d bytes\nData Recv:  %d bytes\n", s.Endpoint, time.Now().Unix()-s.LastHandshakeSec, s.TXBytes, s.RXBytes)
				fmt.Fprint(os.Stderr, netreport(time.Minute, 5*time.Minute, 15*time.Minute))
			}),
			wireguardx.WithExpiry(time.Duration(wgcfg.AutohealExpiry)),
			// the configuration takes precedence, then the environment, then the default of autoheal.
			wireguardx.WithMax(langx.FirstNonZero(time.Duration(wgcfg.AutohealMax), envx.Duration(0, env.WireguardAutohealMax))),
			wireguardx.WithHealthcheck(
				wireguardx.HealthCheckDNS(t._dnscache, "google.com"),
			),
		); err != nil {
			return errorsx.Wrap(err, "unable to setup wireguard tunnel")
		}
		t._wgdev.Store(wgdev)

		log.Println("------------------------------------", cfg.Port, wgcfg.Port, "------------------------------------")
		t._dnscache.Store(
			dnscache.New(
				// hostnames are resolved inside the tunnel, the configuration takes precedence over the environment.
				wireguardx.TunnelResolver(wgnet, wcfg, stringsx.First(wgcfg.DNSOverHTTPS, envx.String("", env.TorrentDoHEndpoint))),
				dnscache.CacheOptionRateLimit(wgcfg.RateLimitDNS),
			),
		)

		dhts, err = dht.NewServer(
			dhtk,
			dht.OptionNodeID(peerid),
			dht.OptionMuxer(tmux),
			dht.OptionHostResolver(t._dnscache),
			torrentx.AutomaticIP(wcfg, wgnet, wgcfg.Port),
			dhtinfo,
			dhtdebug,
			bootstrap,
			dht.OptionPassive(!wgcfg.Dht || dhtcfg.Passive),
			dht.OptionTraversalLimiter(traversal),
			retrypaced,
		)
		if err != nil {
			return errorsx.Wrap(err, "unable to setup dht server")
		}
		t._dhts.Store(dhts)

		tnetwork, err = torrentx.SetupTorrentBinder(
			wgnet,
			uint16(cfg.Port),
			guard,
		)
		if err != nil {
			return errorsx.Wrap(err, "unable to setup torrent binder")
		}

	} else {
		t._dnscache.Store(dnscache.New(dnscache.System(10 * time.Minute)))

		log.Println("no wireguard configuration found at", path, wgnet == nil)

		dhts, err = dht.NewServer(
			dhtk,
			dht.OptionNodeID(peerid),
			dht.OptionMuxer(tmux),
			dht.OptionHostResolver(t._dnscache),
			dht.OptionOnQuery(func(source netip.AddrPort, query *krpc.Msg) (propagate bool) {
				const samplerate = 0.01
				ctx, done := context.WithTimeout(context.Background(), time.Second)
				defer done()
				errorsx.Log(errorsx.Wrap(tracking.SamplePeer(ctx, t.db, samplerate, query.A.ID.Int160(), source), "unable to sample peer"))
				return true
			}),
			dht.OptionUPnP,
			dhtinfo,
			dhtdebug,
			bootstrap,
			dht.OptionPassive(dhtcfg.Passive),
			dht.OptionTraversalLimiter(traversal),
			retrypaced,
		)
		if err != nil {
			return errorsx.Wrap(err, "unable to setup dht server")
		}
		t._dhts.Store(dhts)

		log.Println("------------------------------------", cfg.Port, wgcfg.Port, "------------------------------------")
		if tnetwork, err = torrentx.Autosocket(uint16(cfg.Port), guard); err != nil {
			return errorsx.Wrap(err, "unable to setup torrent socket")
		}
	}

	pacing := func(context.Context) error {
		in, out := paced.PacketRates()
		log.Printf("paced: limit %.1f/s established %d refused %d packets in %.1f/s out %.1f/s\n", float64(limit.Limit()), paced.Established(), paced.Refused(), in, out)
		return nil
	}
	go timex.NowAndEvery(dctx, time.Minute, pacing)
	go debugx.OnSignal(dctx, pacing, syscall.SIGUSR1)
	go debugx.OnSignal(dctx, dhtx.Statistics(dhts), syscall.SIGUSR1)

	go dhtx.RecordBootstrapNodes(dctx, time.Minute, dhtminpeers, dhts, torrentpeers)
	go dhts.TableMaintainer(dctx)

	// the dht is bound to the sockets separately from the client, the client reads it from its config.
	if _, err = tnetwork.Bind(dhts); err != nil {
		errorsx.Log(errorsx.Wrap(netx.IgnoreConnectionClosed(tnetwork.Close()), "unable to release torrent sockets"))
		return errorsx.Wrap(err, "unable to bind dht to torrent sockets")
	}

	firewall = torrent.ClientConfigFirewall(connections.NewFirewall(
		connections.BanInvalidPort{},
	))
	if cfg.Firewalled {
		log.Println("disabling public networks for torrent")
		firewall = torrent.ClientConfigFirewall(connections.NewFirewall(
			connections.Private{},
			connections.BanInvalidPort{},
		))
	}

	log.Printf("USING STORAGE %T - %s\n", t.tstore, t.tvfs.Path())

	// the shared dialer is how the tracker announces, webseeds, importer and plugins reach the network, those open
	// their own sockets on the tunnel so they are paced here, the binder only paces the peer sockets it was given.
	t._trackers.Store(cachex.NewStatic(cfg.Trackers))
	t._dialer.Store(guard.Dialer(wireguardx.DefaultDialer(wgnet, t._dnscache)))

	torconfig := torrent.NewDefaultClientConfig(
		torrent.NewMetadataCache(t.tvfs.Path()),
		t.tstore,
		torrent.ClientConfigCacheDirectory(t.tvfs.Path()),
		torrent.ClientConfigPEX(cfg.Pex),
		torrent.ClientConfigSeed(cfg.Seed),
		torrent.ClientConfigDialer(t._dialer),
		// prefer obfuscated peer connections (mse), hides the infohash and payload from anything watching the tunnel.
		torrent.ClientConfigEnableEncryption,
		torrent.ClientConfigDialTimeouts(time.Second, 4*time.Second),
		torrent.ClientConfigHandshakeTimeout(30*time.Second),
		torrent.ClientConfigDialPoolSize(128*runtime.NumCPU()),
		torrent.ClientConfigAcceptLimit(rate.NewLimiter(rate.Limit(langx.FirstNonZero(wgcfg.RateLimitInbound, cfg.Inbound.Rate, math.MaxUint32)), int(cfg.Inbound.Burst))),
		torrent.ClientConfigMaxOutstandingRequests(int(cfg.MaximumRequests)),
		torrent.ClientConfigPeerLimits(cfg.Peers.Min, cfg.Peers.Max),
		torrent.ClientConfigUploadLimit(rate.NewLimiter(rate.Limit(cfg.Upload.Rate), int(cfg.Upload.Burst))),
		torrent.ClientConfigDownloadLimit(rate.NewLimiter(rate.Limit(cfg.Download.Rate), int(cfg.Download.Burst))),
		torrent.ClientConfigHTTPUserAgent(env.TorrentHTTPAgentString()),
		torrent.ClientConfigExtension(ddisctorrent.ExtensionName),
		torrent.ClientConfigConnectionClosed(func(ih int160.T, stats torrent.ConnStats, remaining int) {
			if stats.BytesWrittenData.Uint64() == 0 {
				return
			}

			var md tracking.Metadata
			ictx, done := context.WithTimeout(context.Background(), 3*time.Second)
			defer done()
			if err := tracking.MetadataUploadedByID(ictx, t.db, ih.Bytes(), stats.BytesWrittenData.Uint64()).Scan(&md); errorsx.Ignore(err, sql.ErrNoRows) != nil {
				log.Println(errorsx.Wrapf(err, "%s: unable to record uploaded metrics", ih.String()))
				return
			}
		}),
		info,
		debug,
		firewall,
		torrent.ClientConfigDHT(dhts),
	)

	tclient, err := tnetwork.BindMaybe(torrent.NewClient(torconfig))
	if err != nil {
		// the client only closes the sockets it managed to bind, release the rest.
		errorsx.Log(errorsx.Wrap(netx.IgnoreConnectionClosed(tnetwork.Close()), "unable to release torrent sockets"))
		return errorsx.Wrap(err, "unable to setup torrent client")
	}

	// until the client is stored resetPrevious cannot see it, release it (and its sockets) if init fails.
	defer func() {
		if err != nil {
			errorsx.Log(errorsx.Wrap(tclient.Close(), "unable to release torrent client"))
		}
	}()

	c := httpx.BindRetryTransport(&http.Client{
		Transport: &http.Transport{
			DialContext: t._dialer.DialContext,
		},
	}, http.StatusTooManyRequests, http.StatusBadGateway)

	importer := tracking.NewURIImport(t.db, c, t.rootstore)

	go timex.NowAndEveryVoid(dctx, 24*time.Hour, func(ctx context.Context) {
		errorsx.Log(errorsx.Wrap(t._trackerpool.Run(ctx, torrentx.TrackerRequest{Client: c, Static: cfg.Trackers, Cached: t._trackers}), "unable to refresh trackers"))
	})

	// TODO: AutoLocateMedia should be located within distributed indexing.
	if cfg.AutoLocateMedia {
		const freq = 15 * time.Minute
		policy := ddisc.DefaultPolicy()
		go asyncx.Periodic(dctx, t.locate, backoffx.New(
			backoffx.Constant(freq),
			backoffx.JitterRandom(time.Second),
		), "locate media - periodic")
		asyncx.Background(dctx, t.locate, func(ctx context.Context) error {
			return errorsx.Wrap(LocateMedia(dctx, t.db, ddisc.NewDownloader(ddisc.DownloadHTTP(c, t.mediastore), ddisc.DownloadTorrent(importer)), disc, dhts, partitions, t.plugins, t.peertube, policy, t.mc), "failed to locate media")
		})
	} else {
		log.Println("auto locate media is disabled, to enable add --auto-locate-media flag.")
	}

	if t.plugins != nil || t.peertube != nil {
		errorsx.Log(SearchQueueBackground(dctx, t.db, t.plugins, t.peertube, t.mc))
	}

	if disc.Enabled && disc.Ratio > 0 {
		go dhtx.WaitForMinimumNodes(dctx, 32, dhts, func() {
			go func() {
				// finds infohashes from the dht
				if err := AutoDiscovery(dctx, t.db, dhts, t.tstore); err != nil {
					asyncfailure(errorsx.Wrap(err, "autodiscovery from peers failed"))
					return
				}
			}()

			go func() {
				// extracts media metadata we've been able to download the metadata for.
				if err := DiscoverMedia(dctx, t.db, dhts, tclient); err != nil {
					asyncfailure(errorsx.Wrap(err, "index discovered media failed"))
					return
				}
			}()

			go func() {
				if err := ddisctorrent.Announce(dctx, tclient, dhts, localpartition); err != nil {
					asyncfailure(errorsx.Wrap(err, "failed to announce partition(s)"))
					return
				}
			}()

			go func() {
				log.Println("auto retrieval of unknown infohashes initiated")
				defer log.Println("auto retrieval of unknown infohashes completed")

				var (
					block ddisc.Filter = ddisc.FilterNone
				)

				if disc.Ratio < 100 {
					n := partitions.Max(peerid.Bytes())
					block = ddisc.FilterRatio(cryptox.NewChaCha8(n[:]), uint8(disc.Ratio)).Filter
				}

				if err := DiscoverDHTMetadata(dctx, uint64(disc.Workloads), t.db, tclient, block); err != nil {
					asyncfailure(errorsx.Wrap(err, "infohash sampling failed"))
					return
				}
			}()
		})
		log.Println("autodiscovery is enabled. this is an experimental feature.")
	} else if disc.Ratio == 0 {
		log.Println("autodiscovery is disabled, to enable set --discovery-ratio=1, this is an experimental feature.")
	} else {
		log.Println("autodiscovery is disabled, due to no dht servers. this is an experimental feature.")
	}

	go asyncx.Periodic(dctx, t.pub, backoffx.New(
		backoffx.Constant(15*time.Minute),
		backoffx.JitterRandom(time.Second),
	), "ddisc publish - periodic")

	asyncx.Background(dctx, t.pub, func(ctx context.Context) error {
		return errorsx.Wrap(PublishDiscoveredMedia(ctx, t.db), "failed to publish discovered media")
	})

	go func() {
		if err := DiscoverFromRSSFeeds(dctx, t.db, c, t.rootstore, t.resume); errorsx.Ignore(err, context.Canceled) != nil {
			asyncfailure(errorsx.Wrap(err, "autodiscovery of RSS feeds failed"))
			return
		}
	}()

	go timex.NowAndEveryVoid(dctx, envx.Duration(24*time.Hour, env.TorrentVerifyFrequency), func(ctx context.Context) {
		VerifyTorrents(dctx, t.db, t.rootstore, t.mc, tclient, t.tstore, t.pub, cfg.Trackers...)
	})

	if cfg.Resumable {
		go AnnounceSeeded(dctx, t.db, dhts, t.rootstore, tclient, t.tstore, t.PublicTrackers)
		go ResumeDownloads(dctx, t.db, t.rootstore, t.mc, tclient, t.tstore, t.pub, t.resume, cfg.Trackers...)
	} else {
		log.Println("announce/resume disabled")
	}

	go torrentx.ClearIdleTorrents(dctx, time.Hour, tclient)

	if t.socks5 == nil || wgnet == nil {
		log.Printf("socks5 service is disabled - enabled(%t) vpn(%t)\n", t.socks5 != nil, wgnet != nil)
	} else {
		if err = t.socks5.Close(); err != nil {
			log.Printf("socks5 socket closed, reopening - %T - %v\n", err, err)
		}

		if t.socks5, err = net.Listen(t.socks5.Addr().Network(), t.socks5.Addr().String()); err != nil {
			return errorsx.Wrap(err, "unable to serve socks5 - listen")
		}

		if err := Socks5(dctx, paced.Dialer(wgnet), WireguardResolver{Resolver: t._dnscache}, t.socks5); err != nil {
			return errorsx.Wrap(err, "unable to serve socks5 - serve")
		}
	}

	t._tclient.Store(tclient)

	return nil
}
