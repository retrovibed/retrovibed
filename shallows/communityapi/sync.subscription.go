package communityapi

import (
	"context"
	"log"
	"time"

	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/tracking"
)

// SyncContentFromDeeppool fetches published content for a community from deeppool
// and imports it into the local database. Returns the number of items synced.
func SyncContentFromDeeppool(ctx context.Context, q sqlx.Queryer, client deeppool.Published, communityID string, autodownload bool, limit uint64) (int, error) {
	resp, err := client.List(ctx, communityID, &deeppool.PublishedContentSearchRequest{Limit: limit})
	if err != nil {
		return 0, errorsx.Wrap(err, "failed to fetch published content from deeppool")
	}

	synced := 0
	for _, pc := range resp.Items {
		if err := SyncPublishedContentItem(ctx, q, pc, autodownload); err != nil {
			log.Println("failed to sync published content", pc.Id, err)
			continue
		}
		synced++
	}

	return synced, nil
}

// SyncPublishedContentItem syncs a single published content item from deeppool into the local database.
func SyncPublishedContentItem(ctx context.Context, q sqlx.Queryer, pc *deeppool.PublishedContent, autodownload bool) error {
	md, err := metainfo.ParseMagnetURI(pc.MagnetUri)
	if err != nil {
		return errorsx.Wrap(err, "failed to parse magnet URI")
	}

	tmeta := tracking.NewMetadata(
		new(int160.FromByteArray(md.InfoHash)),
		tracking.MetadataOptionFromMagnet(&md),
		tracking.MetadataOptionDescription(md.DisplayName),
		tracking.MetadataOptionKnownMediaID(stringsx.First(pc.KnownMediaId, uuidx.Max().String())),
		tracking.MetadataOptionEntropySeed(md.InfoHash.Bytes()),
		tracking.MetadataOptionMimetype(pc.Mimetype),
		tracking.MetadataOptionAutoDescription,
		tracking.MetadataOptionAutoHidden,
	)

	if err = tracking.MetadataInsertWithDefaults(ctx, q, tmeta).Scan(&tmeta); err != nil {
		return errorsx.Wrap(err, "failed to insert torrent metadata")
	}

	if autodownload {
		if err = tracking.MetadataAutoDownloadByID(ctx, q, tmeta.ID).Scan(&tmeta); err != nil {
			return errorsx.Wrap(err, "failed to mark torrent for automatic download")
		}
	}

	// deeppool does not track library ids, content published from this device comes back without one.
	// it does preserve the published content id, so the upsert conflicts on it and updates the local row.
	dbpc := community.NewPublishedContent(community.PublishedContent{
		// the md5x uuid is a partial hack due to duckdb not supporting partial indexes.
		// the likelyhood of a real collision  with an actual bit of library data is miniscule.
		LibraryID:    stringsx.First(pc.LibraryId, md5x.FormatUUID(md5x.Digest(pc.CommunityId, pc.MagnetUri))),
		KnownMediaID: tmeta.KnownMediaID,
	}, PublishedContentOptionFromProto(pc))

	if err = community.PublishedContentSyncWithID(ctx, q, dbpc).Scan(&dbpc); err != nil {
		return errorsx.Wrap(err, "failed to insert published content")
	}

	return nil
}

// NewSubscriptionSync creates a background worker that periodically syncs
// content from all subscribed communities. async can also be Broadcast() to
// trigger an immediate sync pass on demand (e.g. from an HTTP-triggered resync).
func NewSubscriptionSync(ctx context.Context, q sqlx.Queryer, client deeppool.Published, async *asyncx.Wakeup, interval time.Duration) error {
	log.Println("subscription sync worker initiated")
	defer log.Println("subscription sync worker completed")

	s := backoffx.New(backoffx.Constant(interval), backoffx.Jitter(0.1))
	go asyncx.Periodic(ctx, async, s, "subscription sync initiated")

	return asyncx.Run(ctx, async, func(ctx context.Context) error {
		return syncSubscriptions(ctx, q, backoffx.New(backoffx.Constant(24*time.Hour), backoffx.JitterRandom(time.Minute)), client)
	})
}

func syncSubscriptions(ctx context.Context, q sqlx.Queryer, bs backoffx.Strategy, client deeppool.Published) error {
	subs := sqlx.Scan(community.CommunitySearch(ctx, q, community.CommunitySearchBuilder().Where(
		community.CommunityQueryNeedsSync(),
	)))
	for sub := range subs.Iter() {
		synced, err := SyncContentFromDeeppool(ctx, q, client, sub.ID, sub.AutoDownload != 0, 0)
		if err != nil {
			log.Println(errorsx.Wrap(err, "subscription sync failed for "+sub.ID))
			continue
		}

		if synced > 0 {
			log.Printf("subscription sync: imported %d items for %s", synced, sub.ID)
		}

		sub.NextSyncAt = time.Now().Add(bs.Backoff(0))

		if err = community.CommunityUpdateNextSyncAt(ctx, q, sub).Scan(&sub); err != nil {
			log.Println(errorsx.Wrapf(err, "failed to update next_sync_at for %s", sub.ID))
			continue
		}
	}

	return subs.Err()
}
