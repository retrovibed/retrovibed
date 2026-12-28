package daemons_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/james-lawrence/torrent/storage"
	"github.com/retrovibed/retrovibed/retroapi/blockcache"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/shallows/cmd/retrovibe/daemons"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestCommunityPluginTorrentImport(t *testing.T) {
	wasmModule := func(t *testing.T, n int) []byte {
		t.Helper()
		return append([]byte{0x00, 0x61, 0x73, 0x6D}, bytes.Repeat([]byte{0x42}, n)...)
	}

	notWasm := func(t *testing.T, n int) []byte {
		t.Helper()
		return bytes.Repeat([]byte{0x24}, n)
	}

	setup := func(t *testing.T, description string, content []byte, options ...func(*tracking.Metadata)) (sqlx.Queryer, fsx.Virtual, storage.ClientImpl, string, tracking.Metadata) {
		t.Helper()

		q := sqltestx.Metadatabase(t)

		seedir := t.TempDir()
		tvfs := fsx.DirVirtual(seedir)
		tstore := blockcache.NewTorrentFromVirtualFS(tvfs)
		mdcache := torrent.NewMetadataCache(seedir)
		plugindir := t.TempDir()

		contentdir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(contentdir, "plugin.wasm"), content, 0600))

		info, err := metainfo.NewFromPath(contentdir)
		require.NoError(t, err)

		md, err := torrent.NewFromInfo(info, torrent.OptionStorage(storage.NewFile(contentdir)))
		require.NoError(t, err)
		require.NoError(t, mdcache.Write(md))

		storedir := storage.InfoHashPathMaker(seedir, md.ID, info, nil)
		cache, err := blockcache.NewDirectoryCache(storedir)
		require.NoError(t, err)
		_, err = cache.WriteAt(content, 0)
		require.NoError(t, err)

		lmd := tracking.NewMetadata(
			new(md.ID),
			append([]func(*tracking.Metadata){
				tracking.MetadataOptionFromInfo(info),
				tracking.MetadataOptionMimetype(mimex.RetrovibedModuleCommunity),
				tracking.MetadataOptionDescription(description),
			}, options...)...,
		)
		require.NoError(t, tracking.MetadataInsertWithDefaults(t.Context(), q, lmd).Scan(&lmd))

		return q, tvfs, tstore, plugindir, lmd
	}

	t.Run("installs under its digest and marks it imported", func(t *testing.T) {
		content := wasmModule(t, 4096)
		q, tvfs, tstore, plugindir, lmd := setup(t, "podcast", content, tracking.MetadataOptionCompleted)
		require.NoError(t, daemons.CommunityPluginTorrentImport(t.Context(), q, plugindir, tvfs, tstore))

		written, err := os.ReadFile(filepath.Join(plugindir, md5x.FormatUUID(md5x.Digest(string(content)))+".wasm"))
		require.NoError(t, err)
		require.Equal(t, content, written)

		var updated tracking.Metadata
		require.NoError(t, tracking.MetadataFindByID(t.Context(), q, lmd.ID).Scan(&updated))
		require.NotEqual(t, timex.Inf(), updated.ImportedAt)
	})

	t.Run("tombstones payloads that aren't wasm", func(t *testing.T) {
		q, tvfs, tstore, plugindir, lmd := setup(t, "podcast", notWasm(t, 4096), tracking.MetadataOptionCompleted)
		require.NoError(t, daemons.CommunityPluginTorrentImport(t.Context(), q, plugindir, tvfs, tstore))

		entries, err := os.ReadDir(plugindir)
		require.NoError(t, err)
		require.Empty(t, entries)

		var updated tracking.Metadata
		require.NoError(t, tracking.MetadataFindByID(t.Context(), q, lmd.ID).Scan(&updated))
		require.NotEqual(t, timex.Inf(), updated.TombstonedAt)
	})

	t.Run("ignores other modules", func(t *testing.T) {
		q, tvfs, tstore, plugindir, _ := setup(
			t, "lemmy", wasmModule(t, 4096),
			tracking.MetadataOptionCompleted,
			tracking.MetadataOptionMimetype(mimex.RetrovibedPublishModule),
		)
		require.NoError(t, daemons.CommunityPluginTorrentImport(t.Context(), q, plugindir, tvfs, tstore))

		entries, err := os.ReadDir(plugindir)
		require.NoError(t, err)
		require.Empty(t, entries)
	})
}
