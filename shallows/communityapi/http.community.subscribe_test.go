package communityapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/communityapi"
	"github.com/retrovibed/retrovibed/shallows/httpauthtest"
	"github.com/retrovibed/retrovibed/shallows/internal/grpcx"
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/metaapi"
	"github.com/stretchr/testify/require"
)

func newCommunityMockClient(communityID string) *http.Client {
	return httptestx.NewTestClient(func(req *http.Request) *http.Response {
		if req.Method == http.MethodGet && strings.Contains(req.URL.Path, communityID) {
			body, _ := json.Marshal(&deeppool.CommunityFindResponse{
				Community: &deeppool.Community{
					Id:          communityID,
					Description: communityID,
					Entropy:     uuidx.WithSuffix(1),
					Url:         "https://community.community.retrovibe.space",
				},
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(string(body))),
				Header:     make(http.Header),
			}
		}
		return &http.Response{
			StatusCode: http.StatusNotFound,
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Header:     make(http.Header),
		}
	})
}

func TestSubscribeEndpoint(t *testing.T) {
	// the encoded form of an unsubscribed community's subscribed_at (infinity).
	unsubscribed := grpcx.EncodeTime(timex.RFC3339NanoEncode(timex.Inf()))

	t.Run("subscribes to a community", func(t *testing.T) {
		var (
			p   meta.Profile
			v   meta.Authz
			sub community.Community
			got deeppool.CommunitySubscribeResponse
		)
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)
		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPOptionHTTPClient(newCommunityMockClient(communityID)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))

		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/subscribe",
			nil,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &got))
		require.Equal(t, communityID, got.Community.Id)
		require.NotEqual(t, unsubscribed, got.Community.SubscribedAt)

		require.NoError(t, community.CommunityFindByID(ctx, q, communityID).Scan(&sub))
		require.Equal(t, communityID, sub.ID)
	})

	t.Run("toggle unsubscribes", func(t *testing.T) {
		var (
			p   meta.Profile
			v   meta.Authz
			sub community.Community
			got deeppool.CommunitySubscribeResponse
		)
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)
		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPOptionHTTPClient(newCommunityMockClient(communityID)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)
		// subscribe
		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/subscribe",
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)
		got.Reset()
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &got))
		require.Equal(t, communityID, got.Community.Id)
		require.NotEqual(t, unsubscribed, got.Community.SubscribedAt)
		require.NoError(t, community.CommunityFindByID(ctx, q, communityID).Scan(&sub))
		// unsubscribe
		resp, req, err = httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/subscribe",
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)
		got.Reset()
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &got))
		require.Equal(t, communityID, got.Community.Id)
		require.Equal(t, unsubscribed, got.Community.SubscribedAt)
		require.NoError(t, community.CommunityFindByID(ctx, q, communityID).Scan(&sub))
		require.True(t, sub.SubscribedAt.Equal(timex.Inf()), "expected subscribed_at to be infinity after unsubscribe")
	})

	t.Run("resubscribe after unsubscribe", func(t *testing.T) {
		var (
			p   meta.Profile
			v   meta.Authz
			sub community.Community
			got deeppool.CommunitySubscribeResponse
		)
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)
		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPOptionHTTPClient(newCommunityMockClient(communityID)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)

		// subscribe
		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/subscribe",
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)
		got.Reset()
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &got))
		require.Equal(t, communityID, got.Community.Id)
		require.NotEqual(t, unsubscribed, got.Community.SubscribedAt)
		require.NoError(t, community.CommunityFindByID(ctx, q, communityID).Scan(&sub))
		// unsubscribe
		resp, req, err = httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/subscribe",
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)
		got.Reset()
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &got))
		require.Equal(t, communityID, got.Community.Id)
		require.Equal(t, unsubscribed, got.Community.SubscribedAt)
		require.NoError(t, community.CommunityFindByID(ctx, q, communityID).Scan(&sub))
		require.True(t, sub.SubscribedAt.Equal(timex.Inf()), "expected subscribed_at to be infinity after unsubscribe")
		// resubscribe
		resp, req, err = httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/subscribe",
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)
		got.Reset()
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &got))
		require.Equal(t, communityID, got.Community.Id)
		require.NotEqual(t, unsubscribed, got.Community.SubscribedAt)
		require.NoError(t, community.CommunityFindByID(ctx, q, communityID).Scan(&sub))
		require.Equal(t, communityID, sub.ID)
	})

	t.Run("forwards deeppool 402 status", func(t *testing.T) {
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

		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPOptionHTTPClient(httpx.NewFixedStatusClient(http.StatusPaymentRequired)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/subscribe",
			nil,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusPaymentRequired, resp.Code)
	})

	t.Run("forwards deeppool 405 status", func(t *testing.T) {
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

		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPOptionHTTPClient(httpx.NewFixedStatusClient(http.StatusMethodNotAllowed)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/subscribe",
			nil,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusMethodNotAllowed, resp.Code)
	})

	t.Run("forwards deeppool 429 status", func(t *testing.T) {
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

		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPOptionHTTPClient(httpx.NewFixedStatusClient(http.StatusTooManyRequests)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/subscribe",
			nil,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusTooManyRequests, resp.Code)
	})

	t.Run("custom communities never contact deeppool", func(t *testing.T) {
		var (
			ctx, done = testx.Context(t)
			q         = sqltestx.Metadatabase(t)
			p         meta.Profile
			v         meta.Authz
			sub       community.Community
		)
		defer done()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))
		require.NoError(t, community.CommunityInsertWithDefaults(ctx, q, community.Community{ID: uuidx.NewV7().String(), AccountID: uuidx.Nil().String(), Genres: uuidx.Nil().String(), SyncCursorPublishedContent: uuidx.Nil().String(), URL: "https://example.com/podcast.xml", SyncMimetype: mimex.RSS, NextSyncAt: timex.Inf()}).Scan(&sub))

		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)

		for _, subscribed := range []bool{true, false} {
			resp, req, err := httptestx.BuildRequestBytes(http.MethodPost, "/c/"+sub.ID+"/subscribe", nil, httptestx.RequestOptionAuthorization(token))
			require.NoError(t, err)
			routes.ServeHTTP(resp, req)
			require.Equal(t, http.StatusOK, resp.Code)
			require.NoError(t, community.CommunityFindByID(ctx, q, sub.ID).Scan(&sub))
			require.Equal(t, subscribed, sub.SubscribedAt.Before(timex.Inf()))
			require.Equal(t, "https://example.com/podcast.xml", sub.URL)
			require.False(t, sub.NextSyncAt.Before(timex.Inf()))
		}
	})
}
