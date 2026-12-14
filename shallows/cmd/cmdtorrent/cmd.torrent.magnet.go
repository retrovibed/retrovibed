package cmdtorrent

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/coder/websocket"
	"github.com/retrovibed/retrovibed/retroapi/authn"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/internal/grpcx"
	"github.com/retrovibed/retrovibed/shallows/media"
)

type cmdMagnet struct {
	Endpoint string    `flag:"" name:"peer" help:"http address for the library you want to connect to" default:"localhost:9998"`
	Wait     bool      `flag:"" name:"wait" help:"block until each download completes"`
	Magnets  []url.URL `arg:"" name:"magnet" help:"magnet uri to download" required:"true"`
}

func (t cmdMagnet) Run(gctx *cmdopts.Global, tls *cmdopts.TLSConfig) error {
	c := authn.AutoOauth2Client(gctx.Context, tls.Config(), authn.EndpointSSHAuth(fmt.Sprintf("https://%s", t.Endpoint)))

	for _, uri := range t.Magnets {
		var (
			err     error
			encoded []byte
			req     *http.Request
			resp    *http.Response
			magnet  media.MagnetCreateResponse
		)

		if encoded, err = jsonx.Marshal(&media.MagnetCreateRequest{Uri: uri.String()}); err != nil {
			return errorsx.Wrap(err, "unable to encode magnet request")
		}

		if req, err = http.NewRequestWithContext(gctx.Context, http.MethodPost, fmt.Sprintf("https://%s/d/magnet", t.Endpoint), bytes.NewReader(encoded)); err != nil {
			return errorsx.Wrap(err, "unable to create http request")
		}

		if resp, err = httpx.AsError(c.Do(req)); err != nil {
			return errorsx.Wrap(err, "http request failed")
		}

		if err = httpx.DecodeJSON(resp, &magnet); err != nil {
			return errorsx.Wrap(err, "unable to decode response")
		}

		log.Println("downloading", magnet.Download.Media.Id, magnet.Download.Media.Description)

		if !t.Wait {
			continue
		}

		if err = t.wait(gctx.Context, c, magnet.Download.Media.Id); err != nil {
			return err
		}

		log.Println("completed", magnet.Download.Media.Id, magnet.Download.Media.Description)
	}

	return nil
}

// wait blocks until the download completes or the context is cancelled.
func (t cmdMagnet) wait(ctx context.Context, c *http.Client, id string) error {
	ws, _, err := websocket.Dial(ctx, fmt.Sprintf("wss://%s/d/%s/socket", t.Endpoint, id), &websocket.DialOptions{HTTPClient: c})
	if err != nil {
		return errorsx.Wrap(err, "unable to connect to the download socket")
	}
	defer ws.Close(websocket.StatusNormalClosure, "") //nolint: errcheck

	for {
		var (
			data   []byte
			status media.Download
		)

		if _, data, err = ws.Read(ctx); err != nil {
			return errorsx.Wrap(err, "download socket failed")
		}

		if err = jsonx.Unmarshal(data, &status); err != nil {
			return errorsx.Wrap(err, "unable to decode download status")
		}

		// downloaded bytes reach the total before verification finishes, so also wait for the completion timestamp.
		// incomplete downloads encode completed_at as infinity, which is in the future or fails to parse.
		if completed, err := grpcx.DecodeTime(status.CompletedAt); err == nil && status.Bytes > 0 && status.Downloaded >= status.Bytes && !completed.After(time.Now()) {
			return nil
		}

		log.Println("progress", id, status.Downloaded, "/", status.Bytes, "peers", status.Peers)
	}
}
