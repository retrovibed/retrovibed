package media

import (
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
)

// FromInfoHash builds a Media whose uri is the given magnet.
func FromInfoHash(mg metainfo.Magnet, options ...MediaOption) *Media {
	return new(langx.Clone(Media{Uri: mg.String()}, options...))
}
