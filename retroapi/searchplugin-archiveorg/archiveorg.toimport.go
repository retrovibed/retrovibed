package main

import (
	"math"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/internal/langx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
)

// toImport converts a search hit into an Import pointing at the item's
// auto-generated torrent. The torrent embeds archive.org's web seeds, so the
// client can download from archive.org directly even with no peers.
func toImport(d doc, source string) *ddiscapi.Import {
	health := d.Downloads
	if health > math.MaxUint32 {
		health = math.MaxUint32
	}

	return &ddiscapi.Import{
		Uri:      "https://archive.org/download/" + d.Identifier + "/" + d.Identifier + "_archive.torrent",
		Uritype:  mimex.Bittorrent,
		Health:   uint32(health),
		Mimetype: mimetypeOf(d.Mediatype),
		// some items, observed on etree (Live Music Archive) uploads, have no
		// title field at all.
		Title:      langx.FirstNonZero(string(d.Title), d.Identifier),
		Overview:   string(d.Description),
		Source:     source,
		Bytes:      d.ItemSize,
		Licensed:   licenseStatus(string(d.LicenseURL)),
		LicenseUrl: string(d.LicenseURL),
		SourceUrl:  "https://archive.org/details/" + d.Identifier,
	}
}
