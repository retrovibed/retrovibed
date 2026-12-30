package communityapi_test

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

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
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/metaapi"
	"github.com/stretchr/testify/require"
)

func newResyncMockClient(communityID string, items ...*deeppool.PublishedContent) *http.Client {
	return httptestx.NewTestClient(func(req *http.Request) *http.Response {
		switch {
		case req.Method == http.MethodGet && strings.HasPrefix(req.URL.Path, "/c/") && strings.Contains(req.URL.Path, communityID):
			body, _ := jsonx.Marshal(&deeppool.CommunityFindResponse{
				Community: &deeppool.Community{
					Id:          communityID,
					Description: communityID,
					Entropy:     uuidx.WithSuffix(1),
					Url:         "https://resynced.community.retrovibe.space",
				},
			})
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(body))), Header: make(http.Header)}
		case req.Method == http.MethodGet && req.URL.Path == "/p/sync" && req.URL.Query().Get("community_id") == communityID && req.URL.Query().Get("sync") == uuidx.Nil().String():
			body, _ := jsonx.Marshal(&deeppool.PublishedContentSearchResponse{Items: items})
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(body))), Header: make(http.Header)}
		default:
			return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(`{}`)), Header: make(http.Header)}
		}
	})
}

func TestResyncEndpoint(t *testing.T) {
	t.Run("refreshes community metadata and returns local published content", func(t *testing.T) {
		var (
			p   meta.Profile
			v   meta.Authz
			sub community.Community
			pc  community.PublishedContent
		)
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)
		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		before := time.Now().Add(-time.Hour)
		sub = community.Community{ID: communityID, AccountID: uuidx.Nil().String(), Genres: uuidx.Nil().String(), SyncCursorPublishedContent: uuidx.Nil().String(), NextSyncAt: before}
		require.NoError(t, community.CommunityInsertWithDefaults(ctx, q, sub).Scan(&sub))

		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPOptionHTTPClient(newResyncMockClient(communityID)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))

		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/resync",
			nil,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var result deeppool.PublishedContentSearchResponse
		require.NoError(t, jsonx.Unmarshal(resp.Body.Bytes(), &result))
		require.Equal(t, communityID, result.Community.Id)
		require.Equal(t, "https://resynced.community.retrovibe.space", result.Community.Url)
		require.Len(t, result.Items, 1)
		require.Equal(t, pc.ID, result.Items[0].Id)

		var updated community.Community
		require.NoError(t, community.CommunityFindByID(ctx, q, communityID).Scan(&updated))
		require.Equal(t, "https://resynced.community.retrovibe.space", updated.URL)
		require.True(t, updated.NextSyncAt.After(time.Now()))
	})

	t.Run("stores and returns the content published by other accounts", func(t *testing.T) {
		var (
			p meta.Profile
			v meta.Authz
		)
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)
		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		item := &deeppool.PublishedContent{
			Id:          uuidx.NewV7().String(),
			CommunityId: communityID,
			Uri:         "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567",
			Title:       "published by someone else",
		}

		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPOptionHTTPClient(newResyncMockClient(communityID, item)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))

		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/resync",
			nil,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var result deeppool.PublishedContentSearchResponse
		require.NoError(t, jsonx.Unmarshal(resp.Body.Bytes(), &result))
		require.Len(t, result.Items, 1)
		require.Equal(t, item.Id, result.Items[0].Id)
		require.Equal(t, item.Title, result.Items[0].Title)
	})

	t.Run("hands back a cursor that skips its own results", func(t *testing.T) {
		var (
			p   meta.Profile
			v   meta.Authz
			sub community.Community
		)
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)
		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		sub = community.Community{ID: communityID, AccountID: uuidx.Nil().String(), Genres: uuidx.Nil().String(), SyncCursorPublishedContent: uuidx.Nil().String(), NextSyncAt: time.Now().Add(-time.Hour)}
		require.NoError(t, community.CommunityInsertWithDefaults(ctx, q, sub).Scan(&sub))

		for range 2 {
			var pc community.PublishedContent
			require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
				p.ID = uuidx.NewV7().String()
				p.CommunityID = communityID
				p.LibraryID = uuidx.NewV7().String()
				p.PublishedAt = time.Now()
			}))
			require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))
		}

		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPOptionHTTPClient(newResyncMockClient(communityID)),
		).Bind(routes.PathPrefix("/c").Subrouter())
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
		).Bind(routes.PathPrefix("/c/p").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)

		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/resync",
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var resynced deeppool.PublishedContentSearchResponse
		require.NoError(t, jsonx.Unmarshal(resp.Body.Bytes(), &resynced))
		require.Len(t, resynced.Items, 2)

		// the console assigns the resync response wholesale to its state and pages
		// from the cursor it was handed, so that cursor has to address the content
		// that was just returned.
		followup, freq, err := httptestx.BuildRequestBytes(
			http.MethodGet,
			fmt.Sprintf("/c/p/%s?offset=%d&limit=%d", communityID, resynced.Next.Offset, resynced.Next.Limit),
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)

		routes.ServeHTTP(followup, freq)
		require.Equal(t, http.StatusOK, followup.Code)

		var paged deeppool.PublishedContentSearchResponse
		require.NoError(t, jsonx.Unmarshal(followup.Body.Bytes(), &paged))
		require.Len(t, paged.Items, 2)
	})

	t.Run("returns 503 when the deeppool http client is not configured", func(t *testing.T) {
		var (
			p meta.Profile
			v meta.Authz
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
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))

		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/c/"+communityID+"/resync",
			nil,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusServiceUnavailable, resp.Code)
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
			"/c/"+communityID+"/resync",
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
			"/c/"+communityID+"/resync",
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
			"/c/"+communityID+"/resync",
			nil,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusTooManyRequests, resp.Code)
	})

	t.Run("custom communities have their feed checked without contacting deeppool", func(t *testing.T) {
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
		require.NoError(t, community.CommunityInsertWithDefaults(ctx, q, community.Community{ID: uuidx.NewV7().String(), AccountID: uuidx.Nil().String(), Genres: uuidx.Nil().String(), SyncCursorPublishedContent: uuidx.Nil().String(), URL: "https://example.com/podcast.xml", SyncMimetype: mimex.RSS, NextSyncAt: timex.NegInf()}).Scan(&sub))

		routes := mux.NewRouter()
		communityapi.NewHTTP(
			q,
			communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPOptionFeedClient(httptestx.NewTestClient(func(req *http.Request) *http.Response {
				body := `<rss version="2.0"><channel><title>example</title><item><guid>1</guid><title>Episode 1</title><pubDate>Mon, 02 Jan 2006 15:04:05 GMT</pubDate><enclosure url="https://example.com/1.mp3" type="audio/mpeg" length="6"/></item></channel></rss>`
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header), Request: req}
			})),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)

		sub.NextContentAt = time.Now().Add(time.Hour)
		require.NoError(t, community.CommunityUpdateNextContentAt(ctx, q, sub).Scan(&sub))

		resp, req, err := httptestx.BuildRequestBytes(http.MethodPost, "/c/"+sub.ID+"/resync", nil, httptestx.RequestOptionAuthorization(token))
		require.NoError(t, err)
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var result deeppool.PublishedContentSearchResponse
		require.NoError(t, jsonx.Unmarshal(resp.Body.Bytes(), &result))
		require.Len(t, result.Items, 1)
		require.Equal(t, "https://example.com/1.mp3", result.Items[0].Uri)

		require.NoError(t, community.CommunityFindByID(ctx, q, sub.ID).Scan(&sub))
		require.False(t, sub.NextContentAt.After(time.Now()))
		require.True(t, sub.NextSyncAt.After(time.Now()))
	})
}
