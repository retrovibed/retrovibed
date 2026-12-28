package deeppool

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/retrovibed/retrovibed/retroapi/env"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/formx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"

	"github.com/retrovibed/retrovibed/retroapi/mimex"
)

func NewPublished(c *http.Client) Published {
	return Published{
		c:        c,
		endpoint: env.Deeppool(),
	}
}

type Published struct {
	c        *http.Client
	endpoint string
}

// Sync returns the published content after the sync cursor, no matter which account published it.
// the cursor is required, use the nil uuid for everything. limited to a single community when one is provided.
func (t Published) Sync(ctx context.Context, req *PublishedContentSearchRequest) (*PublishedContentSearchResponse, error) {
	var (
		err  error
		r    *http.Request
		resp *http.Response
		msg  PublishedContentSearchResponse
	)

	params, err := formx.NewEncoder().Encode(req)
	if err != nil {
		return nil, err
	}

	uri := fmt.Sprintf("https://%s/p/sync?%s", t.endpoint, params.Encode())
	if r, err = http.NewRequestWithContext(ctx, http.MethodGet, uri, nil); err != nil {
		return nil, err
	}

	if resp, err = httpx.AsError(t.c.Do(r)); err != nil {
		return nil, errorsx.Wrap(err, "sync request failed")
	}
	defer resp.Body.Close()

	if err = jsonx.UnmarshalRead(resp.Body, &msg); err != nil {
		return nil, err
	}

	return &msg, nil
}

// List returns the published content for a community that belongs to the account making the request.
func (t Published) List(ctx context.Context, communityID string, req *PublishedContentSearchRequest) (*PublishedContentSearchResponse, error) {
	var (
		err  error
		r    *http.Request
		resp *http.Response
		msg  PublishedContentSearchResponse
	)

	req.CommunityId = communityID
	params, err := formx.NewEncoder().Encode(req)
	if err != nil {
		return nil, err
	}

	uri := fmt.Sprintf("https://%s/p/?%s", t.endpoint, params.Encode())
	if r, err = http.NewRequestWithContext(ctx, http.MethodGet, uri, nil); err != nil {
		return nil, err
	}

	if resp, err = httpx.AsError(t.c.Do(r)); err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err = jsonx.UnmarshalRead(resp.Body, &msg); err != nil {
		return nil, err
	}

	return &msg, nil
}

// Publish publishes content to a community in deeppool.
func (t Published) Publish(ctx context.Context, communityID string, pc *PublishedContent) (*PublishContentResponse, error) {
	var (
		err  error
		req  *http.Request
		resp *http.Response
		msg  PublishContentResponse
	)

	body, err := jsonx.Marshal(&PublishContentRequest{PublishedContent: pc})
	if err != nil {
		return nil, err
	}

	uri := fmt.Sprintf("https://%s/c/%s/publish", t.endpoint, communityID)
	if req, err = http.NewRequestWithContext(ctx, http.MethodPost, uri, bytes.NewReader(body)); err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", mimex.JSON)

	if resp, err = httpx.AsError(t.c.Do(req)); err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err = jsonx.UnmarshalRead(resp.Body, &msg); err != nil {
		return nil, err
	}

	return &msg, nil
}

// Delete removes published content from a community in deeppool.
func (t Published) Delete(ctx context.Context, id string) (*PublishContentDeleteResponse, error) {
	var (
		err  error
		req  *http.Request
		resp *http.Response
		msg  PublishContentDeleteResponse
	)

	uri := fmt.Sprintf("https://%s/p/%s", t.endpoint, id)
	if req, err = http.NewRequestWithContext(ctx, http.MethodDelete, uri, nil); err != nil {
		return nil, err
	}

	if resp, err = httpx.AsError(t.c.Do(req)); err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err = jsonx.UnmarshalRead(resp.Body, &msg); err != nil {
		return nil, err
	}

	return &msg, nil
}

// DeleteByLineage removes every version of an item from a community in
// deeppool, identified by its lineage rather than by the id of any one
// version.
func (t Published) DeleteByLineage(ctx context.Context, communityID string, lineageID string) (*PublishContentDeleteLineageResponse, error) {
	var (
		err  error
		req  *http.Request
		resp *http.Response
		msg  PublishContentDeleteLineageResponse
	)

	params := url.Values{}
	params.Set("community", communityID)

	uri := fmt.Sprintf("https://%s/p/lineage/%s?%s", t.endpoint, lineageID, params.Encode())
	if req, err = http.NewRequestWithContext(ctx, http.MethodDelete, uri, nil); err != nil {
		return nil, err
	}

	if resp, err = httpx.AsError(t.c.Do(req)); err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err = jsonx.UnmarshalRead(resp.Body, &msg); err != nil {
		return nil, err
	}

	return &msg, nil
}
