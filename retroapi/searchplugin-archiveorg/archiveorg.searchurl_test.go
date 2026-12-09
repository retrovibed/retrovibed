package main

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSearchURL(t *testing.T) {
	t.Run("TargetsAdvancedSearchJSON", func(t *testing.T) {
		u, err := url.Parse(searchURL("ubuntu", nil, "", 50))
		require.NoError(t, err)
		require.Equal(t, "https", u.Scheme)
		require.Equal(t, "archive.org", u.Host)
		require.Equal(t, "/advancedsearch.php", u.Path)
		require.Equal(t, "json", u.Query().Get("output"))
	})

	t.Run("RequestsTheFieldsToImport", func(t *testing.T) {
		u, err := url.Parse(searchURL("ubuntu", nil, "", 50))
		require.NoError(t, err)
		require.Equal(t, []string{"identifier", "title", "description", "item_size", "downloads", "mediatype", "licenseurl"}, u.Query()["fl[]"])
	})

	t.Run("KeepsRelevanceOrdering", func(t *testing.T) {
		u, err := url.Parse(searchURL("ubuntu", nil, "", 50))
		require.NoError(t, err)
		require.NotContains(t, u.Query(), "sort[]")
	})

	t.Run("RowsIsPassedThrough", func(t *testing.T) {
		u, err := url.Parse(searchURL("ubuntu", nil, "", 7))
		require.NoError(t, err)
		require.Equal(t, "7", u.Query().Get("rows"))
	})

	t.Run("BareQueryIsGrouped", func(t *testing.T) {
		u, err := url.Parse(searchURL("night of the living dead", nil, "", 50))
		require.NoError(t, err)
		require.Equal(t, "(night of the living dead)", u.Query().Get("q"))
	})

	t.Run("QueryIsEscaped", func(t *testing.T) {
		u, err := url.Parse(searchURL("spider-man && x", nil, "", 50))
		require.NoError(t, err)
		require.Equal(t, `(spider\-man \&\& x)`, u.Query().Get("q"))
	})

	t.Run("RestrictsByMediatype", func(t *testing.T) {
		u, err := url.Parse(searchURL("ubuntu", []string{"movies", "audio"}, "", 50))
		require.NoError(t, err)
		require.Equal(t, "(ubuntu) AND mediatype:(movies OR audio)", u.Query().Get("q"))
	})

	t.Run("RestrictsByCollection", func(t *testing.T) {
		u, err := url.Parse(searchURL("ubuntu", nil, "moviesandfilms", 50))
		require.NoError(t, err)
		require.Equal(t, "(ubuntu) AND collection:moviesandfilms", u.Query().Get("q"))
	})

	t.Run("CollectionIsEscaped", func(t *testing.T) {
		u, err := url.Parse(searchURL("ubuntu", nil, "opensource-audio", 50))
		require.NoError(t, err)
		require.Equal(t, `(ubuntu) AND collection:opensource\-audio`, u.Query().Get("q"))
	})

	t.Run("CombinesMediatypeAndCollection", func(t *testing.T) {
		u, err := url.Parse(searchURL("ubuntu", []string{"etree"}, "GratefulDead", 50))
		require.NoError(t, err)
		require.Equal(t, "(ubuntu) AND mediatype:(etree) AND collection:GratefulDead", u.Query().Get("q"))
	})
}
