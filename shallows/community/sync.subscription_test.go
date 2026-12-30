package community

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestSyncPublishedContentItem(t *testing.T) {
	download := func(t *testing.T, q sqlx.Queryer, id string) {
		t.Helper()
		var d ddisc.Discovered
		require.NoError(t, ddisc.DiscoveredFindByID(t.Context(), q, id).Scan(&d))
		_, err := ddisc.DownloadInto(t.Context(), q, ddisc.DownloadTorrent(tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir()))), io.Discard, d, ddisc.AcquisitionStateDownloading)
		require.NoError(t, err)
	}

	t.Run("propagates description to the stored published content", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		pc := &deeppool.PublishedContent{
			Id:          uuidx.NewV7().String(),
			CommunityId: uuidx.NewV7().String(),
			MagnetUri:   "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33",
			Title:       "Test Title",
			Description: "a detailed description of the content",
		}

		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, pc, false))

		stored, err := sqlx.ScanOne(PublishedContentSearch(ctx, q, PublishedContentSearchBuilder().Where(PublishedContentQueryCommunityID(pc.CommunityId))))
		require.NoError(t, err)
		require.Equal(t, pc.Description, stored.Description)
	})

	t.Run("round-trips proto through the database unchanged", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		pc := &deeppool.PublishedContent{
			Id:            uuidx.NewV7().String(),
			CommunityId:   uuidx.NewV7().String(),
			MagnetUri:     "magnet:?xt=urn:btih:2beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a35",
			Title:         "Test Title",
			Description:   "a detailed description of the content",
			OauthGoogleId: uuidx.NewV7().String(),
			Bytes:         uint64(3 * bytesx.MiB),
			Mimetype:      "video/mp4",
		}

		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, pc, false))

		stored, err := sqlx.ScanOne(PublishedContentSearch(ctx, q, PublishedContentSearchBuilder().Where(PublishedContentQueryCommunityID(pc.CommunityId))))
		require.NoError(t, err)

		roundtripped := &deeppool.PublishedContent{}
		PublishedContentOptionFromDB(stored)(roundtripped)

		require.Equal(t, pc.CommunityId, roundtripped.CommunityId)
		require.Equal(t, pc.MagnetUri, roundtripped.MagnetUri)
		require.Equal(t, pc.Title, roundtripped.Title)
		require.Equal(t, pc.Description, roundtripped.Description)
		require.Equal(t, pc.OauthGoogleId, roundtripped.OauthGoogleId)
		require.Equal(t, pc.Bytes, roundtripped.Bytes)
		require.Equal(t, pc.Mimetype, roundtripped.Mimetype)
	})

	t.Run("stores items separately when multiple lack a local library association", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		communityID := uuidx.NewV7().String()

		pc1 := &deeppool.PublishedContent{
			Id:          uuidx.NewV7().String(),
			CommunityId: communityID,
			MagnetUri:   "magnet:?xt=urn:btih:3beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a36",
			Title:       "Test Title 1",
		}
		pc2 := &deeppool.PublishedContent{
			Id:          uuidx.NewV7().String(),
			CommunityId: communityID,
			MagnetUri:   "magnet:?xt=urn:btih:4beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a37",
			Title:       "Test Title 2",
		}

		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, pc1, false))
		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, pc2, false))

		var stored []PublishedContent
		require.NoError(t, sqlx.ScanInto(PublishedContentSearch(ctx, q, PublishedContentSearchBuilder().Where(PublishedContentQueryCommunityID(communityID))), &stored))
		require.Len(t, stored, 2, "items with distinct magnet URIs should be stored separately even without a local library association")
	})

	t.Run("records the content as available without creating a torrent", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		c := Community{ID: uuidx.NewV7().String(), Entropy: uuidx.NewV4().String()}
		pc := &deeppool.PublishedContent{
			Id:           uuidx.NewV7().String(),
			CommunityId:  c.ID,
			KnownMediaId: uuidx.NewV7().String(),
			MagnetUri:    "magnet:?xt=urn:btih:5beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a38&dn=lemmy.wasm",
			Title:        "lemmy.wasm",
			Mimetype:     mimex.RetrovibedPublishModule,
			Bytes:        128,
		}

		require.NoError(t, SyncPublishedContentItem(ctx, q, c, pc, false))
		require.Zero(t, sqltestx.Count(t, q, "SELECT COUNT(*) FROM torrents_metadata"))

		var d ddisc.Discovered
		require.NoError(t, ddisc.DiscoveredFindByID(ctx, q, pc.Id).Scan(&d))
		require.Equal(t, int32(ddisc.AcquisitionStateAvailable), d.AcquisitionState)
		require.Equal(t, pc.MagnetUri, d.URI)
		require.Equal(t, pc.Title, d.Title)
		require.Equal(t, pc.Mimetype, d.Mimetype)
		require.Equal(t, pc.KnownMediaId, d.KnownMediaID)
		require.Equal(t, pc.Bytes, d.Bytes)
		require.Equal(t, c.Entropy, d.Entropy)
		require.Equal(t, timex.Inf(), d.TombstonedAt)
		require.Equal(t, timex.Inf(), d.NextCheckAt, "there is nothing to identify")

		stored, err := sqlx.ScanOne(PublishedContentSearch(ctx, q, PublishedContentSearchBuilder().Where(PublishedContentQueryCommunityID(c.ID))))
		require.NoError(t, err)
		require.Equal(t, pc.KnownMediaId, stored.KnownMediaID)
	})

	t.Run("downloads publish modules as machinery the import can select", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		pc := &deeppool.PublishedContent{
			Id:          uuidx.NewV7().String(),
			CommunityId: uuidx.NewV7().String(),
			MagnetUri:   "magnet:?xt=urn:btih:6beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a39&dn=lemmy.wasm",
			Title:       "lemmy.wasm",
			Mimetype:    mimex.RetrovibedPublishModule,
		}
		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, pc, false))
		download(t, q, pc.Id)

		// the predicate PublishPluginTorrentImport selects on; a module that misses it never reaches publish.d.
		stored, err := sqlx.ScanOne(tracking.MetadataSearch(ctx, q, tracking.MetadataSearchBuilder().Where(tracking.MetadataQueryPublishModule())))
		require.NoError(t, err)
		require.NotEqual(t, timex.Inf(), stored.HiddenAt, "a publish module is not media")

		var d ddisc.Discovered
		require.NoError(t, ddisc.DiscoveredFindByID(ctx, q, pc.Id).Scan(&d))
		require.Equal(t, int32(ddisc.AcquisitionStateDownloading), d.AcquisitionState)
		require.False(t, d.Private, "shared with peers once downloaded")
	})

	t.Run("does not duplicate content already published from this device", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		communityID := uuidx.NewV7().String()
		magnet := "magnet:?xt=urn:btih:8beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a41&dn=hello.world.txt"

		// published locally, so it carries a real library id which deeppool never returns.
		local := NewPublishedContent(PublishedContent{
			CommunityID:  communityID,
			LibraryID:    uuidx.NewV7().String(),
			KnownMediaID: uuidx.Max().String(),
			MagnetURI:    magnet,
			Title:        "hello.world.txt",
		})
		require.NoError(t, PublishedContentInsertWithDefaults(ctx, q, local).Scan(&local))

		// deeppool preserves the id the content was published with.
		synced := &deeppool.PublishedContent{
			Id:          local.ID,
			CommunityId: communityID,
			MagnetUri:   magnet,
			Title:       "hello.world.txt",
		}
		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, synced, false))

		var stored []PublishedContent
		require.NoError(t, sqlx.ScanInto(PublishedContentSearch(ctx, q, PublishedContentSearchBuilder().Where(PublishedContentQueryCommunityID(communityID))), &stored))
		require.Len(t, stored, 1, "syncing back our own publication must not create a second row")
		require.Equal(t, local.ID, stored[0].ID)
	})

	t.Run("does not revive content tombstoned locally", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		communityID := uuidx.NewV7().String()
		magnet := "magnet:?xt=urn:btih:abeec7b5ea3f0fdbc95d0dd47f3c5bc275da8a43&dn=hello.world.txt"

		local := NewPublishedContent(PublishedContent{
			CommunityID:  communityID,
			LibraryID:    uuidx.NewV7().String(),
			KnownMediaID: uuidx.Max().String(),
			MagnetURI:    magnet,
			Title:        "hello.world.txt",
		})
		require.NoError(t, PublishedContentInsertWithDefaults(ctx, q, local).Scan(&local))

		// the delete has not reached deeppool yet, so a sync still lists the content.
		require.NoError(t, PublishedContentTombstone(ctx, q, local.ID).Scan(&local))
		require.NotEqual(t, timex.Inf(), local.TombstonedAt)

		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, &deeppool.PublishedContent{
			Id:          local.ID,
			CommunityId: communityID,
			MagnetUri:   magnet,
			Title:       "hello.world.txt",
		}, false))

		var stored PublishedContent
		require.NoError(t, PublishedContentFindByID(ctx, q, local.ID).Scan(&stored))
		require.NotEqual(t, timex.Inf(), stored.TombstonedAt, "a sync must not undo a tombstone")
		require.True(t, local.TombstonedAt.Equal(stored.TombstonedAt), "the earliest tombstone is kept")
	})

	t.Run("stores the same magnet separately in different communities", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		magnet := "magnet:?xt=urn:btih:9beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a42&dn=hello.world.txt"
		pc1 := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: uuidx.NewV7().String(), MagnetUri: magnet, Title: "hello.world.txt"}
		pc2 := &deeppool.PublishedContent{Id: uuidx.NewV7().String(), CommunityId: uuidx.NewV7().String(), MagnetUri: magnet, Title: "hello.world.txt"}

		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, pc1, false))
		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, pc2, false))

		for _, cid := range []string{pc1.CommunityId, pc2.CommunityId} {
			var stored []PublishedContent
			require.NoError(t, sqlx.ScanInto(PublishedContentSearch(ctx, q, PublishedContentSearchBuilder().Where(PublishedContentQueryCommunityID(cid))), &stored))
			require.Len(t, stored, 1)
		}
	})

	t.Run("repairs the mimetype of a row recorded before the mimetype was carried", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		pc := &deeppool.PublishedContent{
			Id:          uuidx.NewV7().String(),
			CommunityId: uuidx.NewV7().String(),
			MagnetUri:   "magnet:?xt=urn:btih:7beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a40&dn=noop.wasm",
			Title:       "noop.wasm",
			Mimetype:    mimex.RetrovibedPublishModule,
		}

		magnet, err := metainfo.ParseMagnetURI(pc.MagnetUri)
		require.NoError(t, err)

		// the row an earlier sync left behind, before the published mimetype was
		// carried onto it. downloading it is the only repair path a user has, so the
		// insert has to correct the existing row rather than leave it as media.
		stale := tracking.NewMetadata(new(int160.FromByteArray(magnet.InfoHash)), tracking.MetadataOptionFromMagnet(&magnet))
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, stale).Scan(&stale))
		require.Equal(t, mimex.Bittorrent, stale.Mimetype)
		require.Equal(t, timex.Inf(), stale.HiddenAt)

		require.NoError(t, SyncPublishedContentItem(ctx, q, Community{}, pc, false))
		download(t, q, pc.Id)

		var updated tracking.Metadata
		require.NoError(t, tracking.MetadataFindByID(ctx, q, stale.ID).Scan(&updated))
		require.Equal(t, mimex.RetrovibedPublishModule, updated.Mimetype)
		// a stale row is unhidden too, so the repair has to take the module out of
		// the media listings, not just make it installable.
		require.NotEqual(t, timex.Inf(), updated.HiddenAt)
	})
}

