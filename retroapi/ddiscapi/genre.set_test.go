package ddiscapi_test

import (
	"slices"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/stretchr/testify/require"
)

func TestGenreSet(t *testing.T) {
	// verifies every combination of up to n of the genres contains nothing else.
	exact := func(t *testing.T, vocabulary []ddiscapi.Genre, n int) {
		t.Helper()
		var combine func(start int, chosen []ddiscapi.Genre)
		combine = func(start int, chosen []ddiscapi.Genre) {
			s := ddiscapi.NewGenreSet(chosen...)
			for _, g := range vocabulary {
				if s.Contains(g) != slices.Contains(chosen, g) {
					require.Fail(t, "incorrect set", "%s - %v", g, chosen)
				}
			}

			if len(chosen) == n {
				return
			}

			for i := start; i < len(vocabulary); i++ {
				combine(i+1, append(slices.Clone(chosen), vocabulary[i]))
			}
		}
		combine(0, nil)
	}

	// the layout is stored in databases and mirrored by the console, these values must never change.
	t.Run("has a fixed layout", func(t *testing.T) {
		require.Equal(t, uuidx.Nil().String(), ddiscapi.NewGenreSet().String())
		require.Equal(t, "00040000-0010-0490-0400-000004000008", ddiscapi.NewGenreSet(ddiscapi.GenreNews).String())
		require.Equal(t, "00042014-0010-0692-0c00-00000400a008", ddiscapi.NewGenreSet(ddiscapi.GenreNews, ddiscapi.GenreNewsBusiness).String())
		require.Equal(t, "00010088-020e-002c-e080-010000a40042", ddiscapi.NewGenreSet(ddiscapi.GenreMusicRock, ddiscapi.GenreVideoComedy, ddiscapi.GenreNewsHealth).String())
	})

	t.Run("lists the genres it was created from", func(t *testing.T) {
		require.Empty(t, ddiscapi.NewGenreSet().Genres())
		// news is both an audio and a video genre, it is listed once.
		require.Equal(t,
			[]ddiscapi.Genre{ddiscapi.GenreNews, ddiscapi.GenreNewsBusiness, ddiscapi.GenreVideoComedy},
			ddiscapi.NewGenreSet(ddiscapi.GenreVideoComedy, ddiscapi.GenreNewsBusiness, ddiscapi.GenreNews).Genres(),
		)
	})

	t.Run("up to 3 genres are exact", func(t *testing.T) {
		vocabulary := slices.Concat(ddiscapi.GenresAudio, ddiscapi.GenresVideo)
		slices.Sort(vocabulary)
		exact(t, slices.Compact(vocabulary), 3)
	})

	t.Run("up to 5 news genres are exact", func(t *testing.T) {
		exact(t, ddiscapi.GenresNews, 5)
	})
}
