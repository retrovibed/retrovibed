package communityapi

import (
	"context"
	"net/http"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
)

// ResyncOne refreshes a single community's metadata from deeppool and inline-syncs
// up to 128 of its published content items.
func ResyncOne(ctx context.Context, q sqlx.Queryer, httpc *http.Client, cid string) (*community.Community, error) {
	var existing community.Community

	com, err := deeppool.NewCommunities(httpc).Find(ctx, cid)
	if err != nil {
		return nil, errorsx.Wrapf(err, "unable to find community from deeppool - %s", cid)
	}

	if err := community.CommunityInsertWithDefaults(ctx, q, community.CommunityFromDeeppool(com)).Scan(&existing); err != nil {
		return nil, errorsx.Wrap(err, "unable to refresh community metadata")
	}

	if _, err := community.SyncContentFromDeeppool(ctx, q, deeppool.NewPublished(httpc), cid, existing.AutoDownload != 0, 128); err != nil {
		return nil, errorsx.Wrap(err, "unable to sync published content from deeppool")
	}

	existing.NextSyncAt = time.Now().Add(time.Hour)
	if err := community.CommunityUpdateNextSyncAt(ctx, q, existing).Scan(&existing); err != nil {
		return nil, errorsx.Wrap(err, "unable to update next sync time")
	}

	return &existing, nil
}
