package openverse

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/internal/langx"
	"github.com/retrovibed/retrovibed/retroapi/iterx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"golang.org/x/time/rate"
)

// Source is the provenance tag on every candidate this strategy
// yields. The console keys the Openverse logo (the provider credit, same role
// as the TMDB/MusicBrainz logos in KnownMediaSource) on this value.
const Source = "openverse.org"

const (
	openverseBase = "https://api.openverse.org/v1"
	// openverse only exposes the top 10,000 results of any query, asking
	// for a page beyond page_count is rejected.
	openverseMaxDepth = 10000
	// how long a result total is reused, each search spends rate limit quota.
	openverseCountTTL = 24 * time.Hour
)

type openverseAudio struct {
	ID                string `json:"id"`
	Title             string `json:"title"`
	URL               string `json:"url"`
	Creator           string `json:"creator"`
	License           string `json:"license"`
	LicenseURL        string `json:"license_url"`
	Thumbnail         string `json:"thumbnail"`
	ForeignLandingURL string `json:"foreign_landing_url"`
	Filesize          uint64 `json:"filesize"`
}

type openverseResponse struct {
	ResultCount uint             `json:"result_count"`
	PageCount   uint             `json:"page_count"`
	Results     []openverseAudio `json:"results"`
}

type openverseToken struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
}

type openverseCount struct {
	total uint
	at    time.Time
}

// Recommender recommends random audio from Openverse's catalogue of Creative
// Commons media (https://openverse.org). Like PeerTubeStrategy it is trusted
// first-party code running in-process. Results point directly at the file
// (mimex.HTTP), not a torrent. It deliberately does not search: anonymous access
// is limited to 10 searches a day, which recommendations (one run a day) fit in.
//
// Credentials, see OptionCredentials, are optional and raise the limits.
type Recommender struct {
	client   *http.Client
	base     string
	id       string
	secret   string
	category string
	limiter  *rate.Limiter

	mu     sync.Mutex
	token  string
	expiry time.Time
	counts map[bool]openverseCount
}

type Option func(*Recommender)

// OptionCredentials sets the application credentials registered at
// POST /v1/auth_tokens/register/.
func OptionCredentials(id, secret string) Option {
	return func(t *Recommender) { t.id, t.secret = id, secret }
}

// OptionBase overrides the api base url, i.e. https://api.openverse.org/v1.
func OptionBase(base string) Option {
	return func(t *Recommender) { t.base = strings.TrimRight(base, "/") }
}

// OptionCategory sets the audio category recommendations are limited to,
// defaults to music. Only jamendo has a music category, the other sources are
// sound effects and speech. An empty category searches everything.
func OptionCategory(category string) Option {
	return func(t *Recommender) { t.category = category }
}

// OptionRate sets the maximum requests per second issued to openverse.
func OptionRate(requestsPerSecond float64) Option {
	return func(t *Recommender) { t.limiter = rate.NewLimiter(rate.Limit(requestsPerSecond), 1) }
}

func New(c *http.Client, options ...Option) *Recommender {
	t := &Recommender{
		client:   c,
		base:     openverseBase,
		category: "music",
		limiter:  rate.NewLimiter(1, 1),
		counts:   map[bool]openverseCount{},
	}

	for _, opt := range options {
		opt(t)
	}

	return t
}

func (t *Recommender) configured() bool {
	return t.id != "" && t.secret != ""
}

// pagesize is the largest page openverse allows this caller, anonymous requests
// are rejected above 20. The authenticated cap is not documented where we could
// read it, so this stays conservative.
func (t *Recommender) pagesize() uint {
	if t.configured() {
		return 100
	}

	return 20
}

