// Command searchplugin-archiveorg is a search plugin for
// retroapi/searchplugin's Registry that searches the Internet Archive
// (archive.org). Every result points at the item's auto-generated
// <id>_archive.torrent, which embeds archive.org's web seeds, so downloads
// work through the regular torrent client with no extra plumbing.
//
// build it for the registry with:
//
//	GOOS=wasip1 GOARCH=wasm go build -o archiveorg.wasm ./retroapi/searchplugin-archiveorg
//
// and drop archiveorg.wasm in the search.d plugin directory, or install it
// with `retrovibed ddisc search plugin install`.
//
// The protocol (argv shape, newline-delimited JSON *ddiscapi.Import on
// stdout) is documented in ../examples/searchplugin-noop.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alecthomas/kong"
	"github.com/retrovibed/retrovibed/retroapi/kongx"

	// wires net/http at wasinet's virtual sockets when built for wasip1.
	_ "github.com/egdaemon/wasinet/wasinet/autohijack"
)

// source is this build's default provenance tag, overridable at build time via
// `-ldflags "-X main.source=..."` and at runtime via ARCHIVEORG_SOURCE.
var source = "archive.org"

var cli struct {
	Search          searchCmd          `cmd:"" help:"invoked by searchplugin.Registry to run a search"`
	Recommendations recommendationsCmd `cmd:"" help:"invoked by searchplugin.Registry to emit recommended content"`
	Env             envCmd             `cmd:"" help:"invoked by searchplugin.Registry to report the variables this plugin understands"`
}

type envCmd struct{}

// environment is this plugin's configuration schema, see
// retroapi/envfile for the format.
const environment = `# provenance tag for every result; defaults to archive.org
ARCHIVEORG_SOURCE=""
# restrict searches to a single archive.org collection (e.g. moviesandfilms, opensource_audio); blank searches everything
ARCHIVEORG_COLLECTION=""
`

func (cmd *envCmd) Run(ctx context.Context) error {
	_, err := fmt.Fprint(os.Stdout, environment)
	return err
}

type searchCmd struct {
	Mimetype   []string `flag:"" name:"mimetype" help:"discovery mimetype to search within (repeatable)"`
	Query      string   `flag:"" name:"query" help:"search text to query" required:""`
	Source     string   `flag:"" name:"source" help:"provenance tag for every result" default:"${source}" env:"ARCHIVEORG_SOURCE"`
	Collection string   `flag:"" name:"collection" help:"restrict the search to a single archive.org collection" env:"ARCHIVEORG_COLLECTION"`
	Rows       uint     `flag:"" name:"rows" help:"maximum number of results" default:"50"`
	Genre      []string `flag:"" name:"genre" help:"accepted for compatibility; archive.org results are not filtered by genre"`
	// archive.org is a public source with no adult flag, so these are accepted
	// (Registry passes them) but don't change the search.
	Adult  bool `flag:"" name:"adult" help:"accepted for compatibility; archive.org has no adult filter"`
	Public bool `flag:"" name:"public" help:"accepted for compatibility; every archive.org result is public"`
}

func (cmd *searchCmd) Run(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	docs, err := fetch(ctx, searchURL(cmd.Query, mediatypes(cmd.Mimetype), cmd.Collection, cmd.Rows))
	if err != nil {
		return err
	}

	enc := json.NewEncoder(os.Stdout)
	for _, d := range docs {
		if d.Identifier == "" {
			continue
		}

		if err := enc.Encode(toImport(d, cmd.Source)); err != nil {
			return fmt.Errorf("failed to encode result: %w", err)
		}
	}

	return nil
}

// recommendationsCmd emits nothing yet; the flags mirror Registry's
// invocation so the subcommand parses.
type recommendationsCmd struct {
	Mimetype []string `flag:"" name:"mimetype" help:"discovery mimetype to recommend content within (repeatable)"`
	Limit    uint     `flag:"" name:"limit" help:"number of recommended results to emit" default:"5"`
	Lang     string   `flag:"" name:"lang" help:"restrict recommended results to this language"`
	Adult    bool     `flag:"" name:"adult" help:"allow adult content"`
	Public   bool     `flag:"" name:"public" help:"only return results a public source could produce"`
}

func (cmd *recommendationsCmd) Run(ctx context.Context) error {
	return nil
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	kctx := kongx.Parse(&cli, kong.BindTo(ctx, (*context.Context)(nil)), kong.Vars{"source": source})
	kctx.FatalIfErrorf(kctx.Run())
}
