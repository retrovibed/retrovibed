package community

import (
	"context"
	"log"
	"time"

	"github.com/james-lawrence/torrent/metainfo"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

// SyncContentFromDeeppool records the content deeppool has for the community since its cursor, no matter which account
// published it, and returns the number of items recorded. Nothing is downloaded, content
// published since subscribing, everything with autodownload, is marked for ddisc.DownloadResume.
func SyncContentFromDeeppool(ctx context.Context, q sqlx.Queryer, client deeppool.Published, communityID string, autodownload bool) (synced int, err error) {
	const limit = 256 // the most deeppool returns at once.

	// the community doesn't have to be known locally.
	c := Community{SyncCursorPublishedContent: uuidx.Nil().String(), SubscribedAt: timex.Inf()}
	if err := sqlx.IgnoreNoRows(CommunityFindByID(ctx, q, communityID).Scan(&c)); err != nil {
		return 0, errorsx.Wrapf(err, "unable to lookup %s", communityID)
	}

	// content from before the subscription is only listed.
	since := max(c.SyncCursorPublishedContent, uuidx.NewV7AtTime(c.SubscribedAt).String())
	cursor := c.SyncCursorPublishedContent
	for offset, more := uint64(0), true; more; offset++ {
		resp, err := client.Sync(ctx, &deeppool.PublishedContentSearchRequest{
			CommunityId: communityID,
			Sync:        c.SyncCursorPublishedContent,
			Offset:      offset,
			Limit:       limit,
		})
		if err != nil {
			return synced, errorsx.Wrapf(err, "unable to retrieve the content of %s", communityID)
		}
		more = len(resp.Items) == limit

		for _, pc := range resp.Items {
			cursor = max(cursor, pc.Id)
			if err := SyncPublishedContentItem(ctx, q, c, pc, autodownload || pc.Id > since); err != nil {
				log.Println("failed to sync published content", pc.Id, err)
				continue
			}
			synced++
		}
	}

	if c.ID == "" || cursor == c.SyncCursorPublishedContent {
		return synced, nil
	}

	// the pages are newest first, the cursor can only move once all of them are recorded.
	c.SyncCursorPublishedContent = cursor
	return synced, errorsx.Wrapf(CommunityInsertWithDefaults(ctx, q, c).Scan(&c), "unable to record the sync cursor of %s", c.ID)
}

// SyncPublishedContentItem records content published to the community, and that it's available for download, or marked for
// it by autodownload.
func SyncPublishedContentItem(ctx context.Context, q sqlx.Queryer, c Community, pc *deeppool.PublishedContent, autodownload bool) error {
	if _, err := metainfo.ParseMagnetURI(pc.MagnetUri); err != nil {
		return errorsx.Wrap(err, "failed to parse magnet URI")
	}

	// deeppool does not track library ids, content published from this device comes back without one.
	// it does preserve the published content id, so the upsert conflicts on it and updates the local row.
	dbpc := NewPublishedContent(PublishedContent{
		// the md5x uuid is a partial hack due to duckdb not supporting partial indexes.
		// the likelyhood of a real collision  with an actual bit of library data is miniscule.
		LibraryID:    stringsx.First(pc.LibraryId, md5x.FormatUUID(md5x.Digest(pc.CommunityId, pc.MagnetUri))),
		KnownMediaID: stringsx.First(pc.KnownMediaId, uuidx.Max().String()),
	}, PublishedContentOptionFromProto(pc))

	state := ddisc.AcquisitionStateAvailable
	if autodownload {
		state = ddisc.AcquisitionStateDownloading
	}

	d := ddisc.NewDiscoveredFromImport(
		&ddiscapi.Import{
			Source:   "retrovibed.community." + pc.CommunityId,
			Uri:      pc.MagnetUri,
			Uritype:  mimex.Bittorrent,
			Title:    pc.Title,
			Overview: pc.Description,
			Bytes:    pc.Bytes,
		},
		ddisc.DiscoveredOptionMimetype(pc.Mimetype),
		ddisc.DiscoveredOptionKnownMedia(dbpc.KnownMediaID),
		ddisc.DiscoveredOptionAcquisitionState(state),
		func(d *ddisc.Discovered) {
			d.ID = pc.Id
			d.TombstonedAt = timex.Inf()
			d.Entropy = uuidx.FromStringOrNil(c.Entropy).String()
		},
	)

	if err := ddisc.DiscoveredInsertWithDefaults(ctx, q, d).Scan(&d); err != nil {
		return errorsx.Wrap(err, "failed to insert discovered content")
	}

	// deeppool already describes the content, there is nothing to identify by sampling it.
	if err := ddisc.DiscoveredIndexed(ctx, q, d).Scan(&d); err != nil {
		return errorsx.Wrap(err, "failed to mark discovered content as indexed")
	}

	return errorsx.Wrap(PublishedContentSyncWithID(ctx, q, dbpc).Scan(&dbpc), "failed to insert published content")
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
	subs := sqlx.Scan(CommunitySearch(ctx, q, CommunitySearchBuilder().Where(
		CommunityQueryNeedsSync(),
	)))
	for sub := range subs.Iter() {
		synced, err := SyncContentFromDeeppool(ctx, q, client, sub.ID, false)
		if err != nil {
			log.Println(errorsx.Wrap(err, "subscription sync failed for "+sub.ID))
			continue
		}

		if synced > 0 {
			log.Printf("subscription sync: imported %d items for %s", synced, sub.ID)
		}

		sub.NextSyncAt = time.Now().Add(bs.Backoff(0))

		if err = CommunityUpdateNextSyncAt(ctx, q, sub).Scan(&sub); err != nil {
			log.Println(errorsx.Wrapf(err, "failed to update next_sync_at for %s", sub.ID))
			continue
		}
	}

	return subs.Err()
}
