package ddisc_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/autobind"
	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/james-lawrence/torrent/storage"
	"github.com/james-lawrence/torrent/torrenttest"
	"github.com/james-lawrence/torrent/torrenttestx"
	"github.com/retrovibed/retrovibed/retroapi/blockcache"
	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/torrentx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

// servesTorrent starts an httptest server serving a single, freshly built
// .torrent (private per the argument) at "/x.torrent" and returns its URL.
func servesTorrent(t *testing.T, private bool) string {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "content"), []byte("payload"), 0600))

	info := testx.Must(metainfo.NewFromPath(filepath.Join(dir, "content")))(t)
	info.Private = new(private)
	mi := metainfo.MetaInfo{InfoBytes: testx.Must(metainfo.Encode(info))(t)}
	encoded := testx.Must(metainfo.Encode(mi))(t)

	mux := http.NewServeMux()
	mux.HandleFunc("/x.torrent", httptestx.HandleIO(bytes.NewReader(encoded)))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv.URL + "/x.torrent"
}

func TestDownloadInto(t *testing.T) {
	t.Run("clears the default-private flag once a public torrent is actually resolved", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)
		importer := tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir()))

		uri := servesTorrent(t, false)
		d := ddisc.NewDiscoveredFromImport(&ddiscapi.Import{Uri: uri})
		require.True(t, d.Private, "an unresolved candidate must default to private")

		d, err := ddisc.DownloadInto(ctx, q, ddisc.NewDownloader(ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())), ddisc.DownloadTorrent(importer)), io.Discard, d, ddisc.AcquisitionStateDownloading)
		require.NoError(t, err)
		require.False(t, d.Private, "resolving a public torrent must clear the default")

		// the struct returned by DownloadInto is only as trustworthy
		// as what actually landed in ddisc_media - peers are only ever
		// filtered against that row, never against this in-memory value.
		require.EqualValues(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM ddisc_media WHERE id = ? AND private = false", d.ID))
	})

	t.Run("leaves an actually-private torrent private once resolved", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)
		importer := tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir()))

		uri := servesTorrent(t, true)
		d := ddisc.NewDiscoveredFromImport(&ddiscapi.Import{Uri: uri})
		require.True(t, d.Private)

		d, err := ddisc.DownloadInto(ctx, q, ddisc.NewDownloader(ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())), ddisc.DownloadTorrent(importer)), io.Discard, d, ddisc.AcquisitionStateDownloading)
		require.NoError(t, err)
		require.True(t, d.Private, "a BEP 27 private torrent must stay private after resolving")

		require.EqualValues(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM ddisc_media WHERE id = ? AND private = true", d.ID))
	})

	t.Run("describes the torrent as the candidate does", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		var md tracking.Metadata
		q := sqltestx.Metadatabase(t)
		entropy := uuidx.NewV4()
		d := ddisc.NewDiscoveredFromImport(
			&ddiscapi.Import{Uri: "magnet:?xt=urn:btih:0000000000000000000000000000000000000001", Title: "example", Bytes: 128},
			ddisc.DiscoveredOptionMimetype("audio/mpeg"),
			func(d *ddisc.Discovered) { d.Entropy = entropy.String() },
		)

		d, err := ddisc.DownloadInto(ctx, q, ddisc.DownloadTorrent(tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir()))), io.Discard, d, ddisc.AcquisitionStateDownloading)
		require.NoError(t, err)
		require.NoError(t, tracking.MetadataFindByID(ctx, q, torrentx.HashUID(new(int160.FromBytes(d.Infohash)))).Scan(&md))
		require.Equal(t, "audio/mpeg", md.Mimetype)
		require.Equal(t, "example", md.Description)
		require.EqualValues(t, 128, md.Bytes)
		require.Equal(t, md5x.FormatUUID(md5x.Digest(md.Infohash, entropy.Bytes())), md.EncryptionSeed)
	})

	t.Run("the resolved torrent actually downloads real bytes from a peer", func(t *testing.T) {
		// this exercises the whole pipeline for real: the .torrent bytes
		// URIImport fetches over HTTP are the same bytes a torrent.Client
		// needs to open and download the torrent, written to the same
		// rootstore layout tracking.Resume reads from (see
		// tracking.NewResumableMetadata) - not just parsed and discarded.
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		seedir := t.TempDir()
		mi, _, err := torrenttest.Random(seedir, 128*bytesx.KiB)
		require.NoError(t, err)

		seeder := torrenttestx.Client(
			t,
			autobind.NewLoopback(),
			torrent.NewMetadataCache(seedir),
			blockcache.NewTorrentFromVirtualFS(fsx.DirVirtual(seedir)),
		)
		defer seeder.Close()

		smd, err := torrent.NewFromInfo(mi, torrent.OptionStorage(storage.NewFile(seedir)))
		require.NoError(t, err)
		seederTorrent, _, err := seeder.Start(smd)
		require.NoError(t, err)
		require.NoError(t, torrent.Verify(ctx, seederTorrent))

		// serve the exact same metainfo a search plugin's tracker uri would.
		encoded := testx.Must(metainfo.Encode(metainfo.MetaInfo{InfoBytes: testx.Must(metainfo.Encode(mi))(t)}))(t)
		mux := http.NewServeMux()
		mux.HandleFunc("/x.torrent", httptestx.HandleIO(bytes.NewReader(encoded)))
		torrentSrv := httptest.NewServer(mux)
		defer torrentSrv.Close()

		root := fsx.DirVirtual(t.TempDir())
		leechdir := root.Path("torrent")
		require.NoError(t, fsx.MkDirs(0700, leechdir, root.Path("media")))

		importer := tracking.NewURIImport(q, http.DefaultClient, root)
		disc := ddisc.NewDiscoveredFromImport(&ddiscapi.Import{Uri: torrentSrv.URL + "/x.torrent"})

		disc, err = ddisc.DownloadInto(ctx, q, ddisc.NewDownloader(ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())), ddisc.DownloadTorrent(importer)), io.Discard, disc, ddisc.AcquisitionStateDownloading)
		require.NoError(t, err)
		require.False(t, disc.Private)

		var lmd tracking.Metadata
		require.NoError(t, tracking.MetadataFindByID(ctx, q, torrentx.HashUID(new(int160.FromBytes(disc.Infohash)))).Scan(&lmd))

		tstore := blockcache.NewTorrentFromVirtualFS(fsx.DirVirtual(leechdir))
		leecher := torrenttestx.Client(
			t,
			autobind.NewLoopback(),
			torrent.NewMetadataCache(leechdir),
			tstore,
		)
		defer leecher.Close()

		_, added, err := tracking.Resume(ctx, q, root, library.QueryCleanerNoop(), leecher, tstore, lmd, asyncx.NewWakeup(ctx), nil, torrent.TuneClientPeer(seeder), torrent.TuneNewConns)
		require.NoError(t, err)
		require.True(t, added)

		var completed tracking.Metadata
		require.Eventually(t, func() bool {
			require.NoError(t, tracking.MetadataFindByID(ctx, q, lmd.ID).Scan(&completed))
			return completed.CompletedAt.Before(time.Now())
		}, 15*time.Second, 100*time.Millisecond)

		require.EqualValues(t, mi.TotalLength(), completed.Downloaded, "the real bytes must actually have been pulled from the seeder, not just the metadata")
	})

	t.Run("downloads an http candidate straight into the library and marks it completed", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		payload := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, bytesx.KiB)...)
		mux := http.NewServeMux()
		mux.HandleFunc("/track", httptestx.HandleIO(bytes.NewReader(payload)))
		srv := httptest.NewServer(mux)
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		media := fsx.DirVirtual(t.TempDir())
		importer := tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir()))

		d := ddisc.NewDiscoveredFromImport(&ddiscapi.Import{
			Uri:     srv.URL + "/track",
			Uritype: mimex.HTTP,
			Title:   "artist - track",
		})
		placeholder := d.Infohash

		d, err := ddisc.DownloadInto(ctx, q, ddisc.NewDownloader(ddisc.DownloadHTTP(http.DefaultClient, media), ddisc.DownloadTorrent(importer)), io.Discard, d, ddisc.AcquisitionStateDownloading)
		require.NoError(t, err)
		require.Equal(t, placeholder, d.Infohash, "there is no torrent to resolve a real infohash from")
		require.True(t, d.Private, "there is no torrent info dict to clear the default private flag")

		require.Eventually(t, func() bool {
			return sqltestx.Count(t, q, "SELECT COUNT(*) FROM ddisc_media WHERE id = ? AND acquisition_state = ?", d.ID, int32(ddisc.AcquisitionStateCompleted)) == 1
		}, 15*time.Second, 50*time.Millisecond)

		require.EqualValues(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM library_metadata WHERE description = ? AND bytes = ?", "artist - track", len(payload)))
		require.EqualValues(t, 0, sqltestx.Count(t, q, "SELECT COUNT(*) FROM torrents_metadata"), "an http source has no torrent to record")
	})

	t.Run("records a recommendation without fetching when an http candidate is only available", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		var hits atomic.Int32
		mux := http.NewServeMux()
		mux.HandleFunc("/track", func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			_, _ = w.Write([]byte("payload"))
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		importer := tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir()))

		d := ddisc.NewDiscoveredFromImport(&ddiscapi.Import{
			Uri:     srv.URL + "/track",
			Uritype: mimex.HTTP,
			Title:   "artist - track",
		})

		d, err := ddisc.DownloadInto(ctx, q, ddisc.NewDownloader(ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())), ddisc.DownloadTorrent(importer)), io.Discard, d, ddisc.AcquisitionStateAvailable)
		require.NoError(t, err)

		require.EqualValues(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM ddisc_media WHERE id = ? AND acquisition_state = ?", d.ID, int32(ddisc.AcquisitionStateAvailable)))
		require.EqualValues(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM library_recommendations"))

		require.Never(t, func() bool {
			return hits.Load() > 0 || sqltestx.Count(t, q, "SELECT COUNT(*) FROM library_metadata") > 0
		}, 500*time.Millisecond, 50*time.Millisecond, "nothing may be downloaded until the user asks for it")
	})

	t.Run("returns the failure and stops reporting an http candidate as downloading when the fetch fails", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		hit := make(chan struct{}, 1)
		mux := http.NewServeMux()
		mux.HandleFunc("/track", func(w http.ResponseWriter, r *http.Request) {
			select {
			case hit <- struct{}{}:
			default:
			}
			http.Error(w, "gone", http.StatusNotFound)
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()

		q := sqltestx.Metadatabase(t)
		importer := tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir()))

		d := ddisc.NewDiscoveredFromImport(&ddiscapi.Import{
			Uri:     srv.URL + "/track",
			Uritype: mimex.HTTP,
			Title:   "artist - track",
		})

		d, err := ddisc.DownloadInto(ctx, q, ddisc.NewDownloader(ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())), ddisc.DownloadTorrent(importer)), io.Discard, d, ddisc.AcquisitionStateDownloading)
		require.Error(t, err, "the download runs before returning, its failure is the caller's")

		select {
		case <-hit:
		case <-time.After(15 * time.Second):
			t.Fatal("the candidate was never fetched")
		}

		require.Never(t, func() bool {
			return sqltestx.Count(t, q, "SELECT COUNT(*) FROM ddisc_media WHERE id = ? AND acquisition_state = ?", d.ID, int32(ddisc.AcquisitionStateCompleted)) > 0 ||
				sqltestx.Count(t, q, "SELECT COUNT(*) FROM library_metadata") > 0
		}, 500*time.Millisecond, 50*time.Millisecond)
		require.EqualValues(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM ddisc_media WHERE id = ? AND acquisition_state = ?", d.ID, int32(ddisc.AcquisitionStateAvailable)))
	})
}
