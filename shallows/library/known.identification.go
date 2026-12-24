package library

import (
	"context"
	"log"
	"runtime/trace"
	"strings"

	"github.com/Masterminds/squirrel"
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

// Identify the known media for the input, mimetype restricts candidates to a mimetype category, blank does not restrict.
func (t KnownIdentifier) Identify(ctx context.Context, mimetype string, i string) (res KnownScored, err error) {
	var (
		cleaned, query, subquery, release, episode string
		task                                       *trace.Task
	)

	ctx, task = trace.NewTask(ctx, "known.identify")
	defer task.End()

	trace.Logf(ctx, "input", "%q", i)

	// a miss is the unknown media.
	res = KnownScored{Known: Unknown()}

	if cleaned, _, _, err = t.cleaner.Clean(ctx, i); err != nil {
		log.Println("unable to clean query", err)
		query = i
	} else {
		query, subquery, release, episode = ParseReleaseEpisode(cleaned)
	}

	collation := KnownStringCollationEpisode(episode)
	squery := StripHallucinations(i, query)
	ssubquery := StripHallucinations(i, subquery)

	terms := strings.ReplaceAll(stringsx.CompactWhitespace(lucenex.Clean(query)), " ", " OR ")

	trace.Logf(ctx, "cleaned", "%q", cleaned)
	trace.Logf(ctx, "parsed", "title: %q subtitle: %q episode: %q release: %q", query, subquery, episode, release)
	trace.Logf(ctx, "lucene", "%q", terms)
	trace.Logf(ctx, "stripped", "%q | %q", squery, ssubquery)

	log.Printf("extracted mode: %T title: %q subtitle: %q episode: %q release: %q\n", t.cleaner, query, subquery, episode, release)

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
		OrderByClause(KnownOrderCollationNearest(collation)).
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
				res = cur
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
