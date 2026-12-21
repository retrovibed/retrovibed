package ddiscapi

import "github.com/retrovibed/retrovibed/retroapi/mimex"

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

// GenresFor returns the genres which apply to the mimetype, including the discovery mimetypes.
// audio and music are music genres, video, movies, and tv are tv/movie genres, anything else has none.
func GenresFor(mimetype string) []Genre {
	switch mimetype {
	case mimex.RetrovibedDiscoveryAudio, mimex.RetrovibedDiscoveryMusic:
		return GenresMusic
	case mimex.RetrovibedDiscoveryVideo, mimex.RetrovibedDiscoveryMovies, mimex.RetrovibedDiscoveryTV:
		return GenresVideo
	}

	switch mimex.Category(mimetype) {
	case mimex.Audio:
		return GenresMusic
	case mimex.Video:
		return GenresVideo
	default:
		return nil
	}
}
