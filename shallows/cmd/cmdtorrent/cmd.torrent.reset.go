package cmdtorrent

import (
	"fmt"
	"log"
	"net/http"

	"github.com/retrovibed/retrovibed/retroapi/authn"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/media"
)

type cmdReset struct {
	Endpoint string   `flag:"" name:"peer" help:"http address for the library you want to connect to" default:"localhost:9998"`
	Download bool     `flag:"" name:"download" help:"start downloading the torrents again once they are reset" default:"true" negatable:""`
	IDs      []string `arg:"" name:"id" help:"id of the torrent to reset, removes its downloaded data and progress" required:"true"`
}

func (t cmdReset) Run(gctx *cmdopts.Global, tls *cmdopts.TLSConfig) error {
	c := authn.AutoOauth2Client(gctx.Context, tls.Config(), authn.EndpointSSHAuth(fmt.Sprintf("https://%s", t.Endpoint)))

	for _, id := range t.IDs {
		var (
			err     error
			req     *http.Request
			resp    *http.Response
			reset   media.DownloadDeleteResponse
			started media.DownloadBeginResponse
		)

		if req, err = http.NewRequestWithContext(gctx.Context, http.MethodDelete, fmt.Sprintf("https://%s/d/%s/reset", t.Endpoint, id), nil); err != nil {
			return errorsx.Wrap(err, "unable to create reset request")
		}

		if resp, err = httpx.AsError(c.Do(req)); err != nil {
			return errorsx.Wrapf(err, "reset request failed: %s", id)
		}

		if err = httpx.DecodeJSON(resp, &reset); err != nil {
			return errorsx.Wrap(err, "unable to decode reset response")
		}

		log.Println("reset", reset.Download.Media.Id, reset.Download.Media.Description)

		if !t.Download {
			continue
		}

		if req, err = http.NewRequestWithContext(gctx.Context, http.MethodPost, fmt.Sprintf("https://%s/d/%s", t.Endpoint, id), nil); err != nil {
			return errorsx.Wrap(err, "unable to create download request")
		}

		if resp, err = httpx.AsError(c.Do(req)); err != nil {
			return errorsx.Wrapf(err, "download request failed: %s", id)
		}

		if err = httpx.DecodeJSON(resp, &started); err != nil {
			return errorsx.Wrap(err, "unable to decode download response")
		}

		log.Println("downloading", started.Download.Media.Id, started.Download.Media.Description)
	}

	return nil
}
