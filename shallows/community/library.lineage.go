package community

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/library"
)

// NewLineageSuperseded retires the older versions of the lineage of every event it receives.
func NewLineageSuperseded(q sqlx.Queryer) LineageSuperseded {
	return LineageSuperseded{q: q}
}

// LineageSuperseded tombstones the live versions of a lineage which are older than the event's content.
// events may arrive out of order (deeppool pages are newest first), so the older content is
// selected by its id, a newer version is never retired by an older event.
type LineageSuperseded struct {
	q sqlx.Queryer
}

func (t LineageSuperseded) Message(ctx context.Context, m []byte) error {
	var e library.LineageEvent
	if err := jsonx.Unmarshal(m, &e); err != nil {
		return errorsx.Wrap(err, "unable to decode lineage event")
	}

	if e.LineageID == uuidx.Nil().String() || e.LineageID == "" {
		return nil
	}

	older := sqlx.Scan(PublishedContentSearch(ctx, t.q, PublishedContentSearchBuilder().Where(
		squirrel.And{
			PublishedContentQueryLineage(e.CommunityID, e.LineageID),
			PublishedContentQueryIDBefore(e.ID),
			PublishedContentQueryNotTombstoned(),
		},
	)))

	for pc := range older.Iter() {
		var tombstoned PublishedContent
		if err := PublishedContentTombstone(ctx, t.q, pc.ID).Scan(&tombstoned); err != nil {
			return errorsx.Wrapf(err, "unable to tombstone superseded content %s", pc.ID)
		}
	}

	return errorsx.Wrap(older.Err(), "unable to find superseded content")
}
