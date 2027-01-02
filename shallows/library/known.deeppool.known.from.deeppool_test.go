package library_test

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/stretchr/testify/require"
)

func TestKnownFromDeeppool(t *testing.T) {
	t.Run("sets the auto description from the title, original title and overview", func(t *testing.T) {
		known := library.KnownFromDeeppool(&deeppool.MediaMetadata{
			Uid:           "746d6462-77bf-242f-0000-000000014fbc",
			Title:         "Star Trek: Lower Decks",
			OriginalTitle: "Star Trek: Lower Decks (original)",
			Overview:      "The support crew of the least important ship.",
		})

		require.Equal(t, "Star Trek: Lower Decks\nStar Trek: Lower Decks (original)\nThe support crew of the least important ship.", known.AutoDescription)
	})

	t.Run("matches the auto description the import builds", func(t *testing.T) {
		known := library.KnownFromDeeppool(&deeppool.MediaMetadata{
			Uid:   "746d6462-7f04-66b5-0000-0000000142fc",
			Title: "That Time I Got Reincarnated as a Slime",
		})

		imported := library.Known{Title: known.Title, OriginalTitle: known.OriginalTitle, Overview: known.Overview}
		library.KnownOptionAutoDescription(&imported)

		require.NotEmpty(t, known.AutoDescription)
		require.Equal(t, imported.AutoDescription, known.AutoDescription)
	})

	t.Run("the auto description is searchable by the title", func(t *testing.T) {
		known := library.KnownFromDeeppool(&deeppool.MediaMetadata{
			Uid:   "746d6462-77bf-242f-0000-000000014fbc",
			Title: "Star Trek: Lower Decks",
		})

		require.NotEmpty(t, known.AutoDescription)
		require.Contains(t, known.AutoDescription, known.Title)
	})
}
