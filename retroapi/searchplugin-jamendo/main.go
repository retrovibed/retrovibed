// Command searchplugin-jamendo is a search plugin for
// retroapi/searchplugin's Registry that searches Jamendo's catalogue of
// Creative Commons music. Results point directly at Jamendo's download urls
// (Uritype mimex.HTTP), not a torrent.
//
// Jamendo's API is free for non-commercial use and needs a personal client id,
// created at https://devportal.jamendo.com/ and supplied as RETROVIBED_JAMENDO_CLIENT_ID.
// Do not share a client id or build one into a published module, the API terms
// require it be kept private. Without a client id the plugin is a quiet no-op
// (a hint is written to stderr), so it is safe to auto-install before it is configured.
//
// build it for the registry with:
//
//	GOOS=wasip1 GOARCH=wasm go build -o jamendo.wasm ./retroapi/searchplugin-jamendo
//
// The protocol (argv shape, newline-delimited JSON *ddiscapi.Import on
// stdout) is documented in ../examples/searchplugin-noop.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/alecthomas/kong"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/kongx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"

	// wires net/http at wasinet's virtual sockets when built for wasip1.
	_ "github.com/egdaemon/wasinet/wasinet/autohijack"
)

// source is this build's default provenance tag, overridable at build time via
// `-ldflags "-X main.source=..."` and at runtime via JAMENDO_SOURCE.
var source = "jamendo.com"

var cli struct {
	Search          searchCmd          `cmd:"" help:"invoked by searchplugin.Registry to run a search"`
	Recommendations recommendationsCmd `cmd:"" help:"invoked by searchplugin.Registry to emit recommended content"`
	Env             envCmd             `cmd:"" help:"invoked by searchplugin.Registry to report the variables this plugin understands"`
}

type envCmd struct{}

// environment is this plugin's configuration schema, see
// retroapi/envfile for the format.
const environment = `# personal Jamendo API client id, create one at https://devportal.jamendo.com/ (required)
# sensitive
RETROVIBED_JAMENDO_CLIENT_ID=""
# provenance tag for every result; defaults to jamendo.com
JAMENDO_SOURCE=""
`

func (cmd *envCmd) Run(ctx context.Context) error {
	_, err := fmt.Fprint(os.Stdout, environment)
	return err
}

const noClientIDHint = "RETROVIBED_JAMENDO_CLIENT_ID is not set, create a client id at https://devportal.jamendo.com/ and configure the plugin with it"

// emit fetches u and writes each downloadable track to stdout as jsonl.
func emit(ctx context.Context, u, source string) error {
	tracks, err := fetch(ctx, u)
	if err != nil {
		return err
	}

	enc := json.NewEncoder(os.Stdout)
	for _, t := range tracks {
		// an artist may disallow downloads, in which case audiodownload is blank.
		if !t.AudioDownloadOK || t.AudioDownload == "" {
			continue
		}

		if err := enc.Encode(toImport(t, source)); err != nil {
			return fmt.Errorf("failed to encode result: %w", err)
		}
	}

	return nil
}

type searchCmd struct {
	Mimetype []string `flag:"" name:"mimetype" help:"discovery mimetype to search within (repeatable)"`
	Query    string   `flag:"" name:"query" help:"search text to query" required:""`
	ClientID string   `flag:"" name:"client-id" help:"jamendo api client id" env:"RETROVIBED_JAMENDO_CLIENT_ID"`
	Source   string   `flag:"" name:"source" help:"provenance tag for every result" default:"${source}" env:"JAMENDO_SOURCE"`
	Rows     uint     `flag:"" name:"rows" help:"maximum number of results" default:"50"`
	Genre    []string `flag:"" name:"genre" help:"genre uuid to restrict results to (repeatable), see ddiscapi.GenresMusic"`
	// jamendo is a public source with no adult flag, so these are accepted
	// (Registry passes them) but don't change the search.
	Adult  bool `flag:"" name:"adult" help:"accepted for compatibility; jamendo has no adult filter"`
	Public bool `flag:"" name:"public" help:"accepted for compatibility; every jamendo result is public"`
}

