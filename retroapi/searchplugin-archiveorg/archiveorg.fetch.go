package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// userAgent identifies this plugin to archive.org, which asks automated
// clients to identify themselves.
const userAgent = "retrovibed-searchplugin-archiveorg/0.1"

// fetch runs the advancedsearch request at u and returns the matching items.
func fetch(ctx context.Context, u string) ([]doc, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("archive.org search failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("archive.org search failed: unexpected status %s", resp.Status)
	}

	var r response
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("failed to decode archive.org response: %w", err)
	}

	return r.Response.Docs, nil
}
