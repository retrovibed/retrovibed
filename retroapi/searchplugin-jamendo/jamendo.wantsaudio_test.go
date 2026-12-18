package main

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/stretchr/testify/require"
)

func TestWantsAudio(t *testing.T) {
	t.Run("NoRestrictionWantsAudio", func(t *testing.T) {
		require.True(t, wantsaudio(nil))
	})

	t.Run("DiscoveryMusicAndAudioWantAudio", func(t *testing.T) {
		require.True(t, wantsaudio([]string{mimex.RetrovibedDiscoveryMusic}))
		require.True(t, wantsaudio([]string{mimex.RetrovibedDiscoveryAudio}))
	})

	t.Run("AudioMimetypeWantsAudio", func(t *testing.T) {
		require.True(t, wantsaudio([]string{"audio/mpeg"}))
	})

	t.Run("AnyMatchingMimetypeWins", func(t *testing.T) {
		require.True(t, wantsaudio([]string{"video/mp4", "audio/ogg"}))
	})

	t.Run("NonAudioDoesNot", func(t *testing.T) {
		require.False(t, wantsaudio([]string{"video/mp4"}))
		require.False(t, wantsaudio([]string{"video/mp4", "application/pdf"}))
	})
}
