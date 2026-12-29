package apple_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/communityplugin"
	apple "github.com/retrovibed/retrovibed/retroapi/communityplugin-apple"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/internal/httptestx"
	"github.com/stretchr/testify/require"
)

func TestDirectory(t *testing.T) {
	var _ communityplugin.T = (*apple.Directory)(nil)

	t.Run("yields the podcasts found", func(t *testing.T) {
		seq := apple.New(httptestx.NewTestClient(func(req *http.Request) *http.Response {
			require.Equal(t, "/search", req.URL.Path)
			require.Equal(t, "example money", req.URL.Query().Get("term"))
			require.Equal(t, "podcast", req.URL.Query().Get("entity"))

			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"resultCount": 3, "results": [
				{"collectionName": "Example Money", "artistName": "Example Radio", "feedUrl": "https://example.com/1.xml", "artworkUrl600": "https://example.com/1.jpg", "genres": ["Business", "Podcasts", "News"]},
				{"collectionName": "Without a feed", "artistName": "Example Radio"},
				{"collectionName": "Other Money", "artistName": "Someone", "feedUrl": "https://example.com/2.xml"}
			]}`))}
		})).Search(t.Context(), "example money")

		var found []*deeppool.Community
		for c := range seq.Each(t.Context()) {
			found = append(found, c)
		}
		require.NoError(t, seq.Err())
		require.Len(t, found, 2)
		require.Equal(t, "https://example.com/1.xml", found[0].Url)
		require.Equal(t, "Example Money - Example Radio", found[0].Description)
		require.Equal(t, "audio", found[0].Mimetype)
		require.Equal(t, ddiscapi.NewGenreSet(ddiscapi.GenreNewsBusiness, ddiscapi.GenreNews).String(), found[0].Genres)
		require.EqualValues(t, 720*3600, found[0].AutodownloadWindow)
		require.EqualValues(t, 720*3600, found[0].CacheTtl)
		require.Equal(t, "https://example.com/1.jpg", found[0].PosterUrl)
		require.Empty(t, found[1].PosterUrl)
	})

	t.Run("fails when the directory does", func(t *testing.T) {
		seq := apple.New(httpx.NewFixedStatusClient(http.StatusServiceUnavailable)).Search(t.Context(), "example")
		for range seq.Each(t.Context()) {
			require.Fail(t, "unexpected podcast")
		}
		require.Error(t, seq.Err())
	})
}
