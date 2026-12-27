package ddiscapi

import (
	"slices"

	"github.com/retrovibed/retrovibed/retroapi/mimex"
)

// Genre identifies a genre by uuid, the md5 of ("genre", slug) formatted as a uuid.
// The values are constants, genre_test.go guards them against drifting from their slug.
// it is the value of the lucene `genre:` field and of a search plugin's --genre flag.
type Genre string

// music genres.
const (
	GenreMusicRock         Genre = "fe9b2146-bb6a-45ba-ee3f-7e924693bf8f" // rock
	GenreMusicPop          Genre = "d0d9ddbc-5a93-ae27-ca14-8ae73c51feea" // pop
	GenreMusicJazz         Genre = "789cf9c1-e55c-e39e-3f5e-b0b6ec1451ff" // jazz
	GenreMusicClassical    Genre = "e77cadc5-abb7-0814-f1a0-8b37172c34dc" // classical
	GenreMusicElectronic   Genre = "e32f7fcc-2463-371f-0e72-81d135af26d6" // electronic
	GenreMusicHipHop       Genre = "bcc97754-256f-6d44-a7f4-15b5746d7516" // hiphop
	GenreMusicMetal        Genre = "d555af57-8f02-9c1a-ccd7-d3a0ee68f8ef" // metal
	GenreMusicFolk         Genre = "af708c58-1b15-e03a-7a97-79e2fc314fdd" // folk
	GenreMusicBlues        Genre = "6752b719-1d17-cb6c-0c62-9ede22802a1d" // blues
	GenreMusicCountry      Genre = "cbb97699-16d3-1fe2-3ef3-efdbefdb9fb6" // country
	GenreMusicReggae       Genre = "6a65e553-a7b2-40e1-b746-4e04166bcdaa" // reggae
	GenreMusicAmbient      Genre = "bcb65bfd-14ae-d0d3-42c5-4be2d802715a" // ambient
	GenreMusicSoundtrack   Genre = "798f4559-e3e5-3acf-167e-d45c25022183" // soundtrack
	GenreMusicPunk         Genre = "fb9303c6-9de8-9a76-e87c-60a7761da755" // punk
	GenreMusicRnB          Genre = "b8bddd5d-799b-e8e3-33c0-4152c4379762" // rnb
	GenreMusicSoul         Genre = "e766699b-c065-2139-7894-08269ce56939" // soul
	GenreMusicLatin        Genre = "15827f61-292a-0738-fe2a-2f476fcf6113" // latin
	GenreMusicWorld        Genre = "a98a262b-b532-318a-c767-623d5624e644" // world
	GenreMusicExperimental Genre = "1a7c04c5-2014-8b43-59bc-8d3e128437ef" // experimental
)

// tv and movie genres.
const (
	GenreVideoAction      Genre = "b080634c-58b0-a03f-a936-2b2118b6681e" // action
	GenreVideoAdventure   Genre = "83c67d18-1a03-6fba-cb18-ec63f552c2bb" // adventure
	GenreVideoAnimation   Genre = "31397faa-548a-24df-34cf-b028c5658882" // animation
	GenreVideoComedy      Genre = "2a50efed-c508-f9cf-54ed-4eaa13a3fb99" // comedy
	GenreVideoCrime       Genre = "49a4fd43-8d2d-cdc5-4f4b-2a164f719209" // crime
	GenreVideoDocumentary Genre = "15fdaada-e0dd-9232-55b5-81de871355ed" // documentary
	GenreVideoDrama       Genre = "dbfce37c-ec16-6081-2217-7c33ef54c47a" // drama
	GenreVideoFamily      Genre = "f734cd41-f1cf-794c-1042-a952495e1f70" // family
	GenreVideoFantasy     Genre = "225af603-e503-8bf2-3632-2753cce40676" // fantasy
	GenreVideoHistory     Genre = "83bd52be-b755-e66b-3631-83c18eb98ad8" // history
	GenreVideoHorror      Genre = "898a94a9-2a6b-b136-a762-0636c905af0b" // horror
	GenreVideoMusic       Genre = "8dcee89f-81fa-683e-d8f0-5897cd25c5d7" // music
	GenreVideoMystery     Genre = "9845c72d-ba44-a84f-ea28-5421694a7f61" // mystery
	GenreVideoRomance     Genre = "9dd0dcaa-e9a8-37f0-28ad-2d3d59038445" // romance
	GenreVideoSciFi       Genre = "99dd865a-3ad7-dd8a-bff5-55334c48ad22" // scifi
	GenreVideoThriller    Genre = "a69d8fed-d8b2-86c2-c4ef-a6f54d13a416" // thriller
	GenreVideoWar         Genre = "be7ffd41-b25d-0ab8-0bb8-40203c44aaad" // war
	GenreVideoWestern     Genre = "2457f6f6-720d-154a-fc0d-a1eb232a9f41" // western
	GenreVideoReality     Genre = "154ca384-49ac-8816-b15b-4b162311ef2e" // reality
	GenreVideoNews        Genre = "e2bfb2fb-ac0a-bcc2-8d88-aebaae8b5594" // news
	GenreVideoKids        Genre = "84626c8c-24d2-e847-205a-847c4e643259" // kids
)

