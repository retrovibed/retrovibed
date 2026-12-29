package community

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/retrovibed/retrovibed/shallows/internal/grpcx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/slicesx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/rss"
	"github.com/retrovibed/retrovibed/shallows/tracking"
)

// EnqueueContentSync requests the content of the communities which are due.
func EnqueueContentSync(ctx context.Context, q sqlx.Queryer, wq eqx.Queue) error {
	due := sqlx.Scan(CommunitySearch(ctx, q, CommunitySearchBuilder().Where(CommunityQueryNeedsContent())))
	for c := range due.Iter() {
		c.NextContentAt = time.Now().Add(time.Hour)
		if err := CommunityUpdateNextContentAt(ctx, q, c).Scan(&c); err != nil {
			return errorsx.Wrapf(err, "unable to schedule the next check of %s", c.ID)
		}

		if err := wq.Enqueue(ctx, []byte(c.ID)); err != nil {
			return errorsx.Wrapf(err, "unable to queue %s", c.ID)
		}
	}

	return due.Err()
}

// NewContentDeeppool downloads the content of communities hosted by deeppool, resume is woken to start the torrents.
func NewContentDeeppool(q sqlx.Queryer, client deeppool.Published, resume *asyncx.Wakeup) ContentDeeppool {
	return ContentDeeppool{q: q, client: client, resume: resume}
}

// ContentDeeppool downloads the content of communities hosted by deeppool.
type ContentDeeppool struct {
	q      sqlx.Queryer
	client deeppool.Published
	resume *asyncx.Wakeup
}

func (t ContentDeeppool) Message(ctx context.Context, m []byte) error {
	const limit = 256 // the most deeppool returns at once.

	var c Community
	if err := CommunityFindByID(ctx, t.q, string(m)).Scan(&c); err != nil {
		return sqlx.IgnoreNoRows(err)
	}

	if c.SubscribedAt.After(time.Now()) || !Hosted(c.URL) {
		return nil
	}

	cursor := c.SyncCursorPublishedContent
	since := time.Now().Add(-c.AutodownloadWindow)
	for offset, more := uint64(0), true; more; offset++ {
		resp, err := t.client.Sync(ctx, &deeppool.PublishedContentSearchRequest{
			CommunityId: c.ID,
			Sync:        c.SyncCursorPublishedContent,
			Offset:      offset,
			Limit:       limit,
		})
		if err != nil {
			return errorsx.Wrapf(err, "unable to retrieve the content of %s", c.ID)
		}
		more = len(resp.Items) == limit

		// newest first.
		for _, pc := range resp.Items {
			cursor = max(cursor, pc.Id)
			if c.AutodownloadWindow < AutodownloadEverything && errorsx.Zero(grpcx.DecodeTime(pc.PublishedAt)).Before(since) {
				more = false
				break
			}

			if err := t.download(ctx, pc); err != nil {
				log.Println("unable to download content", c.ID, pc.Id, err)
			}
		}
	}

	if cursor == c.SyncCursorPublishedContent {
		return nil
	}

	t.resume.Broadcast()

	c.SyncCursorPublishedContent = cursor
	return errorsx.Wrapf(CommunityInsertWithDefaults(ctx, t.q, c).Scan(&c), "unable to record the sync cursor of %s", c.ID)
}

// download the content unless its torrent was already started, or removed: the record of it being published
// outlives the torrent.
func (t ContentDeeppool) download(ctx context.Context, pc *deeppool.PublishedContent) error {
	magnet, err := metainfo.ParseMagnetURI(pc.MagnetUri)
	if err != nil {
		return errorsx.Wrap(err, "unable to parse magnet")
	}

	var seen PublishedContent
	if err := sqlx.IgnoreNoRows(PublishedContentFindByID(ctx, t.q, pc.Id).Scan(&seen)); err != nil {
		return err
	}

	var existing tracking.Metadata
	if err := sqlx.IgnoreNoRows(tracking.MetadataFindByID(ctx, t.q, tracking.NewMetadata(new(int160.FromByteArray(magnet.InfoHash))).ID).Scan(&existing)); err != nil {
		return err
	}

	removed := existing.ID == "" && seen.ID != ""
	return SyncPublishedContentItem(ctx, t.q, pc, !removed && (existing.ID == "" || tracking.MetadataUntouched(existing)))
}

