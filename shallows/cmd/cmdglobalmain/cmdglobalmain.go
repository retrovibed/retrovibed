package cmdglobalmain

import (
	"context"
	"fmt"
	"log"
	"math"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/alecthomas/kong"
	"github.com/egdaemon/gdx"
	"github.com/egdaemon/gdx/konggdx"
	"github.com/retrovibed/retrovibed/retroapi/debugx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/rendezvous"
	"github.com/retrovibed/retrovibed/retroapi/userx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdcommunity"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdddisc"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdetl"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdlibrary"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdmedia"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdmeta"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdtorrent"
	"github.com/retrovibed/retrovibed/shallows/cmd/retrovibe/daemons"
	"github.com/retrovibed/retrovibed/shallows/internal/env"
	"github.com/retrovibed/retrovibed/shallows/internal/envx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/willabides/kongplete"
	"golang.zx2c4.com/wireguard/device"

	_ "github.com/benbjohnson/immutable"
)

func Hostname() string {
	return stringsx.First(errorsx.Zero(os.Hostname()), "localhost")
}

func Username() string {
	u := userx.CurrentUserOrDefault(userx.Zero())
	return stringsx.First(u.Name, u.Username, u.Uid)
}

// Main runs the cli, returning any error instead of exiting the process so it can be embedded.
func Main(mctx context.Context, args ...string) (err error) {
	var shellcli struct {
		cmdopts.Global
		cmdopts.TLSConfig
		cmdopts.PeerID
		cmdopts.SSHID
		cmdopts.Endpoint
		cmdopts.Trace
		cmdopts.GDX
		Version   cmdopts.Version        `cmd:"" help:"display versioning information"`
		Identity  cmdmeta.Identity       `cmd:"" help:"identity management commands"`
		Cloud     cmdmeta.Cloud          `cmd:"" name:"cloud" help:"retrovibe.space cloud service commands"`
		U12t      cmdmeta.Usermanagement `cmd:"" name:"u12t" help:"user management commands"`
		Device    cmdmeta.Device         `cmd:"" name:"device" help:"manage known devices/peer daemons"`
		Meta      cmdmeta.Meta           `cmd:"" name:"meta" help:"metadata database management commands"`
		DB        cmdmeta.DB             `cmd:"" name:"db" help:"sql shell on the database (cache attached as cache)"`
		Media     cmdmedia.Commands      `cmd:"" help:"media metadata management (import/export)"`
		Library   cmdlibrary.Commands    `cmd:"" help:"manage your media library"`
		Torrent   cmdtorrent.Commands    `cmd:"" help:"torrent commands"`
		Community cmdcommunity.Commands  `cmd:"" help:"community commands"`
		Ddisc     cmdddisc.Commands      `cmd:"" help:"media discovery commands, used to manage discovery of media"`
		ETL       cmdetl.Commands        `cmd:"" help:"etl commands for processing jsonl through llm endpoints"`
		Gdx       konggdx.Commands       `cmd:"" help:"pull profiles/traces from a running eg debug socket"`
		Daemon    daemons.Command        `cmd:"" help:"run the backend daemon"`
		Console   cmdopts.CmdExec        `cmd:"" help:"open the retrovibe console (ui)" default:"withargs"`
	}

	var (
		ctx *kong.Context
	)

	gdxpath := filepath.Join(filepath.Dir(gdx.AutoSocket()), fmt.Sprintf("gdx.%d.socket", os.Getpid()))
	shellcli.Context, shellcli.Shutdown = context.WithCancel(mctx)
	shellcli.Cleanup = &sync.WaitGroup{}
	shellcli.Console = cmdopts.NewCmdExec("retrovibe")
	// ensure the context is always released, otherwise the signal/gdx goroutines leak across restarts.
	defer shellcli.Shutdown()

	log.SetFlags(log.Lshortfile | log.LUTC | log.Ltime)
	log.SetPrefix(fmt.Sprintf("%d ", os.Getpid()))

	log.Println("wireguard preallocated buffers per pool", device.PreallocatedBuffersPerPool)
	debugx.Println("jwt checksum", md5x.FormatUUID(md5x.Digest(env.JWTSecret())))

	go cmdopts.Cleanup(shellcli.Context, shellcli.Shutdown, shellcli.Cleanup, os.Kill, os.Interrupt, syscall.SIGTERM)(func() {
		log.Println("waiting for systems to shutdown")
	})

	tsstarted := time.Now().UTC()
	parser := kong.Must(
		&shellcli,
		kong.Name(userx.DefaultRelRoot()),
		kong.Description("daemon"),
		kong.Vars{
			"vars_private_key":                  env.PrivateKeyPath(),
			"vars_user_configuration_directory": userx.DefaultConfigDir(userx.DefaultRelRoot()),
			"vars_user_cache_directory":         userx.DefaultCacheDirectory(userx.DefaultRelRoot()),
			"vars_date_started":                 tsstarted.UTC().Format(time.DateOnly),
			"vars_timestamp_started":            tsstarted.UTC().Format(time.RFC3339),
			"vars_random_seed":                  uuidx.NewV4().String(),
			"vars_cores":                        strconv.Itoa(runtime.GOMAXPROCS(0)),
			"vars_limit_max":                    strconv.FormatInt(math.MaxInt64, 10),
			"vars_downloads_directory":          userx.DefaultDownloadDirectory(),
			"vars_media_directory":              env.MediaDir(),
			"vars_ddisc_partition_seed":         rendezvous.DefaultPartitionSeed,
			"vars_ddisc_partition_count":        strconv.FormatUint(uint64(rendezvous.DefaultPartitionCount), 10),
			"env_http_endpoint":                 env.Endpoint,
			"env_mdns_advertise":                env.MDNSAdvertise,
			"env_mdns_discovery":                env.MDNSDiscovery,
			"env_auto_bootstrap":                env.AutoBootstrap,
			"env_auto_discovery":                env.AutoDiscovery,
			"env_auto_peertube":                 env.AutoPeerTube,
			"env_auto_apple_podcasts":           env.AutoApplePodcasts,
			"env_auto_openverse":                env.AutoOpenverse,
			"env_openverse_client_id":           env.OpenverseClientID,
			"env_openverse_client_secret":       env.OpenverseClientSecret,
			"env_auto_subscriptions":            env.AutoSubscriptions,
			"env_peertube_domain":               env.PeerTubeDomain,
			"env_self_signed_hosts":             env.SelfSignedHosts,
			"env_daemon_socket":                 env.DaemonSocket,
			"env_torrent_port":                  env.TorrentPort,
			"env_torrent_private":               env.TorrentPrivateNetwork,
			"env_torrent_public_trackers":       env.TorrentPublicTrackers,
			"env_torrent_public_trackers_uri":   env.TorrentPublicTrackersURI,
			"env_torrent_ipv4":                  env.TorrentPublicIP4,
			"env_torrent_ipv6":                  env.TorrentPublicIP6,
			"env_torrent_directory_watch":       env.TorrentDirectoryWatch,
			"env_torrent_logging":               env.TorrentLogging,
			"env_torrent_debug":                 env.TorrentDebug,
			"env_dht_logging":                   env.DHTLogging,
			"env_dht_debug":                     env.DHTDebug,
			"env_discovery_index_ratio":         env.DDiscIndexRatio,
			"env_discovery_p2p_locate":          env.DDiscP2PLocate,
			"env_auto_identify_media":           env.AutoIdentifyMedia,
			"env_auto_locate_media":             env.AutoLocateMedia,
			"env_auto_archive":                  env.AutoArchive,
			"env_auto_backup":                   env.AutoBackup,
			"env_backup_frequency":              env.BackupFrequency,
			"env_auto_reclaim":                  env.AutoReclaim,
			"env_trace":                         env.Trace,
			"env_gdx":                           env.GDX,
			"vars_gdx_socket":                   gdxpath,
			"vars_exec_cwd":                     envx.String(".", "APPRUN_RUNTIME"),
			"vars_gdx_default_output":           "-",
		},
		kong.UsageOnError(),
		kong.Bind(
			&shellcli.TLSConfig,
			&shellcli.Global,
			&shellcli.PeerID,
			&shellcli.SSHID,
			&shellcli.Endpoint,
			&shellcli.GDX,
		),
		kong.BindTo(shellcli.Context, (*context.Context)(nil)),
		kong.BindTo(os.Stdin, (*cmdopts.Stdin)(nil)),
		kong.BindTo(os.Stdout, (*cmdopts.Stdout)(nil)),
		kong.BindTo(cmdopts.DeeppoolClientDefault{SSHID: &shellcli.SSHID, Global: &shellcli.Global}, (*cmdopts.DeeppoolClient)(nil)),
		kong.TypeMapper(reflect.TypeOf(&net.IP{}), kong.MapperFunc(cmdopts.ParseIP)),
		kong.TypeMapper(reflect.TypeOf(&net.TCPAddr{}), kong.MapperFunc(cmdopts.ParseTCPAddr)),
		kong.TypeMapper(reflect.TypeOf([]*net.TCPAddr(nil)), kong.MapperFunc(cmdopts.ParseTCPAddrArray)),
		kong.NamedMapper("durationinf", kong.MapperFunc(cmdopts.ParseDurationInf)),
		kong.NamedMapper("timestampinf", kong.MapperFunc(cmdopts.ParseTimestampInf)),
		kong.NamedMapper("envvar", kong.MapperFunc(cmdopts.ParseEnviron)),
	)

	// Run kongplete.Complete to handle completion requests
	kongplete.Complete(parser)

	if ctx, err = parser.Parse(args); err != nil {
		return err
	}
	defer shellcli.Trace.Close() // nolint: staticcheck

	if err = errorsx.LogErr(ctx.Run()); err != nil {
		shellcli.Shutdown()
	}

	shellcli.Cleanup.Wait()
	debugx.Println("system cleanup completed")
	return err
}