// openverseWantsAudio reports whether a request restricted to mimetypes could be
// answered by openverse, which this strategy only uses for audio. No restriction
// means anything goes.
func openverseWantsAudio(mimetypes []string) bool {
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

// openverseURL builds the audio browse request, there is deliberately no q which
// is how random recommendations walk the catalogue.
func openverseURL(base string, adult bool, category string, size, page uint) string {
	v := url.Values{}
	v.Set("page_size", strconv.FormatUint(uint64(size), 10))
	v.Set("page", strconv.FormatUint(uint64(page), 10))
	v.Set("mature", strconv.FormatBool(adult))
	if category != "" {
		v.Set("category", category)
	}

	return base + "/audio/?" + v.Encode()
}

// openverseLicensed maps a result onto ddiscapi.Import_LicenseStatus, the same
// convention as the jamendo and archiveorg plugins: Licensed for a Creative
// Commons or public domain url (including cc0 and the public domain mark),
// otherwise Unknown. It never reports Unlicensed, a missing license url does not
// mean the work is unlicensed.
func openverseLicensed(a openverseAudio) ddiscapi.Import_LicenseStatus {
	l := strings.ToLower(a.LicenseURL)
	if strings.Contains(l, "creativecommons.org") || strings.Contains(l, "publicdomain") {
		return ddiscapi.Import_Licensed
	}

	return ddiscapi.Import_Unknown
}

// openverseImport converts a result into an Import fetched directly over http.
// The overview carries the source page only. The license travels in
// Import.LicenseUrl, and the creator and title that complete the Creative
// Commons attribution are in the import title. Openverse's own attribution
// sentence is boilerplate and not used.
func openverseImport(a openverseAudio) *ddiscapi.Import {
	title := a.Title
	if a.Creator != "" {
		title = a.Creator + " - " + a.Title
	}

	return &ddiscapi.Import{
		Uri:        a.URL,
		Uritype:    mimex.HTTP,
		Mimetype:   mimex.Audio,
		Title:      title,
		PosterPath: a.Thumbnail,
		Bytes:      a.Filesize,
		Source:     Source,
		Licensed:   openverseLicensed(a),
		LicenseUrl: a.LicenseURL,
		SourceUrl:  a.ForeignLandingURL,
	}
}

// bearer returns a live access token, exchanging the credentials when there is
// none or it is about to expire.
func (t *Recommender) bearer(ctx context.Context) (string, error) {
	// anonymous, lower limits.
	if !t.configured() {
		return "", nil
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.token != "" && time.Until(t.expiry) > time.Minute {
		return t.token, nil
	}

	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {t.id},
		"client_secret": {t.secret},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.base+"/auth_tokens/token/", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", openverseAgent)

	resp, err := t.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("openverse token request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("openverse token request failed: unexpected status %s", resp.Status)
	}

	var tok openverseToken
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return "", fmt.Errorf("failed to decode openverse token: %w", err)
	}

	t.token = tok.AccessToken
	t.expiry = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second)

	return t.token, nil
}

func (t *Recommender) invalidate(token string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.token == token {
		t.token = ""
	}
}

const openverseAgent = "retrovibed/openverse-discovery (+https://github.com/retrovibed/retrovibed)"

// get fetches target into out, retrying once with a fresh token when the
// cached one was rejected.
func (t *Recommender) get(ctx context.Context, target string, out any) error {
	for attempt := range 2 {
		token, err := t.bearer(ctx)
		if err != nil {
			return err
		}

		if err := t.limiter.Wait(ctx); err != nil {
			return err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", openverseAgent)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		resp, err := t.client.Do(req)
		if err != nil {
			return fmt.Errorf("openverse request failed: %w", err)
		}

		switch {
		case resp.StatusCode == http.StatusUnauthorized && attempt == 0 && token != "":
			resp.Body.Close()
			t.invalidate(token)
			continue
		case resp.StatusCode != http.StatusOK:
			resp.Body.Close()
			return fmt.Errorf("openverse request failed: unexpected status %s", resp.Status)
		}

		err = json.NewDecoder(resp.Body).Decode(out)
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("failed to decode openverse response: %w", err)
		}

		return nil
	}

	return fmt.Errorf("openverse request failed: token rejected")
}

// total is the number of results the unfiltered browse query has, cached for a
// day. Anonymous or not, each search is quota, and the total barely moves.
func (t *Recommender) total(ctx context.Context, adult bool) (uint, error) {
	t.mu.Lock()
	c := t.counts[adult]
	t.mu.Unlock()

	if c.total > 0 && time.Since(c.at) < openverseCountTTL {
		return c.total, nil
	}

	var resp openverseResponse
	if err := t.get(ctx, openverseURL(t.base, adult, t.category, 1, 1), &resp); err != nil {
		return 0, err
	}

	t.mu.Lock()
	t.counts[adult] = openverseCount{total: resp.ResultCount, at: time.Now()}
	t.mu.Unlock()

	return resp.ResultCount, nil
}

// Recommend implements searchplugin.R, emitting up to limit random audio
// results. openverse has no random endpoint, so a random page of the browse
// query is used. lang and public are ignored, openverse filters on neither.
func (t *Recommender) Recommend(ctx context.Context, mimetypes []string, limit uint, lang string, adult, public bool) iterx.Seq[*ddiscapi.Import] {
	return iterx.FromFn(func(ctx context.Context, yield func(*ddiscapi.Import) bool) error {
		if !openverseWantsAudio(mimetypes) {
			return nil
		}

		// a larger page is rejected (401), and each page costs search quota, so
		// a run emits at most one page.
		limit := min(langx.FirstNonZero(limit, 5), t.pagesize())

		total, err := t.total(ctx, adult)
		if err != nil {
			log.Printf("ddisc: openverse: recommendations failed to count results: %v", err)
			return err
		}

		pages := max(1, min(total, openverseMaxDepth)/limit)
		page := 1 + rand.UintN(pages)

		var resp openverseResponse
		if err := t.get(ctx, openverseURL(t.base, adult, t.category, limit, page), &resp); err != nil {
			log.Printf("ddisc: openverse: recommendations failed on page %d of %d: %v", page, pages, err)
			return err
		}

		log.Printf("ddisc: openverse: recommendations page %d of %d returned %d results", page, pages, len(resp.Results))

		for _, a := range resp.Results {
			imp := openverseImport(a)
			if imp.Uri == "" {
				continue
			}

			if !yield(imp) {
				return nil
			}
		}

		return nil
	})
}
