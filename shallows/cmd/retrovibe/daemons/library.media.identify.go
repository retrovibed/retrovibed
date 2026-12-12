package daemons

import (
	"context"
	"log"

	"github.com/Masterminds/squirrel"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/library"
)

func IdentifyLibraryMedia(ctx context.Context, db sqlx.Queryer, mc library.QueryCleaner, options ...func(*library.KnownIdentifier)) error {
	q := library.MetadataSearchBuilder().Where(
		squirrel.And{
			library.MetadataQueryNeedsKnownMediaID(),
			library.MetadataQueryNotTombstoned(),
		},
	)

	iter := sqlx.Scan(library.MetadataSearch(ctx, db, q))

	log.Println("attempting to identify library media initiated")
	defer log.Println("attempting to identify library media completed")

	identifier := library.NewKnownIdentifier(db, mc, options...)

	for md := range iter.Iter() {
		var (
			err   error
			known library.KnownScored
		)

		if known, err = identifier.Identify(ctx, mimex.Category(stringsx.First(md.Mimetype, mimex.Binary)), md.Description); err != nil {
			log.Println("unable to detect known media for library media", md.ID, md.Description, "|", err)
			continue
		}

		if uuidx.FromStringOrNil(known.UID).IsZero() {
			log.Println("no match for library media", md.ID, md.Description)
			updated := md
			updated.KnownMediaID = uuidx.Nil().String()
			if err = library.MetadataUpdate(ctx, db, md.ID, updated).Scan(&md); err != nil {
				log.Println("unable to mark library media as unidentifiable", md.ID, err)
			}
			continue
		}

		updated := md
		updated.KnownMediaID = known.UID
		if err = library.MetadataUpdate(ctx, db, md.ID, updated).Scan(&md); err != nil {
			log.Println("unable to assign known media id to library media", md.ID, known.UID, err)
			continue
		}

		log.Println("matched", md.ID, "->", known.UID, md.Description, "->", known.Title)
	}

	return errorsx.Wrap(iter.Err(), "failed to identify library media")
}
