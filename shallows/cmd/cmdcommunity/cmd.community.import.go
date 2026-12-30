package cmdcommunity

import (
	"database/sql"
	"io"
	"os"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

type cmdCommunityImport struct {
	Database string `flag:"" name:"database" help:"database to write" default:"${vars_user_configuration_directory}/meta.db"`
	DryRun   bool   `flag:"" name:"dry-run" help:"validate and show what would be imported without making changes"`
	Input    string `flag:"" name:"input" help:"input file path" required:"true"`
	Output   string `flag:"" name:"output" help:"output file path" required:"true"`
}

func (t cmdCommunityImport) Run(gctx *cmdopts.Global) (err error) {
	var (
		db            *sql.DB
		comm          deeppool.Community
		pc            deeppool.PublishedContent
		input, output *os.File
	)

	if input, err = os.Open(t.Input); err != nil {
		return errorsx.Wrap(err, "failed to open input file")
	}
	defer input.Close()

	if output, err = os.Create(t.Output); err != nil {
		return errorsx.Wrap(err, "failed to create output file")
	}
	defer output.Close()

	dec := jsonl.NewDecoder(input)
	enc := jsonl.NewEncoder(output)

	if err = dec.Decode(&comm); err != nil {
		return errorsx.Wrap(err, "failed to decode community")
	}

	if db, err = cmdopts.DatabaseMetaCustom(gctx.Context, t.Database); err != nil {
		return err
	}
	defer db.Close()

	for err = dec.Decode(&pc); err == nil; err = dec.Decode(&pc) {
		pc.CommunityId = comm.Id

		if t.DryRun {
			err = enc.Encode(&pc)
		} else {
			dbpc := community.NewPublishedContent(community.PublishedContent{
				CommunityID:  pc.CommunityId,
				KnownMediaID: pc.KnownMediaId,
				URI:          pc.Uri,
				Contentmime:  pc.Contentmime,
				LibraryID:    stringsx.First(pc.LibraryId, uuidx.Nil().String()), OAuthGoogleID: uuidx.Nil().String(),
				PublishedAt: timex.Inf(),
			})
			err = community.PublishedContentInsertWithDefaults(gctx.Context, db, dbpc).Scan(&dbpc)
		}

		if err != nil {
			return err
		}
		pc = deeppool.PublishedContent{}
	}

	if err != io.EOF {
		return err
	}

	return nil
}
