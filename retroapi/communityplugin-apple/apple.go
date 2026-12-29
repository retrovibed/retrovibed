// Package apple finds podcasts in Apple's podcast directory. It is trusted first-party code which runs in-process,
// unlike the plugins loaded by communityplugin.Registry.
package apple

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/iterx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
)

// retention is how far back episodes are downloaded, and how long they are kept.
const retention = 30 * 24 * time.Hour

func New(c *http.Client) *Directory {
	return &Directory{c: c}
}

// Directory satisfies communityplugin.T.
type Directory struct {
	c *http.Client
}

// Search https://performance-partners.apple.com/search-api, there is no way to retrieve more than the first results.
// The communities use the feed of the podcast's publisher, episodes are downloaded directly from them.
func (t *Directory) Search(_ context.Context, query string) iterx.Seq[*deeppool.Community] {
	return iterx.FromFn(func(ctx context.Context, yield func(*deeppool.Community) bool) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://itunes.apple.com/search?"+url.Values{
			"term":   {query},
			"media":  {"podcast"},
			"entity": {"podcast"},
			"limit":  {"200"},
		}.Encode(), nil)
		if err != nil {
			return err
		}

		resp, err := httpx.AsError(t.c.Do(req))
		if err != nil {
			return errorsx.Wrap(err, "unable to search apple's podcasts")
		}
		defer resp.Body.Close()

		var found struct {
			Results []struct {
				Name      string   `json:"collectionName"`
				Publisher string   `json:"artistName"`
				Feed      string   `json:"feedUrl"`
				Genres    []string `json:"genres"`
				Artwork   string   `json:"artworkUrl600"`
			} `json:"results"`
		}
		if err = jsonx.UnmarshalRead(resp.Body, &found); err != nil {
			return errorsx.Wrap(err, "unable to read apple's podcasts")
		}

		for _, p := range found.Results {
			if p.Feed == "" {
				continue
			}

			if !yield(&deeppool.Community{
				Url:                p.Feed,
				Description:        p.Name + " - " + p.Publisher,
				Mimetype:           mimex.Audio,
				Genres:             ddiscapi.NewGenreSet(ddiscapi.GenresFromCategories(p.Genres...)...).String(),
				AutodownloadWindow: uint64(retention / time.Second),
				CacheTtl:           uint64(retention / time.Second),
				PosterUrl:          p.Artwork,
			}) {
				return nil
			}
		}

		return nil
	})
}