func (cmd *searchCmd) Run(ctx context.Context) error {
	// jamendo only serves music, anything else has no results to give.
	if !wantsaudio(cmd.Mimetype) {
		return nil
	}

	// none of the genres exist on jamendo (news), searching without them would return unrelated music.
	tags := genretags(cmd.Genre)
	if len(cmd.Genre) > 0 && len(tags) == 0 {
		return nil
	}

	if cmd.ClientID == "" {
		fmt.Fprintln(os.Stderr, noClientIDHint)
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	return emit(ctx, searchURL(cmd.ClientID, cmd.Query, "", cmd.Rows, tags...), cmd.Source)
}

type recommendationsCmd struct {
	Mimetype []string `flag:"" name:"mimetype" help:"discovery mimetype to recommend content within (repeatable)"`
	Limit    uint     `flag:"" name:"limit" help:"number of recommended results to emit" default:"5"`
	Lang     string   `flag:"" name:"lang" help:"restrict recommended results to this language"`
	Adult    bool     `flag:"" name:"adult" help:"allow adult content"`
	Public   bool     `flag:"" name:"public" help:"only return results a public source could produce"`
	ClientID string   `flag:"" name:"client-id" help:"jamendo api client id" env:"RETROVIBED_JAMENDO_CLIENT_ID"`
	Source   string   `flag:"" name:"source" help:"provenance tag for every result" default:"${source}" env:"JAMENDO_SOURCE"`
}

// Run emits what's currently popular on Jamendo.
func (cmd *recommendationsCmd) Run(ctx context.Context) error {
	if !wantsaudio(cmd.Mimetype) {
		return nil
	}

	if cmd.ClientID == "" {
		fmt.Fprintln(os.Stderr, noClientIDHint)
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	return emit(ctx, searchURL(cmd.ClientID, "", "popularity_week", cmd.Limit), cmd.Source)
}

// userAgent identifies this plugin to Jamendo.
const userAgent = "retrovibed-searchplugin-jamendo/0.1"

// musicinfo is the include=musicinfo block.
type musicinfo struct {
	Tags struct {
		Genres []string `json:"genres"`
	} `json:"tags"`
}

// track is one item in the /v3.0/tracks response results.
type track struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Duration        uint32    `json:"duration"`
	ArtistName      string    `json:"artist_name"`
	AlbumName       string    `json:"album_name"`
	ReleaseDate     string    `json:"releasedate"`
	LicenseCCURL    string    `json:"license_ccurl"`
	AudioDownload   string    `json:"audiodownload"`
	AudioDownloadOK bool      `json:"audiodownload_allowed"`
	ShareURL        string    `json:"shareurl"`
	Image           string    `json:"image"`
	MusicInfo       musicinfo `json:"musicinfo"`
}

// response is the envelope of every Jamendo read call. Failures are reported
// in headers (code != 0) with an HTTP 200, not via the status line.
type response struct {
	Headers struct {
		Code         int    `json:"code"`
		ErrorMessage string `json:"error_message"`
	} `json:"headers"`
	Results []track `json:"results"`
}

// fetch runs the tracks request at u and returns the matching tracks.
func fetch(ctx context.Context, u string) ([]track, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("jamendo search failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("jamendo search failed: unexpected status %s", resp.Status)
	}

	var r response
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("failed to decode jamendo response: %w", err)
	}

	// code 5 is an invalid client id, 6 is rate limited, see
	// https://developer.jamendo.com/v3.0/response-codes
	if r.Headers.Code != 0 {
		return nil, fmt.Errorf("jamendo search failed: code %d: %s", r.Headers.Code, r.Headers.ErrorMessage)
	}

	return r.Results, nil
}

// searchURL builds the /v3.0/tracks request for query. order is a Jamendo
// order value (e.g. "relevance", "popularity_week"); a blank query omits the
// search parameter, which is how recommendations browse the catalogue.
func searchURL(clientID, query, order string, rows uint, tags ...string) string {
	v := url.Values{}
	v.Set("client_id", clientID)
	v.Set("format", "json")
	v.Set("limit", strconv.FormatUint(uint64(min(rows, 200)), 10))
	v.Set("include", "musicinfo")
	// both singles and album tracks; the default is album tracks only.
	v.Set("type", "single albumtrack")
	if query != "" {
		v.Set("search", query)
	}
	if order != "" {
		v.Set("order", order)
	}
	if len(tags) > 0 {
		// fuzzytags ranks tracks by how many of the '+' joined tags they carry, rather than requiring all.
		v.Set("fuzzytags", strings.Join(tags, "+"))
	}

	return "https://api.jamendo.com/v3.0/tracks/?" + v.Encode()
}

// licenseStatus reports Licensed for tracks carrying a Creative Commons
// license url, which is every track Jamendo serves through the API.
// Everything else is Unknown.
func licenseStatus(ccurl string) ddiscapi.Import_LicenseStatus {
	if strings.Contains(strings.ToLower(ccurl), "creativecommons.org") {
		return ddiscapi.Import_Licensed
	}

	return ddiscapi.Import_Unknown
}

// wantsaudio reports whether a search restricted to mimetypes could be
// answered by Jamendo, which only serves music. No restriction means anything
// goes.
func wantsaudio(mimetypes []string) bool {
	if len(mimetypes) == 0 {
		return true
	}

	for _, m := range mimetypes {
		switch m {
		case mimex.RetrovibedDiscoveryMusic, mimex.RetrovibedDiscoveryAudio:
			return true
		}

		if mimex.Category(m) == mimex.Audio {
			return true
		}
	}

	return false
}

// toImport converts a track into an Import fetched directly over http. The
// overview carries the attribution Jamendo's API terms require: the artist,
// the provider and a link back to the track's Jamendo page.
func toImport(t track, source string) *ddiscapi.Import {
	var overview []string
	if t.AlbumName != "" {
		overview = append(overview, "Album: "+t.AlbumName)
	}
	if len(t.MusicInfo.Tags.Genres) > 0 {
		overview = append(overview, "Genres: "+strings.Join(t.MusicInfo.Tags.Genres, ", "))
	}
	if t.LicenseCCURL != "" {
		overview = append(overview, "License: "+t.LicenseCCURL)
	}
	overview = append(overview, "Music by "+t.ArtistName+" on Jamendo: "+t.ShareURL)

	return &ddiscapi.Import{
		Uri:        t.AudioDownload,
		Uritype:    mimex.HTTP,
		Mimetype:   mimex.Audio,
		Title:      t.ArtistName + " - " + t.Name,
		Overview:   strings.Join(overview, "\n"),
		PosterPath: t.Image,
		Source:     source,
		Licensed:   licenseStatus(t.LicenseCCURL),
		LicenseUrl: t.LicenseCCURL,
		SourceUrl:  t.ShareURL,
	}
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	kctx := kongx.Parse(&cli, kong.BindTo(ctx, (*context.Context)(nil)), kong.Vars{"source": source})
	kctx.FatalIfErrorf(kctx.Run())
}
