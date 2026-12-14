package cmdtorrent

import (
	"context"
	"crypto/md5"
	"log"
	"net/http"
	"net/url"
	"os"
	"syscall"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/dht"
	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/storage"
	"github.com/retrovibed/retrovibed/retroapi/asynccompute"
	"github.com/retrovibed/retrovibed/retroapi/debugx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	retronetx "github.com/retrovibed/retrovibed/retroapi/netx"
	"github.com/retrovibed/retrovibed/retroapi/ratex"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/ddisc/ddisctorrent"
	"github.com/retrovibed/retrovibed/shallows/internal/cachex"
	"github.com/retrovibed/retrovibed/shallows/internal/dhtx"
	"github.com/retrovibed/retrovibed/shallows/internal/env"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/torrentx"
	"golang.org/x/time/rate"
)

type cmdDownload struct {
	Magnet    url.URL   `arg:"" name:"magnet" help:"magnet uri to download (e.g. magnet:?xt=urn:btih:...)" required:"true"`
	Peers     []url.URL `flag:"" name:"peer" help:"peer uri to connect to (e.g. p0000000000000000000000000000000000000000://[::1]:3196) — may be repeated"`
	Bootstrap bool      `flag:"" name:"bootstrap" help:"bootstrap the DHT using well-known trackers (default: true; use --no-bootstrap to skip)" negatable:"" default:"true"`

	TorrentPublicTrackersURI []string `flag:"" name:"torrent-public-trackers-uri" help:"urls returning one tracker per line, added to public (non-private) torrents" env:"${env_torrent_public_trackers_uri}"`
}

func (t cmdDownload) Run(gctx *cmdopts.Global, gdx *cmdopts.GDX) error {
	defer gdx.Serve(gctx.Context)()

	var (
		tnetwork     torrent.Gateway
		digest                                  = md5.New()
		bootstrap    dht.Option                 = dht.OptionNoop
		dhtdebug     dht.Option                 = dht.OptionNoop
		torrentinfo                             = torrent.ClientConfigInfoLogger(log.Default())
		torrentdebug torrent.ClientConfigOption = torrent.ClientConfigNoop
	)

	if gctx.Verbosity >= 2 {
		log.Println("-------------------------- DHT DEBUG LOGGING ENABLED --------------------------")
		dhtdebug = dht.OptionLogger(log.Default())
	}

	if gctx.Verbosity >= 1 {
		log.Println("-------------------------- TORRENT DEBUG LOGGING ENABLED --------------------------")
		torrentdebug = torrent.ClientConfigDebugLogger(log.Default())
	}

	log.Println("-------------------------- ", gctx.Verbosity, " --------------------------")

	if t.Bootstrap {
		bootstrap = dht.OptionBootstrapGlobal
	}

	md, err := torrent.NewFromMagnet(t.Magnet.String())
	if err != nil {
		return errorsx.Wrap(err, "unable to parse magnet uri")
	}

	// the pool loads asynchronously, shutdown waits for it so the trackers are available before the torrent starts.
	var trackers cachex.Ptr[[]string]
	tpool := torrentx.TrackersURI(t.TorrentPublicTrackersURI...)
	if err := tpool.Run(gctx.Context, torrentx.TrackerRequest{Client: http.DefaultClient, Cached: &trackers}); err != nil {
		return errorsx.Wrap(err, "unable to load public trackers")
	}

	if err := asynccompute.Shutdown(gctx.Context, tpool); err != nil {
		return errorsx.Wrap(err, "unable to load public trackers")
	}

	md = md.Merge(torrent.OptionPublicTrackers(false, trackers.Load()...))

	peers := torrent.NewPeersFromURI(t.Peers...)

	tmpdir, err := os.MkdirTemp("", "retrovibed.torrent.test.*")
	if err != nil {
		return errorsx.Wrap(err, "failed to create temporary directory for torrent testing")
	}
	defer func() {
		errorsx.Log(errorsx.Wrap(os.RemoveAll(tmpdir), "failed to cleanup temp directory"))
	}()

	rootvfs := fsx.DirVirtual(tmpdir)
	tvfs := fsx.DirVirtual(rootvfs.Path("torrents"))
	tstore := storage.NewFile(tvfs.Path())
	_dht, err := dht.NewServer(
		32,
		bootstrap,
		dht.OptionUPnP,
		dhtdebug,
	)
	if err != nil {
		log.Fatalln(err)
	}

	go _dht.TableMaintainer(gctx.Context)

	// the paced sockets own the dial and dht pacing, the client's static dial limit is removed.
	limit := ratex.NewDynamic(rate.NewLimiter(4, 16), ratex.Initial(2), ratex.Min(rate.Every(time.Minute)), ratex.Unit(1))
	paced := retronetx.NewPaced(limit)
	go debugx.OnSignal(gctx.Context, func(context.Context) error {
		in, out := paced.PacketRates()
		log.Printf("paced: limit %.1f/s established %d refused %d packets in %.1f/s out %.1f/s\n", float64(limit.Limit()), paced.Established(), paced.Refused(), in, out)
		return nil
	}, syscall.SIGUSR1)

	torconfig := torrent.NewDefaultClientConfig(
		torrent.NewMetadataCache(tvfs.Path()),
		tstore,
		torrent.ClientConfigCacheDirectory(tvfs.Path()),
		torrent.ClientConfigPEX(true),
		torrent.ClientConfigSeed(true),
		torrent.ClientConfigDialTimeouts(4*time.Second, 3*time.Minute),
		torrent.ClientConfigHTTPUserAgent(env.TorrentHTTPAgentString()),
		torrent.ClientConfigConnectionClosed(func(id int160.T, stats torrent.ConnStats, remaining int) {
			log.Println("connection closed", id, remaining, spew.Sdump(stats))
		}),
		torrent.ClientConfigMaxOutstandingRequests(2048),
		torrent.ClientConfigExtension(ddisctorrent.ExtensionName),
		torrentinfo,
		torrentdebug,
		torrent.ClientConfigDHT(_dht),
	)

	if tnetwork, err = torrentx.Autosocket(0, paced); err != nil {
		return errorsx.Wrap(err, "unable to setup torrent socket")
	}

	if _, err = tnetwork.Bind(_dht); err != nil {
		return errorsx.Wrap(err, "unable to bind dht to socket")
	}

	tclient, err := tnetwork.BindMaybe(torrent.NewClient(torconfig))
	if err != nil {
		return errorsx.Wrap(err, "unable to setup torrent client")
	}

	dl, _, err := tclient.Start(md, torrent.TunePeers(peers...), torrent.TuneAnnounceUntilComplete)
	if err != nil {
		return errorsx.Wrap(err, "unable to start torrent")
	}

	go debugx.OnSignal(gctx.Context, dhtx.Statistics(_dht), syscall.SIGUSR1)
	go debugx.OnSignal(gctx.Context, torrentx.Info(dl), syscall.SIGUSR1)
	go torrentx.DownloadProgress(gctx.Context, dl)

	n, err := torrent.DownloadInto(gctx.Context, digest, dl)
	if err != nil {
		return errorsx.Wrap(err, "torrent download failed")
	}

	log.Println("download succeed", n, "bytes", md5x.FormatUUID(digest))
	return nil
}
