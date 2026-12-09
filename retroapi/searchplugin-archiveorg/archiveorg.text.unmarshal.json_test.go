package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTextUnmarshalJSON(t *testing.T) {
	t.Run("String", func(t *testing.T) {
		var v text
		require.NoError(t, json.Unmarshal([]byte(`"hello"`), &v))
		require.Equal(t, text("hello"), v)
	})

	t.Run("ArrayIsJoinedWithNewlines", func(t *testing.T) {
		var v text
		require.NoError(t, json.Unmarshal([]byte(`["first","second","third"]`), &v))
		require.Equal(t, text("first\nsecond\nthird"), v)
	})

	t.Run("EmptyArrayIsBlank", func(t *testing.T) {
		var v text
		require.NoError(t, json.Unmarshal([]byte(`[]`), &v))
		require.Equal(t, text(""), v)
	})

	t.Run("NullIsBlank", func(t *testing.T) {
		v := text("stale")
		require.NoError(t, json.Unmarshal([]byte(`null`), &v))
		require.Equal(t, text(""), v)
	})

	t.Run("UnexpectedShapesAreBlankNotErrors", func(t *testing.T) {
		for _, in := range []string{`42`, `{"a":1}`, `true`, `[1,2]`} {
			v := text("stale")
			require.NoError(t, json.Unmarshal([]byte(in), &v), in)
			require.Equal(t, text(""), v, in)
		}
	})
}
