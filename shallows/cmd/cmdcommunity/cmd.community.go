package cmdcommunity

// Deeppool community commands
type Commands struct {
	Create    cmdCommunityCreate    `cmd:"" help:"create a new community"`
	Delete    cmdCommunityDelete    `cmd:"" help:"delete a community"`
	Update    cmdCommunityUpdate    `cmd:"" help:"update a community"`
	Info      cmdCommunityInfo      `cmd:"" help:"display the community details"`
	Publish   cmdCommunityPublish   `cmd:"" help:"create and publish a rss feed from a list of torrents"`
	Unpublish cmdCommunityUnpublish `cmd:"" help:"remove every version of an item published to a community in deeppool"`
	Add       cmdCommunityAdd       `cmd:"" help:"add content to a community in deeppool"`
	List      cmdCommunityList      `cmd:"" help:"list published content for a community"`
	Import    cmdCommunityImport    `cmd:"" help:"import published content to local database from stdin"`
	Sync      cmdCommunitySync      `cmd:"" help:"sync published content from deeppool to local database"`

	Publisher publisher `cmd:"" help:"manage the publish plugins content is cross-posted through"`
}
