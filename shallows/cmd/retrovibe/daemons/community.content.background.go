package daemons

import (
	"context"
	"net/http"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

// SyncContent downloads the content of subscribed communities until the context is done. hosted and custom
// are channels of the same topic, each community is processed by one of them. custom communities are operated by
// anyone, they're only ever contacted using c which must not carry credentials. resume is woken to start torrents.
func SyncContent(ctx context.Context, q sqlx.Queryer, deepjwt, c *http.Client, hosted, custom, downloads eqx.Queue, resume *asyncx.Wakeup) error {
	if err := hosted.Consume(ctx, community.NewContentDeeppool(q, deeppool.NewPublished(deepjwt), resume)); err != nil {
		return err
	}

	if err := custom.Consume(ctx, community.NewContentRSS(q, c, downloads)); err != nil {
		return err
	}

	return timex.NowAndEvery(ctx, 5*time.Minute, func(ctx context.Context) error {
		errorsx.Log(errorsx.Wrap(community.EnqueueContentSync(ctx, q, hosted), "unable to queue communities"))
		errorsx.Log(errorsx.Wrap(ddisc.DownloadResume(ctx, q, downloads), "unable to resume downloads"))
		return nil
	})
}
