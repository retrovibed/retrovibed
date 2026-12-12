package torrentx

import (
	"bufio"
	"context"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/asynccompute"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/shallows/internal/cachex"
)

type TrackerRequest struct {
	Client *http.Client
	// Static are the configured trackers, always included in the result.
	Static []string
	// Cached receives the static trackers merged with those loaded from the endpoints.
	Cached *cachex.Ptr[[]string]
}

// TrackersURI returns a pool which loads (https only, other endpoints are ignored) the trackers from the endpoints (one tracker per line) and stores them, merged
// with the requests Static trackers, in the requests Cached. Cached is always replaced, with only the static trackers when every endpoint fails.
func TrackersURI(endpoints ...string) *asynccompute.Pool[TrackerRequest] {
	secure := make([]string, 0, len(endpoints))
	for _, uri := range endpoints {
		if u, err := url.Parse(uri); err != nil || u.Scheme != "https" {
			log.Println("ignoring tracker uri, https is required", uri)
			continue
		}

		secure = append(secure, uri)
	}

	return asynccompute.New(func(ctx context.Context, c TrackerRequest) error {
		ctx, done := context.WithTimeout(context.Background(), 30*time.Second)
		defer done()

		var trackers []string
		trackers = append(trackers, c.Static...)

		for _, uri := range secure {
			found, err := trackersFetch(ctx, c.Client, uri)
			if err != nil {
				log.Println("unable to load trackers", uri, err)
				continue
			}

			trackers = append(trackers, found...)
		}

		slices.Sort(trackers)

		c.Cached.Store(cachex.NewStatic(slices.Compact(trackers)))

		return nil
	})
}

func trackersFetch(ctx context.Context, c *http.Client, uri string) (trackers []string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}

	resp, err := httpx.AsError(c.Do(req))
	if resp != nil {
		defer resp.Body.Close()
	}

	if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		trackers = append(trackers, line)
	}

	return trackers, scanner.Err()
}
