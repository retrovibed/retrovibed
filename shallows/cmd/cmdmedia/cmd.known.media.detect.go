package cmdmedia

import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"log"
	"os"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/library"
)

type knowndetect struct {
	Database string `flag:"" name:"database" help:"cache database to read" default:"${vars_user_cache_directory}/cache.db"`
}

func (t knowndetect) Run(gctx *cmdopts.Global) (err error) {
	var db *sql.DB

	if db, err = cmdopts.DatabaseCache(gctx.Context, t.Database); err != nil {
		return err
	}
	defer db.Close()

	cleaner := library.NewQueryerCleanerAuto()

	var in io.Reader = bytes.NewReader(nil)
	if cmdopts.Readable(os.Stdin) {
		in = os.Stdin
	}

	return t.run(gctx.Context, in, db, cleaner)
}

func (t knowndetect) run(ctx context.Context, in io.Reader, db sqlx.Queryer, cleaner library.QueryCleaner) error {
	type input struct {
		Query    string `json:"query"`
		Mimetype string `json:"mimetype"`
	}

	var count int
	identifier := library.NewKnownIdentifier(db, cleaner)
	seq := jsonl.Iter[input](jsonl.NewDecoder(in))
	for rec := range seq.Each(ctx) {
		count++

		result, err := identifier.Identify(ctx, mimex.Category(rec.Mimetype), stringsx.CompactLines(rec.Query))
		if err != nil {
			return err
		}

		log.Printf(
			"result %s relevance: %.3f title: %q subtitle: %q collation: %q release: %q\n",
			result.UID, result.Relevance, result.Title, result.Subtitle, library.KnownCollationString(result.Collation), result.Released.Format(time.DateOnly),
		)
	}

	if err := seq.Err(); err != nil {
		return errorsx.Wrap(err, "failed to decode input")
	}

	if count == 0 {
		return errorsx.New("query is required: stdin was empty")
	}

	return nil
}
