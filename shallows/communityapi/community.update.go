package communityapi

import (
	"context"
	"fmt"
	"net/http"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/env"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
)

func CommunityUpdate(ctx context.Context, c *http.Client, domainOrId string, com *deeppool.CommunityUpdateRequest) (resp *deeppool.CommunityUpdateResponse, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, fmt.Sprintf("https://%s/c/%s", env.Deeppool(), domainOrId), nil)
	if err != nil {
		return nil, err
	}

	if err = httpx.EncodeJSON(req, com); err != nil {
		return nil, err
	}

	_resp, err := httpx.AsError(c.Do(req))
	if err != nil {
		return nil, err
	}

	resp = new(deeppool.CommunityUpdateResponse)

	if err = jsonx.UnmarshalRead(_resp.Body, resp); err != nil {
		return nil, err
	}

	return resp, nil
}
