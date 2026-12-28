package cmdcommunity

import (
	"context"
	"io"
	"net/http"
	"os"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/communityapi"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
)

// cmdCommunityUnpublish removes every version of a previously published item
// from a community in deeppool. it talks to deeppool directly, so it needs no
// local daemon and no record of what earlier runs published.
type cmdCommunityUnpublish struct {
	Community string `arg:"" name:"community" help:"name of the community to unpublish from" required:"true"`
	Name      string `flag:"" name:"name" help:"name the item was published under, e.g. archiveorg.wasm; every version published under it is removed" xor:"target" required:""`
	Lineage   string `flag:"" name:"lineage" help:"lineage id of the item, as an alternative to --name" xor:"target" required:""`
}

func (t cmdCommunityUnpublish) Run(gctx *cmdopts.Global, dpc cmdopts.DeeppoolClient) (err error) {
	c, err := dpc.HTTPClient(gctx.Context)
	if err != nil {
		return errorsx.Wrap(err, "unable to create deeppool client")
	}

	return t.run(gctx.Context, c, os.Stdout)
}

func (t cmdCommunityUnpublish) run(ctx context.Context, c *http.Client, out io.Writer) (err error) {
	commresp, err := communityapi.CommunityInfo(ctx, c, t.Community)
	if err != nil {
		return errorsx.Wrap(err, "failed to locate community")
	}

	lineage := t.Lineage
	if lineage == "" {
		lineage = community.PublishedContentLineageID(commresp.Community.Id, t.Name)
	}

	resp, err := deeppool.NewPublished(c).DeleteByLineage(ctx, commresp.Community.Id, lineage)
	if err != nil {
		return errorsx.Wrap(err, "failed to unpublish")
	}

	enc := jsonl.NewEncoder(out)
	for _, pc := range resp.Items {
		if err = enc.Encode(pc); err != nil {
			return errorsx.Wrap(err, "unable to write unpublished content")
		}
	}

	return nil
}
