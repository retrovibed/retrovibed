package library

import (
	"context"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
)

// KnownDeeppoolSearchLimit is the number of deeppool search results cached during resolution.
const KnownDeeppoolSearchLimit = 128

// KnownDeeppoolSearcher searches the deeppool golden copy, satisfied by deeppool.MediaMetadataClient.
type KnownDeeppoolSearcher interface {
	Search(ctx context.Context, req *deeppool.MediaMetadataSearchRequest) (*deeppool.MediaMetadataSearchResponse, error)
}

// KnownCacheFromDeeppool upserts the first KnownDeeppoolSearchLimit deeppool search results for the query
// into the local known media cache. mimetype restricts results to a mimetype category, blank does not restrict.
func KnownCacheFromDeeppool(ctx context.Context, q sqlx.Queryer, c KnownDeeppoolSearcher, mimetype string, query string) error {
	resp, err := c.Search(ctx, &deeppool.MediaMetadataSearchRequest{
		Query:    query,
		Mimetype: mimetype,
		Limit:    KnownDeeppoolSearchLimit,
	})
	if err != nil {
		return errorsx.Wrap(err, "unable to search deeppool for known media")
	}

	if len(resp.Items) == 0 {
		return nil
	}

	known := make([]Known, 0, len(resp.Items))
	for _, m := range resp.Items {
		known = append(known, KnownFromDeeppool(m))
	}

	return errorsx.Wrap(sqlx.Discard(sqlx.Scan(NewKnownBatchInsertWithDefaults(ctx, q, known...))), "unable to cache deeppool known media")
}
