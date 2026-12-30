package community

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/slicesx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/rss"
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

// NewContentDeeppool queues the content of communities hosted by deeppool in downloads.
func NewContentDeeppool(q sqlx.Queryer, client deeppool.Published, downloads eqx.Queue) ContentDeeppool {
	return ContentDeeppool{q: q, client: client, downloads: downloads}
}

// ContentDeeppool downloads the content of communities hosted by deeppool.
type ContentDeeppool struct {
	q         sqlx.Queryer
	client    deeppool.Published
	downloads eqx.Queue
}

func (t ContentDeeppool) Message(ctx context.Context, m []byte) error {
	var c Community
	if err := CommunityFindByID(ctx, t.q, string(m)).Scan(&c); err != nil {
		return sqlx.IgnoreNoRows(err)
	}

	if c.SubscribedAt.After(time.Now()) || !Hosted(c.URL) {
		return nil
	}

	if _, err := SyncContentFromDeeppool(ctx, t.q, t.client, c.ID, false); err != nil {
		return err
	}

	return ddisc.DownloadResume(ctx, t.q, t.downloads)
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
