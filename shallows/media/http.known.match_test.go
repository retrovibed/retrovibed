package media_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/shallows/httpauthtest"
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/media"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/metaapi"
	"github.com/retrovibed/retrovibed/shallows/neurals"
	"github.com/stretchr/testify/require"
)

func TestKnownMatch(t *testing.T) {
	var (
		p     meta.Profile
		authz meta.Authz
		known library.Known
	)
	ctx, done := testx.Context(t)
	defer done()

	q := sqltestx.Metadatabase(t)

	require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
	require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
	require.NoError(t, testx.Fake(&authz, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
	require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, authz).Scan(&authz))

	require.NoError(t, testx.Fake(&known, library.KnownOptionTestDefaults))
	known.Title = "The Grand Budapest Hotel"
	known.Mimetype = mimex.Video
	library.KnownOptionAutoDescription(&known)
	require.NoError(t, library.KnownInsertWithDefaults(ctx, q, known).Scan(&known))

	routes := mux.NewRouter()
	media.NewHTTPKnown(
		q,
		media.HTTPKnownOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
	).Bind(routes.PathPrefix("/").Subrouter())

	claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(authz)))

	t.Run("returns the identified match", func(t *testing.T) {
		var result media.KnownMatchResponse

		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodGet,
			"/match?"+url.Values{"query": {"The Grand Budapest Hotel"}, "mimetype": {mimex.Video}}.Encode(),
			nil,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Result().StatusCode)
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &result))
		require.NotNil(t, result.Known)
		require.Equal(t, known.UID, result.Known.Uid)
		require.EqualValues(t, neurals.ConfidenceUnknown, result.Confidence)
		require.Zero(t, result.Garbled)
	})

	t.Run("returns no known media when nothing matches", func(t *testing.T) {
		var result media.KnownMatchResponse

		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodGet,
			"/match?"+url.Values{"query": {"xyzzy completely unknown title 99999"}}.Encode(),
			nil,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Result().StatusCode)
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &result))
		require.Nil(t, result.Known)
	})

	t.Run("the mimetype restricts the candidates", func(t *testing.T) {
		var result media.KnownMatchResponse

		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodGet,
			"/match?"+url.Values{"query": {"The Grand Budapest Hotel"}, "mimetype": {mimex.Audio}}.Encode(),
			nil,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Result().StatusCode)
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &result))
		require.Nil(t, result.Known)
	})
}
