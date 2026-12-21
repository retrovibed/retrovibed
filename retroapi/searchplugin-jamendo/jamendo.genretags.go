package main

import "github.com/retrovibed/retrovibed/retroapi/ddiscapi"

// jamendoGenreTags maps the music genres onto the genre tag jamendo files tracks under.
var jamendoGenreTags = map[ddiscapi.Genre]string{
	ddiscapi.GenreMusicRock:         "rock",
	ddiscapi.GenreMusicPop:          "pop",
	ddiscapi.GenreMusicJazz:         "jazz",
	ddiscapi.GenreMusicClassical:    "classical",
	ddiscapi.GenreMusicElectronic:   "electronic",
	ddiscapi.GenreMusicHipHop:       "hiphop",
	ddiscapi.GenreMusicMetal:        "metal",
	ddiscapi.GenreMusicFolk:         "folk",
	ddiscapi.GenreMusicBlues:        "blues",
	ddiscapi.GenreMusicCountry:      "country",
	ddiscapi.GenreMusicReggae:       "reggae",
	ddiscapi.GenreMusicAmbient:      "ambient",
	ddiscapi.GenreMusicSoundtrack:   "soundtrack",
	ddiscapi.GenreMusicPunk:         "punk",
	ddiscapi.GenreMusicRnB:          "rnb",
	ddiscapi.GenreMusicSoul:         "soul",
	ddiscapi.GenreMusicLatin:        "latin",
	ddiscapi.GenreMusicWorld:        "world",
	ddiscapi.GenreMusicExperimental: "experimental",
}

// genretags converts the genres into jamendo tags, genres jamendo has no tag for (anything
// that isn't a music genre) are dropped.
func genretags(genres []string) []string {
	var tags []string
	for _, g := range genres {
		if tag, ok := jamendoGenreTags[ddiscapi.Genre(g)]; ok {
			tags = append(tags, tag)
		}
	}

	return tags
}
