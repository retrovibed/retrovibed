package daemons

import (
	"context"
	"encoding/hex"

	"github.com/Masterminds/squirrel"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/tracking"
)

// LineageSkipOlder marks the torrents of the versions of the lineage older than the event's content as imported,
// so the importers install the newest version only. older versions whose torrent isn't known locally are ignored.
func LineageSkipOlder(ctx context.Context, q sqlx.Queryer, e library.LineageEvent) error {
	if e.LineageID == uuidx.Nil().String() || e.LineageID == "" {
		return nil
	}

	older := sqlx.Scan(community.PublishedContentSearch(ctx, q, community.PublishedContentSearchBuilder().Where(squirrel.And{
		community.PublishedContentQueryLineage(e.CommunityID, e.LineageID),
		community.PublishedContentQueryIDBefore(e.ID),
	})))

	for pc := range older.Iter() {
		magnet, err := metainfo.ParseMagnetURI(pc.URI)
		if err != nil {
			continue
		}

		infohash := hex.EncodeToString(magnet.InfoHash[:])

		var md tracking.Metadata
		if err := tracking.MetadataFindByInfohash(ctx, q, infohash).Scan(&md); sqlx.ErrNoRows(err) != nil {
			continue
		} else if err != nil {
			return errorsx.Wrapf(err, "unable to lookup the torrent %s", infohash)
		}

		if err := tracking.MetadataImportedByID(ctx, q, md.ID).Scan(&md); err != nil {
			return errorsx.Wrapf(err, "unable to skip the older version %s", infohash)
		}
	}

	return errorsx.Wrap(older.Err(), "unable to find older versions")
}
