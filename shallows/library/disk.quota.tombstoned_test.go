package library_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/stretchr/testify/require"
)

func TestNewTombstonedCleanup(t *testing.T) {
	// media stored the way downloads are: a directory of blocks.
	insert := func(t *testing.T, q sqlx.Queryer, dir fsx.Virtual, options ...func(*library.Metadata)) library.Metadata {
		t.Helper()
		md := library.NewMetadata(uuidx.NewV4().String(), options...)
		require.NoError(t, library.MetadataInsertWithDefaults(t.Context(), q, md).Scan(&md))
		require.NoError(t, os.MkdirAll(dir.Path(md.ID), 0700))
		require.NoError(t, os.WriteFile(filepath.Join(dir.Path(md.ID), "0"), []byte("block"), 0600))
		return md
	}

	listed := func(t *testing.T, q sqlx.Queryer) []string {
		t.Helper()
		return testids(t, library.MetadataSearch(t.Context(), q, library.MetadataSearchBuilder().Where(library.MetadataQueryNotTombstoned())))
	}

	t.Run("removes only the media which expired", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)
		dir := fsx.DirVirtual(t.TempDir())
		permanent := insert(t, q, dir)
		cached := insert(t, q, dir, library.MetadataOptionCacheTTL(time.Hour))
		expired := insert(t, q, dir, func(m *library.Metadata) { m.TombstonedAt = time.Now().Add(-time.Hour) })

		require.ElementsMatch(t, []string{permanent.ID, cached.ID}, listed(t, q))
		require.NoError(t, library.NewTombstonedCleanup(t.Context(), dir, q))

		require.ElementsMatch(t, []string{permanent.ID, cached.ID}, listed(t, q))
		require.DirExists(t, dir.Path(permanent.ID))
		require.DirExists(t, dir.Path(cached.ID))
		require.NoDirExists(t, dir.Path(expired.ID))
		require.Error(t, library.MetadataFindByID(t.Context(), q, expired.ID).Scan(&expired))
	})

	t.Run("removes the record when the media is already gone", func(t *testing.T) {
		q := sqltestx.Metadatabase(t)
		dir := fsx.DirVirtual(t.TempDir())
		md := insert(t, q, dir)
		require.NoError(t, os.RemoveAll(dir.Path(md.ID)))
		require.NoError(t, library.MetadataTombstoneByID(t.Context(), q, md.ID).Scan(&md))

		require.NoError(t, library.NewTombstonedCleanup(t.Context(), dir, q))
		require.Error(t, library.MetadataFindByID(t.Context(), q, md.ID).Scan(&md))
	})
}
