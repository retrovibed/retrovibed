package communityapi_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/communityapi"
	"github.com/retrovibed/retrovibed/shallows/httpauthtest"
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/metaapi"
	"github.com/stretchr/testify/require"
)

func TestSearchEndpoint(t *testing.T) {
	t.Run("response items reflect local DB state", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			p           meta.Profile
			v           meta.Authz
			communityID = uuidx.NewV7().String()
		)
		defer done()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		require.NoError(t, community.CommunityInsertWithDefaults(ctx, q, community.Community{
			ID: communityID, AccountID: uuidx.Nil().String(), URL: "https://testcommunity.community.retrovibe.space", Genres: uuidx.Nil().String(), SyncCursorPublishedContent: uuidx.Nil().String(),
		}).Scan(&community.Community{}))

		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodGet,
			"/c/",
			nil,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var searchResp deeppool.CommunitySearchResponse
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &searchResp))
		require.Len(t, searchResp.Items, 1)
		require.Equal(t, communityID, searchResp.Items[0].Id)
		require.Equal(t, "https://testcommunity.community.retrovibe.space", searchResp.Items[0].Url)
		require.NotEmpty(t, searchResp.Items[0].SubscribedAt)
	})

	t.Run("answers from the local table", func(t *testing.T) {
		account := uuidx.NewV4().String()

		search := func(t *testing.T, q sqlx.Queryer, params url.Values) []string {
			t.Helper()
			var (
				p   meta.Profile
				v   meta.Authz
				got deeppool.CommunitySearchResponse
			)

			require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
			require.NoError(t, meta.ProfileInsertWithDefaults(t.Context(), q, p).Scan(&p))
			require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
			require.NoError(t, meta.AuthzInsertWithDefaults(t.Context(), q, v).Scan(&v))

			routes := mux.NewRouter()
			communityapi.NewHTTP(
				q,
				communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
				communityapi.HTTPOptionHTTPClient(httptestx.NewTestClient(func(req *http.Request) *http.Response {
					require.Fail(t, "deeppool must not be asked", req.URL)
					return nil
				})),
			).Bind(routes.PathPrefix("/c").Subrouter())

			claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration(), jwtx.ClaimsOptionIssuer(account)), metaapi.TokenOptionFromAuthz(v)))
			resp, req, err := httptestx.BuildRequestBytes(
				http.MethodGet,
				"/c/?"+params.Encode(),
				nil,
				httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
			)
			require.NoError(t, err)
			routes.ServeHTTP(resp, req)
			require.Equal(t, http.StatusOK, resp.Code)

			require.NoError(t, jsonx.UnmarshalRead(resp.Body, &got))
			names := []string{}
			for _, c := range got.Items {
				names = append(names, c.Description)
			}
			return names
		}

		insert := func(t *testing.T, q sqlx.Queryer, accountID, uri, description string, genres ...ddiscapi.Genre) (c community.Community) {
			t.Helper()
			require.NoError(t, community.CommunityInsertWithDefaults(t.Context(), q, community.Community{ID: uuidx.NewV7().String(), AccountID: accountID, URL: uri, Description: description, Genres: ddiscapi.NewGenreSet(genres...).String(), SyncCursorPublishedContent: uuidx.Nil().String()}).Scan(&c))
			return c
		}

		t.Run("matches the url", func(t *testing.T) {
			q := sqltestx.Metadatabase(t)
			insert(t, q, uuidx.Nil().String(), "https://kitchen.community.retrovibe.space", "recipes")
			insert(t, q, uuidx.Nil().String(), "https://garden.community.retrovibe.space", "plants")

			require.Equal(t, []string{"recipes"}, search(t, q, url.Values{"query": {"kitchen"}}))
		})

		t.Run("communities of the account are first, and pages", func(t *testing.T) {
			q := sqltestx.Metadatabase(t)
			insert(t, q, uuidx.NewV4().String(), "", "other")
			insert(t, q, account, "", "own")

			require.Equal(t, []string{"own", "other"}, search(t, q, url.Values{}))
			require.Equal(t, []string{"other"}, search(t, q, url.Values{"limit": {"1"}, "offset": {"1"}}))
			require.Equal(t, []string{"own"}, search(t, q, url.Values{"account_id": {account}}))
		})

		t.Run("matches any of the genres, combined with the query", func(t *testing.T) {
			q := sqltestx.Metadatabase(t)
			insert(t, q, uuidx.Nil().String(), "", "business", ddiscapi.GenreNews, ddiscapi.GenreNewsBusiness)
			insert(t, q, uuidx.Nil().String(), "", "comedy", ddiscapi.GenreVideoComedy)
			insert(t, q, uuidx.Nil().String(), "", "jazz", ddiscapi.GenreMusicJazz)
			insert(t, q, uuidx.Nil().String(), "", "none")
			business, comedy := string(ddiscapi.GenreNewsBusiness), string(ddiscapi.GenreVideoComedy)

			require.Equal(t, []string{"business"}, search(t, q, url.Values{"genres": {business}}))
			require.ElementsMatch(t, []string{"business", "comedy"}, search(t, q, url.Values{"genres": {business, comedy}}))
			require.Equal(t, []string{"comedy"}, search(t, q, url.Values{"genres": {business, comedy}, "query": {"comedy"}}))
			require.Empty(t, search(t, q, url.Values{"genres": {string(ddiscapi.GenreMusicRock)}}))
		})
	})
}