func TestSyncSubscriptions(t *testing.T) {
	t.Run("iterates community table without error", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		sub := Community{
			ID:                         uuidx.NewV7().String(),
			AccountID:                  uuidx.Nil().String(),
			Genres:                     uuidx.Nil().String(),
			SyncCursorPublishedContent: uuidx.Nil().String(),
			NextSyncAt:                 time.Now(),
		}
		require.NoError(t, CommunityInsertWithDefaults(ctx, q, sub).Scan(&sub))

		client := deeppool.NewPublished(httptestx.NewTestClient(func(req *http.Request) *http.Response {
			body, _ := json.Marshal(&deeppool.PublishedContentSearchResponse{})
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(string(body))),
				Header:     make(http.Header),
			}
		}))

		require.NoError(t, syncSubscriptions(ctx, q, backoffx.Constant(time.Hour), client))
	})

	t.Run("updates next_sync_at after syncing", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		before := time.Now().Add(-time.Hour)
		sub := Community{
			ID:                         uuidx.NewV7().String(),
			AccountID:                  uuidx.Nil().String(),
			Genres:                     uuidx.Nil().String(),
			SyncCursorPublishedContent: uuidx.Nil().String(),
			NextSyncAt:                 before,
		}
		require.NoError(t, CommunityInsertWithDefaults(ctx, q, sub).Scan(&sub))

		client := deeppool.NewPublished(httptestx.NewTestClient(func(req *http.Request) *http.Response {
			body, _ := json.Marshal(&deeppool.PublishedContentSearchResponse{})
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(string(body))),
				Header:     make(http.Header),
			}
		}))

		require.NoError(t, syncSubscriptions(ctx, q, backoffx.Constant(time.Hour), client))

		var updated Community
		require.NoError(t, CommunityFindByID(ctx, q, sub.ID).Scan(&updated))
		require.True(t, updated.NextSyncAt.After(time.Now()))
	})

	t.Run("does not refresh a community again within the backoff", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		sub := Community{
			ID:                         uuidx.NewV7().String(),
			AccountID:                  uuidx.Nil().String(),
			Genres:                     uuidx.Nil().String(),
			SyncCursorPublishedContent: uuidx.Nil().String(),
			NextSyncAt:                 time.Now().Add(-time.Hour),
		}
		require.NoError(t, CommunityInsertWithDefaults(ctx, q, sub).Scan(&sub))

		requests := 0
		client := deeppool.NewPublished(httptestx.NewTestClient(func(req *http.Request) *http.Response {
			requests++
			body, _ := json.Marshal(&deeppool.PublishedContentSearchResponse{})
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(string(body))),
				Header:     make(http.Header),
			}
		}))

		require.NoError(t, syncSubscriptions(ctx, q, backoffx.Constant(time.Hour), client))
		require.Equal(t, 1, requests)

		// second pass lands inside the backoff window, so the community must be skipped.
		require.NoError(t, syncSubscriptions(ctx, q, backoffx.Constant(time.Hour), client))
		require.Equal(t, 1, requests)
	})
}
