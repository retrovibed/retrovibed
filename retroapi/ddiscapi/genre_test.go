package ddiscapi_test

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/internal/md5x"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/stretchr/testify/require"
)

func TestGenres(t *testing.T) {
	t.Run("music genres are the md5 of their slug", func(t *testing.T) {
		slugs := map[ddiscapi.Genre]string{
			ddiscapi.GenreMusicRock: "rock", ddiscapi.GenreMusicPop: "pop", ddiscapi.GenreMusicJazz: "jazz",
			ddiscapi.GenreMusicClassical: "classical", ddiscapi.GenreMusicElectronic: "electronic",
			ddiscapi.GenreMusicHipHop: "hiphop", ddiscapi.GenreMusicMetal: "metal", ddiscapi.GenreMusicFolk: "folk",
			ddiscapi.GenreMusicBlues: "blues", ddiscapi.GenreMusicCountry: "country", ddiscapi.GenreMusicReggae: "reggae",
			ddiscapi.GenreMusicAmbient: "ambient", ddiscapi.GenreMusicSoundtrack: "soundtrack", ddiscapi.GenreMusicPunk: "punk",
			ddiscapi.GenreMusicRnB: "rnb", ddiscapi.GenreMusicSoul: "soul", ddiscapi.GenreMusicLatin: "latin",
			ddiscapi.GenreMusicWorld: "world", ddiscapi.GenreMusicExperimental: "experimental",
		}
		require.Len(t, slugs, len(ddiscapi.GenresMusic))
		for _, g := range ddiscapi.GenresMusic {
			require.Equal(t, md5x.FormatUUID(md5x.Digest("genre", slugs[g])), string(g), slugs[g])
		}
	})

	t.Run("video genres are the md5 of their slug", func(t *testing.T) {
		slugs := map[ddiscapi.Genre]string{
			ddiscapi.GenreVideoAction: "action", ddiscapi.GenreVideoAdventure: "adventure", ddiscapi.GenreVideoAnimation: "animation",
			ddiscapi.GenreVideoComedy: "comedy", ddiscapi.GenreVideoCrime: "crime", ddiscapi.GenreVideoDocumentary: "documentary",
			ddiscapi.GenreVideoDrama: "drama", ddiscapi.GenreVideoFamily: "family", ddiscapi.GenreVideoFantasy: "fantasy",
			ddiscapi.GenreVideoHistory: "history", ddiscapi.GenreVideoHorror: "horror", ddiscapi.GenreVideoMusic: "music",
			ddiscapi.GenreVideoMystery: "mystery", ddiscapi.GenreVideoRomance: "romance", ddiscapi.GenreVideoSciFi: "scifi",
			ddiscapi.GenreVideoThriller: "thriller", ddiscapi.GenreVideoWar: "war", ddiscapi.GenreVideoWestern: "western",
			ddiscapi.GenreVideoReality: "reality", ddiscapi.GenreVideoNews: "news", ddiscapi.GenreVideoKids: "kids",
		}
		require.Len(t, slugs, len(ddiscapi.GenresVideo))
		for _, g := range ddiscapi.GenresVideo {
			require.Equal(t, md5x.FormatUUID(md5x.Digest("genre", slugs[g])), string(g), slugs[g])
		}
	})

	t.Run("news genres are the md5 of their slug", func(t *testing.T) {
		slugs := map[ddiscapi.Genre]string{
			ddiscapi.GenreNews:              "news",
			ddiscapi.GenreNewsDaily:         "news.daily",
			ddiscapi.GenreNewsBusiness:      "news.business",
			ddiscapi.GenreNewsPolitics:      "news.politics",
			ddiscapi.GenreNewsCommentary:    "news.commentary",
			ddiscapi.GenreNewsEntertainment: "news.entertainment",
			ddiscapi.GenreNewsSports:        "news.sports",
			ddiscapi.GenreNewsTech:          "news.tech",
			ddiscapi.GenreNewsWorld:         "news.world",
			ddiscapi.GenreNewsScience:       "news.science",
			ddiscapi.GenreNewsHealth:        "news.health",
		}
		require.Len(t, slugs, len(ddiscapi.GenresNews))
		for _, g := range ddiscapi.GenresNews {
			require.Equal(t, md5x.FormatUUID(md5x.Digest("genre", slugs[g])), string(g), slugs[g])
		}
		require.Equal(t, ddiscapi.GenreVideoNews, ddiscapi.GenreNews)
	})

	t.Run("genres for mimetype", func(t *testing.T) {
		require.Equal(t, ddiscapi.GenresAudio, ddiscapi.GenresFor("audio/mpeg"))
		require.Equal(t, ddiscapi.GenresAudio, ddiscapi.GenresFor(mimex.RetrovibedDiscoveryAudio))
		require.Equal(t, ddiscapi.GenresMusic, ddiscapi.GenresFor(mimex.RetrovibedDiscoveryMusic))
		require.Equal(t, ddiscapi.GenresVideo, ddiscapi.GenresFor("video/mp4"))
		require.Equal(t, ddiscapi.GenresVideo, ddiscapi.GenresFor(mimex.RetrovibedDiscoveryTV))
		require.Nil(t, ddiscapi.GenresFor("image/png"))
	})

	t.Run("genres from categories", func(t *testing.T) {
		require.Equal(t,
			[]ddiscapi.Genre{ddiscapi.GenreNews, ddiscapi.GenreNewsBusiness, ddiscapi.GenreVideoCrime, ddiscapi.GenreMusicJazz, ddiscapi.GenreNewsDaily},
			ddiscapi.GenresFromCategories("News", "Business News", "business", " TRUE CRIME ", "jazz", "news.daily", "Leisure", ""),
		)
		require.Empty(t, ddiscapi.GenresFromCategories())
	})
}
