package media_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/httpauthtest"
	"github.com/retrovibed/retrovibed/shallows/internal/grpcx"
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/media"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/metaapi"
	"github.com/stretchr/testify/require"
)

func TestKnownCreate(t *testing.T) {
	var (
		p     meta.Profile
		authz meta.Authz
	)
	ctx, done := testx.Context(t)
	defer done()

	q := sqltestx.Metadatabase(t)

	require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
	require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
	require.NoError(t, testx.Fake(&authz, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
	require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, authz).Scan(&authz))

	routes := mux.NewRouter()
	media.NewHTTPKnown(
		q,
		media.HTTPKnownOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
	).Bind(routes.PathPrefix("/").Subrouter())

	claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(authz)))

	t.Run("defaults ParentUid to the nil UUID for a newly created standalone record", func(t *testing.T) {
		body := errorsx.Must(jsonx.Marshal(&media.KnownCreateRequest{
			Known: &media.Known{
				Description: "My Movie",
				Summary:     "A great film",
				Released:    grpcx.EncodeTime(time.Now()),
			},
		}))

		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/",
			body,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Result().StatusCode)

		var result media.KnownCreateResponse
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &result))
		require.Equal(t, uuidx.Nil().String(), result.Known.ParentUid, "a newly created known-media record is never anyone's child")
	})

	t.Run("rejects a request with no description", func(t *testing.T) {
		body := errorsx.Must(jsonx.Marshal(&media.KnownCreateRequest{Known: &media.Known{}}))

		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/",
			body,
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)

		require.Equal(t, http.StatusBadRequest, resp.Result().StatusCode)
	})

	create := func(t *testing.T, known *media.Known) *media.Known {
		known.Released = grpcx.EncodeTime(time.Now())
		resp, req, err := httptestx.BuildRequestBytes(
			http.MethodPost,
			"/",
			errorsx.Must(jsonx.Marshal(&media.KnownCreateRequest{Known: known})),
			httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Result().StatusCode)

		var result media.KnownCreateResponse
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &result))
		return result.Known
	}

	t.Run("different content sharing a title has its own record", func(t *testing.T) {
		a := create(t, &media.Known{Id: uuidx.NewV4().String(), Description: "Shared Title"})
		b := create(t, &media.Known{Id: uuidx.NewV4().String(), Description: "Shared Title"})
		require.NotEqual(t, a.Uid, b.Uid)
	})

	t.Run("creating the same content again updates its record", func(t *testing.T) {
		id := uuidx.NewV4().String()
		a := create(t, &media.Known{Id: id, Description: "Original", Image: "https://example.com/a.jpg"})
		b := create(t, &media.Known{Id: id, Description: "Updated", Image: "https://example.com/b.jpg", Adult: true})
		require.Equal(t, a.Uid, b.Uid)
		require.Equal(t, "Updated", b.Description)
		require.Equal(t, "https://example.com/b.jpg", b.Image)
		require.True(t, b.Adult)
	})

	t.Run("without a usable id records are matched by title and summary", func(t *testing.T) {
		a := create(t, &media.Known{Description: "Matched", Summary: "by its text", Image: "https://example.com/a.jpg"})
		for _, id := range []string{"", "invalid", uuidx.Nil().String(), uuidx.Max().String()} {
			b := create(t, &media.Known{Id: id, Description: "Matched", Summary: "by its text", Image: "https://example.com/b.jpg"})
			require.Equal(t, a.Uid, b.Uid)
			require.Equal(t, a.Image, b.Image, "the existing record is returned as is")
		}
	})
}
