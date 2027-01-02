package daemons

import (
	"context"

	"github.com/james-lawrence/torrent/storage"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/library"
)

// LineageCommunityPlugin installs community generating plugins once they are downloaded. it consumes its own
// channel of the library lineage topic, ignores the events of the other mimetypes and skips the older versions of
// the lineage.
type LineageCommunityPlugin struct {
	db        sqlx.Queryer
	plugindir string
	tvfs      fsx.Virtual
	tstore    storage.ClientImpl
}

func (t LineageCommunityPlugin) Message(ctx context.Context, m []byte) error {
	var e library.LineageEvent
	if err := jsonx.Unmarshal(m, &e); err != nil {
		return errorsx.Wrap(err, "unable to decode lineage event")
	}

	if e.Mimetype != mimex.RetrovibedModuleCommunity {
		return nil
	}

	if err := LineageSkipOlder(ctx, t.db, e); err != nil {
		return err
	}

	return CommunityPluginTorrentImport(ctx, t.db, t.plugindir, t.tvfs, t.tstore)
}
