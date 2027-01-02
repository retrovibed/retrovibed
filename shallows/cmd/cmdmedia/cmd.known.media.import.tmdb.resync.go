package cmdmedia

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"strconv"
	"sync"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/alecthomas/kong"
	"github.com/retrovibed/retrovibed/retroapi/asynccompute"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/debugx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/library"

	tmdb "github.com/cyruzin/golang-tmdb"
)

type tmdbresync struct {
	Database    string `flag:"" name:"database" help:"cache database containing the records marked resync" default:"${vars_user_cache_directory}/cache.db"`
	APIKey      string `flag:"" name:"apikey" help:"api key for requests" require:"true" env:"RETROVIBED_TMDB_APIKEY"`
	URL         string `flag:"" name:"baseurl" help:"url base for image assets" default:"https://image.tmdb.org/t/p/original"`
	Lang        string `flag:"" name:"lang" help:"language to request from tmdb" default:"en-US"`
	Attempts    uint   `flag:"" name:"attempts" help:"set maximum number of attempts per request" default:"5"`
	Concurrency uint16 `flag:"" name:"concurrency" help:"maximum number of requests to make concurrently" default:"8"`
	Endpoint    string `flag:"" name:"tmdb-endpoint" help:"override the tmdb api base url" hidden:"true"`
}

