package daemons

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/james-lawrence/torrent/storage"
	"github.com/retrovibed/retrovibed/retroapi/blockcache"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestLineageNeural(t *testing.T) {
	t.Run("ignores the events of other mimetypes", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		// the worker has no database, anything past the mimetype check would panic.
		event, err := jsonx.Marshal(library.LineageEvent{CommunityID: uuidx.NewV7().String(), LineageID: uuidx.NewV7().String(), ID: uuidx.NewV7().String(), Mimetype: mimex.RetrovibedMediaArchive})
		require.NoError(t, err)
		require.NoError(t, LineageNeural{}.Message(ctx, event))
	})

	t.Run("rejects a message that is not an event", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		require.Error(t, LineageNeural{}.Message(ctx, []byte("not json")))
	})

	t.Run("skips the older versions of the lineage before importing", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		cid, lineage := uuidx.NewV7().String(), uuidx.NewV7().String()
		older := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: lineage, Mimetype: mimex.RetrovibedNeural, Uri: "magnet:?xt=urn:btih:9beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a39", Title: "older"}
		newer := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: lineage, Mimetype: mimex.RetrovibedNeural, Uri: "magnet:?xt=urn:btih:abeec7b5ea3f0fdbc95d0dd47f3c5bc275da8a3a", Title: "newer"}
		require.NoError(t, community.SyncPublishedContentItem(ctx, q, community.Community{}, older, false))
		require.NoError(t, community.SyncPublishedContentItem(ctx, q, community.Community{}, newer, false))

		stored := map[string]tracking.Metadata{}
		for _, pc := range []*deeppool.PublishedContent{older, newer} {
			magnet, err := metainfo.ParseMagnetURI(pc.Uri)
			require.NoError(t, err)
			md := tracking.NewMetadata(new(int160.FromByteArray(magnet.InfoHash)), tracking.MetadataOptionFromMagnet(&magnet))
			require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, md).Scan(&md))
			stored[pc.Id] = md
		}

		event, err := jsonx.Marshal(library.LineageEvent{CommunityID: cid, LineageID: lineage, ID: newer.Id, Mimetype: mimex.RetrovibedNeural})
		require.NoError(t, err)
		require.NoError(t, LineageNeural{db: q, neuraldir: t.TempDir(), tvfs: fsx.DirVirtual(t.TempDir())}.Message(ctx, event))

		var md tracking.Metadata
		require.NoError(t, tracking.MetadataFindByID(ctx, q, stored[older.Id].ID).Scan(&md))
		require.False(t, md.ImportedAt.Equal(timex.Inf()), "the older version must be skipped")
		require.NoError(t, tracking.MetadataFindByID(ctx, q, stored[newer.Id].ID).Scan(&md))
		require.True(t, md.ImportedAt.Equal(timex.Inf()), "the newest version must stay importable")
	})

	t.Run("replaces the weights on disk with the newest version", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		seedir := t.TempDir()
		tvfs := fsx.DirVirtual(seedir)
		tstore := blockcache.NewTorrentFromVirtualFS(tvfs)
		mdcache := torrent.NewMetadataCache(seedir)
		neuraldir := t.TempDir()

		// the weights of the version which is currently installed.
		installed := bytes.Repeat([]byte{0x01}, 4096)
		require.NoError(t, os.WriteFile(filepath.Join(neuraldir, "mediaid.onnx"), installed, 0600))

		cid, lineage := uuidx.NewV7().String(), uuidx.NewV7().String()
		versions := []struct {
			content []byte
			pc      *deeppool.PublishedContent
			md      tracking.Metadata
		}{
			{content: bytes.Repeat([]byte{0x02}, 4096)},
			{content: bytes.Repeat([]byte{0x03}, 8192)},
		}

		for i := range versions {
			contentdir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(contentdir, "mediaid.onnx"), versions[i].content, 0600))

			info, err := metainfo.NewFromPath(contentdir)
			require.NoError(t, err)

			md, err := torrent.NewFromInfo(info, torrent.OptionStorage(storage.NewFile(contentdir)))
			require.NoError(t, err)
			require.NoError(t, mdcache.Write(md))

			cache, err := blockcache.NewDirectoryCache(storage.InfoHashPathMaker(seedir, md.ID, info, nil))
			require.NoError(t, err)
			_, err = cache.WriteAt(versions[i].content, 0)
			require.NoError(t, err)

			versions[i].md = tracking.NewMetadata(
				new(md.ID),
				tracking.MetadataOptionFromInfo(info),
				tracking.MetadataOptionMimetype(mimex.RetrovibedNeural),
				tracking.MetadataOptionCompleted,
				tracking.MetadataOptionDescription("mediaid.onnx"),
			)
			require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, versions[i].md).Scan(&versions[i].md))

			versions[i].pc = &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: lineage, Mimetype: mimex.RetrovibedNeural, Uri: "magnet:?xt=urn:btih:" + md.ID.String(), Title: "mediaid.onnx"}
			require.NoError(t, community.SyncPublishedContentItem(ctx, q, community.Community{}, versions[i].pc, false))
		}

		newest := versions[1]
		event, err := jsonx.Marshal(library.LineageEvent{CommunityID: cid, LineageID: lineage, ID: newest.pc.Id, Mimetype: mimex.RetrovibedNeural})
		require.NoError(t, err)
		require.NoError(t, LineageNeural{db: q, neuraldir: neuraldir, tvfs: tvfs, tstore: tstore}.Message(ctx, event))

		written, err := os.ReadFile(filepath.Join(neuraldir, "mediaid.onnx"))
		require.NoError(t, err)
		require.Equal(t, newest.content, written)

		var md tracking.Metadata
		require.NoError(t, tracking.MetadataFindByID(ctx, q, newest.md.ID).Scan(&md))
		require.False(t, md.ImportedAt.Equal(timex.Inf()), "the newest version must be marked imported")
	})
}
