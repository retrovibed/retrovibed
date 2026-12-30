package community_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/iterx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/stretchr/testify/require"
)

type pluginfn func(ctx context.Context, query string, yield func(*deeppool.Community) bool) error

func (t pluginfn) Search(_ context.Context, query string) iterx.Seq[*deeppool.Community] {
	return iterx.FromFn(func(ctx context.Context, yield func(*deeppool.Community) bool) error { return t(ctx, query, yield) })
}

func TestDiscover(t *testing.T) {
	finds := func(found ...*deeppool.Community) community.DiscoverStrategy {
		return community.PluginStrategy(pluginfn(func(_ context.Context, _ string, yield func(*deeppool.Community) bool) error {
			for _, c := range found {
				if !yield(c) {
					return nil
				}
			}
			return nil
		}))
	}

	discover := func(ctx context.Context, q sqlx.Queryer, req *deeppool.CommunitySearchRequest, strategies ...community.DiscoverStrategy) (names []string, err error) {
		seq := community.Discover(ctx, q, req, strategies...)
		for c := range seq.Each(ctx) {
			names = append(names, c.Description)
		}
		return names, seq.Err()
	}

	news := &deeppool.CommunitySearchRequest{Query: "news"}

	t.Run("a failing strategy keeps what the others find", func(t *testing.T) {
		names, err := discover(t.Context(), sqltestx.Metadatabase(t), news,
			community.DeeppoolStrategy(deeppool.NewCommunities(httpx.NewFixedStatusClient(http.StatusPaymentRequired))),
			finds(&deeppool.Community{Url: "https://example.com/1.xml", Description: "one"}),
		)
		require.Equal(t, []string{"one"}, names)
		cause, ok := httpx.Errored(err)
		require.True(t, ok)
		require.Equal(t, http.StatusPaymentRequired, cause.Code)
	})

	t.Run("a slow strategy doesn't hold up the others and is stopped", func(t *testing.T) {
		ctx, done := context.WithTimeout(t.Context(), 30*time.Second)
		defer done()

		stopped := make(chan struct{})
		slow := community.PluginStrategy(pluginfn(func(ctx context.Context, _ string, _ func(*deeppool.Community) bool) error {
			defer close(stopped)
			<-ctx.Done()
			return ctx.Err()
		}))

		seq := community.Discover(ctx, sqltestx.Metadatabase(t), news, slow, finds(&deeppool.Community{Url: "https://example.com/1.xml", Description: "one"}))
		for c := range seq.Each(ctx) {
			require.Equal(t, "one", c.Description)
			break
		}
		require.NoError(t, seq.Err())

		select {
		case <-stopped:
		case <-ctx.Done():
			require.Fail(t, "strategy was not stopped")
		}
	})

	t.Run("a blank query and the following pages only ask deeppool", func(t *testing.T) {
		client := httptestx.NewTestClient(func(req *http.Request) *http.Response {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"items":[{"id":"` + uuidx.NewV7().String() + `","description":"hosted"}]}`))}
		})
		plugin := community.PluginStrategy(pluginfn(func(_ context.Context, query string, _ func(*deeppool.Community) bool) error {
			require.Fail(t, "unexpected search", query)
			return nil
		}))

		for _, req := range []*deeppool.CommunitySearchRequest{{}, {Query: " "}, {Query: "news", Offset: 1}} {
			names, err := discover(t.Context(), sqltestx.Metadatabase(t), req, plugin, community.DeeppoolStrategy(deeppool.NewCommunities(client)))
			require.NoError(t, err)
			require.Equal(t, []string{"hosted"}, names)
		}
	})

	t.Run("stores custom communities, finding one again keeps its subscription and settings", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)
		feed := &deeppool.Community{Id: uuidx.NewV7().String(), AccountId: uuidx.NewV4().String(), Url: "https://example.com/podcast.xml", Description: "daily", Mimetype: mimex.Audio, AutodownloadWindow: 3600, CacheTtl: 60, PosterUrl: "https://example.com/1.jpg"}

		names, err := discover(t.Context(), q, news, finds(
			feed,
			&deeppool.Community{Url: "https://example.com/everything.xml", Description: "everything"},
			&deeppool.Community{Url: "file:///etc/passwd", Description: "invalid"},
			&deeppool.Community{Url: community.CommunityURLFromDomain("example"), Description: "hosted"},
		))
		require.NoError(t, err)
		require.Equal(t, []string{"daily", "everything"}, names)

		var c, everything community.Community
		require.NoError(t, community.CommunityFindByID(t.Context(), q, md5x.String("https://example.com/everything.xml")).Scan(&everything))
		require.Equal(t, community.AutodownloadEverything, everything.AutodownloadWindow)
		require.NoError(t, community.CommunityFindByID(t.Context(), q, md5x.String(feed.Url)).Scan(&c))
		require.Equal(t, uuidx.Nil().String(), c.AccountID)
		require.Equal(t, mimex.Audio, c.Mimetype)
		require.Equal(t, time.Hour, c.AutodownloadWindow)
		require.Equal(t, time.Minute, c.CacheTTL)
		require.Equal(t, "https://example.com/1.jpg", c.PosterURL)
		require.False(t, c.SubscribedAt.Before(timex.Inf()))
		require.Equal(t, mimex.RSS, c.SyncMimetype)
		require.True(t, c.NextSyncAt.Before(time.Now()), "due, the feed hasn't been read")

		require.NoError(t, community.CommunitySubscribe(t.Context(), q, c.ID).Scan(&c))
		feed.Description, feed.AutodownloadWindow, feed.CacheTtl, feed.PosterUrl = "changed", 0, 0, ""
		seq := community.Discover(t.Context(), q, news, finds(feed))
		for c := range seq.Each(t.Context()) {
			require.Equal(t, "changed", c.Description)
			require.True(t, c.SubscribedAt.Before(timex.Inf()))
			require.Equal(t, time.Hour, c.AutodownloadWindow)
			require.Equal(t, time.Minute, c.CacheTTL)
			require.Equal(t, "https://example.com/1.jpg", c.PosterURL)
		}
		require.NoError(t, seq.Err())
	})

	t.Run("the results of deeppool keep the genres known by this device", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)
		c := community.Community{ID: uuidx.NewV7().String(), AccountID: uuidx.Nil().String(), Description: "business", Genres: ddiscapi.NewGenreSet(ddiscapi.GenreNews).String(), SyncCursorPublishedContent: uuidx.Nil().String()}
		require.NoError(t, community.CommunityInsertWithDefaults(t.Context(), q, c).Scan(&c))
		client := httptestx.NewTestClient(func(req *http.Request) *http.Response {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"items":[{"id":"` + c.ID + `","description":"updated"}]}`))}
		})

		names, err := discover(t.Context(), q, &deeppool.CommunitySearchRequest{Genres: []string{string(ddiscapi.GenreNews)}}, community.DeeppoolStrategy(deeppool.NewCommunities(client)))
		require.NoError(t, err)
		require.Equal(t, []string{"updated"}, names)
	})

	t.Run("filters by genre and account", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)
		found := finds(
			&deeppool.Community{Url: "https://example.com/1.xml", Description: "business", Genres: ddiscapi.NewGenreSet(ddiscapi.GenreNews, ddiscapi.GenreNewsBusiness).String()},
			&deeppool.Community{Url: "https://example.com/2.xml", Description: "none"},
		)

		names, err := discover(t.Context(), q, &deeppool.CommunitySearchRequest{Query: "news", Genres: []string{string(ddiscapi.GenreNewsBusiness), string(ddiscapi.GenreMusicJazz)}}, found)
		require.NoError(t, err)
		require.Equal(t, []string{"business"}, names)

		names, err = discover(t.Context(), q, &deeppool.CommunitySearchRequest{Query: "news", AccountId: uuidx.NewV4().String()}, found)
		require.NoError(t, err)
		require.Empty(t, names)
	})
}
