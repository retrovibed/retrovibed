package cmdmedia

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTmdbImportImgpath(t *testing.T) {
	t.Run("blank path stays blank", func(t *testing.T) {
		tm := tmdbimport{URL: "https://image.tmdb.org/t/p/original"}
		require.Equal(t, "", tm.imgpath(""))
	})

	t.Run("non-blank path is prefixed with the configured base url", func(t *testing.T) {
		tm := tmdbimport{URL: "https://image.tmdb.org/t/p/original"}
		require.Equal(t, "https://image.tmdb.org/t/p/original/poster.jpg", tm.imgpath("/poster.jpg"))
	})
}
