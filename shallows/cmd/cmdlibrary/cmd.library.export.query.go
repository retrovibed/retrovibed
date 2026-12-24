package cmdlibrary

import (
	"context"
	"io"

	"github.com/Masterminds/squirrel"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/media"
)

// exportQuery emits the library records as media.KnownMatchRequest jsonl, the same
// records as `torrent export query --format media`, so the output chains into
// `media known query`.
type exportQuery struct {
	Database   string   `flag:"" name:"database" help:"database to read" default:"${vars_user_configuration_directory}/meta.db"`
	KnownMedia *bool    `flag:"" name:"known-media" help:"--known-media only includes identified media, --no-known-media only media that is not identified, unset includes both" negatable:""`
	Torrent    *bool    `flag:"" name:"torrent" help:"filter by torrent presence" negatable:""`
	ID         []string `flag:"" name:"id" help:"export only the specified media id(s)" optional:""`
}

func (t exportQuery) Run(gctx *cmdopts.Global, stdout cmdopts.Stdout) (err error) {
	db, err := cmdopts.DatabaseMetaCustom(gctx.Context, t.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	return t.run(gctx.Context, db, stdout)
}

func (t exportQuery) run(ctx context.Context, db sqlx.Queryer, w io.Writer) error {
	enc := jsonl.NewEncoder(w)

	q := library.MetadataSearchBuilder().Where(squirrel.And{
		library.MetadataQueryNotTombstoned(),
		library.MetadataQueryIsDirectory(false),
	}).OrderBy("id ASC")
	if t.KnownMedia != nil {
		q = q.Where(library.MetadataQueryHasKnownMedia(*t.KnownMedia))
	}
	if t.Torrent != nil {
		q = q.Where(library.MetadataQueryHasTorrent(*t.Torrent))
	}
	q = q.Where(library.MetadataQueryByIDs(t.ID...))

	iter := sqlx.Scan(library.MetadataSearch(ctx, db, q))
	for md := range iter.Iter() {
		if err := enc.Encode(&media.KnownMatchRequest{Query: md.Description}); err != nil {
			return errorsx.Wrap(err, "unable to write library media")
		}
	}

	return errorsx.Wrap(iter.Err(), "unable to search library media")
}
