package authn

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/env"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"golang.org/x/crypto/ssh"
	"golang.org/x/oauth2"
)

// AutoJWTClient returns a client authorized against /m/* endpoints via the
// authz layer (requires the identity to already have a profile). Never pass
// its result to Register — Register creates the first profile, but this
// client's authz layer requires one to already exist to fetch a bearer at
// all, including for Register's own /authn/ssh request. Use
// RegistrationJWTClient for that instead.
// account selects the profile when the key is associated with multiple, a blank account requires the
// key to be associated with a single profile.
func AutoJWTClient(ctx context.Context, signer ssh.Signer, account string, options ...httpx.ClientOption) (c *http.Client, err error) {
	c, err = Oauth2DeeppoolHTTPClient(ctx, signer, options...)
	if err != nil {
		return nil, errorsx.Wrap(err, "failed to create oauth2 http client")
	}

	// every layer makes its own requests, each needs the options.
	return RetryClient(AuthzClient(JWTClientHostname(c, env.Deeppool(), account, options...), options...)), nil
}

// RegistrationJWTClient returns the client Register must be called with: the
// layer-1 SSH-signed JWT client only, with no dependency on an existing
// profile. See AutoJWTClient's doc comment for why that client can't be used
// here.
func RegistrationJWTClient(ctx context.Context, signer ssh.Signer, options ...httpx.ClientOption) (*http.Client, error) {
	return RegistrationJWTClientWithEndpoint(ctx, signer, DeeppoolEndpoint(), options...)
}

// RegistrationJWTClientWithEndpoint is RegistrationJWTClient with an explicit
// endpoint instead of env.Deeppool(), for tests driving a fake server.
func RegistrationJWTClientWithEndpoint(ctx context.Context, signer ssh.Signer, endpoint oauth2.Endpoint, options ...httpx.ClientOption) (*http.Client, error) {
	return Oauth2DeeppoolHTTPClientWithEndpoint(ctx, signer, endpoint, options...)
}

// JWTClientHostname account selects the profile when the key is associated with multiple.
func JWTClientHostname(oauth2c *http.Client, hostname string, account string, options ...httpx.ClientOption) *http.Client {
	return oauth2.NewClient(
		context.WithValue(context.Background(), oauth2.HTTPClient, HTTPClientDefaults(options...)),
		&jwttokensource{
			oauth2c:  oauth2c,
			endpoint: fmt.Sprintf("https://%s", hostname),
			account:  account,
		},
	)
}

type jwttokensource struct {
	oauth2c  *http.Client
	endpoint string
	account  string
}

func (t *jwttokensource) Token() (*oauth2.Token, error) {
	var (
		authed Authed
	)

	ctx, done := context.WithTimeout(context.Background(), 3*time.Second)
	defer done()

	options, err := LoginOptionsToken(ctx, t.oauth2c, t.endpoint, t.account)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/authn/ssh", t.endpoint), bytes.NewReader(options))
	if err != nil {
		return nil, err
	}

	resp, err := httpx.AsError(t.oauth2c.Do(req))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err = jsonx.UnmarshalRead(resp.Body, &authed); err != nil {
		return nil, err
	}

	switch len(authed.Profiles) {
	case 0:
		return nil, fmt.Errorf("no profiles associated with this identity. this should have been done automatically during boot")
	case 1:
	default:
		return nil, ambiguousProfiles(&authed)
	}

	return &oauth2.Token{AccessToken: authed.Profiles[0].Token}, err
}

func AuthzClient(oauth2c *http.Client, options ...httpx.ClientOption) *http.Client {
	return AuthzClientEndpoint(context.WithValue(context.Background(), oauth2.HTTPClient, HTTPClientDefaults(options...)), oauth2c, fmt.Sprintf("https://%s/m/authz/", env.Deeppool()))
}

func AuthzClientLibrary(tls *tls.Config, oauth2c *http.Client, endpoint string) *http.Client {
	cc := HTTPClientLocalDefaults(tls)
	return AuthzClientEndpoint(context.WithValue(context.Background(), oauth2.HTTPClient, cc), oauth2c, fmt.Sprintf("%s/meta/authz/", endpoint))
}

func AuthzClientEndpoint(ctx context.Context, oauth2c *http.Client, endpoint string) *http.Client {
	return oauth2.NewClient(
		ctx,
		&metatokensource{
			oauth2c:  oauth2c,
			endpoint: endpoint,
		},
	)
}

type metatokensource struct {
	oauth2c  *http.Client
	endpoint string
}

// FetchAuthz retrieves the authorization (bearer + granted permissions) from the authz endpoint.
func FetchAuthz(ctx context.Context, oauth2c *http.Client, endpoint string) (authed *AuthzResponse, err error) {
	ctx, done := context.WithTimeout(ctx, 3*time.Second)
	defer done()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return authed, err
	}

	resp, err := httpx.AsError(oauth2c.Do(req))
	if err != nil {
		return authed, err
	}
	defer resp.Body.Close()

	authed = new(AuthzResponse)
	if err = jsonx.UnmarshalRead(resp.Body, authed); err != nil {
		return nil, err
	}

	return authed, nil
}

// FetchCloudAuthz retrieves the permissions granted to the signer's profile by the cloud service.
// account selects the profile when the key is associated with multiple.
func FetchCloudAuthz(ctx context.Context, signer ssh.Signer, account string, options ...httpx.ClientOption) (*AuthzResponse, error) {
	c, err := Oauth2DeeppoolHTTPClient(ctx, signer, options...)
	if err != nil {
		return nil, errorsx.Wrap(err, "failed to create oauth2 http client")
	}

	return FetchAuthz(ctx, JWTClientHostname(c, env.Deeppool(), account, options...), fmt.Sprintf("https://%s/m/authz/", env.Deeppool()))
}

func (t *metatokensource) Token() (*oauth2.Token, error) {
	authed, err := FetchAuthz(context.Background(), t.oauth2c, t.endpoint)
	if err != nil {
		return nil, err
	}

	return &oauth2.Token{
		AccessToken: authed.Bearer,
		Expiry:      time.UnixMilli(authed.Token.Exp * 1000),
		ExpiresIn:   authed.Token.Exp,
	}, nil
}
