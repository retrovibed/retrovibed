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

// IdentifyLibraryMedia matches the records awaiting identification against the known media
// and names them from the result.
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
		known, desc, auto, err := identifier.Describe(ctx, stringsx.First(md.Mimetype, mimex.Binary), stringsx.CompactWhitespace(md.Description), md.Description)
		if err != nil {
			log.Println("unable to detect known media for library media", md.ID, md.Description, "|", err)
			continue
		}

		// nil marks the record as unidentifiable.
		kid := stringsx.First(known.UID, uuidx.Nil().String())
		previous := md.Description

		if err = library.MetadataUpdateReindexByID(ctx, db, md.ID, desc, auto, kid).Scan(&md); err != nil {
			log.Println("unable to identify library media", md.ID, kid, err)
			continue
		}

		if uuidx.FromStringOrNil(kid).IsZero() {
			log.Println("no match for library media", md.ID, previous, "->", md.Description)
			continue
		}

		log.Println("matched", md.ID, "->", kid, previous, "->", md.Description)
	}

	return errorsx.Wrap(iter.Err(), "failed to identify library media")
}
