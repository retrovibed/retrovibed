package main

import (
	"context"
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

func TestSearchGenres(t *testing.T) {
	// a cancelled context fails any request the search makes.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	t.Run("OnlyUnknownGenresSearchesNothing", func(t *testing.T) {
		cmd := searchCmd{Query: "example", ClientID: "example", Genre: []string{string(ddiscapi.GenreNews)}}
		require.NoError(t, cmd.Run(ctx))
	})

	t.Run("AnyKnownGenreSearches", func(t *testing.T) {
		cmd := searchCmd{Query: "example", ClientID: "example", Genre: []string{string(ddiscapi.GenreNews), string(ddiscapi.GenreMusicJazz)}}
		require.Error(t, cmd.Run(ctx))
	})
}
