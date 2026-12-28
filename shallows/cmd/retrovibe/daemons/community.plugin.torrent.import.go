package daemons

import (
	"context"
	"crypto/md5"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/Masterminds/squirrel"
	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/storage"
	"github.com/retrovibed/retrovibed/retroapi/asynccompute"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/publishplugin"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/tracking"
)

// CommunityPluginTorrentImport finds completed, unimported RetrovibedModuleCommunity torrents, verifies their
// payload is a real wasm module and installs valid ones into plugindir (communityplugin's watched community.d
// directory). It is the counterpart of PublishPluginTorrentImport: modules are installed under the digest of
// their content and payloads that aren't valid wasm are tombstoned.
//
// A different build is a different plugin, it never replaces an installed one nor inherits its configuration.
func CommunityPluginTorrentImport(ctx context.Context, db sqlx.Queryer, plugindir string, tvfs fsx.Virtual, tstore storage.ClientImpl) error {
	log.Println("import latest community plugins initiated")
	defer log.Println("import latest community plugins completed")

	if err := os.MkdirAll(plugindir, 0o700); err != nil {
		return errorsx.Wrapf(err, "unable to create community plugin directory: %s", plugindir)
	}

	q := tracking.MetadataSearchBuilder().Where(
		squirrel.And{
			tracking.MetadataQueryCommunityModule(),
			tracking.MetadataQueryCompleted(true),
			tracking.MetadataQueryNotImported(),
			tracking.MetadataQueryNotTombstoned(),
		},
	).OrderBy("created_at ASC")

	mdcache := torrent.NewMetadataCache(tvfs.Path())
	iter := sqlx.Scan(tracking.MetadataSearch(ctx, db, q))

	pool := asynccompute.New(func(ctx context.Context, _md tracking.Metadata) error {
		id := int160.FromBytes(_md.Infohash)

		md, err := mdcache.Read(id)
		if err != nil {
			return errorsx.Wrap(err, "unable to read torrent metadata")
		}
		info, err := md.Metainfo().UnmarshalInfo()
		if err != nil {
			return errorsx.Wrap(err, "unable to decode torrent info")
		}

		disk, err := tstore.OpenTorrent(&info, md.ID)
		if err != nil {
			return errorsx.Wrap(err, "unable to open torrent reader")
		}

		if err := publishplugin.VerifyWasmMagic(io.NewSectionReader(disk, 0, int64(_md.Bytes))); errors.Is(err, publishplugin.ErrNotWasi) {
			log.Println("rejecting community plugin, not a valid wasm module", _md.ID, _md.Description)
			return errorsx.Wrap(tracking.MetadataTombstoneByID(ctx, db, _md.ID).Scan(&_md), "unable to tombstone invalid community plugin")
		} else if err != nil {
			return errorsx.Wrap(err, "unable to sniff wasm magic bytes")
		}

		tmp, err := os.CreateTemp(plugindir, "retrovibed.import.*")
		if err != nil {
			return errorsx.Wrapf(err, "unable to create temporary file: %s", plugindir)
		}
		// a successful rename leaves nothing behind to remove; anything else
		// did, and the watcher must never see a partial module.
		defer func() {
			errorsx.Log(errorsx.Wrap(fsx.IgnoreIsNotExist(os.Remove(tmp.Name())), "unable to remove tmp"))
		}()
		defer tmp.Close()

		digest := md5.New()
		if _, err := io.Copy(io.MultiWriter(tmp, digest), io.NewSectionReader(disk, 0, int64(_md.Bytes))); err != nil {
			return errorsx.Wrapf(err, "unable to copy community plugin: %s - %s", _md.ID, _md.Description)
		}

		dstpath := filepath.Join(plugindir, md5x.FormatUUID(digest)+".wasm")
		if err := os.Rename(tmp.Name(), dstpath); err != nil {
			return errorsx.Wrapf(err, "unable to install community plugin: %s", dstpath)
		}

		log.Println("imported community plugin", _md.Description, dstpath)

		if err = tracking.MetadataImportedByID(ctx, db, _md.ID).Scan(&_md); err != nil {
			return errorsx.Wrap(err, "unable to mark community plugin as imported")
		}

		return nil
	})

	for _md := range iter.Iter() {
		if err := pool.Run(ctx, _md); err != nil {
			return errorsx.Wrap(err, "unable to enqueue for import")
		}
	}

	if err := iter.Err(); err != nil {
		return errorsx.Wrap(iter.Err(), "failed to ingest latest community plugins")
	}

	if err := asynccompute.Shutdown(ctx, pool); err != nil {
		return err
	}

	return nil
}
