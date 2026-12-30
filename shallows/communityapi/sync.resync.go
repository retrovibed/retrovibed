package communityapi

import (
	"context"
	"net/http"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

// ResyncOne refreshes a single community's metadata and the content published since the last sync from deeppool.
// Downloading its content, for a custom community retrieving its feed, is due immediately.
func ResyncOne(ctx context.Context, q sqlx.Queryer, httpc *http.Client, cid string) (*community.Community, error) {
	existing, err := refresh(ctx, q, httpc, cid)
	if err != nil {
		return nil, err
	}

	if existing.NextSyncAt.Before(timex.Inf()) {
		if _, err := community.SyncContentFromDeeppool(ctx, q, deeppool.NewPublished(httpc), cid, false); err != nil {
			return nil, errorsx.Wrap(err, "unable to sync published content from deeppool")
		}

		existing.NextSyncAt = time.Now().Add(time.Hour)
		if err := community.CommunityUpdateNextSyncAt(ctx, q, existing).Scan(&existing); err != nil {
			return nil, errorsx.Wrap(err, "unable to update next sync time")
		}
	}

	existing.NextContentAt = time.Now()
	return &existing, errorsx.Wrap(community.CommunityUpdateNextContentAt(ctx, q, existing).Scan(&existing), "unable to schedule content")
}
