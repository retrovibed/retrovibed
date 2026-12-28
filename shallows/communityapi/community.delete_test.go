package communityapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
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

func TestCommunityDelete(t *testing.T) {
	t.Run("deletes community successfully", func(t *testing.T) {
		var expected communityapi.CommunityDeleteResponse
		require.NoError(t, testx.Fake(&expected))

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodDelete, r.Method)
			require.Contains(t, r.URL.Path, "/c/")
			require.NoError(t, json.NewEncoder(w).Encode(&expected))
		}))

		c := &http.Client{}
		c.Transport = httpx.RewriteHostTransport(testx.Must(url.ParseRequestURI(srv.URL))(t), c.Transport)
		_, err := communityapi.CommunityDelete(t.Context(), c, "test-community")
		require.NoError(t, err)
	})

	t.Run("includes domain in path", func(t *testing.T) {
		var expected communityapi.CommunityDeleteResponse
		require.NoError(t, testx.Fake(&expected))

		domainOrId := "my-test-domain"

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, "/c/"+domainOrId, r.URL.Path)
			require.NoError(t, json.NewEncoder(w).Encode(&expected))
		}))

		c := &http.Client{}
		c.Transport = httpx.RewriteHostTransport(testx.Must(url.ParseRequestURI(srv.URL))(t), c.Transport)
		_, err := communityapi.CommunityDelete(t.Context(), c, domainOrId)
		require.NoError(t, err)
	})

	t.Run("returns error on server failure", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))

		c := &http.Client{}
		c.Transport = httpx.RewriteHostTransport(testx.Must(url.ParseRequestURI(srv.URL))(t), c.Transport)
		_, err := communityapi.CommunityDelete(t.Context(), c, "test-community")
		require.Error(t, err)
	})

	t.Run("endpoint", func(t *testing.T) {
		remove := func(t *testing.T, q sqlx.Queryer, id string, c *http.Client, option meta.AuthzOption) int {
			t.Helper()
			routes := mux.NewRouter()
			communityapi.NewHTTP(
				q,
				communityapi.HTTPOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
				communityapi.HTTPOptionHTTPClient(c),
			).Bind(routes.PathPrefix("/c").Subrouter())

			var v meta.Authz
			require.NoError(t, testx.Fake(&v, option))
			claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(uuidx.Nil().String(), jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
			resp, req, err := httptestx.BuildRequestBytes(http.MethodDelete, "/c/"+id, nil, httptestx.RequestOptionAuthorization(httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)))
			require.NoError(t, err)
			routes.ServeHTTP(resp, req)
			return resp.Code
		}

		deleted := httptestx.NewTestClient(func(req *http.Request) *http.Response {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{}`)), Header: make(http.Header)}
		})

		for _, tc := range []struct {
			name      string
			client    *http.Client
			option    meta.AuthzOption
			code      int
			remaining int
		}{
			{"removes the local row", deleted, meta.AuthzOptionAdmin, http.StatusOK, 0},
			{"removes the local row of a community unknown to deeppool", httpx.NewFixedStatusClient(http.StatusNotFound), meta.AuthzOptionAdmin, http.StatusOK, 0},
			{"keeps the local row when deeppool fails", httpx.NewFixedStatusClient(http.StatusInternalServerError), meta.AuthzOptionAdmin, http.StatusInternalServerError, 1},
			{"requires a privileged token", deleted, meta.AuthzOptionNoPrivileges, http.StatusUnauthorized, 1},
		} {
			t.Run(tc.name, func(t *testing.T) {
				q := sqltestx.Metadatabase(t)
				c := community.Community{ID: uuidx.NewV7().String(), AccountID: uuidx.Nil().String()}
				require.NoError(t, community.CommunityInsertWithDefaults(t.Context(), q, c).Scan(&c))

				require.Equal(t, tc.code, remove(t, q, c.ID, tc.client, tc.option))
				require.Equal(t, tc.remaining, sqltestx.Count(t, q, "SELECT COUNT(*) FROM community WHERE id = ?", c.ID))
			})
		}
	})
}
