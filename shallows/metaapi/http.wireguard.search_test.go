package metaapi_test

import (
	"math"
	"net/http"
	"os"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/httpauthtest"
	"github.com/retrovibed/retrovibed/shallows/internal/formx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/metaapi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHTTPWireguardSearch(t *testing.T) {
	t.Run("search", func(t *testing.T) {
		var (
			result metaapi.WireguardSearchResponse
			claims jwt.RegisteredClaims
			wg     meta.Wireguard
		)

		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		require.NoError(t, testx.Fake(&wg, meta.WireguardOptionTestDefauts, meta.WireguardOptionDescription("test")))
		require.NoError(
			t,
			meta.WireguardInsertWithDefaults(
				ctx,
				q,
				wg,
			).Scan(&wg),
		)

		tmpdir := fsx.DirVirtual(t.TempDir())
		path := wg.ID
		d, err := os.Create(tmpdir.Path(path))
		require.NoError(t, err)
		require.NoError(t, d.Close())

		routes := mux.NewRouter()

		metaapi.NewHTTPWireguard(
			tmpdir.Path(),
			q,
			metaapi.HTTPWireguardOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
		).Bind(routes.PathPrefix("/").Subrouter())

		b := testx.Must(formx.NewEncoder().Encode(&metaapi.WireguardSearchRequest{
			Offset: 0,
		}))(t)

		claims = jwtx.NewJWTClaims(uuidx.Nil().String(), jwtx.ClaimsOptionAuthnExpiration())

		resp, req, err := httptestx.BuildRequestContextBytes(ctx, http.MethodGet, "/?"+b.Encode(), nil, httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(&claims, httpauthtest.UnsafeJWTSecretSource)))
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)

		require.NoError(t, httpx.ErrorCode(resp.Result()))
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &result))

		require.Equal(t, len(result.Items), 1)
		assert.EqualValues(t, result.Items[0].Id, wg.ID)
		assert.EqualValues(t, result.Items[0].Nettype, wg.Nettype)
		assert.EqualValues(t, result.Items[0].Description, wg.Description)
		assert.EqualValues(t, result.Items[0].MaximumConnections, wg.MaximumConnections)
		assert.EqualValues(t, result.Items[0].RateLimitDns, wg.RateLimitDNS)
		assert.EqualValues(t, result.Items[0].RateLimitOutbound, wg.RateLimitOutbound)
	})

	// Regression: dart's jsonDecode turns integers beyond int64 into a double,
	// which protobuf refuses to decode, and unlimited connections is max uint64.
	// assert on the wire format, jsonx decodes either form and hides the failure.
	t.Run("unlimited maximum connections is encoded as a string", func(t *testing.T) {
		var (
			result metaapi.WireguardSearchResponse
			claims jwt.RegisteredClaims
			wg     meta.Wireguard
		)

		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		require.NoError(t, testx.Fake(&wg, meta.WireguardOptionTestDefauts, func(w *meta.Wireguard) {
			w.MaximumConnections = math.MaxUint64
		}))
		require.NoError(t, meta.WireguardInsertWithDefaults(ctx, q, wg).Scan(&wg))
		require.Equal(t, uint64(math.MaxUint64), wg.MaximumConnections)

		routes := mux.NewRouter()

		metaapi.NewHTTPWireguard(
			t.TempDir(),
			q,
			metaapi.HTTPWireguardOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
		).Bind(routes.PathPrefix("/").Subrouter())

		claims = jwtx.NewJWTClaims(uuidx.Nil().String(), jwtx.ClaimsOptionAuthnExpiration())

		resp, req, err := httptestx.BuildRequestContextBytes(ctx, http.MethodGet, "/", nil, httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(&claims, httpauthtest.UnsafeJWTSecretSource)))
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)

		require.NoError(t, httpx.ErrorCode(resp.Result()))
		require.Contains(t, resp.Body.String(), `"maximum_connections":"18446744073709551615"`)
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &result))
		require.Len(t, result.Items, 1)
		require.Equal(t, uint64(math.MaxUint64), result.Items[0].MaximumConnections)
	})

	t.Run("zero state", func(t *testing.T) {
		var (
			result metaapi.WireguardSearchResponse
			claims jwt.RegisteredClaims
		)

		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		tmpdir := fsx.DirVirtual(t.TempDir())

		routes := mux.NewRouter()

		metaapi.NewHTTPWireguard(
			tmpdir.Path("does.not.exist"),
			q,
			metaapi.HTTPWireguardOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
		).Bind(routes.PathPrefix("/").Subrouter())

		b := testx.Must(formx.NewEncoder().Encode(&metaapi.WireguardSearchRequest{
			Offset: 0,
		}))(t)

		claims = jwtx.NewJWTClaims(uuidx.Nil().String(), jwtx.ClaimsOptionAuthnExpiration())

		resp, req, err := httptestx.BuildRequestContextBytes(ctx, http.MethodGet, "/?"+b.Encode(), nil, httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(&claims, httpauthtest.UnsafeJWTSecretSource)))
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)

		require.NoError(t, httpx.ErrorCode(resp.Result()))
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &result))

		require.Equal(t, len(result.Items), 0)
	})
}
