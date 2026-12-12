package cmdlibrary

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/authn"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/debugx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/communityapi"
	"github.com/retrovibed/retrovibed/shallows/internal/formx"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/meta"
)

type cmdPublish struct {
	DryRun bool `flag:"" name:"dry-run" help:"print what would be published without actually publishing" negatable:"" default:"true"`
	Sync   bool `flag:"" name:"sync" help:"wait until the daemon has uploaded everything published to deeppool before returning" negatable:"" default:"false"`
}

func (t cmdPublish) Run(gctx *cmdopts.Global, tls *cmdopts.TLSConfig, daemon *cmdopts.Endpoint) (err error) {
	httpc := authn.AutoOauth2Client(gctx.Context, tls.Config(), authn.EndpointSSHAuth(daemon.Endpoint))
	return t.run(gctx.Context, daemon.Endpoint, jsonl.NewEncoder(os.Stdout), os.Stdin, httpc)
}

func (t cmdPublish) run(ctx context.Context, endpoint string, enc *jsonl.Encoder, r io.Reader, c *http.Client) error {
	var com communityapi.Community

	debugx.Println("reading community from stdin")
	d := jsonl.NewDecoder(r)
	if err := d.Decode(&com); err != nil {
		return errorsx.Wrap(err, "unable to decode community from stdin")
	}

	// ids are uuidv7 so they sort by creation time. computed before publishing anything so everything
	// we publish is after it, stepping back an hour leaves room for the daemon's and our clocks to disagree.
	sync := uuidx.NewV7AtTime(time.Now().Add(-1 * time.Hour)).String()

	var derr error
	var lmd library.Metadata
	for derr = d.Decode(&lmd); derr == nil; derr = d.Decode(&lmd) {
		if t.DryRun {
			if err := enc.Encode(langx.Clone(lmd, timex.JSONSafeEncodeOption)); err != nil {
				return err
			}
			continue
		}

		resp, err := t.publishItem(ctx, endpoint, c, &com, lmd.ID)
		if err != nil {
			return errorsx.Wrapf(err, "failed to publish library content: %s", lmd.ID)
		}

		if err = enc.Encode(resp.PublishedContent); err != nil {
			return errorsx.Wrap(err, "unable to write published content")
		}
	}

	if err := errorsx.Ignore(derr, io.EOF); err != nil {
		return err
	}

	if t.Sync && !t.DryRun {
		return t.waitSynced(ctx, endpoint, c, com.Id, sync)
	}

	return nil
}

func (t cmdPublish) publishItem(ctx context.Context, endpoint string, c *http.Client, com *communityapi.Community, libraryID string) (*communityapi.PublishContentResponse, error) {
	var (
		err  error
		req  *http.Request
		resp *http.Response
		msg  communityapi.PublishContentResponse
	)

	body, err := jsonx.Marshal(&communityapi.PublishContentRequest{
		PublishedContent: &communityapi.PublishedContent{
			LibraryId:   libraryID,
			CommunityId: com.Id,
		},
		PublishMode: com.DefaultPublishMode,
	})

	if err != nil {
		return nil, err
	}

	uri := fmt.Sprintf("%s/c/p/%s", endpoint, com.Id)
	if req, err = http.NewRequestWithContext(ctx, http.MethodPost, uri, bytes.NewReader(body)); err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", mimex.JSON)

	if resp, err = httpx.AsError(c.Do(req)); err != nil {
		return nil, errorsx.Wrap(err, "failed to publish library content")
	}
	defer resp.Body.Close()

	if err = jsonx.UnmarshalRead(resp.Body, &msg); err != nil {
		return nil, errorsx.Wrap(err, "failed to decode response")
	}

	return &msg, nil
}

