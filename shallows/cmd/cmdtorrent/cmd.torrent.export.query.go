package cmdtorrent

import (
	"database/sql"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/media"
	"github.com/retrovibed/retrovibed/shallows/tracking"
)

// exportQuery searches torrents and emits them as jsonl in the requested format.
//   - media: media.KnownMatchRequest, the input of `media known query`, so the two can be chained.
//   - magnet: media.Media with the magnet as its uri, the records `torrent import peer` reads.
type exportQuery struct {
	Database     string    `flag:"" name:"database" help:"database to read" default:"${vars_user_configuration_directory}/meta.db"`
	Format       string    `flag:"" name:"format" help:"output format; media emits known media queries, magnet emits torrent records" enum:"media,magnet" default:"media"`
	CreatedAfter time.Time `flag:"" name:"created-after" help:"only include torrents created after this timestamp (RFC3339 or -inf)" type:"timestampinf" default:"-inf"`
	Completed    *bool     `flag:"" name:"completed" help:"--completed only includes completed torrents, --no-completed only incomplete torrents, unset includes both" negatable:"" optional:""`
	Hidden       *bool     `flag:"" name:"hidden" help:"--hidden only includes hidden torrents, --no-hidden only visible torrents, unset includes both" negatable:"" optional:""`
	Unidentified bool      `flag:"" name:"unidentified" help:"only include torrents that still need a known media id" negatable:"" default:"true"`
	Limit        uint64    `flag:"" name:"limit" help:"maximum number of torrents to include" default:"${vars_limit_max}"`
}

func (t exportQuery) Run(gctx *cmdopts.Global, stdout cmdopts.Stdout) (err error) {
	var db *sql.DB

	if db, err = cmdopts.DatabaseMetaCustom(gctx.Context, t.Database); err != nil {
		return err
	}
	defer db.Close()

	format := func(md tracking.Metadata) any {
		return &media.KnownMatchRequest{Query: md.Description}
	}

	if t.Format == "magnet" {
		format = func(md tracking.Metadata) any {
			mg := metainfo.NewMagnetFromInfohash(
				md.Infohash,
				metainfo.MagnetOptionTrackers(md.Tracker),
				metainfo.MagnetOptionDisplayName(md.Description),
			)

			return media.FromInfoHash(mg, media.MediaOptionFromTorrentMetadata(md))
		}
	}

	filters := squirrel.And{
		tracking.MetadataQueryNotTombstoned(),
		tracking.MetadataQueryNotMediaArchive(),
		tracking.MetadataQueryNotNeural(),
		tracking.MetadataQueryCreatedAfter(t.CreatedAfter),
	}

	if t.Hidden != nil {
		filters = append(filters, tracking.MetadataQueryHidden(langx.Autoderef(t.Hidden)))
	}

	if t.Completed != nil {
		filters = append(filters, tracking.MetadataQueryCompleted(langx.Autoderef(t.Completed)))
	}

	if t.Unidentified {
		filters = append(filters, tracking.MetadataQueryNeedsKnownMediaID())
	}

	q := tracking.MetadataSearchBuilder().Where(filters).Limit(t.Limit)

	enc := jsonl.NewEncoder(stdout)
	iter := sqlx.Scan(tracking.MetadataSearch(gctx.Context, db, q))
	for md := range iter.Iter() {
		if err = enc.Encode(format(md)); err != nil {
			return errorsx.Wrap(err, "unable to write torrent")
		}
	}

	return errorsx.Wrap(iter.Err(), "unable to search torrents")
}