func (t tmdbresync) Run(kctx *kong.Context, gctx *cmdopts.Global) (err error) {
	c, err := tmdb.Init(t.APIKey)
	if err != nil {
		return errorsx.Wrap(err, "unable to initialize tmdb client")
	}
	c.SetClientAutoRetry()
	c.SetCustomBaseURL(stringsx.First(t.Endpoint, c.GetBaseURL()))

	db, err := cmdopts.DatabaseCache(gctx.Context, t.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	return t.run(gctx.Context, db, c, kctx.Stdout)
}

// run fetches the marked records again, writes those which changed to out and
// clears the mark of every record tmdb returned.
func (t tmdbresync) run(ctx context.Context, db *sql.DB, c *tmdb.Client, out io.Writer) (err error) {
	var m sync.Mutex // guards the encoder.

	enc := jsonl.NewEncoder(out)

	// a job is a movie, or a series along with its episodes.
	pool := asynccompute.New(func(ctx context.Context, root string) error {
		var (
			season  uint32
			show    library.Known
			details *tmdb.TVSeasonDetails
		)

		// ordering by collation keeps the episodes of a season adjacent.
		q := sqlx.Scan(library.KnownSearch(ctx, db, library.KnownSearchBuilder().Where(squirrel.And{
			squirrel.Eq{"resync": true},
			library.KnownQuerySource("tmdb"),
			squirrel.Or{squirrel.Eq{"uid": root}, library.KnownQueryParentUID(root)},
		}).OrderBy(`"collation" ASC`)))

		for v := range q.Iter() {
			var (
				updated library.Known
				found   bool
				err     error
			)

			if v.ParentUID == uuidx.Nil().String() {
				updated, found, err = t.standalone(ctx, c, v)
				if tmdbNotFound(err) {
					log.Println("not found, leaving marked", v.UID, v.Title)
					continue
				}
			} else {
				if details == nil || season != v.Collation>>16 {
					season = v.Collation >> 16
					show, details, err = t.season(ctx, db, c, v)
				}

				if err == nil {
					updated, found = t.episode(v, show, details)
				}
			}

			if err != nil {
				return errorsx.Wrapf(err, "unable to resync %s", v.UID)
			}

			if !found {
				continue
			}

			if updated.Md5 != v.Md5 {
				m.Lock()
				err = enc.Encode(langx.Clone(updated, timex.JSONSafeEncodeOption))
				m.Unlock()

				if err != nil {
					return errorsx.Wrap(err, "unable to encode media")
				}
			}

			if _, err = db.ExecContext(ctx, "UPDATE cache.library_known_media SET resync = false WHERE uid = ?", v.UID); err != nil {
				return errorsx.Wrap(err, "unable to clear resync mark")
			}
		}

		return errorsx.Wrapf(q.Err(), "unable to read the marked records of %s", root)
	}, asynccompute.Workers[string](t.Concurrency), asynccompute.Backlog[string](t.Concurrency))

	// episodes are grouped under their series.
	rows, err := db.QueryContext(ctx, "SELECT DISTINCT (CASE WHEN parent_uid = ? THEN uid ELSE parent_uid END)::VARCHAR FROM cache.library_known_media WHERE resync AND source = 'tmdb'", uuidx.Nil().String())
	if err != nil {
		return errorsx.Compact(errorsx.Wrap(err, "unable to query marked records"), asynccompute.Shutdown(ctx, pool))
	}
	defer rows.Close()

	for rows.Next() {
		var root string

		if err = rows.Scan(&root); err != nil {
			break
		}

		if err = pool.Run(ctx, root); err != nil {
			break
		}
	}

	if err = errorsx.Compact(err, rows.Err(), asynccompute.Shutdown(ctx, pool)); err != nil {
		return err
	}

	marked, err := sqlx.Count(ctx, db, "SELECT COUNT(*) FROM cache.library_known_media WHERE resync")
	if err != nil {
		return errorsx.Wrap(err, "unable to count marked records")
	}

	log.Println("resync completed, records still marked", marked)

	return nil
}

// standalone fetches a movie or series, determined by which of the two generates
// the record's uid. reports false when neither does.
func (t tmdbresync) standalone(ctx context.Context, c *tmdb.Client, v library.Known) (library.Known, bool, error) {
	id, err := strconv.ParseUint(v.ID, 10, 64)
	if err != nil {
		return v, false, errorsx.Wrapf(err, "invalid tmdb id %s", v.ID)
	}

	images := &tmdbimport{URL: t.URL}
	options := map[string]string{"language": t.Lang}

	switch v.UID {
	case ddiscapi.ImportedMediaUintID(v.Source, id, ddiscapi.KindMovie):
		d, err := tmdbattempt(ctx, t.Attempts, func() (*tmdb.MovieDetails, error) {
			return c.GetMovieDetails(int(id), options)
		})
		if err != nil {
			return v, false, err
		}

		v.Adult = d.Adult
		v.Title = d.Title
		v.OriginalTitle = d.OriginalTitle
		v.OriginalLanguage = d.OriginalLanguage
		v.Overview = d.Overview
		v.Popularity = float64(d.Popularity)
		v.PosterPath = images.imgpath(d.PosterPath)
		v.BackdropPath = images.imgpath(d.BackdropPath)
		v.Released = errorsx.ZeroDebug[time.Time](debugx.Fn)(time.Parse(time.DateOnly, d.ReleaseDate))

		return tmdbhashed(v, d), true, nil
	case ddiscapi.ImportedMediaUintID(v.Source, id, ddiscapi.KindSeries):
		d, err := tmdbattempt(ctx, t.Attempts, func() (*tmdb.TVDetails, error) {
			return c.GetTVDetails(int(id), options)
		})
		if err != nil {
			return v, false, err
		}

		v.Title = d.Name
		v.OriginalTitle = d.OriginalName
		v.OriginalLanguage = d.OriginalLanguage
		v.Overview = d.Overview
		v.Popularity = float64(d.Popularity)
		v.PosterPath = images.imgpath(d.PosterPath)
		v.BackdropPath = images.imgpath(d.BackdropPath)
		v.Released = errorsx.ZeroDebug[time.Time](debugx.Fn)(time.Parse(time.DateOnly, d.FirstAirDate))

		return tmdbhashed(v, d), true, nil
	default:
		log.Println("neither a movie nor a series, leaving marked", v.UID, v.Title)
		return v, false, nil
	}
}

// season fetches the series and season of an episode. the season is empty when
// either no longer exists.
func (t tmdbresync) season(ctx context.Context, db *sql.DB, c *tmdb.Client, v library.Known) (show library.Known, _ *tmdb.TVSeasonDetails, _ error) {
	if err := library.KnownFindByID(ctx, db, v.ParentUID).Scan(&show); errors.Is(err, sql.ErrNoRows) {
		log.Println("series record missing, leaving marked", v.ParentUID)
		return show, &tmdb.TVSeasonDetails{}, nil
	} else if err != nil {
		return show, nil, errorsx.Wrapf(err, "unable to lookup series %s", v.ParentUID)
	}

	showid, err := strconv.Atoi(show.ID)
	if err != nil {
		return show, nil, errorsx.Wrapf(err, "invalid tmdb id for series %s", show.UID)
	}

	season := int(v.Collation >> 16)
	if season == int(library.KnownCollationSpecialsSeason) {
		season = 0
	}

	details, err := tmdbattempt(ctx, t.Attempts, func() (*tmdb.TVSeasonDetails, error) {
		return c.GetTVSeasonDetails(showid, season, map[string]string{"language": t.Lang})
	})
	if tmdbNotFound(err) {
		log.Println("season not found, leaving marked", show.Title, season)
		return show, &tmdb.TVSeasonDetails{}, nil
	}

	return show, details, err
}

// episode updates v from its season, reporting false when the season no longer
// lists it.
func (t tmdbresync) episode(v library.Known, show library.Known, details *tmdb.TVSeasonDetails) (library.Known, bool) {
	images := &tmdbimport{URL: t.URL}

	for _, ep := range details.Episodes {
		if strconv.FormatInt(ep.ID, 10) != v.ID {
			continue
		}

		still := images.imgpath(ep.StillPath)
		v.Title = show.Title
		v.OriginalTitle = show.OriginalTitle
		v.OriginalLanguage = show.OriginalLanguage
		v.Subtitle = ep.Name
		v.Overview = ep.Overview
		v.PosterPath = stringsx.First(still, show.PosterPath)
		v.BackdropPath = stringsx.First(still, show.BackdropPath)
		v.Released = errorsx.ZeroDebug[time.Time](debugx.Fn)(time.Parse(time.DateOnly, ep.AirDate))

		// hashing the episode matches the importer.
		return tmdbhashed(v, ep), true
	}

	return v, false
}

// tmdbattempt retries fetch with backoff, giving up immediately when the
// resource does not exist.
func tmdbattempt[T any](ctx context.Context, limit uint, fetch func() (T, error)) (T, error) {
	bs := backoffx.New(backoffx.Exponential(time.Second), backoffx.Maximum(time.Minute))

	return backoffx.AttemptV(ctx, bs, func(ctx context.Context, attempts uint) (zero T, _ error) {
		if attempts > limit {
			return zero, backoffx.ErrStopAttempts
		}

		d, err := fetch()
		if tmdbNotFound(err) {
			return zero, errors.Join(backoffx.ErrStopAttempts, err)
		}

		return d, err
	})
}

// tmdbhashed sets the content hash of v from the tmdb payload it was built from.
func tmdbhashed(v library.Known, payload any) library.Known {
	uid := uuidx.FromBytesOrNil(md5x.JSON(payload).Sum(nil))
	v.Md5, v.Md5Lower = uid.String(), binary.LittleEndian.Uint64(uuidx.LowN(uid, 64))
	return v
}
