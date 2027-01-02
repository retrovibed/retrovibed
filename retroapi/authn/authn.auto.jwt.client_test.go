package authn_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/authn"
	"github.com/retrovibed/retrovibed/retroapi/env"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"
)

// dialerFunc adapts a function to httpx.Dialer.
type dialerFunc func(ctx context.Context, network, address string) (net.Conn, error)

func (t dialerFunc) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return t(ctx, network, address)
}

func TestAutoJWTClient(t *testing.T) {
	t.Run("the login, authorization and api requests all use the dialer", func(t *testing.T) {
		var (
			m      sync.Mutex
			dialed []string // the path of every request which arrived over the dialer.
		)
		t.Setenv(env.InsecureSkipVerify, "true")

		srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			m.Lock()
			dialed = append(dialed, r.URL.Path)
			m.Unlock()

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
		// every request closes its connection, so each one has to dial.
		srv.Config.SetKeepAlivesEnabled(false)
		srv.StartTLS()
		defer srv.Close()

		var dials int
		dialer := dialerFunc(func(ctx context.Context, network, address string) (net.Conn, error) {
			m.Lock()
			dials++
			m.Unlock()
			return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
		})

		_, private, err := ed25519.GenerateKey(rand.Reader)
		require.NoError(t, err)
		signer, err := ssh.NewSignerFromKey(private)
		require.NoError(t, err)

		c, err := authn.AutoJWTClient(t.Context(), signer, "", authn.ClientOptionDialer(dialer))
		require.NoError(t, err)

		resp, err := c.Get("https://" + env.Deeppool() + "/c/")
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())

		require.Equal(t, []string{"/oauth2/ssh/auth", "/oauth2/ssh/token", "/authn/ssh", "/m/authz/", "/c/"}, dialed)
		require.Equal(t, len(dialed), dials)
	})
}
