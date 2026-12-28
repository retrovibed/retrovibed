package ddiscapi

import (
	"slices"
	"strings"

	"github.com/retrovibed/retrovibed/retroapi/internal/md5x"
)

// the categories podcasts are published under which are named differently than the genre.
var categories = map[string]Genre{
	"business":           GenreNewsBusiness,
	"business news":      GenreNewsBusiness,
	"daily news":         GenreNewsDaily,
	"entertainment news": GenreNewsEntertainment,
	"fiction":            GenreVideoDrama,
	"government":         GenreNewsPolitics,
	"health & fitness":   GenreNewsHealth,
	"kids & family":      GenreVideoKids,
	"news commentary":    GenreNewsCommentary,
	"politics":           GenreNewsPolitics,
	"science":            GenreNewsScience,
	"sports":             GenreNewsSports,
	"sports news":        GenreNewsSports,
	"tech news":          GenreNewsTech,
	"technology":         GenreNewsTech,
	"true crime":         GenreVideoCrime,
}

// GenresFromCategories resolves the genres of category names, either the slug of a genre or a name used by
// podcasts. case is ignored, as are unknown names.
func GenresFromCategories(names ...string) (genres []Genre) {
	known := slices.Concat(GenresAudio, GenresVideo)
	for _, name := range names {
		name = strings.ToLower(strings.TrimSpace(name))
		g, ok := categories[name]
		if !ok {
			g = Genre(md5x.FormatUUID(md5x.Digest("genre", name)))
		}

		if slices.Contains(known, g) && !slices.Contains(genres, g) {
			genres = append(genres, g)
		}
	}

	return genres
}
