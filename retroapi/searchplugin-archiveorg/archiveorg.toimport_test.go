package main

import (
	"math"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/stretchr/testify/require"
)

func TestToImport(t *testing.T) {
	t.Run("PointsAtTheItemTorrent", func(t *testing.T) {
		var d doc
		require.NoError(t, testx.Fake(&d, func(d *doc) { d.Identifier = "NightOfTheLivingDead720p1968" }))

		imp := toImport(d, "archive.org")
		require.Equal(t, "https://archive.org/download/NightOfTheLivingDead720p1968/NightOfTheLivingDead720p1968_archive.torrent", imp.Uri)
		require.Equal(t, mimex.Bittorrent, imp.Uritype)
	})

	t.Run("CopiesItemMetadata", func(t *testing.T) {
		var d doc
		require.NoError(t, testx.Fake(&d, func(d *doc) {
			d.Identifier = "item"
			d.Title = "A Title"
			d.Description = "A description"
			d.ItemSize = 3 * bytesx.GiB
			d.Downloads = 42
			d.Mediatype = "movies"
		}))

		imp := toImport(d, "archive.org")
		require.Equal(t, "A Title", imp.Title)
		require.Equal(t, "A description", imp.Overview)
		require.Equal(t, uint64(3*bytesx.GiB), imp.Bytes)
		require.Equal(t, uint32(42), imp.Health)
		require.Equal(t, mimex.Video, imp.Mimetype)
	})

	t.Run("UsesTheGivenSource", func(t *testing.T) {
		var d doc
		require.NoError(t, testx.Fake(&d, func(d *doc) { d.Identifier = "item" }))

		require.Equal(t, "my-mirror", toImport(d, "my-mirror").Source)
	})

	t.Run("ClampsHealthToUint32", func(t *testing.T) {
		var d doc
		require.NoError(t, testx.Fake(&d, func(d *doc) {
			d.Identifier = "item"
			d.Downloads = math.MaxUint32 + 1
		}))

		require.Equal(t, uint32(math.MaxUint32), toImport(d, "archive.org").Health)
	})

	t.Run("FallsBackToIdentifierWhenTitleIsBlank", func(t *testing.T) {
		var d doc
		require.NoError(t, testx.Fake(&d, func(d *doc) {
			d.Identifier = "gd1992-03-08.sbd.flac2496"
			d.Title = ""
		}))

		require.Equal(t, "gd1992-03-08.sbd.flac2496", toImport(d, "archive.org").Title)
	})

	t.Run("CreativeCommonsItemIsLicensed", func(t *testing.T) {
		var d doc
		require.NoError(t, testx.Fake(&d, func(d *doc) {
			d.Identifier = "item"
			d.LicenseURL = "https://creativecommons.org/licenses/by/4.0/"
		}))

		require.Equal(t, ddiscapi.Import_Licensed, toImport(d, "archive.org").Licensed)
	})

	t.Run("ItemWithoutLicenseIsUnknown", func(t *testing.T) {
		var d doc
		require.NoError(t, testx.Fake(&d, func(d *doc) {
			d.Identifier = "item"
			d.LicenseURL = ""
		}))

		require.Equal(t, ddiscapi.Import_Unknown, toImport(d, "archive.org").Licensed)
	})
}
