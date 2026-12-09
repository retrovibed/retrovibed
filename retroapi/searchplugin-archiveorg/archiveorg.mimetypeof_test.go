package main

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/stretchr/testify/require"
)

func TestMimetypeOf(t *testing.T) {
	t.Run("MoviesIsVideo", func(t *testing.T) {
		require.Equal(t, mimex.Video, mimetypeOf("movies"))
	})

	t.Run("AudioIsAudio", func(t *testing.T) {
		require.Equal(t, mimex.Audio, mimetypeOf("audio"))
	})

	t.Run("LiveMusicArchiveIsAudio", func(t *testing.T) {
		require.Equal(t, mimex.Audio, mimetypeOf("etree"))
	})

	t.Run("TextsIsText", func(t *testing.T) {
		require.Equal(t, mimex.Text, mimetypeOf("texts"))
	})

	t.Run("ImageIsImage", func(t *testing.T) {
		require.Equal(t, mimex.Image, mimetypeOf("image"))
	})

	t.Run("UnmappedMediatypeIsBinary", func(t *testing.T) {
		require.Equal(t, mimex.Binary, mimetypeOf("software"))
		require.Equal(t, mimex.Binary, mimetypeOf(""))
	})
}
