package community

import (
	"context"
	"errors"
	"log"
	"net/url"
	"slices"
	"sync"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/communityplugin"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/iterx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

// DiscoverStrategy finds communities, they aren't stored yet.
type DiscoverStrategy interface {
	Discover(ctx context.Context, req *deeppool.CommunitySearchRequest) iterx.Seq[Community]
}

// DeeppoolStrategy finds the communities hosted by deeppool.
func DeeppoolStrategy(client deeppool.Communities) DiscoverStrategy {
	return deeppoolStrategy{client: client}
}

type deeppoolStrategy struct {
	client deeppool.Communities
}

func (t deeppoolStrategy) Discover(_ context.Context, req *deeppool.CommunitySearchRequest) iterx.Seq[Community] {
	return iterx.FromFn(func(ctx context.Context, yield func(Community) bool) error {
		resp, err := t.client.Search(ctx, req.Query, req.Offset, req.Limit)
		if err != nil {
			return err
		}

		for _, c := range resp.Items {
			if !yield(CommunityFromDeeppool(c)) {
				return nil
			}
		}

		return nil
	})
}

// PluginStrategy finds custom communities: only this device knows about them and their content comes from the
// feed at their url. plugins find everything at once, there is nothing more for the following pages.
func PluginStrategy(plugins communityplugin.T) DiscoverStrategy {
	return pluginStrategy{plugins: plugins}
}

type pluginStrategy struct {
	plugins communityplugin.T
}

func (t pluginStrategy) Discover(_ context.Context, req *deeppool.CommunitySearchRequest) iterx.Seq[Community] {
	return iterx.FromFn(func(ctx context.Context, yield func(Community) bool) error {
		if req.Offset > 0 || stringsx.Blank(req.Query) {
			return nil
		}

		found := t.plugins.Search(ctx, req.Query)
		for c := range found.Each(ctx) {
			if uri, err := url.Parse(c.Url); err != nil || !slices.Contains([]string{"http", "https"}, uri.Scheme) || uri.Host == "" || Hosted(c.Url) {
				log.Println("ignoring community, its url must be a feed which isn't hosted by deeppool", c.Url)
				continue
			}

			if !yield(Community{
				ID:                         md5x.String(c.Url),
				AccountID:                  uuidx.Nil().String(),
				URL:                        c.Url,
				Description:                c.Description,
				Mimetype:                   c.Mimetype,
				Adult:                      c.Adult,
				DefaultLanguage:            c.DefaultLanguage,
				Genres:                     stringsx.First(c.Genres, uuidx.Nil().String()),
				SyncMimetype:               mimex.RSS,
				NextSyncAt:                 timex.NegInf(), // due: the feed hasn't been read yet.
				SyncCursorPublishedContent: uuidx.Nil().String(),
				AutodownloadWindow:         langx.FirstNonZero(time.Duration(c.AutodownloadWindow)*time.Second, AutodownloadEverything),
				CacheTTL:                   time.Duration(c.CacheTtl) * time.Second,
				PosterURL:                  c.PosterUrl,
			}) {
				return nil
			}
		}

		return found.Err()
	})
}

// Discover asks every strategy at once, stores what they find and yields the stored communities which have the
// genres and account of the request. A strategy which fails doesn't stop the others, its error is reported once
// all of them are done.
func Discover(_ context.Context, q sqlx.Queryer, req *deeppool.CommunitySearchRequest, strategies ...DiscoverStrategy) iterx.Seq[Community] {
	return iterx.FromFn(func(ctx context.Context, yield func(Community) bool) error {
		ctx, done := context.WithCancel(ctx)
		defer done()

		var (
			wg       sync.WaitGroup
			found    = make(chan Community)
			failures = make([]error, len(strategies))
			genres   = ddisc.FilterGenres(req.Genres, mimex.Audio, mimex.Video)
		)

		for i, s := range strategies {
			wg.Go(func() {
				seq := s.Discover(ctx, req)
				for c := range seq.Each(ctx) {
					select {
					case found <- c:
					case <-ctx.Done():
						failures[i] = ctx.Err()
						return
					}
				}
				failures[i] = seq.Err()
			})
		}

		go func() {
			wg.Wait()
			close(found)
		}()

		for c := range found {
			var local Community
			if err := CommunityInsertWithDefaults(ctx, q, c).Scan(&local); err != nil {
				log.Println(errorsx.Wrapf(err, "unable to upsert community: %s", c.URL))
				continue
			}

			if len(genres) > 0 && !slices.ContainsFunc(genres, ddiscapi.GenreSet(uuidx.FromStringOrNil(local.Genres)).Contains) {
				continue
			}

			if stringsx.Present(req.AccountId) && req.AccountId != uuidx.Nil().String() && req.AccountId != local.AccountID {
				continue
			}

			if !yield(local) {
				return nil
			}
		}

		return errors.Join(failures...)
	})
}
