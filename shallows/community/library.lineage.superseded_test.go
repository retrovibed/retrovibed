package community

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/stretchr/testify/require"
)

func TestLineageSuperseded(t *testing.T) {
	t.Run("tombstones the older versions of the lineage", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		cid, lineage := uuidx.NewV7().String(), uuidx.NewV7().String()
		older := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: lineage, Uri: "magnet:?xt=urn:btih:1beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a31", Title: "mediaid.onnx"}
		newer := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: lineage, Uri: "magnet:?xt=urn:btih:2beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a32", Title: "mediaid.onnx"}
		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, older, false))
		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, newer, false))

		event, err := jsonx.Marshal(library.LineageEvent{CommunityID: cid, LineageID: lineage, ID: newer.Id})
		require.NoError(t, err)
		require.NoError(t, NewLineageSuperseded(q).Message(ctx, event))

		var stored PublishedContent
		require.NoError(t, PublishedContentFindByID(ctx, q, older.Id).Scan(&stored))
		require.False(t, stored.TombstonedAt.Equal(timex.Inf()), "the older version must be tombstoned")
		require.NoError(t, PublishedContentFindByID(ctx, q, newer.Id).Scan(&stored))
		require.True(t, stored.TombstonedAt.Equal(timex.Inf()), "the newest version must stay live")
	})

	t.Run("an event for an older version never retires a newer one", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		cid, lineage := uuidx.NewV7().String(), uuidx.NewV7().String()
		older := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: lineage, Uri: "magnet:?xt=urn:btih:3beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33", Title: "mediaid.onnx"}
		newer := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: lineage, Uri: "magnet:?xt=urn:btih:4beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a34", Title: "mediaid.onnx"}
		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, older, false))
		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, newer, false))

		event, err := jsonx.Marshal(library.LineageEvent{CommunityID: cid, LineageID: lineage, ID: older.Id})
		require.NoError(t, err)
		require.NoError(t, NewLineageSuperseded(q).Message(ctx, event))

		var live []PublishedContent
		require.NoError(t, sqlx.ScanInto(PublishedContentSearch(ctx, q, PublishedContentSearchBuilder().Where(PublishedContentQueryLineage(cid, lineage))), &live))
		require.Len(t, live, 2)
		for _, pc := range live {
			require.True(t, pc.TombstonedAt.Equal(timex.Inf()))
		}
	})

	t.Run("leaves other lineages and the nil lineage alone", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		cid := uuidx.NewV7().String()
		other := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: uuidx.NewV7().String(), Uri: "magnet:?xt=urn:btih:5beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a35", Title: "other"}
		none := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, Uri: "magnet:?xt=urn:btih:6beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a36", Title: "none"}
		newest := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: cid, LineageId: uuidx.NewV7().String(), Uri: "magnet:?xt=urn:btih:7beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a37", Title: "newest"}
		for _, pc := range []*deeppool.PublishedContent{other, none, newest} {
			require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, pc, false))
		}

		for _, e := range []library.LineageEvent{
			{CommunityID: cid, LineageID: newest.LineageId, ID: newest.Id},
			{CommunityID: cid, LineageID: uuidx.Nil().String(), ID: newest.Id},
		} {
			event, err := jsonx.Marshal(e)
			require.NoError(t, err)
			require.NoError(t, NewLineageSuperseded(q).Message(ctx, event))
		}

		for _, id := range []string{other.Id, none.Id, newest.Id} {
			var stored PublishedContent
			require.NoError(t, PublishedContentFindByID(ctx, q, id).Scan(&stored))
			require.True(t, stored.TombstonedAt.Equal(timex.Inf()), id)
		}
	})
}
