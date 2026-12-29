package metaapi_test

import (
	"encoding/json"
	"fmt"
	"io"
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
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/metaapi"
	"github.com/stretchr/testify/require"
)

func TestHTTPWireguardUpdate(t *testing.T) {
	t.Run("update payload", func(t *testing.T) {
		var (
			result metaapi.WireguardUpdateResponse
			claims jwt.RegisteredClaims
			wg     meta.Wireguard
		)

		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		require.NoError(
			t,
			meta.WireguardInsertWithDefaults(
				ctx,
				q,
				meta.NewWireguard(uuidx.NewV4().String(), meta.WireguardOptionDescription("test")),
			).Scan(&wg),
		)

		tmpdir := fsx.DirVirtual(t.TempDir())
		path := wg.ID
		d, err := os.Create(tmpdir.Path(path))
		require.NoError(t, err)
		_, err = io.Copy(d, testx.Read(testx.Fixture("wireguard", "example.1.conf")))
		require.NoError(t, err)
		require.NoError(t, d.Close())

		routes := mux.NewRouter()

		metaapi.NewHTTPWireguard(
			tmpdir.Path(),
			q,
			metaapi.HTTPWireguardOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
		).Bind(routes.PathPrefix("/").Subrouter())

		claims = jwtx.NewJWTClaims(uuidx.Nil().String(), jwtx.ClaimsOptionAuthnExpiration())

		request := metaapi.WireguardUpdateRequest{
			Wireguard: &metaapi.Wireguard{
				Id:                 wg.ID,
				Description:        "updated description",
				MaximumConnections: 100,
				RateLimitOutbound:  10,
				RateLimitInbound:   20,
				Dht:                false,
				DnsOverHttps:       "https://192.0.2.53/dns-query",
			},
		}

		resp, req, err := httptestx.BuildRequestContextBytes(ctx, http.MethodPatch, fmt.Sprintf("/%s", path), testx.Must(json.Marshal(&request))(t), httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(&claims, httpauthtest.UnsafeJWTSecretSource)))
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)

		require.NoError(t, httpx.ErrorCode(resp.Result()))
		require.NoError(t, jsonx.UnmarshalRead(resp.Body, &result))

		require.Equal(t, wg.ID, result.Wireguard.Id)
		require.Equal(t, "updated description", result.Wireguard.Description)
		require.Equal(t, uint64(100), result.Wireguard.MaximumConnections)
		require.Equal(t, uint32(10), result.Wireguard.RateLimitOutbound)
		require.Equal(t, uint32(20), result.Wireguard.RateLimitInbound)
		require.False(t, result.Wireguard.Dht)
		require.Equal(t, "https://192.0.2.53/dns-query", result.Wireguard.DnsOverHttps)
	})

	for _, endpoint := range []string{"http://192.0.2.53/dns-query", "192.0.2.53", "https://", "https://%zz"} {
		t.Run("rejects dns over https endpoint "+endpoint, func(t *testing.T) {
			ctx, done := testx.Context(t)
			defer done()

			var wg meta.Wireguard
			q := sqltestx.Metadatabase(t)
			require.NoError(t, meta.WireguardInsertWithDefaults(ctx, q, meta.NewWireguard(uuidx.NewV4().String())).Scan(&wg))

			routes := mux.NewRouter()
			metaapi.NewHTTPWireguard(
				t.TempDir(),
				q,
				metaapi.HTTPWireguardOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			).Bind(routes.PathPrefix("/").Subrouter())

			claims := jwtx.NewJWTClaims(uuidx.Nil().String(), jwtx.ClaimsOptionAuthnExpiration())
			resp, req, err := httptestx.BuildRequestContextBytes(ctx, http.MethodPatch, "/"+wg.ID, testx.Must(json.Marshal(&metaapi.WireguardUpdateRequest{
				Wireguard: &metaapi.Wireguard{Id: wg.ID, DnsOverHttps: endpoint},
			}))(t), httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(&claims, httpauthtest.UnsafeJWTSecretSource)))
			require.NoError(t, err)
			routes.ServeHTTP(resp, req)
			require.Equal(t, http.StatusBadRequest, resp.Code)
		})
	}
}
