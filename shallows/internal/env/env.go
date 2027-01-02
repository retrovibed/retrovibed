package env

import (
	"sync"

	"github.com/retrovibed/retrovibed/retroapi/env"
	"github.com/retrovibed/retrovibed/retroapi/userx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/envx"
)

func TorrentHTTPAgentString() string      { return env.TorrentHTTPAgentString(TorrentHTTPAgent) }
func MediaDir() string                    { return env.MediaDir() }
func TorrentDir() string                  { return env.TorrentDir() }
func PrivateKeyPath() string              { return env.PrivateKeyPath(userx.DefaultRelRoot()) }
func TLSPoolDir() string                  { return env.TLSPoolDir() }
func RootStorageDir(rel ...string) string { return env.RootStorageDir(rel...) }

const (
	// smoke test exit after initialization
	Smoke = "RETROVIBED_SMOKE"

	// percentage of requests that should fail.
	ChaosRate = "RETROVIBED_CHAOS_RATE"

	// health code config
	HTTPHealthzProbability = "RETROVIBED_PROBABILITY"
	HTTPHealthzCode        = "RETROVIBED_HEALTHZ_CODE"

	// TLS pem location.
	DaemonTLSPEM = "RETROVIBED_TLS_PEM"
	DaemonSocket = "RETROVIBED_DAEMON_SOCKET" // specify the socket/port to listen on in the form: tcp://:9998

	// used for local dev to change default.
	DeeppoolEndpoint = "RETROVIBED_META_ENDPOINT"

	// JWTSharedSecret used to create jwt tokens
	JWTSharedSecret             = "RETROVIBED_JWT_SECRET"
	Endpoint                    = "RETROVIBED_HTTP_ENDPOINT"                    // http address for the retrovibed daemon
	NeuralMediaID               = "RETROVIBED_NEURALS_MEDIA_ID"                 // model for extracting media metadata from essentially file names. used in identification of media.
	NeuralMediaIDMinConfidence  = "RETROVIBED_NEURALS_MEDIA_ID_MIN_CONFIDENCE"  // minimum confidence (0.0-1.0) of a media identification result for it to be used, 0 disables. models without a confidence output are always accepted.
	MediaIdentificationDisabled = "RETROVIBED_MEDIA_IDENTIFICATION_DISABLED"    // disable loading the media identification neural model, falls back to a noop cleaner.
	AutoDownloadNeurals         = "RETROVIBED_NEURALS_AUTODOWNLOAD"             // enable/disable automatically downloading ai models.
	AutoDownloadMetadata        = "RETROVIBED_METADATA_AUTODOWNLOAD"            // enable/disable automatically downloading metadata.
	MDNSAdvertise               = "RETROVIBED_MDNS_ADVERTISE"                   // enable/disable multicast dns registration, allows for the frontend to automatically find daemons on the local network.
	MDNSDiscovery               = "RETROVIBED_MDNS_DISCOVERY"                   // enable/disable api driven mdns lan peer discovery.
	AutoArchive                 = "RETROVIBED_MEDIA_AUTO_ARCHIVE"               // enable/disable automatic archiving of eligible media.
	AutoBackup                  = "RETROVIBED_META_AUTO_BACKUP"                 // enable/disable automatic encrypted backups of the metadata database.
	BackupFrequency             = "RETROVIBED_META_BACKUP_FREQUENCY"            // how often the metadata database is backed up.
	AutoReclaim                 = "RETROVIBED_MEDIA_AUTO_RECLAIM"               // enable/disable automatic reclaiming of disk space for media that has been archived.
	AutoIdentifyMedia           = "RETROVIBED_MEDIA_AUTO_IDENTIFY"              // enable/disable automatically identified media.
	AutoLocateMedia             = "RETROVIBED_MEDIA_AUTO_LOCATE"                // enable/disable automatically locate and download media.
	RecommendationFrequency     = "RETROVIBED_MEDIA_RECOMMENDATION_FREQUENCY"   // how often random recommendations are regenerated. time.ParseDuration
	AutoDiscovery               = "RETROVIBED_TORRENT_AUTO_DISCOVERY"           // enable/disable automatically discovering torrents from peers.
	AutoPeerTube                = "RETROVIBED_AUTO_PEERTUBE"                    // enable/disable the built-in PeerTube/SepiaSearch discovery strategy.
	AutoApplePodcasts           = "RETROVIBED_AUTO_APPLE_PODCASTS"              // enable/disable finding podcasts in Apple's directory when searching for communities.
	AutoOpenverse               = "RETROVIBED_AUTO_OPENVERSE"                   // enable/disable the built-in Openverse (creative commons audio) recommendation source.
	OpenverseClientID           = "RETROVIBED_OPENVERSE_CLIENT_ID"              // optional client id of a registered Openverse application, anonymous access is limited to 10 searches a day.
	OpenverseClientSecret       = "RETROVIBED_OPENVERSE_CLIENT_SECRET"          // client secret of the registered Openverse application.
	AutoSubscriptions           = "RETROVIBED_AUTO_SUBSCRIPTIONS"               // enable/disable auto subscription setup, primarily used for retrokiosk since they are low powered devices
	PeerTubeDomain              = "PEERTUBE_DOMAIN"                             // base url of the PeerTube/SepiaSearch instance to search.
	AutoBootstrap               = "RETROVIBED_TORRENT_AUTO_BOOTSTRAP"           // enable/disable the predefined set of public swarms to bootstrap from.
	TorrentHTTPAgent            = "RETROVIBED_TORRENT_HTTP_AGENT"               // specify the http agent for torrents
	TorrentPort                 = "RETROVIBED_TORRENT_PORT"                     // specify the port to listen to torrents on
	TorrentPublicTrackers       = "RETROVIBED_TORRENT_PUBLIC_TRACKERS"          // comma separated list of trackers added to public (non-private) torrents.
	TorrentPublicTrackersURI    = "RETROVIBED_TORRENT_PUBLIC_TRACKERS_URI"      // comma separated list of urls, each returning one tracker per line, added to public (non-private) torrents.
	TorrentPublicIP4            = "RETROVIBED_TORRENT_PUBLIC_IP4"               // specify the public ipv4 address the torrent service.
	TorrentPublicIP6            = "RETROVIBED_TORRENT_PUBLIC_IP6"               // specify the public ipv6 address the torrent service.
	TorrentLogging              = "RETROVIBED_TORRENT_LOGGING"                  // enable/disable torrent logging. strconv.ParseBool
	TorrentDebug                = "RETROVIBED_TORRENT_DEBUG"                    // enable/disable torrent debug logging. strconv.ParseBool
	TorrentDisableWireguard     = "RETROVIBED_TORRENT_DISABLE_WIREGUARD"        // enable/disable torrent vpn functionality. strconv.ParseBool
	WireguardAutohealFrequency  = "RETROVIBED_WIREGUARD_AUTOHEAL_FREQUENCY"     // base interval for wireguard autoheal exponential backoff. time.Duration format.
	WireguardAutohealMax        = "RETROVIBED_WIREGUARD_AUTOHEAL_MAX"           // maximum interval between wireguard autoheal recovery attempts. time.Duration format.
	TorrentDoHEndpoint          = "RETROVIBED_TORRENT_DOH_ENDPOINT"             // specify the dns over https endpoint used to resolve hostnames inside the tunnel, for vpns which don't set their own.
	NetworkRateLimitOutbound    = "RETROVIBED_NETWORK_RATE_LIMIT_OUTBOUND"      // new addresses contacted a second, for networks whose vpn configuration doesn't set one.
	NetworkRateLimitInbound     = "RETROVIBED_NETWORK_RATE_LIMIT_INBOUND"       // inbound connections accepted a second, for networks whose vpn configuration doesn't set one. 128 by default.
	TorrentPEX                  = "RETROVIBED_TORRENT_PEX"                      // enable/disable torrent pex functionality. strconv.ParseBool
	TorrentAllowSeeding         = "RETROVIBED_TORRENT_ALLOW_SEEDING"            // enable/disable torrent allow the daemon to seed. strconv.ParseBool
	TorrentDownloadStats        = "RETROVIBED_TORRENT_DOWNLOAD_STATS_FREQUENCY" // adjust the frequency at which download stats are logged. time.Duration format.
	TorrentPrivateNetwork       = "RETROVIBED_TORRENT_PRIVATE"                  // specify that the torrent system should firewall to only private networks.
	TorrentDirectoryWatch       = "RETROVIBED_TORRENT_DIRECTORY_WATCH"          // specify the list of directories to watch for torrent files.
	TorrentVerifyFrequency      = "RETROVIBED_TORRENT_VERIFY_FREQUENCY"         // specify how frequently to check for torrents to verify.
	DHTPassive                  = "RETROVIBED_DHT_PASSIVE"                      // run the dht in passive mode, only answering queries instead of actively participating. strconv.ParseBool
	DHTLogging                  = "RETROVIBED_DHT_LOGGING"                      // enable dht info logging. strconv.ParseBool
	DHTDebug                    = "RETROVIBED_DHT_DEBUG"                        // enable dht debug logging, traces every dht method executed. strconv.ParseBool
	CommunityHost               = "RETROVIBED_COMMUNITY_HOST"                   // fqdn suffix used to build/parse hosted community urls, e.g. "community.retrovibe.space"
	SelfSignedHosts             = "RETROVIBED_SELF_SIGNED_HOSTS"                // list of hosts to add to the self signed certificate.
	DDiscFrequency              = "RETROVIBED_DDISC_ANNOUNCE_FREQUENCY"         // how frequently to announce partitions frequency.
	DDiscP2PLocate              = "RETROVIBED_DDISC_P2P_LOCATE"                 // enable the discovery of media from peers.
	DDiscIndexRatio             = "RETROVIBED_DDISC_INDEX_RATIO"                // what percentage of discovered media to attempt to index.
	DDiscBackgroundFrequency    = "RETROVIBED_DDISC_BACKGROUND_FREQUENCY"       // how frequently to push work into the queue.
	DDiscBackgroundWorkers      = "RETROVIBED_DDISC_BACKGROUND_WORKERS"         // number of identifying workers
	LoggingVerbosity            = "RETROVIBED_LOGGING_VERBOSITY"                // controls logging verbosity level
	Trace                       = "RETROVIBED_TRACE"                            // enable/disable recording a runtime trace for the entire run. strconv.ParseBool
	GDX                         = "RETROVIBED_GDX"                              // enable the gdx debug socket for this process. strconv.ParseBool
)

var v = sync.OnceValue(func() []byte {
	return []byte(envx.String(
		uuidx.NewV4().String(),
		JWTSharedSecret,
	))
})

func JWTSecret() []byte {
	return v()
}
