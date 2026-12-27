package ddisc

import (
	"slices"
	"strings"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
)

// the categories podcasts are published under which are named differently than the genre.
var categories = map[string]ddiscapi.Genre{
	"business":           ddiscapi.GenreNewsBusiness,
	"business news":      ddiscapi.GenreNewsBusiness,
	"daily news":         ddiscapi.GenreNewsDaily,
	"entertainment news": ddiscapi.GenreNewsEntertainment,
	"fiction":            ddiscapi.GenreVideoDrama,
	"government":         ddiscapi.GenreNewsPolitics,
	"health & fitness":   ddiscapi.GenreNewsHealth,
	"kids & family":      ddiscapi.GenreVideoKids,
	"news commentary":    ddiscapi.GenreNewsCommentary,
	"politics":           ddiscapi.GenreNewsPolitics,
	"science":            ddiscapi.GenreNewsScience,
	"sports":             ddiscapi.GenreNewsSports,
	"sports news":        ddiscapi.GenreNewsSports,
	"tech news":          ddiscapi.GenreNewsTech,
	"technology":         ddiscapi.GenreNewsTech,
	"true crime":         ddiscapi.GenreVideoCrime,
}

// GenresFromCategories resolves the genres of category names, either the slug of a genre or a name used by
// podcasts. case is ignored, as are unknown names.
func GenresFromCategories(names ...string) (genres []ddiscapi.Genre) {
	known := slices.Concat(ddiscapi.GenresAudio, ddiscapi.GenresVideo)
	for _, name := range names {
		name = strings.ToLower(strings.TrimSpace(name))
		g, ok := categories[name]
		if !ok {
			g = ddiscapi.Genre(md5x.FormatUUID(md5x.Digest("genre", name)))
		}

		if slices.Contains(known, g) && !slices.Contains(genres, g) {
			genres = append(genres, g)
		}
	}

	return genres
}