// news genres, following the news subcategories podcasts are published under. they are prefixed so they
// don't collide with genres of the same name (world music).
const (
	GenreNews              Genre = "e2bfb2fb-ac0a-bcc2-8d88-aebaae8b5594" // news, the same genre as GenreVideoNews.
	GenreNewsDaily         Genre = "ccabdf7a-9312-dee4-35cb-e0feacd619ce" // news.daily
	GenreNewsBusiness      Genre = "9c393195-c39a-f577-c0fd-2b60a56d9769" // news.business
	GenreNewsPolitics      Genre = "308687e1-2484-21a5-1480-398a96a0c3a1" // news.politics
	GenreNewsCommentary    Genre = "e9af04a7-fdc4-285c-9d57-6ce950aa9f9a" // news.commentary
	GenreNewsEntertainment Genre = "03cccb73-5e1d-9961-40f7-72a9aa461b05" // news.entertainment
	GenreNewsSports        Genre = "b3a3d731-004d-8b7c-7592-21d82beac080" // news.sports
	GenreNewsTech          Genre = "dc60807b-8168-c7ea-c399-03edf004e224" // news.tech
	GenreNewsWorld         Genre = "f52caba8-28f1-58ce-37e3-f079d118f613" // news.world
	GenreNewsScience       Genre = "ecca9715-b0de-d636-142b-2cc5e39c523f" // news.science
	GenreNewsHealth        Genre = "f947461f-3d29-cfab-2e90-94652ce25e25" // news.health
)

var GenresMusic = []Genre{
	GenreMusicRock, GenreMusicPop, GenreMusicJazz, GenreMusicClassical, GenreMusicElectronic,
	GenreMusicHipHop, GenreMusicMetal, GenreMusicFolk, GenreMusicBlues, GenreMusicCountry,
	GenreMusicReggae, GenreMusicAmbient, GenreMusicSoundtrack, GenreMusicPunk, GenreMusicRnB,
	GenreMusicSoul, GenreMusicLatin, GenreMusicWorld, GenreMusicExperimental,
}

var GenresVideo = []Genre{
	GenreVideoAction, GenreVideoAdventure, GenreVideoAnimation, GenreVideoComedy, GenreVideoCrime,
	GenreVideoDocumentary, GenreVideoDrama, GenreVideoFamily, GenreVideoFantasy, GenreVideoHistory,
	GenreVideoHorror, GenreVideoMusic, GenreVideoMystery, GenreVideoRomance, GenreVideoSciFi,
	GenreVideoThriller, GenreVideoWar, GenreVideoWestern, GenreVideoReality, GenreVideoNews,
	GenreVideoKids,
}

var GenresNews = []Genre{
	GenreNews, GenreNewsDaily, GenreNewsBusiness, GenreNewsPolitics, GenreNewsCommentary,
	GenreNewsEntertainment, GenreNewsSports, GenreNewsTech, GenreNewsWorld,
	GenreNewsScience, GenreNewsHealth,
}

// GenresAudio are the genres of anything audible, not only music.
var GenresAudio = slices.Concat(GenresMusic, GenresNews)

// GenresFor returns the genres which apply to the mimetype, including the discovery mimetypes.
// audio has music and news genres, music only music genres, video, movies, and tv are tv/movie genres, anything else has none.
func GenresFor(mimetype string) []Genre {
	switch mimetype {
	case mimex.RetrovibedDiscoveryAudio:
		return GenresAudio
	case mimex.RetrovibedDiscoveryMusic:
		return GenresMusic
	case mimex.RetrovibedDiscoveryVideo, mimex.RetrovibedDiscoveryMovies, mimex.RetrovibedDiscoveryTV:
		return GenresVideo
	}

	switch mimex.Category(mimetype) {
	case mimex.Audio:
		return GenresAudio
	case mimex.Video:
		return GenresVideo
	default:
		return nil
	}
}
