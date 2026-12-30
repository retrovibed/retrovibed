package communityapi

import (
	"context"
	"net/http"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

// refresh the local record of the community from deeppool. custom communities only exist on this device, they
// are never synced from deeppool and are returned as is.
func refresh(ctx context.Context, q sqlx.Queryer, httpc *http.Client, cid string) (existing community.Community, err error) {
	if err = sqlx.IgnoreNoRows(community.CommunityFindByID(ctx, q, cid).Scan(&existing)); err != nil {
		return existing, errorsx.Wrap(err, "unable to lookup community")
	}

	if existing.SyncMimetype == mimex.RSS {
		return existing, nil
	}

	if httpc == nil {
		httpc = httpx.NewFixedStatusClient(http.StatusServiceUnavailable)
	}

	com, err := deeppool.NewCommunities(httpc).Find(ctx, cid)
	if err != nil {
		return existing, errorsx.Wrapf(err, "unable to find community from deeppool - %s", cid)
	}

	return existing, errorsx.Wrap(community.CommunityInsertWithDefaults(ctx, q, community.CommunityFromDeeppool(com)).Scan(&existing), "unable to upsert community")
}

// SubscribeCommunity refreshes the community and — if not already subscribed — marks it subscribed.
// Idempotent: calling it again for an already-subscribed community is a no-op.
func SubscribeCommunity(ctx context.Context, q sqlx.Queryer, httpc *http.Client, cid string) (existing community.Community, err error) {
	if existing, err = refresh(ctx, q, httpc, cid); err != nil {
		return existing, err
	}

	if existing.SubscribedAt.Before(timex.Inf()) {
		return existing, nil
	}

	sub := community.Community{ID: cid}
	if err := community.CommunityUpsertAutoDownload(ctx, q, sub).Scan(&sub); err != nil {
		return existing, errorsx.Wrap(err, "unable to upsert community")
	}

	if err := community.CommunitySubscribe(ctx, q, cid).Scan(&existing); err != nil {
		return existing, errorsx.Wrap(err, "unable to subscribe")
	}

	return existing, nil
}
