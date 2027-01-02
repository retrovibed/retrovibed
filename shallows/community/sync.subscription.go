package community

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/james-lawrence/torrent/metainfo"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/grpcx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/slicesx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/rss"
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
	for more := true; more; {
		// pages follow the cursor, deeppool counts the request whose sync is the initial, the first.
		resp, err := client.Sync(ctx, &deeppool.PublishedContentSearchRequest{
			CommunityId: communityID,
			Sync:        cursor,
			Initial:     c.SyncCursorPublishedContent,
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

	// pages follow a local cursor, the recorded one can only move once all of them are recorded.
	c.SyncCursorPublishedContent = cursor
	return synced, errorsx.Wrapf(CommunityInsertWithDefaults(ctx, q, c).Scan(&c), "unable to record the sync cursor of %s", c.ID)
}

// SyncContentFromRSS records the content the feed of a custom community has which isn't recorded yet, and returns
// the number of items recorded. Nothing is downloaded, content published since subscribing, everything with
// autodownload, is marked for ddisc.DownloadResume. custom communities are operated by anyone, client must not carry
// credentials.
func SyncContentFromRSS(ctx context.Context, q sqlx.Queryer, client *http.Client, communityID string, autodownload bool) (synced int, err error) {
	var c Community
	if err := CommunityFindByID(ctx, q, communityID).Scan(&c); err != nil {
		return 0, errorsx.Wrapf(err, "unable to lookup %s", communityID)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return 0, errorsx.Wrapf(err, "unable to build feed request for %s", c.ID)
	}

	resp, err := httpx.AsError(client.Do(req))
	if err != nil {
		return 0, errorsx.Wrapf(err, "unable to retrieve the feed of %s", c.ID)
	}
	defer resp.Body.Close()

	_, channel, items, err := rss.Parse(ctx, resp.Body)
	if err != nil {
		return 0, errorsx.Wrapf(err, "unable to parse the feed of %s", c.ID)
	}

	genres, poster := c.Genres, stringsx.First(channel.Poster(), c.PosterURL)
	if found := ddiscapi.GenresFromCategories(channel.Categories()...); len(found) > 0 {
		genres = ddiscapi.NewGenreSet(found...).String()
	}
	entropy := uuidx.FirstNonNil(uuidx.FromStringOrNil(c.Entropy), uuidx.FromStringOrNil(channel.Retrovibed.Entropy)).String()

	if genres != c.Genres || poster != c.PosterURL || entropy != c.Entropy {
		c.Genres, c.PosterURL, c.Entropy = genres, poster, entropy
		if err := CommunityUpdateFromFeed(ctx, q, c).Scan(&c); err != nil {
			return 0, errorsx.Wrapf(err, "unable to record the genres, poster, and entropy of %s", c.ID)
		}
	}

	// items are identified by their community and guid, once recorded they're never recorded again, so
	// their downloads aren't restarted even when they've expired or been removed.
	for _, item := range items {
		if stringsx.Blank(item.Title) {
			log.Println("skipping content without a title", c.ID, item.Guid, item.Link)
			continue
		}

		if timex.Inf().Equal(item.PublishDate) {
			log.Println("skipping content without a valid published date", c.ID, item.Title)
			continue
		}

		contentmime := mimex.Bittorrent
		enclosure, ok := slicesx.First(rss.FindBittorrentEnclosures(item)...)
		if !ok {
			contentmime = mimex.HTTP
			if enclosure, ok = slicesx.First(rss.FindMediaEnclosures(item)...); !ok {
				continue
			}
		}

		id := md5x.FormatUUID(md5x.Digest(c.ID, stringsx.First(item.Guid, enclosure.URL)))

		var known PublishedContent
		if err := PublishedContentFindByID(ctx, q, id).Scan(&known); sqlx.ErrNoRows(err) == nil {
			if err != nil {
				return synced, errorsx.Wrapf(err, "unable to lookup %s", id)
			}
			continue
		}

		pc := &deeppool.PublishedContent{
			Id:          id,
			LibraryId:   id,
			CommunityId: c.ID,
			Uri:         enclosure.URL,
			Contentmime: contentmime,
			Mimetype:    channel.Retrovibed.MimetypeFor(enclosure),
			Title:       item.Title,
			Description: rss.PlainText(item.Description),
			Bytes:       enclosure.Length,
			PublishedAt: grpcx.EncodeTime(item.PublishDate),
		}
		source := func(d *ddisc.Discovered) {
			d.SourceURL = item.Link
			d.PosterURI = stringsx.First(item.Image, c.PosterURL)
		}
		if err := SyncPublishedContentItem(ctx, q, c, pc, autodownload || item.PublishedSince(c.SubscribedAt), source); err != nil {
			log.Println("failed to sync published content", pc.Id, err)
			continue
		}
		synced++
	}

	return synced, nil
}

// SyncPublishedContentItem records content published to the community, and that it's available for download, or marked for
// it by autodownload.
func SyncPublishedContentItem(ctx context.Context, q sqlx.Queryer, c Community, pc *deeppool.PublishedContent, autodownload bool, options ...ddisc.DiscoveredOption) error {
	// magnets must parse, feeds also provide torrent files and media over http.
	uri, err := url.Parse(pc.Uri)
	if err != nil || !slices.Contains([]string{"magnet", "http", "https"}, uri.Scheme) {
		return errorsx.Errorf("unsupported content uri: %s", pc.Uri)
	}

	if uri.Scheme == "magnet" {
		if _, err := metainfo.ParseMagnetURI(pc.Uri); err != nil {
			return errorsx.Wrap(err, "failed to parse magnet URI")
		}
	}

	// deeppool does not track library ids, content published from this device comes back without one.
	// it does preserve the published content id, so the upsert conflicts on it and updates the local row.
	dbpc := NewPublishedContent(PublishedContent{
		// the md5x uuid is a partial hack due to duckdb not supporting partial indexes.
		// the likelyhood of a real collision  with an actual bit of library data is miniscule.
		LibraryID:    stringsx.First(pc.LibraryId, md5x.FormatUUID(md5x.Digest(pc.CommunityId, pc.Uri))),
		KnownMediaID: stringsx.First(pc.KnownMediaId, uuidx.Max().String()),
	}, PublishedContentOptionFromProto(pc))

	state := ddisc.AcquisitionStateAvailable
	if autodownload {
		state = ddisc.AcquisitionStateDownloading
	}

	d := ddisc.NewDiscoveredFromImport(
		&ddiscapi.Import{
			Source:   "retrovibed.community." + pc.CommunityId,
			Uri:      pc.Uri,
			Uritype:  pc.Contentmime, // blank means bittorrent.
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
			d.CacheTTL = c.CacheTTL // zero for hosted communities.
		},
		langx.Compose(options...),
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
