package daemons_test

import (
	"testing"

	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/cmd/retrovibe/daemons"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestLineageSkipOlder(t *testing.T) {
	t.Run("marks the older versions imported and leaves the newest", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		cid, lineage := uuidx.NewV7().String(), uuidx.NewV7().String()
		older := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: lineage, Uri: "magnet:?xt=urn:btih:9beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a39", Title: "mediaid.onnx"}
		newer := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: lineage, Uri: "magnet:?xt=urn:btih:abeec7b5ea3f0fdbc95d0dd47f3c5bc275da8a3a", Title: "mediaid.onnx"}
		require.NoError(t, community.SyncPublishedContentItem(ctx, q, community.Community{}, older, false))
		require.NoError(t, community.SyncPublishedContentItem(ctx, q, community.Community{}, newer, false))

		stored := map[string]tracking.Metadata{}
		for _, pc := range []*deeppool.PublishedContent{older, newer} {
			magnet, err := metainfo.ParseMagnetURI(pc.Uri)
			require.NoError(t, err)
			md := tracking.NewMetadata(new(int160.FromByteArray(magnet.InfoHash)), tracking.MetadataOptionFromMagnet(&magnet))
			require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, md).Scan(&md))
			require.True(t, md.ImportedAt.Equal(timex.Inf()))
			stored[pc.Id] = md
		}

		require.NoError(t, daemons.LineageSkipOlder(ctx, q, library.LineageEvent{CommunityID: cid, LineageID: lineage, ID: newer.Id}))

		var md tracking.Metadata
		require.NoError(t, tracking.MetadataFindByID(ctx, q, stored[older.Id].ID).Scan(&md))
		require.False(t, md.ImportedAt.Equal(timex.Inf()), "the older version must be skipped")
		require.NoError(t, tracking.MetadataFindByID(ctx, q, stored[newer.Id].ID).Scan(&md))
		require.True(t, md.ImportedAt.Equal(timex.Inf()), "the newest version must stay importable")
	})

	t.Run("ignores older versions whose torrent is unknown and the nil lineage", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		cid, lineage := uuidx.NewV7().String(), uuidx.NewV7().String()
		older := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: lineage, Uri: "magnet:?xt=urn:btih:bbeec7b5ea3f0fdbc95d0dd47f3c5bc275da8a3b", Title: "mediaid.onnx"}
		require.NoError(t, community.SyncPublishedContentItem(ctx, q, community.Community{}, older, false))

		require.NoError(t, daemons.LineageSkipOlder(ctx, q, library.LineageEvent{CommunityID: cid, LineageID: lineage, ID: uuidx.NewV7().String()}))
		require.NoError(t, daemons.LineageSkipOlder(ctx, q, library.LineageEvent{CommunityID: cid, LineageID: uuidx.Nil().String(), ID: uuidx.NewV7().String()}))
	})
}
