package cmdddisc

import (
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/dht"
	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/storage"
	"github.com/retrovibed/retrovibed/retroapi/authn"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	retronetx "github.com/retrovibed/retrovibed/retroapi/netx"
	"github.com/retrovibed/retrovibed/retroapi/userx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/ddiscapi"
	"github.com/retrovibed/retrovibed/shallows/internal/env"
	"github.com/retrovibed/retrovibed/shallows/internal/netipx"
	"github.com/retrovibed/retrovibed/shallows/internal/torrentx"
)

type cmdDiscoveryIdentify struct {
	ID          string        `flag:"" name:"id" help:"unknown-hash id to identify" required:"true"`
	PeerTimeout time.Duration `flag:"" name:"peer-timeout" help:"how long to wait for a reachable peer" default:"1m"`
	InfoTimeout time.Duration `flag:"" name:"info-timeout" help:"how long to wait for torrent metadata/content" default:"10m"`
	DHTPeers    []string      `flag:"" name:"dht-peers" help:"use these dht peers as the sole bootstrap nodes instead of the public network" hidden:"true"`
	Peer        []string      `flag:"" name:"peer" help:"connect directly to these torrent peer(s) (host:port)" hidden:"true"`
	Bootstrap   bool          `flag:"" name:"dht-bootstrap" help:"bootstrap the DHT using well-known trackers" negatable:"" default:"true"`
}

func (t cmdDiscoveryIdentify) Run(gctx *cmdopts.Global, tls *cmdopts.TLSConfig, id *cmdopts.SSHID, daemon *cmdopts.Endpoint) (err error) {
	signer, err := id.Signer()
	if err != nil {
		return errorsx.Wrap(err, "failed to create signer")
	}

	c := authn.AutoOauth2Client(gctx.Context, tls.Config(), authn.EndpointSSHAuth(daemon.Endpoint), authn.SSHTokenSourceOptionSigner(signer))
	cc := authn.AuthzClientLibrary(tls.Config(), c, daemon.Endpoint)

	disc, err := t.lookup(gctx, daemon.Endpoint, cc)
	if err != nil {
		return err
	}

	dhts, tclient, ttstore, err := t.torrentClient()
	if err != nil {
		return errorsx.Wrap(err, "unable to setup torrent client")
	}
	defer tclient.Close()

	tuners, err := t.peerTuners(gctx)
	if err != nil {
		return errorsx.Wrap(err, "unable to resolve peers")
	}

	result, err := ddisc.IdentifyOne(gctx.Context, dhts, tclient, ttstore, t.PeerTimeout, t.InfoTimeout, disc, tuners...)
	if err != nil {
		return errorsx.Wrap(err, "unable to identify media")
	}

	media, err := t.persist(gctx, daemon.Endpoint, cc, result)
	if err != nil {
		return err
	}

	if err = t.cleanup(gctx, daemon.Endpoint, cc); err != nil {
		return err
	}

	log.Println("media identified", spew.Sdump(media))

	return nil
}

func (t cmdDiscoveryIdentify) lookup(gctx *cmdopts.Global, endpoint string, cc *http.Client) (_ ddisc.Discovered, err error) {
	result, err := ddiscapi.DiscoverySearch(gctx.Context, cc, endpoint, &ddiscapi.DiscoverySearchRequest{
		Id:    []string{t.ID},
		Limit: 1,
	})
	if err != nil {
		return ddisc.Discovered{}, err
	}

	if len(result.Items) != 1 {
		return ddisc.Discovered{}, errorsx.Errorf("expected exactly one discovery entry for id %s, found %d", t.ID, len(result.Items))
	}

	infohash := int160.FromBytesOrZero(result.Items[0].GetInfohash())

	return ddisc.NewDiscovered(&infohash, ddisc.DiscoveredOptionAutoMagnet), nil
}

func (t cmdDiscoveryIdentify) peerTuners(gctx *cmdopts.Global) (_ []torrent.Tuner, err error) {
	if len(t.Peer) == 0 {
		return nil, nil
	}

	peers := make([]torrent.Peer, 0, len(t.Peer))
	for _, p := range t.Peer {
		host, port, err := net.SplitHostPort(p)
		if err != nil {
			return nil, errorsx.Wrapf(err, "invalid peer address %s", p)
		}

		addrs, err := net.DefaultResolver.LookupIP(gctx.Context, "ip4", host)
		if err != nil {
			return nil, errorsx.Wrapf(err, "unable to resolve peer %s", p)
		}

		portn, err := strconv.Atoi(port)
		if err != nil {
			return nil, errorsx.Wrapf(err, "invalid peer port %s", p)
		}

		peers = append(peers, torrent.NewPeerDeprecated(int160.Zero(), addrs[0], uint16(portn), torrent.PeerOptionTrusted(true)))
	}

	return []torrent.Tuner{torrent.TunePeers(peers...)}, nil
}

func (t cmdDiscoveryIdentify) torrentClient() (dhts *dht.Server, tclient *torrent.Client, ttstore storage.ClientImpl, err error) {
	var (
		globalbootstrap dht.Option = dht.OptionNoop
	)

	cachedir := userx.DefaultCacheDirectory("torrentddisc")

	if t.Bootstrap && len(t.DHTPeers) == 0 {
		globalbootstrap = dht.OptionBootstrapGlobal
	}

	dhtOptions := []dht.Option{
		dht.OptionMuxer(dht.DefaultMuxer()),
		dht.OptionBootstrapAddrPort(netipx.AddrPortFromStrings(t.DHTPeers...)...),
		globalbootstrap,
	}

	if dhts, err = dht.NewServer(32, dhtOptions...); err != nil {
		return nil, nil, nil, errorsx.Wrap(err, "failed to initialize dht")
	}

	tnetwork, err := torrentx.Autosocket(0, retronetx.NewConnUnlimited())
	if err != nil {
		return nil, nil, nil, errorsx.Wrap(err, "unable to setup torrent socket")
	}

	if _, err = tnetwork.Bind(dhts); err != nil {
		return nil, nil, nil, errorsx.Wrap(err, "unable to bind dht to socket")
	}

	ttstore = storage.NewFile(cachedir)

	torconfig := torrent.NewDefaultClientConfig(
		torrent.NewMetadataCache(cachedir),
		ttstore,
		torrent.ClientConfigCacheDirectory(cachedir),
		torrent.ClientConfigSeed(false),
		torrent.ClientConfigPEX(false),
		torrent.ClientConfigHTTPUserAgent(env.TorrentHTTPAgentString()),
		torrent.ClientConfigDHT(dhts),
	)

	if tclient, err = tnetwork.BindMaybe(torrent.NewClient(torconfig)); err != nil {
		return nil, nil, nil, errorsx.Wrap(err, "unable to bind torrent to socket")
	}

	return dhts, tclient, ttstore, nil
}

func (t cmdDiscoveryIdentify) persist(gctx *cmdopts.Global, endpoint string, cc *http.Client, result ddisc.Discovered) (_ *ddiscapi.Media, err error) {
	mrsp, err := ddiscapi.MediaCreate(gctx.Context, cc, endpoint, &ddiscapi.MediaCreateRequest{
		Media: ddiscapi.NewMediaFromDiscovered(result),
	})
	if err != nil {
		return nil, err
	}

	return mrsp.Media, nil
}

func (t cmdDiscoveryIdentify) cleanup(gctx *cmdopts.Global, endpoint string, cc *http.Client) (err error) {
	_, err = ddiscapi.DiscoveryDelete(gctx.Context, cc, endpoint, t.ID)
	return err
}
