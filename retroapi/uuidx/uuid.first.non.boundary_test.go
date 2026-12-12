package uuidx_test

import (
	"testing"

	. "github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/stretchr/testify/require"
)

func TestFirstNonBoundary(t *testing.T) {
	t.Run("should return the first uuid that is not nil or max", func(t *testing.T) {
		first, second := NewV4(), NewV4()
		require.Equal(t, first, FirstNonBoundary(Nil(), Max(), first, second))
	})

	t.Run("should return the first argument when it is not a boundary", func(t *testing.T) {
		first, second := NewV4(), NewV4()
		require.Equal(t, first, FirstNonBoundary(first, second))
	})

	t.Run("should skip the max uuid", func(t *testing.T) {
		id := NewV4()
		require.Equal(t, id, FirstNonBoundary(Max(), id))
	})

	t.Run("should skip the nil uuid", func(t *testing.T) {
		id := NewV4()
		require.Equal(t, id, FirstNonBoundary(Nil(), id))
	})

	t.Run("should return the zero value when every uuid is a boundary", func(t *testing.T) {
		require.Equal(t, UUID{}, FirstNonBoundary(Nil(), Max()))
	})

	t.Run("should return the zero value when given no uuids", func(t *testing.T) {
		require.Equal(t, UUID{}, FirstNonBoundary[UUID]())
	})
}
