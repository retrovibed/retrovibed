package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEscape(t *testing.T) {
	t.Run("LeavesPlainTextAlone", func(t *testing.T) {
		require.Equal(t, "night of the living dead", escape("night of the living dead"))
	})

	t.Run("EmptyStaysEmpty", func(t *testing.T) {
		require.Equal(t, "", escape(""))
	})

	t.Run("LeavesNonASCIIAlone", func(t *testing.T) {
		require.Equal(t, "café 夜", escape("café 夜"))
	})

	t.Run("EscapesHyphen", func(t *testing.T) {
		require.Equal(t, `spider\-man`, escape("spider-man"))
	})

	t.Run("EscapesBooleanOperators", func(t *testing.T) {
		require.Equal(t, `a \&\& b \|\| c`, escape("a && b || c"))
	})

	t.Run("EscapesQuotesAndGrouping", func(t *testing.T) {
		require.Equal(t, `\"x\" \(y\) \{z\} \[w\]`, escape(`"x" (y) {z} [w]`))
	})

	t.Run("EscapesFieldAndWildcardSyntax", func(t *testing.T) {
		require.Equal(t, `title\:foo\* b\?r \~2 \^3 \!x \+y \\ \/`, escape(`title:foo* b?r ~2 ^3 !x +y \ /`))
	})
}
