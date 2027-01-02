package library

import (
	"context"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
)

// LineageTopic is the queue topic every change of library content caused by a lineage id passes through.
// communities are only a source of the changes, each consumer is a channel of the topic and receives every event.
const LineageTopic = "library.lineage"

// LineageChannelSuperseded is the channel which retires the older versions of the content.
const LineageChannelSuperseded = "superseded"

// LineageEvent states that content carrying a lineage id was downloaded, the older versions
// of the lineage are out of date.
type LineageEvent struct {
	CommunityID string `json:"community_id"`
	LineageID   string `json:"lineage_id"`
	ID          string `json:"id"`
	Mimetype    string `json:"mimetype"`
}

// EnqueueLineage publishes the event, content without a lineage never changes other content.
func EnqueueLineage(ctx context.Context, q eqx.Queue, e LineageEvent) error {
	if e.LineageID == uuidx.Nil().String() || e.LineageID == "" {
		return nil
	}

	return errorsx.Wrap(eqx.Enqueue(ctx, q, e), "unable to queue lineage event")
}
