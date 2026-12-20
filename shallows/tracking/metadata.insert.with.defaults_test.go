package tracking_test

import (
	"testing"

	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestMetadataInsertWithDefaults(t *testing.T) {
	t.Run("keeps a specific mimetype when the same torrent is recorded with the default mimetype", func(t *testing.T) {
		ctx := t.Context()
		q := sqltestx.Metadatabase(t)
		id := int160.Random()

		first := tracking.NewMetadata(
			new(id),
			tracking.MetadataOptionDescription("jamendo.wasm"),
			tracking.MetadataOptionMimetype(mimex.RetrovibedDiscoverySearch),
			tracking.MetadataOptionAutoHidden,
		)
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, first).Scan(&first))

		// a download initiated from a magnet link has no way to know the mimetype.
		second := tracking.NewMetadata(
			new(id),
			tracking.MetadataOptionDescription("jamendo.wasm"),
			tracking.MetadataOptionAutoHidden,
		)
		require.Equal(t, mimex.Bittorrent, second.Mimetype)
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, second).Scan(&second))

		require.Equal(t, first.ID, second.ID)
		require.Equal(t, mimex.RetrovibedDiscoverySearch, second.Mimetype)

		var stored tracking.Metadata
		require.NoError(t, tracking.MetadataFindByID(ctx, q, first.ID).Scan(&stored))
		require.Equal(t, mimex.RetrovibedDiscoverySearch, stored.Mimetype)
	})

	t.Run("replaces the default mimetype with a specific mimetype", func(t *testing.T) {
		ctx := t.Context()
		q := sqltestx.Metadatabase(t)
		id := int160.Random()

		first := tracking.NewMetadata(
			new(id),
			tracking.MetadataOptionDescription("jamendo.wasm"),
		)
		require.Equal(t, mimex.Bittorrent, first.Mimetype)
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, first).Scan(&first))

		second := tracking.NewMetadata(
			new(id),
			tracking.MetadataOptionDescription("jamendo.wasm"),
			tracking.MetadataOptionMimetype(mimex.RetrovibedDiscoverySearch),
		)
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, second).Scan(&second))

		require.Equal(t, first.ID, second.ID)
		require.Equal(t, mimex.RetrovibedDiscoverySearch, second.Mimetype)
	})

	t.Run("replaces a specific mimetype with a different specific mimetype", func(t *testing.T) {
		ctx := t.Context()
		q := sqltestx.Metadatabase(t)
		id := int160.Random()

		first := tracking.NewMetadata(
			new(id),
			tracking.MetadataOptionDescription("jamendo.wasm"),
			tracking.MetadataOptionMimetype(mimex.RetrovibedDiscoverySearch),
		)
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, first).Scan(&first))

		second := tracking.NewMetadata(
			new(id),
			tracking.MetadataOptionDescription("jamendo.wasm"),
			tracking.MetadataOptionMimetype(mimex.RetrovibedPublishModule),
		)
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, second).Scan(&second))

		require.Equal(t, mimex.RetrovibedPublishModule, second.Mimetype)
	})

	t.Run("a new torrent recorded with the default mimetype keeps it", func(t *testing.T) {
		ctx := t.Context()
		q := sqltestx.Metadatabase(t)

		md := tracking.NewMetadata(
			new(int160.Random()),
			tracking.MetadataOptionDescription("ubuntu.iso"),
		)
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, md).Scan(&md))

		require.Equal(t, mimex.Bittorrent, md.Mimetype)
	})
}
