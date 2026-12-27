package ddisc_test

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/stretchr/testify/require"
)

func TestFilterGenres(t *testing.T) {
	t.Run("keeps genres which apply to the mimetype", func(t *testing.T) {
		genres := ddisc.FilterGenres([]string{string(ddiscapi.GenreMusicAmbient)}, ddisc.Category(mimex.Audio)...)
		require.Equal(t, []ddiscapi.Genre{ddiscapi.GenreMusicAmbient}, genres)
	})

	t.Run("drops genres of the other category", func(t *testing.T) {
		genres := ddisc.FilterGenres([]string{string(ddiscapi.GenreMusicAmbient)}, ddisc.Category(mimex.Video)...)
		require.Empty(t, genres)
	})

	t.Run("drops values which are not genres", func(t *testing.T) {
		require.Empty(t, ddisc.FilterGenres([]string{"rock", ""}, mimex.Audio))
	})

	t.Run("duplicates and case are normalized", func(t *testing.T) {
		genres := ddisc.FilterGenres([]string{"FE9B2146-BB6A-45BA-EE3F-7E924693BF8F", string(ddiscapi.GenreMusicRock)}, mimex.Audio)
		require.Equal(t, []ddiscapi.Genre{ddiscapi.GenreMusicRock}, genres)
	})

	t.Run("keeps several genres in order", func(t *testing.T) {
		genres := ddisc.FilterGenres([]string{string(ddiscapi.GenreMusicJazz), string(ddiscapi.GenreMusicRock)}, mimex.Audio)
		require.Equal(t, []ddiscapi.Genre{ddiscapi.GenreMusicJazz, ddiscapi.GenreMusicRock}, genres)
	})

	t.Run("genres from categories", func(t *testing.T) {
		require.Equal(t,
			[]ddiscapi.Genre{ddiscapi.GenreNews, ddiscapi.GenreNewsBusiness, ddiscapi.GenreVideoCrime, ddiscapi.GenreMusicJazz, ddiscapi.GenreNewsDaily},
			ddisc.GenresFromCategories("News", "Business News", "business", " TRUE CRIME ", "jazz", "news.daily", "Leisure", ""),
		)
		require.Empty(t, ddisc.GenresFromCategories())
	})
}
