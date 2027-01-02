package daemons

import (
	"context"
	"net/http"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/retrovibed/retrovibed/retroapi/authn"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/shallows/internal/contextx"
)

func AutoRegistration(ctx context.Context, signer ssh.Signer, account string, options ...httpx.ClientOption) {
	contextx.Run(ctx, func() {
		var c *http.Client

		// building the client logs in, retried until the api can be reached.
		err := backoffx.Attempt(ctx, backoffx.New(backoffx.Exponential(time.Second), backoffx.Maximum(5*time.Minute)), func(ctx context.Context, _ uint) (err error) {
			c, err = authn.RegistrationJWTClient(ctx, signer, options...)
			errorsx.Log(errorsx.Wrap(err, "unable to reach the archival service"))
			return err
		})
		if err != nil {
			errorsx.Log(errorsx.Wrap(err, "unable to register with archival service"))
			return
		}

		if _, err := authn.Register(ctx, c, account); err != nil {
			errorsx.Log(errorsx.Wrap(err, "unable to register with archival service"))
		}
	})
}
