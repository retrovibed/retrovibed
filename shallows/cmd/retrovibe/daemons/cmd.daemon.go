package daemons

import (
	"context"
	"database/sql"
	"log"
	"net"
	"net/http"
	"net/netip"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/egdaemon/eq"
	"github.com/egdaemon/wasinet/wasinet/wnetruntime"
	"github.com/golang-jwt/jwt/v5"
	"github.com/justinas/alice"
	"golang.org/x/crypto/ssh"

	"github.com/retrovibed/retrovibed/retroapi/authn"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/blockcache"
	"github.com/retrovibed/retrovibed/retroapi/communityplugin"
	apple "github.com/retrovibed/retrovibed/retroapi/communityplugin-apple"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/retroapi/netmonx"
	"github.com/retrovibed/retrovibed/retroapi/publishplugin"
	"github.com/retrovibed/retrovibed/retroapi/searchplugin"
	"github.com/retrovibed/retrovibed/retroapi/searchplugin-openverse"
	"github.com/retrovibed/retrovibed/retroapi/tlsx"
	"github.com/retrovibed/retrovibed/retroapi/userx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/communityapi"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/ddiscapi"
	"github.com/retrovibed/retrovibed/shallows/dnscache"
	"github.com/retrovibed/retrovibed/shallows/downloads"
	"github.com/retrovibed/retrovibed/shallows/ftuxapi"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/contextx"
	"github.com/retrovibed/retrovibed/shallows/internal/cryptox"
	"github.com/retrovibed/retrovibed/shallows/internal/env"
	"github.com/retrovibed/retrovibed/shallows/internal/envx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/netx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/sshx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/internal/torrentx"
	"github.com/retrovibed/retrovibed/shallows/internal/wireguardx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/media"
	"github.com/retrovibed/retrovibed/shallows/mediaapi"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/meta/identityssh"
	"github.com/retrovibed/retrovibed/shallows/metaapi"
	"github.com/retrovibed/retrovibed/shallows/tracking"

	_ "github.com/duckdb/duckdb-go/v2"

	"github.com/james-lawrence/torrent/storage"

	"github.com/gorilla/mux"
	"github.com/logrusorgru/aurora"
)

