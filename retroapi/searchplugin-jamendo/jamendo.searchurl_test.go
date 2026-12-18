package main

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSearchURL(t *testing.T) {
	t.Run("TargetsTheTracksEndpointWithTheClientID", func(t *testing.T) {
		u, err := url.Parse(searchURL("abc123", "jazz", "", 10))
		require.NoError(t, err)
		require.Equal(t, "api.jamendo.com", u.Host)
		require.Equal(t, "/v3.0/tracks/", u.Path)
		require.Equal(t, "abc123", u.Query().Get("client_id"))
		require.Equal(t, "json", u.Query().Get("format"))
		require.Equal(t, "musicinfo", u.Query().Get("include"))
		require.Equal(t, "single albumtrack", u.Query().Get("type"))
	})

	t.Run("EscapesTheQuery", func(t *testing.T) {
		u, err := url.Parse(searchURL("id", "a&b=c d", "", 10))
		require.NoError(t, err)
		require.Equal(t, "a&b=c d", u.Query().Get("search"))
	})

	t.Run("BlankQueryOmitsSearch", func(t *testing.T) {
		u, err := url.Parse(searchURL("id", "", "popularity_week", 10))
		require.NoError(t, err)
		require.False(t, u.Query().Has("search"))
		require.Equal(t, "popularity_week", u.Query().Get("order"))
	})

	t.Run("BlankOrderOmitsOrder", func(t *testing.T) {
		u, err := url.Parse(searchURL("id", "jazz", "", 10))
		require.NoError(t, err)
		require.False(t, u.Query().Has("order"))
	})

	t.Run("CapsRowsAtTheApiMaximum", func(t *testing.T) {
		u, err := url.Parse(searchURL("id", "jazz", "", 5000))
		require.NoError(t, err)
		require.Equal(t, "200", u.Query().Get("limit"))

		u, err = url.Parse(searchURL("id", "jazz", "", 25))
		require.NoError(t, err)
		require.Equal(t, "25", u.Query().Get("limit"))
	})
}
