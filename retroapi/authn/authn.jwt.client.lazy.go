package authn

import (
	"context"
	"net/http"
	"sync"

	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"golang.org/x/crypto/ssh"
)

// LazyJWTClient is AutoJWTClient for long running processes, it logs in on the first request instead of
// when it's built. a failed login fails that request and is attempted again by the next, so a process
// started without access to deeppool recovers once it has it.
func LazyJWTClient(ctx context.Context, signer ssh.Signer, account string, options ...httpx.ClientOption) *http.Client {
	return &http.Client{Transport: &lazytransport{
		login: func() (*http.Client, error) {
			return AutoJWTClient(ctx, signer, account, options...)
		},
	}}
}

type lazytransport struct {
	login func() (*http.Client, error)
	m     sync.Mutex
	c     *http.Client
}

func (t *lazytransport) client() (_ *http.Client, err error) {
	t.m.Lock()
	defer t.m.Unlock()

	if t.c != nil {
		return t.c, nil
	}

	if t.c, err = t.login(); err != nil {
		return nil, err
	}

	return t.c, nil
}

func (t *lazytransport) RoundTrip(req *http.Request) (*http.Response, error) {
	c, err := t.client()
	if err != nil {
		if req.Body != nil {
			req.Body.Close()
		}
		return nil, err
	}

	return c.Transport.RoundTrip(req)
}
