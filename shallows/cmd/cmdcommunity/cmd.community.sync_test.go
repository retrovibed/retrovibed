package cmdcommunity

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/stretchr/testify/require"
)

func TestCommunitySync(t *testing.T) {
	t.Run("syncs published content from deeppool", func(t *testing.T) {
		ctx, cancel := testx.Context(t)
		defer cancel()

		db := sqltestx.Metadatabase(t)
		defer db.Close()

		communityID := uuidx.NewV7().String()
		knownMediaID := uuidx.NewV7().String()
		publishedContentID := uuidx.NewV7().String()
		libraryID := uuidx.NewV7().String()

		var pc deeppool.PublishedContent
		require.NoError(t, testx.Fake(&pc, func(p *deeppool.PublishedContent) {
			p.Id = publishedContentID
			p.CommunityId = communityID
			p.KnownMediaId = knownMediaID
			p.MagnetUri = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33&dn=testfile.txt"
			p.LibraryId = libraryID
			p.OauthGoogleId = uuidx.Nil().String()
			p.LineageId = uuidx.Nil().String()
		}))

		err := community.SyncPublishedContentItem(ctx, db, community.Community{ID: communityID}, &pc, false)
		require.NoError(t, err)

		require.Zero(t, errorsx.Zero(sqlx.Count(ctx, db, "SELECT COUNT(*) FROM torrents_metadata")))

		var d ddisc.Discovered
		require.NoError(t, ddisc.DiscoveredFindByID(ctx, db, publishedContentID).Scan(&d))
		require.Equal(t, pc.Title, d.Title)
		require.EqualValues(t, 0x0b, d.Infohash[0])
		require.EqualValues(t, 0xee, d.Infohash[1])
		require.EqualValues(t, 0xc7, d.Infohash[2])

		require.Equal(t, 1, errorsx.Zero(sqlx.Count(ctx, db, "SELECT COUNT(*) FROM published_content")))
	})

	t.Run("syncs multiple published items", func(t *testing.T) {
		ctx, cancel := testx.Context(t)
		defer cancel()

		db := sqltestx.Metadatabase(t)
		defer db.Close()

		communityID := uuidx.NewV7().String()

		magnets := []string{
			"magnet:?xt=urn:btih:1111111111111111111111111111111111111111&dn=file1.txt",
			"magnet:?xt=urn:btih:2222222222222222222222222222222222222222&dn=file2.txt",
			"magnet:?xt=urn:btih:3333333333333333333333333333333333333333&dn=file3.txt",
		}

		items := make([]*deeppool.PublishedContent, 0, len(magnets))
		for _, magnet := range magnets {
			var pc deeppool.PublishedContent
			require.NoError(t, testx.Fake(&pc, func(p *deeppool.PublishedContent) {
				p.Id = uuidx.NewV7().String()
				p.CommunityId = communityID
				p.KnownMediaId = uuidx.NewV7().String()
				p.MagnetUri = magnet
				p.LibraryId = uuidx.NewV7().String()
				p.OauthGoogleId = uuidx.Nil().String()
				p.LineageId = uuidx.Nil().String()
			}))
			items = append(items, &pc)
		}

		for _, item := range items {
			require.NoError(t, community.SyncPublishedContentItem(ctx, db, community.Community{ID: communityID}, item, false))
		}

		require.Equal(t, 3, errorsx.Zero(sqlx.Count(ctx, db, "SELECT COUNT(*) FROM ddisc_media")))
		require.Equal(t, 3, errorsx.Zero(sqlx.Count(ctx, db, "SELECT COUNT(*) FROM published_content")))
	})

	t.Run("handles duplicate sync idempotently", func(t *testing.T) {
		ctx, cancel := testx.Context(t)
		defer cancel()

		db := sqltestx.Metadatabase(t)
		defer db.Close()

		communityID := uuidx.NewV7().String()
		publishedContentID := uuidx.NewV7().String()
		libraryID := uuidx.NewV7().String()

		var pc deeppool.PublishedContent
		require.NoError(t, testx.Fake(&pc, func(p *deeppool.PublishedContent) {
			p.Id = publishedContentID
			p.CommunityId = communityID
			p.KnownMediaId = uuidx.NewV7().String()
			p.MagnetUri = "magnet:?xt=urn:btih:4444444444444444444444444444444444444444&dn=duplicate.txt"
			p.LibraryId = libraryID
			p.OauthGoogleId = uuidx.Nil().String()
			p.LineageId = uuidx.Nil().String()
		}))

		require.NoError(t, community.SyncPublishedContentItem(ctx, db, community.Community{ID: communityID}, &pc, false))
		require.NoError(t, community.SyncPublishedContentItem(ctx, db, community.Community{ID: communityID}, &pc, false))
		require.Equal(t, 1, errorsx.Zero(sqlx.Count(ctx, db, "SELECT COUNT(*) FROM ddisc_media")))
		require.Equal(t, 1, errorsx.Zero(sqlx.Count(ctx, db, "SELECT COUNT(*) FROM published_content")))

		var pc2 deeppool.PublishedContent
		require.NoError(t, testx.Fake(&pc2, func(p *deeppool.PublishedContent) {
			p.Id = uuidx.NewV7().String()
			p.CommunityId = communityID
			p.KnownMediaId = uuidx.NewV7().String()
			p.MagnetUri = "magnet:?xt=urn:btih:4444444444444444444444444444444444444444&dn=duplicate.txt"
			p.LibraryId = uuidx.NewV7().String()
			p.OauthGoogleId = uuidx.Nil().String()
			p.LineageId = uuidx.Nil().String()
		}))
		require.NoError(t, community.SyncPublishedContentItem(ctx, db, community.Community{ID: communityID}, &pc2, false))
		require.Equal(t, 2, errorsx.Zero(sqlx.Count(ctx, db, "SELECT COUNT(*) FROM published_content")), "should create separate published content records")
	})

	t.Run("rejects invalid magnet uri", func(t *testing.T) {
		ctx, cancel := testx.Context(t)
		defer cancel()

		db := sqltestx.Metadatabase(t)
		defer db.Close()

		communityID := uuidx.NewV7().String()

		var pc deeppool.PublishedContent
		require.NoError(t, testx.Fake(&pc, func(p *deeppool.PublishedContent) {
			p.Id = uuidx.NewV7().String()
			p.CommunityId = communityID
			p.KnownMediaId = uuidx.NewV7().String()
			p.MagnetUri = "not-a-valid-magnet-uri"
			p.LibraryId = uuidx.NewV7().String()
			p.OauthGoogleId = uuidx.Nil().String()
			p.LineageId = uuidx.Nil().String()
		}))

		err := community.SyncPublishedContentItem(ctx, db, community.Community{ID: communityID}, &pc, false)
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to parse magnet URI")
	})

	t.Run("syncs with autodownload enabled", func(t *testing.T) {
		ctx, cancel := testx.Context(t)
		defer cancel()

		db := sqltestx.Metadatabase(t)
		defer db.Close()

		communityID := uuidx.NewV7().String()

		var pc deeppool.PublishedContent
		require.NoError(t, testx.Fake(&pc, func(p *deeppool.PublishedContent) {
			p.Id = uuidx.NewV7().String()
			p.CommunityId = communityID
			p.KnownMediaId = uuidx.NewV7().String()
			p.MagnetUri = "magnet:?xt=urn:btih:5555555555555555555555555555555555555555&dn=autodownload.txt"
			p.LibraryId = uuidx.NewV7().String()
			p.OauthGoogleId = uuidx.Nil().String()
			p.LineageId = uuidx.Nil().String()
		}))

		require.NoError(t, community.SyncPublishedContentItem(ctx, db, community.Community{ID: communityID}, &pc, true))

		var d ddisc.Discovered
		require.NoError(t, ddisc.DiscoveredFindByID(ctx, db, pc.Id).Scan(&d))
		require.Equal(t, int32(ddisc.AcquisitionStateDownloading), d.AcquisitionState)
		require.Zero(t, errorsx.Zero(sqlx.Count(ctx, db, "SELECT COUNT(*) FROM torrents_metadata")), "the daemon creates the torrent")
	})

	t.Run("preserves known media id from published content", func(t *testing.T) {
		ctx, cancel := testx.Context(t)
		defer cancel()

		db := sqltestx.Metadatabase(t)
		defer db.Close()

		communityID := uuidx.NewV7().String()
		knownMediaID := uuidx.NewV7().String()
		publishedContentID := uuidx.NewV7().String()

		var pc deeppool.PublishedContent
		require.NoError(t, testx.Fake(&pc, func(p *deeppool.PublishedContent) {
			p.Id = publishedContentID
			p.CommunityId = communityID
			p.KnownMediaId = knownMediaID
			p.MagnetUri = "magnet:?xt=urn:btih:6666666666666666666666666666666666666666&dn=knownmedia.txt"
			p.LibraryId = uuidx.NewV7().String()
			p.OauthGoogleId = uuidx.Nil().String()
			p.LineageId = uuidx.Nil().String()
		}))

		require.NoError(t, community.SyncPublishedContentItem(ctx, db, community.Community{ID: communityID}, &pc, false))

		var stored community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, db, publishedContentID).Scan(&stored))
		require.Equal(t, knownMediaID, stored.KnownMediaID)
	})
}
