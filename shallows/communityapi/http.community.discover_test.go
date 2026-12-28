package communityapi_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/iterx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/communityapi"
	"github.com/retrovibed/retrovibed/shallows/httpauthtest"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/websocketx"
	"github.com/stretchr/testify/require"
)

type strategyfn func(ctx context.Context, req *deeppool.CommunitySearchRequest, yield func(community.Community) bool) error

func (t strategyfn) Discover(_ context.Context, req *deeppool.CommunitySearchRequest) iterx.Seq[community.Community] {
	return iterx.FromFn(func(ctx context.Context, yield func(community.Community) bool) error { return t(ctx, req, yield) })
}

func TestDiscoverEndpoint(t *testing.T) {
	dial := func(ctx context.Context, t *testing.T, q sqlx.Queryer, query string, strategies ...community.DiscoverStrategy) *websocket.Conn {
		t.Helper()
		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPOptionDiscover(strategies...),
		).Bind(routes.PathPrefix("/c").Subrouter())
		server := httptest.NewServer(routes)
		t.Cleanup(server.Close)

		claims := jwtx.NewJWTClaims(uuidx.NewV4().String(), jwtx.ClaimsOptionAuthnExpiration())
		c, _, err := websocket.Dial(ctx, fmt.Sprintf("ws://%s/c/discover?%s", server.Listener.Addr(), query), &websocket.DialOptions{
			HTTPHeader: http.Header{"Authorization": []string{"Bearer " + httpauthtest.UnsafeClaimsToken(&claims, httpauthtest.UnsafeJWTSecretSource)}},
		})
		require.NoError(t, err)
		t.Cleanup(func() { c.CloseNow() }) //nolint: errcheck
		return c
	}

	receive := func(ctx context.Context, t *testing.T, c *websocket.Conn) (names []string, status websocket.StatusCode) {
		t.Helper()
		for {
			kind, data, err := c.Read(ctx)
			if err != nil {
				return names, websocket.CloseStatus(err)
			}
			require.Equal(t, websocket.MessageBinary, kind)

			var v deeppool.Community
			require.NoError(t, jsonx.Unmarshal(data, &v))
			names = append(names, v.Description)
		}
	}

	found := func(id string) strategyfn {
		return func(_ context.Context, req *deeppool.CommunitySearchRequest, yield func(community.Community) bool) error {
			yield(community.Community{ID: id, AccountID: uuidx.Nil().String(), Description: req.Query, Genres: uuidx.Nil().String(), SyncCursorPublishedContent: uuidx.Nil().String()})
			return nil
		}
	}

	t.Run("streams the communities and stores them", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		q := sqltestx.Metadatabase(t)
		id := uuidx.NewV7().String()

		names, status := receive(ctx, t, dial(ctx, t, q, "query=news", found(id)))
		require.Equal(t, []string{"news"}, names)
		require.Equal(t, websocket.StatusNormalClosure, status)

		var stored community.Community
		require.NoError(t, community.CommunityFindByID(ctx, q, id).Scan(&stored))
		require.Equal(t, "news", stored.Description)
	})

	t.Run("reports failures once everything is streamed", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		for _, code := range []int{http.StatusPaymentRequired, http.StatusMethodNotAllowed, http.StatusTooManyRequests} {
			failing := community.DeeppoolStrategy(deeppool.NewCommunities(httpx.NewFixedStatusClient(code)))
			names, status := receive(ctx, t, dial(ctx, t, sqltestx.Metadatabase(t), "query=news", failing, found(uuidx.NewV7().String())))
			require.Equal(t, []string{"news"}, names)
			require.Equal(t, websocketx.PrivateStatus(code), status)
		}

		_, status := receive(ctx, t, dial(ctx, t, sqltestx.Metadatabase(t), "", strategyfn(func(context.Context, *deeppool.CommunitySearchRequest, func(community.Community) bool) error {
			return fmt.Errorf("unreachable")
		})))
		require.Equal(t, websocketx.PrivateStatus(http.StatusBadGateway), status)
	})

	t.Run("stops when the client leaves", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		started, stopped := make(chan struct{}), make(chan struct{})
		c := dial(ctx, t, sqltestx.Metadatabase(t), "query=news", strategyfn(func(ctx context.Context, _ *deeppool.CommunitySearchRequest, _ func(community.Community) bool) error {
			close(started)
			<-ctx.Done()
			close(stopped)
			return ctx.Err()
		}))

		<-started
		require.NoError(t, c.CloseNow())
		select {
		case <-stopped:
		case <-time.After(10 * time.Second):
			require.Fail(t, "strategy was not stopped")
		}
	})

	t.Run("requires authentication", func(t *testing.T) {
		routes := mux.NewRouter()
		communityapi.NewHTTP(sqltestx.Metadatabase(t), communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource)).Bind(routes.PathPrefix("/c").Subrouter())
		resp := httptest.NewRecorder()
		routes.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/c/discover", strings.NewReader("")))
		require.GreaterOrEqual(t, resp.Code, http.StatusBadRequest)
		require.Less(t, resp.Code, http.StatusInternalServerError)
	})
}
