package community

import (
	"context"
	"net/http"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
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

	if c.SubscribedAt.After(time.Now()) || c.SyncMimetype == mimex.RSS {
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

	if c.SubscribedAt.After(time.Now()) || c.SyncMimetype != mimex.RSS {
		return nil
	}

	if _, err := SyncContentFromRSS(ctx, t.q, t.c, c.ID, false); err != nil {
		return err
	}

	return ddisc.DownloadResume(ctx, t.q, t.downloads)
}
