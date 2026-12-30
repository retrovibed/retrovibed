package library

import (
	"context"
	"log"
	"runtime/trace"
	"strings"

	"github.com/Masterminds/squirrel"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/unsafepretty"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/duckdbx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/lucenex"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
)

type KnownScored struct {
	Known
	Relevance float64
}

func NewKnownIdentifier(q sqlx.Queryer, c QueryCleaner, options ...func(*KnownIdentifier)) *KnownIdentifier {
	return new(langx.Clone(KnownIdentifier{
		q:            q,
		cleaner:      c,
		Cutoff:       0.7,
		Threshold:    0.7,
		MinRelevance: 0.85,
		Limit:        8,
	}, options...))
}

// KnownIdentifierOptionDeeppool caches the closest deeppool search results on a local miss.
func KnownIdentifierOptionDeeppool(c KnownDeeppoolSearcher) func(*KnownIdentifier) {
	return func(t *KnownIdentifier) {
		t.deeppool = c
	}
}

type KnownIdentifier struct {
	deeppool     KnownDeeppoolSearcher
	q            sqlx.Queryer
	cleaner      QueryCleaner
	Cutoff       float32
	Threshold    float32
	MinRelevance float64
	Limit        uint
	Explicit     bool
}

// Identification is what was read from an input and the known media it matched.
type Identification struct {
	KnownScored // Unknown() on a miss.
	Parsed      struct {
		Title, Subtitle, Release, Collation string // title and subtitle have hallucinations stripped
	}
	Confidence, Garbled float32
	Modified            bool // the cleaner succeeded and changed the input.
}

// Description names the media: the known record, else confident model output, else fallback.
func (t Identification) Description(fallback string) string {
	collation := strings.ToUpper(t.Parsed.Collation)

	// the search returns the nearest episode, only an exact one may name the file.
	// both are blank for movies and a show's own row.
	if !uuidx.FromStringOrNil(t.UID).IsZero() && KnownCollationString(t.Collation) == collation {
		return stringsx.CompactWhitespace(stringsx.Join(" ", t.Title, collation, t.Known.Subtitle, t.Parsed.Release))
	}

	// a negative confidence means the model does not report one.
	confident := t.Garbled < 0.5 && (t.Confidence < 0 || t.Confidence*(1-t.Garbled) >= 0.8)
	if !t.Modified || !confident || stringsx.Blank(t.Parsed.Title) {
		return fallback
	}

	return stringsx.CompactWhitespace(stringsx.Join(" ", t.Parsed.Title, collation, t.Parsed.Subtitle, t.Parsed.Release))
}

// Describe identifies the input and names it, using fallback when nothing better is available.
func (t KnownIdentifier) Describe(ctx context.Context, mimetype, input, fallback string) (res Identification, desc, auto string, err error) {
	if res, err = t.Identify(ctx, mimex.Category(mimetype), input); err != nil {
		return res, fallback, NormalizedDescription(fallback), err
	}

	desc = res.Description(fallback)

	return res, desc, NormalizedDescription(desc), nil
}

// Identify the known media for the input, mimetype restricts candidates to a mimetype category, blank does not restrict.
func (t KnownIdentifier) Identify(ctx context.Context, mimetype string, i string) (res Identification, err error) {
	var (
		cleaned, query, subquery, release, collation string
		confidence, garbled                          float32
		task                                         *trace.Task
	)

	ctx, task = trace.NewTask(ctx, "known.identify")
	defer task.End()

	trace.Logf(ctx, "input", "%q", i)

	// a miss is the unknown media.
	res.KnownScored = KnownScored{Known: Unknown()}

	if cleaned, confidence, garbled, err = t.cleaner.Clean(ctx, i); err != nil {
		log.Println("unable to clean query", err)
		query = i
	} else {
		query, subquery, release, collation = ParseReleaseCollation(cleaned)
		res.Modified = cleaned != i
	}

	log.Println("unmodified", unsafepretty.Print(i, unsafepretty.OptionNewlineRunes('|')))
	log.Println("neural scores confidence", confidence, "garbled", garbled)
	log.Println("neural result", unsafepretty.Print(i, unsafepretty.OptionNewlineRunes('|')), "->", unsafepretty.Print(cleaned, unsafepretty.OptionNewlineRunes('|')))
	log.Println("neural parsed", query, "|", collation, "|", subquery, "|", release)

	squery := StripHallucinations(i, query)
	ssubquery := StripHallucinations(i, subquery)

	res.Confidence, res.Garbled = confidence, garbled
	res.Parsed.Title, res.Parsed.Subtitle, res.Parsed.Release, res.Parsed.Collation = squery, ssubquery, release, collation

	terms := strings.ReplaceAll(stringsx.CompactWhitespace(lucenex.Clean(query)), " ", " OR ")

	trace.Logf(ctx, "cleaned", "%q", cleaned)
	trace.Logf(ctx, "parsed", "title: %q subtitle: %q collation: %q release: %q", query, subquery, collation, release)
	trace.Logf(ctx, "lucene", "%q", terms)
	trace.Logf(ctx, "stripped", "%q | %q", squery, ssubquery)

	log.Printf("extracted mode: %T title: %q subtitle: %q collation: %q release: %q\n", t.cleaner, query, subquery, collation, release)

	// nothing to search with (i.e. the cleaner detected a messy input), an empty lucene query would
	// match the entire catalog.
	if stringsx.Blank(terms) {
		return res, nil
	}

	q := KnownSearchBuilder().Where(squirrel.And{
		KnownQueryExplicit(t.Explicit),
		KnownQueryMimetype(mimetype),
		lucenex.Query(duckdbx.NewLucene(), terms, lucenex.WithDefaultField("auto_description")),
	}).
		OrderByClause(KnownOrderCollationNearest(KnownStringCollationEpisode(collation))).
		OrderByClause(KnownOrderReleasedNearest(KnownStringRelease(release))).
		OrderByClause(KnownOrderTitleSimilarity(squery, t.Threshold)).
		OrderByClause(KnownOrderSubtitleSimilarity(ssubquery, t.Threshold)).
		Limit(uint64(t.Limit))

	search := func() error {
		scanner := sqlx.Scan(KnownSearch(ctx, t.q, q))

		for v := range scanner.Iter() {
			cur := KnownScored{Known: v}
			if err := KnownScoreByID(ctx, t.q, v.UID, squery, t.Cutoff).Scan(&cur.Relevance); err != nil {
				log.Println("unable to score", v.UID, err)
				continue
			}

			// only candidates exceeding the minimum relevance can be identified.
			if cur.Relevance > max(res.Relevance, t.MinRelevance) {
				res.KnownScored = cur
			}
		}

		return scanner.Err()
	}

	if err := search(); err != nil {
		return res, err
	}

	// a local miss, cache the closest deeppool matches and try again.
	if t.deeppool != nil && uuidx.FromStringOrNil(res.UID).IsZero() {
		if err := KnownCacheFromDeeppool(ctx, t.q, t.deeppool, mimetype, query); err != nil {
			log.Println("unable to cache deeppool known media", err)
		} else if err := search(); err != nil {
			return res, err
		}
	}

	trace.Logf(ctx, "result", "title: %q relevance: %v", res.Title, res.Relevance)

	return res, nil
}
