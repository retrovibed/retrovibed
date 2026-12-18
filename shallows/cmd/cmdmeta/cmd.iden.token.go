package cmdmeta

import (
	"fmt"
	"os"

	"github.com/retrovibed/retrovibed/retroapi/authn"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
)

// IdenToken prints a bearer token for the daemon, usable with curl:
//
//	curl -k -H "Authorization: Bearer $(retrovibed identity token)" ...
type IdenToken struct{}

func (t IdenToken) Run(gctx *cmdopts.Global, tls *cmdopts.TLSConfig, id *cmdopts.SSHID, daemon *cmdopts.Endpoint) (err error) {
	signer, err := id.Signer()
	if err != nil {
		return err
	}

	src := authn.JWTSSHTokenSource(
		authn.EndpointSSHAuth(daemon.Endpoint),
		authn.HTTPClientLocalDefaults(tls.Config()),
		authn.SSHTokenSourceOptionSigner(signer),
	)

	tok, err := src.Token()
	if err != nil {
		return errorsx.Wrap(err, "unable to retrieve token")
	}

	if _, err = fmt.Fprintln(os.Stdout, tok.AccessToken); err != nil {
		return err
	}

	return nil
}
