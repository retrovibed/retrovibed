package communityapi

import (
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/library"
)

// PublishedContentOptionFromLibraryMetadata applies fields the library record is
// authoritative for — the actual byte size and detected mimetype — since these
// describe the file on disk rather than user-supplied input.
func PublishedContentOptionFromLibraryMetadata(lmd library.Metadata) func(*community.PublishedContent) {
	return func(p *community.PublishedContent) {
		p.LibraryID = lmd.ID
		p.Bytes = lmd.Bytes
		p.Mimetype = lmd.Mimetype
	}
}
