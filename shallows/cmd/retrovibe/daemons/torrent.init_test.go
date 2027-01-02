package daemons

import (
	"context"
	"database/sql"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/autobind"
	"github.com/james-lawrence/torrent/dht"
	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/james-lawrence/torrent/storage"
	"github.com/james-lawrence/torrent/torrenttest"
	"github.com/james-lawrence/torrent/torrenttestx"
	"github.com/retrovibed/retrovibed/retroapi/blockcache"
	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/cachex"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sshx"
	"github.com/retrovibed/retrovibed/shallows/internal/torrentx"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func newTestTorrenting(t *testing.T, q *sql.DB) _torrenting {
	t.Helper()
	signer, err := sshx.SignerFromGenerator(sshx.UnsafeNewKeyGen())
	require.NoError(t, err)

	rootstore := fsx.DirVirtual(t.TempDir())
	require.NoError(t, fsx.MkDirs(0700, rootstore.Path("torrent")))
	vfs := fsx.DirVirtual(t.TempDir())
	tstore := blockcache.NewTorrentFromVirtualFS(vfs)

	ring, err := meta.NewRing(t.Context(), t.TempDir(), meta.WireguardRingDistribution, q)
	require.NoError(t, err)

	return _torrenting{
		pub:              asyncx.NewWakeup(t.Context()),
		resume:           asyncx.NewWakeup(t.Context()),
		cond:             sync.NewCond(&sync.Mutex{}),
		cfgpath:          rootstore.Path("torrent.cfg"),
		dhtcfgpath:       rootstore.Path("dht.cfg"),
		discoverycfgpath: rootstore.Path("discovery.cfg"),
		ddiscidpath:      rootstore.Path("ddisc.id"),
		peercachepath:    rootstore.Path("torrent.peers"),
		machineid:        "test-machine-id",
		ring:             ring,
		db:               q,
		id:               signer,
		rootstore:        rootstore,
		mediastore:       vfs,
		tvfs:             vfs,
		tstore:           tstore,
		_tclient:         &atomic.Pointer[torrent.Client]{},
		_trackers:        &cachex.Ptr[[]string]{},
		_trackerpool:     torrentx.TrackersURI(),
		_dhts:            &atomic.Pointer[dht.Server]{},
		_discovery:       &atomic.Pointer[ddisc.Snapshot]{},
	}
}

func TestInit(t *testing.T) {
	t.Run("resumes in-progress torrent after repeated Init calls", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)

		signer, err := sshx.SignerFromGenerator(sshx.UnsafeNewKeyGen())
		require.NoError(t, err)

		rootstore := fsx.DirVirtual(t.TempDir())
		require.NoError(t, fsx.MkDirs(0700, rootstore.Path("torrent")))
		vfs := fsx.DirVirtual(t.TempDir())
		tstore := blockcache.NewTorrentFromVirtualFS(vfs)

		seedir := t.TempDir()
		mcache := torrent.NewMetadataCache(seedir)
		info, _, err := torrenttest.Random(seedir, 128*bytesx.KiB)
		require.NoError(t, err)
		torrentMD, err := torrent.NewFromInfo(info, torrent.OptionStorage(storage.NewFile(seedir)))
		require.NoError(t, err)
		require.NoError(t, mcache.Write(torrentMD))

		seeder := torrenttestx.Client(t, autobind.NewLoopback(), mcache, storage.NewFile(seedir))
		defer seeder.Close()
		_, _, err = seeder.Start(torrentMD)
		require.NoError(t, err)

		infoBytes := testx.Must(metainfo.Encode(info))(t)
		infohash := int160.New(infoBytes)

		// insert as initiated and incomplete
		md := tracking.NewMetadata(
			&infohash,
			tracking.MetadataOptionInitiate,
			tracking.MetadataOptionBytes(info.TotalLength()),
			tracking.MetadataOptionDownloaded(0),
		)
		require.NoError(t, tracking.MetadataInsertWithDefaults(t.Context(), q, md).Scan(&md))

		ring, err := meta.NewRing(t.Context(), t.TempDir(), meta.WireguardRingDistribution, q)
		require.NoError(t, err)

		tr := _torrenting{
			pub:           asyncx.NewWakeup(t.Context()),
			resume:        asyncx.NewWakeup(t.Context()),
			cond:          sync.NewCond(&sync.Mutex{}),
			cfgpath:       rootstore.Path("torrent.cfg"),
			ddiscidpath:   rootstore.Path("ddisc.id"),
			peercachepath: rootstore.Path("torrent.peers"),
			machineid:     "test-machine-id",
			ring:          ring,
			db:            q,
			id:            signer,
			rootstore:     rootstore,
			mediastore:    vfs,
			tvfs:          vfs,
			tstore:        tstore,
			_tclient:      &atomic.Pointer[torrent.Client]{},
			_trackers:     &cachex.Ptr[[]string]{},
			_trackerpool:  torrentx.TrackersURI(),
			_dhts:         &atomic.Pointer[dht.Server]{},
			_discovery:    &atomic.Pointer[ddisc.Snapshot]{},
		}

		cfg := AutoTorrentSettings(&TorrentSettings{
			Resumable: true,
		})
		disc := &DiscoverySettings{}
		dhtcfg := &DHTSettings{}

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		noop := func(e error) {
			require.NoError(t, err)
		}

		startAndRead := func(c *torrent.Client) {
			dl, _, err := c.Start(torrentMD, torrent.TuneClientPeer(seeder), torrent.TuneNewConns)
			require.NoError(t, err)
			r := torrent.NewReader(dl)
			defer r.Close()
			buf := make([]byte, 1)
			_, err = io.ReadFull(r, buf)
			require.NoError(t, err)
		}

		// first Init - can start and download
		require.NoError(t, tr.Init(ctx, noop, cfg, dhtcfg, disc))
		startAndRead(tr._tclient.Load())

		// second Init (simulates reload) - new client, torrent resumes
		require.NoError(t, tr.Init(ctx, noop, cfg, dhtcfg, disc))
		startAndRead(tr._tclient.Load())
	})

	t.Run("no client is created while the network is unavailable", func(t *testing.T) {
		var wg meta.Wireguard
		q := sqltestx.Metadatabase(t)
		tr := newTestTorrenting(t, q)

		require.NoError(t, meta.WireguardInsertWithDefaults(t.Context(), q, meta.NewWireguard(uuidx.NewV4().String())).Scan(&wg))
		require.NoError(t, meta.WireguardTouch(t.Context(), q, wg.ID, uint32(meta.WireguardRingDistribution)).Scan(&wg))

		dir := fsx.DirVirtual(t.TempDir())
		require.NoError(t, os.WriteFile(dir.Path(wg.ID), []byte("not a wireguard configuration"), 0600))

		var err error
		tr.ring, err = meta.NewRing(t.Context(), dir.Path(), meta.WireguardRingDistribution, q)
		require.NoError(t, err)

		require.Error(t, tr.Init(t.Context(), func(error) {}, AutoTorrentSettings(&TorrentSettings{}), &DHTSettings{}, &DiscoverySettings{}))
		require.Nil(t, tr._tclient.Load())
	})

	t.Run("creates a valid client when Resumable is false", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)
		tr := newTestTorrenting(t, q)

		cfg := AutoTorrentSettings(&TorrentSettings{Resumable: false})
		disc := &DiscoverySettings{}
		dhtcfg := &DHTSettings{}

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		noop := func(e error) { require.NoError(t, e) }

		require.NoError(t, tr.Init(ctx, noop, cfg, dhtcfg, disc))
		require.NotNil(t, tr._tclient.Load())
	})

	t.Run("re-init replaces the previous client", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)
		tr := newTestTorrenting(t, q)

		cfg := AutoTorrentSettings(&TorrentSettings{})
		disc := &DiscoverySettings{}
		dhtcfg := &DHTSettings{}

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		noop := func(e error) { require.NoError(t, e) }

		require.NoError(t, tr.Init(ctx, noop, cfg, dhtcfg, disc))
		first := tr._tclient.Load()
		require.NotNil(t, first)

		require.NoError(t, tr.Init(ctx, noop, cfg, dhtcfg, disc))
		second := tr._tclient.Load()
		require.NotNil(t, second)
		require.NotSame(t, first, second)
	})

	t.Run("dht is served when not passive", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)
		tr := newTestTorrenting(t, q)

		cfg := AutoTorrentSettings(&TorrentSettings{})
		dhtcfg := &DHTSettings{Passive: false}
		disc := &DiscoverySettings{}

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		noop := func(e error) { require.NoError(t, e) }

		require.NoError(t, tr.Init(ctx, noop, cfg, dhtcfg, disc))
		require.NotNil(t, tr._tclient.Load())
		require.True(t, tr._dhts.Load().Available())
	})

	t.Run("dht is not served when passive", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)
		tr := newTestTorrenting(t, q)

		cfg := AutoTorrentSettings(&TorrentSettings{})
		dhtcfg := &DHTSettings{Passive: true}
		disc := &DiscoverySettings{}

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		noop := func(e error) { require.NoError(t, e) }

		require.NoError(t, tr.Init(ctx, noop, cfg, dhtcfg, disc))
		require.NotNil(t, tr._tclient.Load())
		require.False(t, tr._dhts.Load().Available())
	})

	t.Run("creates a valid client when Firewalled is true", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)
		tr := newTestTorrenting(t, q)

		cfg := AutoTorrentSettings(&TorrentSettings{Firewalled: true})
		disc := &DiscoverySettings{}
		dhtcfg := &DHTSettings{}

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		noop := func(e error) { require.NoError(t, e) }

		require.NoError(t, tr.Init(ctx, noop, cfg, dhtcfg, disc))
		require.NotNil(t, tr._tclient.Load())
	})
}