// NewContentRSS queues the content of custom communities in downloads. custom communities are operated by anyone,
// they're only ever contacted using c which must not carry credentials.
func NewContentRSS(q sqlx.Queryer, c *http.Client, downloads eqx.Queue) ContentRSS {
	return ContentRSS{q: q, c: c, downloads: downloads}
}

// ContentRSS downloads the content of custom communities from their rss feed.
type ContentRSS struct {
	q         sqlx.Queryer
	c         *http.Client
	downloads eqx.Queue
}

func (t ContentRSS) Message(ctx context.Context, m []byte) error {
	var c Community
	if err := CommunityFindByID(ctx, t.q, string(m)).Scan(&c); err != nil {
		return sqlx.IgnoreNoRows(err)
	}

	if c.SubscribedAt.After(time.Now()) || Hosted(c.URL) {
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return errorsx.Wrapf(err, "unable to build feed request for %s", c.ID)
	}

	resp, err := httpx.AsError(t.c.Do(req))
	if err != nil {
		return errorsx.Wrapf(err, "unable to retrieve the feed of %s", c.ID)
	}
	defer resp.Body.Close()

	_, channel, items, err := rss.Parse(ctx, resp.Body)
	if err != nil {
		return errorsx.Wrapf(err, "unable to parse the feed of %s", c.ID)
	}

	genres, poster := c.Genres, stringsx.First(channel.Poster(), c.PosterURL)
	if found := ddiscapi.GenresFromCategories(channel.Categories()...); len(found) > 0 {
		genres = ddiscapi.NewGenreSet(found...).String()
	}

	if genres != c.Genres || poster != c.PosterURL {
		c.Genres, c.PosterURL = genres, poster
		if err := CommunityUpdateFromFeed(ctx, t.q, c).Scan(&c); err != nil {
			return errorsx.Wrapf(err, "unable to record the genres and poster of %s", c.ID)
		}
	}

	since := time.Now().Add(-c.AutodownloadWindow)
	for _, item := range items {
		if c.AutodownloadWindow < AutodownloadEverything && !item.PublishedSince(since) {
			continue
		}

		if err := t.download(ctx, c, channel.Retrovibed, item); err != nil {
			log.Println("unable to download content", c.ID, item.Title, err)
		}
	}

	return nil
}

// download the torrent of the item, otherwise the audio or video attached to it. items are identified by their
// community and guid, once started they're never downloaded again even when they've expired or been removed.
func (t ContentRSS) download(ctx context.Context, c Community, channel rss.Retrovibed, item rss.Item) error {
	uritype := mimex.Bittorrent
	enclosure, ok := slicesx.First(rss.FindBittorrentEnclosures(item)...)
	if !ok {
		uritype = mimex.HTTP
		if enclosure, ok = slicesx.First(rss.FindMediaEnclosures(item)...); !ok {
			return nil
		}
	}

	d := ddisc.NewDiscoveredFromImport(
		&ddiscapi.Import{
			Source:    "retrovibed.community." + c.ID,
			SourceUrl: item.Link,
			Uri:       enclosure.URL,
			Uritype:   uritype,
			Title:     item.Title,
			Overview:  item.Description,
			Bytes:     enclosure.Length,
		},
		ddisc.DiscoveredOptionMimetype(channel.MimetypeFor(enclosure)),
		func(d *ddisc.Discovered) {
			d.ID = md5x.FormatUUID(md5x.Digest(c.ID, stringsx.First(item.Guid, enclosure.URL)))
			d.TombstonedAt = timex.Inf()
			d.CacheTTL = c.CacheTTL
			d.Entropy = uuidx.FirstNonNil(uuidx.FromStringOrNil(c.Entropy), uuidx.FromStringOrNil(channel.Entropy)).String()
		},
	)

	var seen ddisc.Discovered
	if err := sqlx.IgnoreNoRows(ddisc.DiscoveredFindByID(ctx, t.q, d.ID).Scan(&seen)); err != nil {
		return errorsx.Wrapf(err, "unable to lookup %s", d.ID)
	}

	if seen.AcquisitionState > int32(ddisc.AcquisitionStateAvailable) {
		return nil
	}

	return ddisc.DownloadEnqueue(ctx, t.downloads, d)
}
