package community

import "github.com/retrovibed/retrovibed/shallows/internal/md5x"

// PublishedContentLineageID identifies every version of one logical item
// within a community, derived from the community and the item's name (for
// uploaded files, the filename). a rebuilt plugin has a new library id, but
// keeps its filename and so its lineage. community ids are fixed length
// uuids, so concatenating them with the name cannot collide.
func PublishedContentLineageID(communityID string, name string) string {
	return md5x.FormatUUID(md5x.Digest(communityID, name))
}
