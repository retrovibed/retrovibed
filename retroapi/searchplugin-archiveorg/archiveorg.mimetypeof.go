package main

import "github.com/retrovibed/retrovibed/retroapi/mimex"

// mimetypeOf maps an archive.org mediatype back onto a discovery mimetype
// category. Unmapped mediatypes (software, data, web, ...) fall back to the
// generic binary type.
func mimetypeOf(mediatype string) string {
	switch mediatype {
	case "movies":
		return mimex.Video
	case "audio", "etree":
		return mimex.Audio
	case "texts":
		return mimex.Text
	case "image":
		return mimex.Image
	default:
		return mimex.Binary
	}
}