type Command struct {
	Alpha                    bool             `flag:"" name:"alpha" help:"enable alpha functionality" default:"false" negatable:"" hidden:"true"`
	MDNSAdvertise            bool             `flag:"" name:"mdns-advertise" help:"enable the multicast dns service" env:"${env_mdns_advertise}" default:"true" negatable:""`
	MDNSDiscovery            bool             `flag:"" name:"mdns-discovery" help:"enable API-driven mDNS LAN peer discovery over websocket (experimental)" env:"${env_mdns_discovery}" default:"false" negatable:""`
	AutoBootstrap            bool             `flag:"" name:"auto-bootstrap" help:"bootstrap from a predefined set of peers" env:"${env_auto_bootstrap}" default:"true" negatable:""`
	AutoDiscovery            bool             `flag:"" name:"auto-discovery" help:"enable automatic discovery of content from peers" env:"${env_auto_discovery}" default:"true" negatable:""`
	AutoPeerTube             bool             `flag:"" name:"auto-peertube" help:"enable the built-in PeerTube/SepiaSearch discovery strategy" env:"${env_auto_peertube}" default:"false" negatable:""`
	AutoApplePodcasts        bool             `flag:"" name:"auto-apple-podcasts" help:"enable finding podcasts in Apple's directory when searching for communities, the search text is sent to Apple" env:"${env_auto_apple_podcasts}" default:"true" negatable:""`
	AutoOpenverse            bool             `flag:"" name:"auto-openverse" help:"enable the built-in Openverse creative commons audio recommendations" env:"${env_auto_openverse}" default:"true" negatable:""`
	OpenverseClientID        string           `flag:"" name:"openverse-client-id" help:"optional client id of a registered Openverse application, raises the rate limits" env:"${env_openverse_client_id}"`
	OpenverseClientSecret    string           `flag:"" name:"openverse-client-secret" help:"client secret of the registered Openverse application" env:"${env_openverse_client_secret}"`
	AutoDefaultSubscriptions bool             `flag:"" name:"auto-subscriptions" help:"enables default subscriptions" env:"${env_auto_subscriptions}" default:"true" negatable:""`
	PeerTubeDomain           string           `flag:"" name:"peertube-domain" help:"base url of the PeerTube/SepiaSearch instance to search" env:"${env_peertube_domain}" default:"https://sepiasearch.org"`
	AutoIdentifyMedia        bool             `flag:"" name:"auto-identify-media" help:"enable automatically identifying media" env:"${env_auto_identify_media}" default:"true" negatable:""`
	AutoLocateMedia          bool             `flag:"" name:"auto-locate-media" help:"enable automatically locating media from distributed index" env:"${env_auto_locate_media}" default:"true" negatable:""`
	AutoArchive              bool             `flag:"" name:"auto-archive" help:"enable automatic archiving of eligible media" env:"${env_auto_archive}" negatable:"" default:"true"`
	AutoBackup               bool             `flag:"" name:"auto-backup" help:"enable automatic encrypted backups of the metadata database" env:"${env_auto_backup}" negatable:"" default:"true"`
	BackupFrequency          time.Duration    `flag:"" name:"backup-freq" help:"how often the metadata database is backed up" env:"${env_backup_frequency}" default:"168h"`
	AutoReclaim              bool             `flag:"" name:"auto-reclaim" help:"EXPERIMENTAL: enable automatic reclaiming of disk space of archived media" negatable:"" env:"${env_auto_reclaim}"`
	AutoImport               bool             `flag:"" name:"auto-import" help:"enable automatic import of files from the monitored directories into the library" default:"true" negatable:""`
	AutoRecommendations      bool             `flag:"" name:"auto-recommendations" help:"enable automatic daily recommendations" default:"true" negatable:""`
	AutoSocks5               bool             `flag:"" name:"auto-socks5" help:"enable the socks5 proxy service" default:"true" negatable:""`
	AutoAcousticsIndex       bool             `flag:"" name:"auto-acoustics-index" help:"acoustic indexing for currently playing song" default:"true" negatable:""`
	Socks5                   cmdopts.Listener `flag:"" name:"socks5-address" help:"enable socks5 proxy, requires a vpn to be configured" default:"tcp://:9999"`
	DHTLogging               bool             `flag:"" name:"dht-logging" help:"enable dht logging" default:"false" negatable:"" env:"${env_dht_logging}"`
	DHTDebug                 bool             `flag:"" name:"dht-debug" help:"enable dht debug logging, traces every dht method executed" default:"false" negatable:"" env:"${env_dht_debug}"`
	RemoteControl            bool             `flag:"" name:"remote-control" help:"enable the remote control websocket relay" default:"false" negatable:""`
	TorrentResume            bool             `flag:"" name:"torrent-resume" help:"enable announcing and resuming torrents" default:"true" negatable:""`
	TorrentFirewalled        bool             `flag:"" name:"torrent-firewalled" help:"restrict torrent connections to private networks" env:"${env_torrent_private}"`
	TorrentLogging           bool             `flag:"" name:"torrent-logging" help:"enable torrent logging" default:"false" negatable:"" env:"${env_torrent_logging}"`
	TorrentDebug             bool             `flag:"" name:"torrent-debug" help:"enable torrent debug logging" default:"false" negatable:"" env:"${env_torrent_debug}"`
	TorrentPort              uint16           `flag:"" name:"torrent-port" help:"port to use for torrenting" env:"${env_torrent_port}" default:"10000"`
	TorrentPublicTrackers    []string         `flag:"" name:"torrent-public-trackers" help:"trackers to add to public (non-private) torrents, can also be set via trackers in torrent.cfg" env:"${env_torrent_public_trackers}"`
	TorrentPublicTrackersURI []string         `flag:"" name:"torrent-public-trackers-uri" help:"urls returning one tracker per line, refreshed daily and added to public (non-private) torrents" env:"${env_torrent_public_trackers_uri}"`
	TorrentPublicIP4         string           `flag:"" name:"torrent-ipv4" help:"public ipv4 address of the torrent" env:"${env_torrent_ipv4}"`
	TorrentPublicIP6         string           `flag:"" name:"torrent-ipv6" help:"public ipv6 address of the torrent" env:"${env_torrent_ipv6}"`
	TorrentMaxRequests       uint32           `flag:"" name:"torrent-max-outstanding" help:"maximum piece requests to allow" default:"1024"`
	TorrentFolderWatch       []string         `flag:"" name:"torrent-watch" help:"monitor the provided directories for torrent files to automatically download" env:"${env_torrent_directory_watch}" default:"${vars_downloads_directory}"`
	DiscoveryWorkloads       uint64           `flag:"" name:"discovery-workloads" help:"maximum number of infohashes to concurrently process while indexing" default:"1"`
	DiscoveryRatio           uint8            `flag:"" name:"discovery-ratio" help:"percentage of infohashes to index, range from 0-100. 0 = off, 100 = attempt to index everything, 1-99 percentage of the designated partition to index" default:"0"  env:"${env_discovery_index_ratio}"`
	DiscoveryPartitions      uint8            `flag:"" name:"discovery-partition" help:"number of partitions to split the infohash space into, adjustments to this value are not recommended as it'll seperate you from identifying synchronization peers" default:"${vars_ddisc_partition_count}"`
	DiscoverySeed            string           `flag:"" name:"discovery-seed" help:"seed to generate partition spaces, adjustments to this value are not recommended as it'll seperate you from identifying synchronization peers" default:"${vars_ddisc_partition_seed}"`
	DiscoveryLocateP2P       bool             `flag:"" name:"discovery-locate-p2p" help:"enable discovering media with peers, since we can't control what media people share you are legally responsible for any media you download and share from index" default:"false" negatable:"" env:"${env_discovery_p2p_locate}"`
	HTTP                     cmdopts.Listener `flag:"" name:"http-address" help:"address to serve daemon api from" default:"tcp://:9998" env:"${env_daemon_socket}"`
	SelfSignedHosts          []string         `flag:"" name:"self-signed-hosts" help:"comma seperated list of hosts to add to the sign signed certificate" env:"${env_self_signed_hosts}"`
	SearchFirewallAllow      []netip.Prefix   `flag:"" name:"search-firewall-allow" help:"cidr ranges search plugins may connect to despite being blocked by default (private, loopback, link-local, multicast), e.g. 127.0.0.1/32"`
}

func (t Command) torrentsettings() *TorrentSettings {
	return AutoTorrentSettings(&TorrentSettings{
		Seed:            envx.Boolean(true, env.TorrentAllowSeeding),
		Pex:             envx.Boolean(true, env.TorrentPEX),
		Log:             envx.Boolean(t.TorrentLogging, env.TorrentLogging),
		Debug:           envx.Boolean(t.TorrentDebug, env.TorrentDebug),
		MaximumRequests: uint64(t.TorrentMaxRequests),
		Ip4:             t.TorrentPublicIP4,
		Ip6:             t.TorrentPublicIP6,
		Resumable:       t.TorrentResume,
		Firewalled:      t.TorrentFirewalled,
		Port:            uint32(t.TorrentPort),
		AutoLocateMedia: t.AutoLocateMedia,
		Trackers:        t.TorrentPublicTrackers,
	})
}

