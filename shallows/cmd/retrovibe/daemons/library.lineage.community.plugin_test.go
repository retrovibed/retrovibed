package daemons

import (
	"testing"

	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/metainfo"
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

func TestLineageCommunityPlugin(t *testing.T) {
	t.Run("ignores the events of other mimetypes", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		// the worker has no database, anything past the mimetype check would panic.
		event, err := jsonx.Marshal(library.LineageEvent{CommunityID: uuidx.NewV7().String(), LineageID: uuidx.NewV7().String(), ID: uuidx.NewV7().String(), Mimetype: mimex.RetrovibedNeural})
		require.NoError(t, err)
		require.NoError(t, LineageCommunityPlugin{}.Message(ctx, event))
	})

	t.Run("rejects a message that is not an event", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		require.Error(t, LineageCommunityPlugin{}.Message(ctx, []byte("not json")))
	})

	t.Run("skips the older versions of the lineage before importing", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		cid, lineage := uuidx.NewV7().String(), uuidx.NewV7().String()
		older := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: lineage, Mimetype: mimex.RetrovibedModuleCommunity, Uri: "magnet:?xt=urn:btih:9beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a39", Title: "older"}
		newer := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: lineage, Mimetype: mimex.RetrovibedModuleCommunity, Uri: "magnet:?xt=urn:btih:abeec7b5ea3f0fdbc95d0dd47f3c5bc275da8a3a", Title: "newer"}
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

		event, err := jsonx.Marshal(library.LineageEvent{CommunityID: cid, LineageID: lineage, ID: newer.Id, Mimetype: mimex.RetrovibedModuleCommunity})
		require.NoError(t, err)
		require.NoError(t, LineageCommunityPlugin{db: q, plugindir: t.TempDir(), tvfs: fsx.DirVirtual(t.TempDir())}.Message(ctx, event))

		var md tracking.Metadata
		require.NoError(t, tracking.MetadataFindByID(ctx, q, stored[older.Id].ID).Scan(&md))
		require.False(t, md.ImportedAt.Equal(timex.Inf()), "the older version must be skipped")
		require.NoError(t, tracking.MetadataFindByID(ctx, q, stored[newer.Id].ID).Scan(&md))
		require.True(t, md.ImportedAt.Equal(timex.Inf()), "the newest version must stay importable")
	})
}
