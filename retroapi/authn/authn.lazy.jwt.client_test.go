package authn_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/authn"
	"github.com/retrovibed/retrovibed/retroapi/env"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"
)

func TestLazyJWTClient(t *testing.T) {
	t.Run("requests fail while the login can't be made and succeed once it can", func(t *testing.T) {
		var up atomic.Bool
		t.Setenv(env.InsecureSkipVerify, "true")

		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/oauth2/ssh/auth":
				io.WriteString(w, `{"code":"code","state":"`+r.URL.Query().Get("state")+`"}`)
			case "/oauth2/ssh/token":
				io.WriteString(w, `{"access_token":"login","token_type":"bearer","expires_in":3600}`)
			case "/authn/ssh":
				jsonx.MarshalWrite(w, &authn.Authed{Profiles: []*authn.Authn{{Token: "profile"}}})
			case "/m/authz/":
				jsonx.MarshalWrite(w, &authn.AuthzResponse{Bearer: "authz", Token: &authn.Token{Exp: 4102444800}})
			default:
				io.WriteString(w, `{}`)
			}
		}))
		defer srv.Close()

		dialer := dialerFunc(func(ctx context.Context, network, address string) (net.Conn, error) {
			if !up.Load() {
				return nil, errors.ErrUnsupported
			}
			return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
		})

		_, private, err := ed25519.GenerateKey(rand.Reader)
		require.NoError(t, err)
		signer, err := ssh.NewSignerFromKey(private)
		require.NoError(t, err)

		c := authn.LazyJWTClient(t.Context(), signer, "", authn.ClientOptionDialer(dialer))

		_, err = c.Get("https://" + env.Deeppool() + "/c/")
		require.ErrorIs(t, err, errors.ErrUnsupported)

		up.Store(true)
		resp, err := c.Get("https://" + env.Deeppool() + "/c/")
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
		require.Equal(t, http.StatusOK, resp.StatusCode)
	})
}