// waitSynced blocks until the daemon has uploaded everything created after the sync uid to deeppool.
// publishing only queues the content, the daemon archives and uploads it in the background.
// items that were superseded or tombstoned are not listed and so never block.
func (t cmdPublish) waitSynced(ctx context.Context, endpoint string, c *http.Client, communityID string, sync string) error {
	var logged string
	var fatal error

	bs := backoffx.New(
		backoffx.Exponential(time.Second),
		backoffx.Maximum(time.Minute),
		backoffx.JitterRandom(200*time.Millisecond),
	)

	err := backoffx.Attempt(ctx, bs, func(ctx context.Context, _ uint) error {
		// fail fast, the daemon does not retry a failed item until its next periodic sync.
		failed, err := t.failed(ctx, endpoint, c, communityID, sync)
		if err != nil {
			return err
		} else if failed != nil {
			fatal = fmt.Errorf("published item %s failed to sync: %s (library %s)", failed.Id, failed.Title, failed.LibraryId)
			return backoffx.ErrStopAttempts
		}

		pending, err := t.unsynced(ctx, endpoint, c, communityID, sync)
		if err != nil {
			return err
		}

		if pending == nil {
			return nil
		}

		// log each item we end up waiting on once, not every poll.
		if pending.Id != logged {
			log.Printf("waiting for published item to sync: %s %s (library %s)\n", pending.Id, pending.Title, pending.LibraryId)
			logged = pending.Id
		}

		return fmt.Errorf("published item %s is not synced", pending.Id)
	})

	if fatal != nil {
		return fatal
	}

	return errorsx.Wrap(err, "gave up waiting for published items to sync")
}

// failed returns a live item in the community created after the sync uid that the daemon failed to
// upload to deeppool, or nil when none have failed.
func (t cmdPublish) failed(ctx context.Context, endpoint string, c *http.Client, communityID string, sync string) (*communityapi.PublishedContent, error) {
	var (
		err  error
		req  *http.Request
		resp *http.Response
		msg  communityapi.PublishedContentSearchResponse
	)

	params, err := formx.NewEncoder().Encode(&communityapi.PublishedContentSearchRequest{
		CommunityId: communityID,
		Sync:        sync,
		// content that has not failed is at the infinity timestamp.
		Failed: meta.NewDateRange(timex.Range{Start: time.UnixMilli(0), End: time.Now().Add(time.Hour)}),
		Limit:  1,
	})
	if err != nil {
		return nil, err
	}

	uri := fmt.Sprintf("%s/c/p/%s?%s", endpoint, communityID, params.Encode())
	if req, err = http.NewRequestWithContext(ctx, http.MethodGet, uri, nil); err != nil {
		return nil, err
	}

	if resp, err = httpx.AsError(c.Do(req)); err != nil {
		return nil, errorsx.Wrap(err, "failed to list failed published content")
	}
	defer resp.Body.Close()

	if err = jsonx.UnmarshalRead(resp.Body, &msg); err != nil {
		return nil, errorsx.Wrap(err, "failed to decode failed published content")
	}

	if len(msg.Items) == 0 {
		return nil, nil
	}

	return msg.Items[0], nil
}

// unsynced returns a live item in the community created after the sync uid that has not yet
// been uploaded to deeppool, or nil when everything is uploaded. a single item is enough to answer.
func (t cmdPublish) unsynced(ctx context.Context, endpoint string, c *http.Client, communityID string, sync string) (*communityapi.PublishedContent, error) {
	var (
		err  error
		req  *http.Request
		resp *http.Response
		msg  communityapi.PublishedContentSearchResponse
	)

	params, err := formx.NewEncoder().Encode(&communityapi.PublishedContentSearchRequest{
		CommunityId: communityID,
		Sync:        sync,
		// content that is not yet uploaded is at the infinity timestamp.
		Published: meta.NewDateRange(timex.Range{Start: timex.Inf(), End: timex.Inf()}),
		Limit:     1,
	})
	if err != nil {
		return nil, err
	}

	uri := fmt.Sprintf("%s/c/p/%s?%s", endpoint, communityID, params.Encode())
	if req, err = http.NewRequestWithContext(ctx, http.MethodGet, uri, nil); err != nil {
		return nil, err
	}

	if resp, err = httpx.AsError(c.Do(req)); err != nil {
		return nil, errorsx.Wrap(err, "failed to list published content")
	}
	defer resp.Body.Close()

	if err = jsonx.UnmarshalRead(resp.Body, &msg); err != nil {
		return nil, errorsx.Wrap(err, "failed to decode published content")
	}

	if len(msg.Items) == 0 {
		return nil, nil
	}

	return msg.Items[0], nil
}
