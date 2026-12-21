package main

import (
	"net/url"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/stretchr/testify/require"
)

func TestGenreTags(t *testing.T) {
	t.Run("MapsEveryMusicGenre", func(t *testing.T) {
		for _, g := range ddiscapi.GenresMusic {
			require.Contains(t, jamendoGenreTags, g)
		}
	})

	t.Run("DropsGenresWithoutATag", func(t *testing.T) {
		require.Equal(t, []string{"jazz"}, genretags([]string{string(ddiscapi.GenreMusicJazz), string(ddiscapi.GenreVideoComedy), "garbage"}))
	})

	t.Run("SearchURLCarriesTheTags", func(t *testing.T) {
		u, err := url.Parse(searchURL("id", "x", "", 10, "jazz", "blues"))
		require.NoError(t, err)
		require.Equal(t, "jazz+blues", u.Query().Get("fuzzytags"))

		u, err = url.Parse(searchURL("id", "x", "", 10))
		require.NoError(t, err)
		require.False(t, u.Query().Has("fuzzytags"))
	})
}
