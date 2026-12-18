package main

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/stretchr/testify/require"
)

func TestToImport(t *testing.T) {
	t.Run("PointsAtTheDownloadOverHTTP", func(t *testing.T) {
		var tr track
		require.NoError(t, testx.Fake(&tr, func(tr *track) { tr.AudioDownload = "https://example.com/1.mp3" }))

		imp := toImport(tr, "jamendo.com")
		require.Equal(t, "https://example.com/1.mp3", imp.Uri)
		require.Equal(t, mimex.HTTP, imp.Uritype)
		require.Equal(t, mimex.Audio, imp.Mimetype)
		require.Equal(t, "jamendo.com", imp.Source)
	})

	t.Run("TitleIsArtistDashName", func(t *testing.T) {
		var tr track
		require.NoError(t, testx.Fake(&tr, func(tr *track) { tr.ArtistName, tr.Name = "Artist", "Song" }))

		require.Equal(t, "Artist - Song", toImport(tr, "jamendo.com").Title)
	})

	t.Run("CopiesThePoster", func(t *testing.T) {
		var tr track
		require.NoError(t, testx.Fake(&tr, func(tr *track) { tr.Image = "https://example.com/cover.jpg" }))

		require.Equal(t, "https://example.com/cover.jpg", toImport(tr, "jamendo.com").PosterPath)
	})

	t.Run("OverviewCarriesAttribution", func(t *testing.T) {
		var tr track
		require.NoError(t, testx.Fake(&tr, func(tr *track) {
			tr.ArtistName = "Artist"
			tr.ShareURL = "https://www.jamendo.com/track/1"
			tr.AlbumName = "Album"
			tr.LicenseCCURL = "https://creativecommons.org/licenses/by/4.0/"
			tr.MusicInfo.Tags.Genres = []string{"rock", "pop"}
		}))

		imp := toImport(tr, "jamendo.com")
		require.Contains(t, imp.Overview, "Music by Artist on Jamendo: https://www.jamendo.com/track/1")
		require.Contains(t, imp.Overview, "Album: Album")
		require.Contains(t, imp.Overview, "Genres: rock, pop")
		require.Contains(t, imp.Overview, "License: https://creativecommons.org/licenses/by/4.0/")
	})

	t.Run("OmitsBlankOverviewSections", func(t *testing.T) {
		imp := toImport(track{ArtistName: "Artist", ShareURL: "https://www.jamendo.com/track/1"}, "jamendo.com")
		require.Equal(t, "Music by Artist on Jamendo: https://www.jamendo.com/track/1", imp.Overview)
	})

	t.Run("CreativeCommonsTracksAreLicensed", func(t *testing.T) {
		imp := toImport(track{LicenseCCURL: "https://creativecommons.org/licenses/by/4.0/"}, "jamendo.com")
		require.Equal(t, ddiscapi.Import_Licensed, imp.Licensed)

		imp = toImport(track{}, "jamendo.com")
		require.Equal(t, ddiscapi.Import_Unknown, imp.Licensed)
	})
}
