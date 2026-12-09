package main

import (
	"slices"

	"github.com/retrovibed/retrovibed/retroapi/mimex"
)

// mediatypes resolves retrovibed discovery mimetypes onto archive.org's
// "mediatype" field values, de-duplicated and in first-seen order. Mimetypes
// with no archive.org equivalent are dropped; an empty result means the
// search should not be restricted by mediatype.
func mediatypes(mimetypes []string) []string {
	var result []string

	for _, m := range mimetypes {
		var mts []string
		switch m {
		case mimex.RetrovibedDiscoveryMovies, mimex.RetrovibedDiscoveryTV, mimex.RetrovibedDiscoveryVideo:
			mts = []string{"movies"}
		case mimex.RetrovibedDiscoveryMusic, mimex.RetrovibedDiscoveryAudio:
			// etree is the Live Music Archive, a separate mediatype from audio.
			mts = []string{"audio", "etree"}
		default:
			switch mimex.Category(m) {
			case mimex.Video:
				mts = []string{"movies"}
			case mimex.Audio:
				mts = []string{"audio", "etree"}
			case mimex.Text:
				mts = []string{"texts"}
			case mimex.Image:
				mts = []string{"image"}
			default:
				continue
			}
		}

		for _, mt := range mts {
			if !slices.Contains(result, mt) {
				result = append(result, mt)
			}
		}
	}

	return result
}
