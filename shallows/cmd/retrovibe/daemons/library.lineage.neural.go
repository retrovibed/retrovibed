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

// LineageNeural installs neural weights once they are downloaded. it consumes its own channel of the library
// lineage topic, ignores the events of the other mimetypes and skips the older versions of the lineage.
type LineageNeural struct {
	db        sqlx.Queryer
	neuraldir string
	tvfs      fsx.Virtual
	tstore    storage.ClientImpl
}

func (t LineageNeural) Message(ctx context.Context, m []byte) error {
	var e library.LineageEvent
	if err := jsonx.Unmarshal(m, &e); err != nil {
		return errorsx.Wrap(err, "unable to decode lineage event")
	}

	if e.Mimetype != mimex.RetrovibedNeural {
		return nil
	}

	if err := LineageSkipOlder(ctx, t.db, e); err != nil {
		return err
	}

	return NeuralImport(ctx, t.db, t.neuraldir, t.tvfs, t.tstore)
}
