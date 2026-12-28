package community

import (
	"context"
	"log"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
)

// SyncSearch stores the communities deeppool finds for the search, they are only potential matches.
func SyncSearch(ctx context.Context, q sqlx.Queryer, client deeppool.Communities, req *deeppool.CommunitySearchRequest) error {
	resp, err := client.Search(ctx, req.Query, req.Offset, req.Limit)
	if err != nil {
		return err
	}

	for _, c := range resp.Items {
		var local Community
		if err := CommunityInsertWithDefaults(ctx, q, CommunityFromDeeppool(c)).Scan(&local); err != nil {
			log.Println(errorsx.Wrap(err, "unable to upsert community"))
		}
	}

	return nil
}
