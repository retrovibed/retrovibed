package community_test

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/stretchr/testify/require"
)

func TestPublishedContentLineageID(t *testing.T) {
	t.Run("the same community and name share a lineage", func(t *testing.T) {
		cid := uuidx.NewV7().String()
		require.Equal(t, community.PublishedContentLineageID(cid, "archiveorg.wasm"), community.PublishedContentLineageID(cid, "archiveorg.wasm"))
		require.NotEqual(t, uuidx.Nil().String(), community.PublishedContentLineageID(cid, "archiveorg.wasm"))
	})

	t.Run("different names get different lineages", func(t *testing.T) {
		cid := uuidx.NewV7().String()
		require.NotEqual(t, community.PublishedContentLineageID(cid, "archiveorg.wasm"), community.PublishedContentLineageID(cid, "other.wasm"))
	})

	t.Run("different communities get different lineages", func(t *testing.T) {
		require.NotEqual(t, community.PublishedContentLineageID(uuidx.NewV7().String(), "archiveorg.wasm"), community.PublishedContentLineageID(uuidx.NewV7().String(), "archiveorg.wasm"))
	})

	t.Run("a blank name is the nil lineage", func(t *testing.T) {
		cid := uuidx.NewV7().String()
		require.Equal(t, uuidx.Nil().String(), community.PublishedContentLineageID(cid, ""))
		require.Equal(t, uuidx.Nil().String(), community.PublishedContentLineageID(cid, "  "))
	})
}
