package main

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/stretchr/testify/require"
)

func TestMediatypes(t *testing.T) {
	t.Run("NoMimetypesIsUnrestricted", func(t *testing.T) {
		require.Empty(t, mediatypes(nil))
	})

	t.Run("MoviesTVAndVideoMapToMovies", func(t *testing.T) {
		require.Equal(t, []string{"movies"}, mediatypes([]string{mimex.RetrovibedDiscoveryMovies}))
		require.Equal(t, []string{"movies"}, mediatypes([]string{mimex.RetrovibedDiscoveryTV}))
		require.Equal(t, []string{"movies"}, mediatypes([]string{mimex.RetrovibedDiscoveryVideo}))
	})

	t.Run("MusicAndAudioIncludeLiveMusicArchive", func(t *testing.T) {
		require.Equal(t, []string{"audio", "etree"}, mediatypes([]string{mimex.RetrovibedDiscoveryMusic}))
		require.Equal(t, []string{"audio", "etree"}, mediatypes([]string{mimex.RetrovibedDiscoveryAudio}))
		require.Equal(t, []string{"audio", "etree"}, mediatypes([]string{mimex.Audio}))
	})

	t.Run("FallsBackToMimetypeCategory", func(t *testing.T) {
		require.Equal(t, []string{"movies"}, mediatypes([]string{"video/mp4"}))
		require.Equal(t, []string{"audio", "etree"}, mediatypes([]string{"audio/flac"}))
		require.Equal(t, []string{"texts"}, mediatypes([]string{mimex.Text}))
		require.Equal(t, []string{"image"}, mediatypes([]string{"image/png"}))
	})

	t.Run("DropsMimetypesWithoutEquivalent", func(t *testing.T) {
		require.Empty(t, mediatypes([]string{"application/pdf", mimex.Binary}))
		require.Equal(t, []string{"movies"}, mediatypes([]string{"application/pdf", mimex.Video}))
	})

	t.Run("DeduplicatesInFirstSeenOrder", func(t *testing.T) {
		require.Equal(t, []string{"movies"}, mediatypes([]string{mimex.RetrovibedDiscoveryMovies, mimex.RetrovibedDiscoveryTV, mimex.Video}))
		require.Equal(t, []string{"movies", "audio", "etree"}, mediatypes([]string{mimex.Video, mimex.Audio, mimex.RetrovibedDiscoveryMusic}))
	})
}