func (t Command) dhtsettings() *DHTSettings {
	return &DHTSettings{
		Passive:       envx.Boolean(false, env.DHTPassive),
		AutoBootstrap: t.AutoBootstrap,
		Log:           envx.Boolean(t.DHTLogging, env.DHTLogging),
		Debug:         envx.Boolean(t.DHTDebug, env.DHTDebug),
	}
}

func (t Command) discoverysettings() *DiscoverySettings {
	return &DiscoverySettings{
		Enabled:    t.AutoDiscovery,
		Ratio:      uint32(t.DiscoveryRatio),
		Partitions: uint32(t.DiscoveryPartitions),
		Workloads:  uint32(t.DiscoveryWorkloads),
		Seed:       t.DiscoverySeed,
		LocateP2P:  t.DiscoveryLocateP2P,
	}
}

func (t Command) Run(gctx *cmdopts.Global, sshid *cmdopts.SSHID, tlscfg *cmdopts.TLSConfig, gdx *cmdopts.GDX) (err error) {
	defer gdx.Serve(gctx.Context)()

	var (
		mc                  = library.NewQueryerCleanerAuto()
		db                  *sql.DB
		id                  ssh.Signer
		authz               meta.Authz
		_socks5             net.Listener
		deepjwt             = httpx.NewFixedStatusClient(http.StatusMethodNotAllowed)
		mediameta           = asyncx.NewWakeup(gctx.Context)
		archival            = asyncx.NewWakeup(gctx.Context)
		backup              = asyncx.NewWakeup(gctx.Context)
		publishing          = asyncx.NewWakeup(gctx.Context)
		communitysync       = asyncx.NewWakeup(gctx.Context)
		mediaidentification = asyncx.NewWakeup(gctx.Context)
		ddiscpublish        = asyncx.NewWakeup(gctx.Context)
		locatemedia         = asyncx.NewWakeup(gctx.Context)
		autoimport          = asyncx.NewWakeup(gctx.Context)
		resume              = asyncx.NewWakeup(gctx.Context)
		vpncfgpath          = userx.DefaultConfigDir(userx.DefaultRelRoot(), "vpn.cfg")
		storagecfgpath      = userx.DefaultConfigDir(userx.DefaultRelRoot(), "storage.cfg")
		queuesdir           = userx.DefaultCacheDirectory(userx.DefaultRelRoot(), "queues.d")
	)

	// socialnetDialer/socialResolver back the "social ring" - the deeppool
	// api (deepjwt) client, publishing and recommendations traffic - kept
	// deliberately separate from distributionnetDialer/distributionnetResolver
	// below, which back the distribution ring torrents and search plugins use.
	socialnetResolver := dnscache.AutoProxyResolver()
	socialringDialer := netx.NewDialerProxy(wireguardx.DefaultDialer(nil, socialnetResolver))

	// distributionnet is the network used for accessing distributing content.
	// since content distribution is sensitive data (privacy) we isolate it
	// from general (socialnet) traffic.
	distributionringResolver := dnscache.AutoProxyResolver()
	distributionringDialer := netx.NewDialerProxy(wireguardx.DefaultDialer(nil, distributionringResolver))

	rootstore := fsx.DirVirtual(env.RootStorageDir())
	mediastore := fsx.DirVirtual(env.MediaDir())
	tvfs := fsx.DirVirtual(env.TorrentDir())

	if err := fsx.MkDirs(0700, rootstore.Path(), mediastore.Path(), tvfs.Path(), wireguardx.ConfigDirectory()); err != nil {
		return err
	}

	// initialize queue directories
	queues, err := eqx.New(queuesdir)
	if err != nil {
		return err
	}
	defer queues.Close()

	mediarecs, err := eqx.NewTopic(gctx.Context, queues, "media.recommendations")
	if err != nil {
		return err
	}

	mediapub, err := eqx.NewTopic(gctx.Context, queues, "media.publishing")
	if err != nil {
		return err
	}

	mediadownloads, err := eqx.NewTopic(gctx.Context, queues, "media.downloads")
	if err != nil {
		return err
	}

	contenthosted, err := eqx.NewTopic(gctx.Context, queues, "community.content", eqx.TopicOptionChannel("deeppool"))
	if err != nil {
		return err
	}

	contentcustom, err := eqx.NewTopic(gctx.Context, queues, "community.content", eqx.TopicOptionChannel("rss"))
	if err != nil {
		return err
	}

	// every lineage change of library content is published to the topic once its download completes, each consumer
	// is a channel. this handle only publishes.
	librarylineage, err := eqx.NewTopic(gctx.Context, queues, library.LineageTopic)
	if err != nil {
		return err
	}

	metabackups, err := eqx.NewTopic(gctx.Context, queues, "meta.backups")
	if err != nil {
		return err
	}

	gctx.Cleanup.Add(1)
	defer gctx.Cleanup.Done()

	// envx.Debug(os.Environ()...)

	if id, err = sshid.Signer(); err != nil {
		return err
	}

	sshjwt := jwtx.NewSSHSigner()
	jwt.RegisterSigningMethod(sshjwt.Alg(), func() jwt.SigningMethod { return sshjwt })
	jwtx.RegisterAlgorithms(sshjwt, jwt.SigningMethodHS512)

	httpbind, err := t.HTTP.Socket()
	if err != nil {
		return errorsx.Wrap(err, "unable to setup http socket")
	}

	go func() {
		<-gctx.Context.Done()
		errorsx.Log(errorsx.Wrap(httpbind.Close(), "http server shutdown failed"))
	}()

	if db, err = cmdopts.Database(gctx.Context); err != nil {
		return err
	}
	defer db.Close()

	log.Println("checkpoint - database")
	// block for first checkpoint
	errorsx.Log(cmdopts.Checkpoint(gctx.Context, db))

	log.Println("checkpoint - initialize admin", sshx.FingerprintMD5(id.PublicKey()))
	if err = identityssh.InitializeAdmin(gctx.Context, db, id.PublicKey()); err != nil {
		return errorsx.Wrap(err, "unable to import ssh identity")
	}

	log.Println("checkpoint - initialize authz")
	if err = meta.AuthzFindByProfileID(gctx.Context, db, sqlx.NewNullString(sshx.FingerprintMD5(id.PublicKey()))).Scan(&authz); err != nil {
		return errorsx.Wrap(err, "unable to load authorization")
	}

	// background management of networks.
	errorsx.Log(errorsx.Wrap(meta.NewWireguardNetworkBackgroundAuto(gctx.Context, wireguardx.ConfigDirectory(), meta.WireguardRingSocial, db, socialringDialer, socialnetResolver), "social ring failed"))
	// too tied up in torrent.go to generalize this yet.
	// errorsx.Log(errorsx.Wrap(meta.NewWireguardNetworkBackgroundAuto(gctx.Context, wireguardx.ConfigDirectory(), meta.WireguardRingDistribution, db, distributionringDialer), "distribution ring failed"))

	if t.AutoDefaultSubscriptions {
		log.Println("checkpoint - initialize default feeds")
		errorsx.Log(errorsx.Wrap(PrepareDefaultFeedsAuto(gctx.Context, db), "unable to initialize default rss feeds"))
	} else {
		log.Println("initialize default feeds disabled")
	}

	if !authz.LocalOnly {
		if c, err := authn.AutoJWTClient(
			gctx.Context,
			id,
			gctx.AccountID,
			// its important that the dialer option is the first in the list.
			// that way we ensure the dialer doesnt cause a panic or we leak connections.
			authn.ClientOptionDialer(socialringDialer),
		); err == nil {
			deepjwt = c
			go AutoRegistration(
				gctx.Context,
				id,
				gctx.AccountID,
				// its important that the dialer option is the first in the list.
				// that way we ensure the dialer doesnt cause a panic or we leak connections.
				authn.ClientOptionDialer(socialringDialer),
			)
		} else {
			// we allow creation to fail the application should function even without the api.
			// just warn that the api is unavailable.
			errorsx.Log(errorsx.Wrap(err, "failed to setup oauth2, api will fail"))
		}
	}

	var tstore storage.ClientImpl = blockcache.NewTorrentFromVirtualFS(tvfs)

	publishers, err := publishplugin.NewRegistryWithSocket(
		gctx.Context,
		wnetruntime.Virtual(
			socialringDialer,
			netx.UnsupportedListenConfig{},
			socialnetResolver,
			wnetruntime.PublicFirewall(),
		),
	)
	if err != nil {
		return errorsx.Wrap(err, "unable to start publish plugin registry")
	}

	// the registry loads publish.d on its own; recording what it found in
	// the catalog is what makes a plugin selectable for a community, and
	// is the only way a hand-installed or symlinked plugin ever gets a row.
	errorsx.Log(errorsx.Wrap(
		PublishPluginImport(gctx.Context, db, publishplugin.PublishPluginDir(userx.DefaultConfigDir(userx.DefaultRelRoot()))),
		"publish plugin import failed",
	))

	if deepjwt != http.DefaultClient {
		log.Println("cloud functionality is enabled")
		errorsx.Log(AutoArchival(gctx.Context, db, deepjwt, mediastore, archival, t.AutoArchive))
		errorsx.Log(AutoBackup(gctx.Context, db, deepjwt, backup, metabackups, cmdopts.MachineID(), t.BackupFrequency, t.AutoBackup))
		errorsx.Log(AutoPublishing(gctx.Context, db, deepjwt, mediastore, tvfs, publishing, mediapub, publishers))
		errorsx.Log(AutoFeedSync(gctx.Context, db, deepjwt, publishing))
		errorsx.Log(SubscriptionSync(gctx.Context, db, deepjwt, communitysync))
		tstore = library.NewTorrentStorageFromHTTP(db, deepjwt, tstore)
	} else {
		log.Println("cloud functionality is disabled")
	}

	errorsx.Log(AutoReclaim(gctx.Context, db, mediastore, asyncx.NewWakeup(gctx.Context), t.AutoReclaim))
	errorsx.Log(AutoImport(gctx.Context, db, tlsx.MustClone(tlscfg.Config(), tlsx.OptionInsecureSkipVerify), autoimport, t.AutoImport))

	if t.AutoSocks5 {
		if _socks5, err = t.Socks5.Socket(); err != nil {
			return errorsx.Wrap(err, "unable to setup socks5 socket")
		}

		// release the port on shutdown, otherwise an in-process restart (console logout/login) fails to rebind it.
		go func(l net.Listener) {
			<-gctx.Context.Done()
			errorsx.Log(errorsx.Wrap(netx.IgnoreConnectionClosed(l.Close()), "socks5 shutdown failed"))
		}(_socks5)
	}

	log.Println("checkpoint - initialize plugins")
	plugins, err := searchplugin.NewRegistryWithSocket(
		gctx.Context,
		wnetruntime.Virtual(
			distributionringDialer,
			netx.UnsupportedListenConfig{},
			distributionringResolver,
			wnetruntime.PublicFirewall(wnetruntime.FirewallOptionAllow(t.SearchFirewallAllow...)),
		),
	)
	if err != nil {
		return errorsx.Wrap(err, "unable to start search plugin registry")
	}

	communityplugins, err := communityplugin.NewRegistryWithSocket(
		gctx.Context,
		wnetruntime.Virtual(
			distributionringDialer,
			netx.UnsupportedListenConfig{},
			distributionringResolver,
			wnetruntime.PublicFirewall(),
		),
	)
	if err != nil {
		return errorsx.Wrap(err, "unable to start community plugin registry")
	}

	// deeppool and apple are trusted first-party code like peertube below, they need no installation.
	communities := []community.DiscoverStrategy{community.PluginStrategy(communityplugins)}
	if t.AutoArchive {
		communities = append(communities, community.DeeppoolStrategy(deeppool.NewCommunities(deepjwt)))
	}
	if t.AutoApplePodcasts {
		communities = append(communities, community.PluginStrategy(apple.New(&http.Client{
			Timeout:   30 * time.Second,
			Transport: &http.Transport{DialContext: distributionringDialer.DialContext},
		})))
	}

	// peertube, unlike plugins, is trusted first-party code that runs
	// in-process (no wasm sandbox) - see ddisc.PeerTubeStrategy. It still
	// dials through distributionnetDialer, the same live
	// wireguard-tunnel-or-host proxy dialer plugins' virtual socket uses,
	// so PeerTube search traffic never bypasses the tunnel the user
	// configured.
	peertube := ddisc.DiscoverStrategy(ddisc.UnimplementedStrategy{})
	if t.AutoPeerTube {
		peertube = ddisc.PeerTubeStrategy(&http.Client{
			Timeout:   30 * time.Second,
			Transport: &http.Transport{DialContext: distributionringDialer.DialContext},
		}, t.PeerTubeDomain)
	}

	// openverse is trusted first-party code like peertube: it dials through the
	// same tunnel-aware dialer, and sits beside the wasm plugins as a
	// recommendation source. It does not search, anonymous access is limited to
	// 10 searches a day.
	recommenders := searchplugin.R(plugins)
	if t.AutoOpenverse {
		ov := openverse.New(
			&http.Client{
				Timeout:   30 * time.Second,
				Transport: &http.Transport{DialContext: distributionringDialer.DialContext},
			},
			openverse.OptionCredentials(t.OpenverseClientID, t.OpenverseClientSecret),
		)
		recommenders = ddisc.ChainRecommenders(plugins, ov)
	}

	tpool := torrentx.TrackersURI(t.TorrentPublicTrackersURI...)

	torrenting := newTorrenting(
		db,
		id,
		rootstore,
		mediastore,
		tvfs,
		mc,
		tstore,
		_socks5,
		ddiscpublish,
		locatemedia,
		resume,
		plugins,
		peertube,
		distributionringDialer,
		distributionringResolver,
		tpool,
	)

	log.Println("checkpoint - distribution")
	if err = torrenting.Reload(gctx.Context, t.torrentsettings(), t.dhtsettings(), t.discoverysettings()); err != nil {
		return errorsx.Wrap(err, "failed to reload torrent")
	}

	if err = torrenting.Watch(
		gctx.Context,
		vpncfgpath,
		storagecfgpath,
	); err != nil {
		return errorsx.Wrap(err, "failed to setup torrent watch")
	}

	log.Println("checkpoint - network monitoring")
	if netmon := netmonx.Global(); netmon != nil {
		go func() {
			for delta := range netmon.Each(gctx.Context) {
				log.Println("network delta", spew.Sdump(delta))
				if delta.IsInitialState {
					continue // initial snapshot, nothing changed; Init has already run.
				}
				torrenting.Broadcast()
			}

			errorsx.Log(errorsx.Wrap(netmon.Err(), "netmon failed"))
		}()
	} else {
		log.Println("network monitor unavailable, network change detection disabled")
	}

	// a completed download publishes its lineage event, each mimetype installed from a download consumes its own channel.
	if err := eqx.Consume(gctx.Context, queues, library.LineageTopic, "media.archive", LineageMediaArchive{db: db, tvfs: tvfs, tstore: tstore}); err != nil {
		return errorsx.Wrap(err, "unable to process library lineage changes: media archive")
	}

	if err := eqx.Consume(gctx.Context, queues, library.LineageTopic, "neural", LineageNeural{db: db, neuraldir: userx.DefaultCacheDirectory(userx.DefaultRelRoot()), tvfs: tvfs, tstore: tstore}); err != nil {
		return errorsx.Wrap(err, "unable to process library lineage changes: neural")
	}

	if err := eqx.Consume(gctx.Context, queues, library.LineageTopic, "search.plugin", LineageSearchPlugin{db: db, plugindir: searchplugin.SearchPluginDir(userx.DefaultConfigDir(userx.DefaultRelRoot())), tvfs: tvfs, tstore: tstore}); err != nil {
		return errorsx.Wrap(err, "unable to process library lineage changes: search plugin")
	}

	if err := eqx.Consume(gctx.Context, queues, library.LineageTopic, "publish.plugin", LineagePublishPlugin{db: db, plugindir: publishplugin.PublishPluginDir(userx.DefaultConfigDir(userx.DefaultRelRoot())), tvfs: tvfs, tstore: tstore}); err != nil {
		return errorsx.Wrap(err, "unable to process library lineage changes: publish plugin")
	}

	if err := eqx.Consume(gctx.Context, queues, library.LineageTopic, "community.plugin", LineageCommunityPlugin{db: db, plugindir: communityplugin.CommunityPluginDir(userx.DefaultConfigDir(userx.DefaultRelRoot())), tvfs: tvfs, tstore: tstore}); err != nil {
		return errorsx.Wrap(err, "unable to process library lineage changes: community plugin")
	}

	asyncx.Background(gctx.Context, mediameta, func(ctx context.Context) error {
		return errorsx.Wrap(NeuralImport(ctx, db, userx.DefaultCacheDirectory(userx.DefaultRelRoot()), tvfs, tstore), "media metadata import failed")
	})
	asyncx.Background(gctx.Context, mediameta, func(ctx context.Context) error {
		return errorsx.Wrap(SearchPluginImport(ctx, db, searchplugin.SearchPluginDir(userx.DefaultConfigDir(userx.DefaultRelRoot())), tvfs, tstore), "search plugin import failed")
	})
	asyncx.Background(gctx.Context, mediameta, func(ctx context.Context) error {
		plugindir := publishplugin.PublishPluginDir(userx.DefaultConfigDir(userx.DefaultRelRoot()))

		if err := PublishPluginTorrentImport(ctx, db, plugindir, tvfs, tstore); err != nil {
			return errorsx.Wrap(err, "publish plugin torrent import failed")
		}

		// copying into publish.d is enough for the registry watch to load the
		// module, but publishing fans out over the catalog, so a plugin with no
		// row is never invoked - reconcile here as well so a plugin installed
		// from a community is usable without waiting for a restart.
		return errorsx.Wrap(PublishPluginImport(ctx, db, plugindir), "publish plugin import failed")
	})
	asyncx.Background(gctx.Context, mediameta, func(ctx context.Context) error {
		plugindir := communityplugin.CommunityPluginDir(userx.DefaultConfigDir(userx.DefaultRelRoot()))
		return errorsx.Wrap(CommunityPluginTorrentImport(ctx, db, plugindir, tvfs, tstore), "community plugin torrent import failed")
	})
	go func() {
		errorsx.Log(errorsx.Wrap(asyncx.WatchDirectories(gctx.Context, mediameta, asyncx.FileCreated, mediastore.Path()), "media metadata file watch failed"))
	}()
	mediameta.Broadcast() // trigger an initial pass incase we shutdown midway through.

	go timex.NowAndEveryVoid(gctx.Context, 24*time.Hour, func(ctx context.Context) {
		errorsx.Log(library.NewTombstonedCleanup(ctx, mediastore, db))
	})

	go timex.NowAndEveryVoid(gctx.Context, 24*time.Hour, func(ctx context.Context) {
		errorsx.Log(library.NewKnownMediaTombstonedCleanup(ctx, db))
	})

	if len(t.TorrentFolderWatch) > 0 {
		log.Println("download folder monitoring enabled")
		dwatcher, err := downloads.NewDirectoryWatcher(gctx.Context, tlsx.MustClone(tlscfg.Config(), tlsx.OptionInsecureSkipVerify), db)
		if err != nil {
			return errorsx.Wrap(err, "unable to setup directory monitoring for torrents")
		}

		for _, dir := range t.TorrentFolderWatch {
			if err = dwatcher.Add(dir); err != nil {
				log.Println(aurora.Yellow("WARNING"), errorsx.Wrapf(err, "unable to watch directory: %s", dir))
				continue
			}
		}
	} else {
		log.Println("download folder monitoring disabled - no watch folders defined")
	}

	go PrintStatistics(gctx.Context, db)

	go func() {
		errorsx.Log(timex.Every(gctx.Context, 10*time.Minute, func(ctx context.Context) error {
			errorsx.Log(cmdopts.Checkpoint(ctx, db))
			return nil
		}))
	}()

	if t.AutoIdentifyMedia {
		log.Println("auto identify media enabled")
		b := backoffx.New(backoffx.Constant(15*time.Minute), backoffx.JitterRandom(time.Second))
		go asyncx.Periodic(gctx.Context, mediaidentification, b, "automatic media identification - periodic")
		asyncx.Background(gctx.Context, mediaidentification, func(ctx context.Context) error {
			return errorsx.Wrap(IdentifyLibraryMedia(gctx.Context, db, mc, library.KnownIdentifierOptionDeeppool(deeppool.NewMediaMetadata(deepjwt))), "failed to identify media")
		})
	} else {
		log.Println("auto identify media is disabled, to enable add --auto-identify-media flag, this is an experimental feature.")
	}

	if t.AutoRecommendations {
		errorsx.Log(media.RecommendationsBackground(gctx.Context, t.DiscoverySeed, db, mediarecs, recommenders))
	} else {
		log.Println("auto recommendations is disabled")
	}

	if t.AutoAcousticsIndex {
		log.Println("*************************************** acoustic indexing is enabled ***************************************")
		mediaFS := library.New(deepjwt, mediastore, func(ctx context.Context, s string) (*library.Metadata, error) {
			var md library.Metadata
			err = library.MetadataFindByID(ctx, db, s).Scan(&md)
			return &md, err
		})
		errorsx.Log(AcousticsBackground(gctx.Context, db, mediaFS))
	} else {
		log.Println("*************************************** acoustic indexing is disabled ***************************************")
	}

	discoveryclient := httpx.BindRetryTransport(&http.Client{
		Transport: &http.Transport{DialContext: distributionringDialer.DialContext},
	}, http.StatusTooManyRequests, http.StatusBadGateway)
	// the http downloads run in this registry, the api watches them through it.
	discoverytransfers := ddisc.NewTransfers()
	discoverydl := ddisc.NewDownloader(
		ddisc.DownloadHTTP(discoveryclient, mediastore, ddisc.DownloadHTTPOptionTransfers(discoverytransfers)),
		ddisc.DownloadTorrent(tracking.NewURIImport(db, discoveryclient, rootstore), ddisc.DownloadTorrentOptionResume(resume)),
	)

	if err := eqx.Consume(gctx.Context, queues, library.LineageTopic, library.LineageChannelSuperseded, community.NewLineageSuperseded(db)); err != nil {
		return errorsx.Wrap(err, "unable to process library lineage changes")
	}

	if err := mediadownloads.Consume(gctx.Context, ddisc.NewDownloadWorker(db, discoverydl, ddisc.DownloadWorkerOptionCompleted(func(ctx context.Context, d ddisc.Discovered) error {
		// discovered content is identified by the id of its published content, anything else has no lineage.
		var pc community.PublishedContent
		if err := community.PublishedContentFindByID(ctx, db, d.ID).Scan(&pc); err != nil {
			return sqlx.IgnoreNoRows(err)
		}

		return library.EnqueueLineage(ctx, librarylineage, library.LineageEvent{
			CommunityID: pc.CommunityID,
			LineageID:   pc.LineageID,
			ID:          pc.ID,
			Mimetype:    pc.Mimetype,
		})
	})), eq.ConsumerOptionMaxInFlight(4)); err != nil {
		return errorsx.Wrap(err, "unable to process queued downloads")
	}

	go func() {
		errorsx.Log(errorsx.Wrap(contextx.IgnoreCancelled(SyncContent(gctx.Context, db, deepjwt, discoveryclient, contenthosted, contentcustom, mediadownloads)), "community content sync failed"))
	}()

	log.Println("checkpoint - http service")
	httpmux := mux.NewRouter()
	httpmux.NotFoundHandler = httpx.NotFound(alice.New())
	httpmux.Use(
		httpx.RouteInvoked,
		// httpx.DebugRequest,
		httpx.Chaos(
			envx.Float64(0.0, env.ChaosRate),
			httpx.ChaosStatusCodes(http.StatusBadGateway),
			httpx.ChaosRateLimited(time.Second),
		),
	)

	httpmux.HandleFunc(
		"/healthz",
		httpx.Healthz(
			cmdopts.MachineID(),
			envx.Float64(0.0, env.HTTPHealthzProbability),
			envx.Int(http.StatusOK, env.HTTPHealthzCode),
		),
	).Methods(http.MethodGet)

	oauth2mux := httpmux.PathPrefix("/oauth2").Subrouter()
	metaapi.NewSSHOauth2(db).Bind(oauth2mux.PathPrefix("/ssh").Subrouter())
	metamux := httpmux.PathPrefix("/meta").Subrouter()

	metaapi.NewHTTP(db).Bind(httpmux.PathPrefix("/sso").Subrouter())
	metaapi.NewHTTPWireguard(wireguardx.ConfigDirectory(), db).Bind(httpmux.PathPrefix("/wireguard").Subrouter())
	metaapi.NewHTTPAudioSink().Bind(httpmux.PathPrefix("/audio/sinks").Subrouter())
	metaapi.NewHTTPUsermanagement(db).Bind(metamux.PathPrefix("/u12t").Subrouter())
	metaapi.NewHTTPDaemons(db, metaapi.HTTPDaemonsOptionMDNSDiscovery(t.MDNSDiscovery)).Bind(metamux.PathPrefix("/d").Subrouter())
	metaapi.NewHTTPAuthz(db).Bind(metamux.PathPrefix("/authz").Subrouter())

	diagmux := httpmux.PathPrefix("/diagnostics").Subrouter()
	metaapi.NewHTTPDiagnostics(torrenting.WireguardSnapshot).Bind(diagmux.PathPrefix("/network").Subrouter())
	metaapi.NewHTTPTorrentDiagnostics(db).Bind(diagmux.PathPrefix("/torrent").Subrouter())
	metaapi.NewHTTPDHTDiagnostics(torrenting.DHTSnapshot).Bind(diagmux.PathPrefix("/dht").Subrouter())
	metaapi.NewHTTPDiscoveryDiagnostics(db, torrenting.DiscoverySnapshot).Bind(diagmux.PathPrefix("/discovery").Subrouter())
	media.NewHTTPLibrary(
		db,
		archival,
		mediaidentification,
		mediastore,
		deepjwt,
		media.HTTPLibraryOptionTorrentStorage(tvfs),
	).Bind(httpmux.PathPrefix("/m").Subrouter())

	media.NewHTTPFilesystem(db).Bind(httpmux.PathPrefix("/fs").Subrouter())
	media.NewHTTPAutoimport(db, autoimport).Bind(httpmux.PathPrefix("/autoimport").Subrouter())
	media.NewHTTPDiscovered(
		db,
		torrenting._tclient,
		tstore,
		ddiscpublish,
		media.HTTPDiscoveredOptionRootStorage(rootstore),
		media.HTTPDiscoveredOptionQueryCleaner(mc),
		media.HTTPDiscoveredOptionPublicTrackers(torrenting.PublicTrackers),
	).Bind(httpmux.PathPrefix("/d").Subrouter())
	media.NewHTTPRecommendations(db, mediarecs).Bind(httpmux.PathPrefix("/r").Subrouter())
	media.NewHTTPSimilar(db).Bind(httpmux.PathPrefix("/similar").Subrouter())
	media.NewHTTPRecent(db).Bind(httpmux.PathPrefix("/w").Subrouter())
	mediaapi.NewHTTPRemoteControl(t.RemoteControl).Bind(httpmux.PathPrefix("/rc").Subrouter())
	ddiscapi.NewHTTPPeerManagement(db).Bind(httpmux.PathPrefix("/ddisc").Subrouter())

	ddiscapi.NewHTTPDiscovery(
		db,
		plugins,
		peertube,
		discoverydl,
		ddiscapi.HTTPDiscoveryOptionQueryCleaner(mc),
		ddiscapi.HTTPDiscoveryOptionTransfers(discoverytransfers),
	).Bind(httpmux.PathPrefix("/ddisc/discovery").Subrouter())
	ddiscapi.NewHTTPMedia(db).Bind(httpmux.PathPrefix("/ddisc/media").Subrouter())
	ddiscapi.NewHTTPPluginEnvironment(plugins).Bind(httpmux.PathPrefix("/ddisc/plugin/environment").Subrouter())
	ddiscapi.NewHTTPPluginManagement(plugins).Bind(httpmux.PathPrefix("/ddisc/plugin").Subrouter())
	ddiscapi.NewHTTPLocate(db, locatemedia).Bind(httpmux.PathPrefix("/l").Subrouter())
	ddiscapi.NewHTTPTorrentInfo(db, ddiscapi.HTTPTorrentInfoOptionRootStorage(rootstore)).Bind(httpmux.PathPrefix("/t").Subrouter())
	media.NewHTTPRSSFeed(db).Bind(httpmux.PathPrefix("/rss").Subrouter())
	media.NewHTTPKnown(
		db,
		media.HTTPKnownOptionIdentifier(library.NewKnownIdentifier(db, mc, library.KnownIdentifierOptionDeeppool(deeppool.NewMediaMetadata(deepjwt)))),
	).Bind(httpmux.PathPrefix("/k").Subrouter())

	metaapi.NewHTTPFileConfig(vpncfgpath).Bind(httpmux.PathPrefix("/s/wireguard").Subrouter())
	metaapi.NewHTTPFileConfig(torrenting.cfgpath).Bind(httpmux.PathPrefix("/s/torrents").Subrouter())
	metaapi.NewHTTPFileConfig(torrenting.dhtcfgpath).Bind(httpmux.PathPrefix("/s/dht").Subrouter())
	metaapi.NewHTTPFileConfig(torrenting.discoverycfgpath).Bind(httpmux.PathPrefix("/s/discovery").Subrouter())
	metaapi.NewHTTPFileConfig(storagecfgpath).Bind(httpmux.PathPrefix("/s/storage").Subrouter())

	communityapi.NewHTTPMetrics(
		db,
		envx.Toggle(communityapi.HTTPMetricsOptionNoop, communityapi.HTTPMetricsOptionHTTPClient(deepjwt), t.AutoArchive),
	).Bind(httpmux.PathPrefix("/c/m").Subrouter())

	communityapi.NewHTTPPublished(
		db,
		envx.Toggle(communityapi.HTTPPublishedOptionNoop, communityapi.HTTPPublishedOptionHTTPClient(deepjwt), t.AutoArchive),
		communityapi.HTTPPublishedOptionPublishQueue(mediapub),
		communityapi.HTTPPublishedOptionPublishing(publishing),
		communityapi.HTTPPublishedOptionMediaStorage(mediastore),
		communityapi.HTTPPublishedOptionTorrentStorage(tvfs),
	).Bind(httpmux.PathPrefix("/c/p").Subrouter())

	communityapi.NewHTTP(
		db,
		envx.Toggle(communityapi.HTTPOptionNoop, communityapi.HTTPOptionHTTPClient(deepjwt), t.AutoArchive),
		communityapi.HTTPOptionCommunitySync(communitysync),
		communityapi.HTTPOptionDiscover(communities...),
		communityapi.HTTPOptionFeedClient(discoveryclient),
	).Bind(httpmux.PathPrefix("/c").Subrouter())

	communityapi.NewHTTPSocial(db).Bind(httpmux.PathPrefix("/c/social").Subrouter())
	// bound ahead of /c/publishers so the more specific prefix wins - the
	// publisher service's own /{id} route would otherwise be the first
	// thing offered a match under that prefix.
	communityapi.NewHTTPPublisherEnvironment(db, publishers).Bind(httpmux.PathPrefix("/c/publishers/environment").Subrouter())
	communityapi.NewHTTPCommunityPublisher(db, publishers).Bind(httpmux.PathPrefix("/c/publishers").Subrouter())

	communityapi.NewHTTPYouTube(db, deepjwt).Bind(httpmux.PathPrefix("/integrations/youtube").Subrouter())

	ftuxapi.NewHTTP(
		db,
		envx.Toggle(ftuxapi.HTTPOptionNoop, ftuxapi.HTTPOptionHTTPClient(deepjwt), t.AutoArchive),
	).Bind(httpmux.PathPrefix("/ftux").Subrouter())

	tlspem := envx.String(userx.DefaultCacheDirectory(userx.DefaultRelRoot(), "tls.pem"), env.DaemonTLSPEM)
	if err = tlsx.SelfSignedLocalHostTLSSeeded(
		cryptox.NewChaCha8(cmdopts.MachineID()),
		tlspem,
		tlsx.X509OptionHosts(t.SelfSignedHosts...),
		tlsx.X509OptionAutoHosts(),
	); err != nil {
		return err
	}

	_ = httpmux.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		if uri, err := route.URLPath(); err == nil {
			log.Println("Route", errorsx.Zero(route.GetPathTemplate()), errorsx.Zero(route.GetMethods()), uri.String())
		}

		return nil
	})

	if t.MDNSAdvertise {
		if err := MulticastService(gctx.Context, httpbind); err != nil {
			return errorsx.Wrap(err, "unable to setup multicast service")
		}
	} else {
		log.Println("mdns service is disabled")
	}

	if !envx.Boolean(false, env.Smoke) { // dont spin up the blocking http server when smoke test is enabled.
		log.Println("https listening on:", httpbind.Addr().String(), tlspem)
		if cause := http.ServeTLS(httpbind, httpmux, tlspem, tlspem); netx.IgnoreConnectionClosed(cause) != nil {
			return errorsx.Wrap(cause, "http server stopped")
		}
	}

	// report any async failures.
	return contextx.IgnoreCancelled(errorsx.Compact(context.Cause(gctx.Context), gctx.Context.Err()))
}
