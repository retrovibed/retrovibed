package cmdmedia

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alecthomas/kong"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	cmdtestx "github.com/retrovibed/retrovibed/shallows/cmd/cmdtestx/v2"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
	"github.com/retrovibed/retrovibed/shallows/internal/slicesx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/stretchr/testify/require"
)

func TestKnownImportRun(t *testing.T) {
	t.Run("inserts records from JSONL", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		var a, b library.Known
		require.NoError(t, testx.Fake(&a, library.KnownOptionTestDefaults))
		require.NoError(t, testx.Fake(&b, library.KnownOptionTestDefaults))

		var input bytes.Buffer
		require.NoError(t, jsonl.NewEncoder(&input).Encode(a, b))
		require.NoError(t, knownimport{Workers: 1}.run(ctx, db, &input))
		require.Equal(t, 2, sqltestx.Count(t, db, `SELECT COUNT(*) FROM cache.library_known_media`))
	})

	t.Run("sets AutoDescription from title, original title, and overview", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		var known library.Known
		require.NoError(t, testx.Fake(&known, library.KnownOptionTestDefaults))
		known.Title = "My Title"
		known.OriginalTitle = "Original Title"
		known.Overview = "A brief overview"

		var input bytes.Buffer
		require.NoError(t, jsonl.NewEncoder(&input).Encode(known))
		require.NoError(t, knownimport{Workers: 1}.run(ctx, db, &input))
		expected := strings.Join([]string{"My Title", "Original Title", "A brief overview"}, "\n")
		require.Equal(t, expected, sqltestx.String(t, db, `SELECT auto_description FROM cache.library_known_media LIMIT 1`))
	})

	t.Run("inserts records from producers that leave every optional uuid column blank", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		// tmdb/tvdb/musicbrainz records only set UID, Md5 and ParentUID - the
		// NOT NULL UUID columns sync_id and partition arrive as Go's zero-value
		// "", which previously failed the insert with DuckDB's
		// "Could not convert string '' to INT128".
		var known library.Known
		require.NoError(t, testx.Fake(&known, library.KnownOptionTestDefaults))
		known.ParentUID = ""
		known.SyncID = ""
		known.Partition = ""

		var input bytes.Buffer
		require.NoError(t, jsonl.NewEncoder(&input).Encode(known))
		require.NoError(t, knownimport{Workers: 1, Attempts: 1}.run(ctx, db, &input))
		require.Equal(t, 1, sqltestx.Count(t, db, `SELECT COUNT(*) FROM cache.library_known_media`))
	})

	t.Run("handles empty input", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		require.NoError(t, knownimport{Workers: 1}.run(ctx, db, &bytes.Buffer{}))
		require.Equal(t, 0, sqltestx.Count(t, db, `SELECT COUNT(*) FROM cache.library_known_media`))
	})

	t.Run("inserts more than one batch", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		records := make([]library.Known, 150)
		for i := range records {
			require.NoError(t, testx.Fake(&records[i], library.KnownOptionTestDefaults, library.KnownOptionRandomID))
		}

		var input bytes.Buffer
		items := slicesx.MapTransform(func(v library.Known) any { return v }, records...)
		require.NoError(t, jsonl.NewEncoder(&input).Encode(items...))
		require.NoError(t, knownimport{Workers: 1, Batch: 1, Backlog: 150}.run(ctx, db, &input))
		require.Equal(t, 150, sqltestx.Count(t, db, `SELECT COUNT(*) FROM cache.library_known_media`))
	})

	t.Run("inserts more than one batch with multiple workers", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		records := make([]library.Known, 150)
		for i := range records {
			require.NoError(t, testx.Fake(&records[i], library.KnownOptionTestDefaults, library.KnownOptionRandomID))
		}

		var input bytes.Buffer
		items := slicesx.MapTransform(func(v library.Known) any { return v }, records...)
		require.NoError(t, jsonl.NewEncoder(&input).Encode(items...))
		require.NoError(t, knownimport{Workers: 8, Batch: 1, Backlog: 150}.run(ctx, db, &input))
		require.Equal(t, 150, sqltestx.Count(t, db, `SELECT COUNT(*) FROM cache.library_known_media`))
	})

	t.Run("bounds retries and returns an error instead of hanging forever when every insert fails", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)
		require.NoError(t, db.Close())

		var known library.Known
		require.NoError(t, testx.Fake(&known, library.KnownOptionTestDefaults))

		var input bytes.Buffer
		require.NoError(t, jsonl.NewEncoder(&input).Encode(known))

		// Attempts:0 still allows one retry after the initial failure - see
		// the equivalent note in cmd.known.media.import.tmdb_test.go.
		require.Error(t, knownimport{Workers: 1, Attempts: 0}.run(ctx, db, &input))
	})

	t.Run("upserts on conflict", func(t *testing.T) {
		cmd := knownimport{Workers: 1}
		ctx, done := testx.Context(t)
		defer done()
		db := sqltestx.Metadatabase(t)

		var known library.Known
		require.NoError(t, testx.Fake(&known, library.KnownOptionTestDefaults))

		var first, second bytes.Buffer
		require.NoError(t, jsonl.NewEncoder(&first).Encode(known))
		require.NoError(t, jsonl.NewEncoder(&second).Encode(known))
		require.NoError(t, cmd.run(ctx, db, &first))
		require.NoError(t, cmd.run(ctx, db, &second))
		require.Equal(t, 1, sqltestx.Count(t, db, `SELECT COUNT(*) FROM cache.library_known_media`))
		require.Equal(t, 1, sqltestx.Count(t, db, `SELECT duplicates FROM cache.library_known_media WHERE uid = ?`, known.UID))
	})
}

func TestKnownImportRunWithGlobal(t *testing.T) {
	t.Run("imports records from stdin into the database at the given path", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		// --database can be any path, the generated cache.library_known_media
		// queries must resolve regardless of the file name.
		path := filepath.Join(t.TempDir(), "derp.db")

		var a, b library.Known
		require.NoError(t, testx.Fake(&a, library.KnownOptionTestDefaults, library.KnownOptionRandomID))
		require.NoError(t, testx.Fake(&b, library.KnownOptionTestDefaults, library.KnownOptionRandomID))

		var input bytes.Buffer
		require.NoError(t, jsonl.NewEncoder(&input).Encode(a, b))

		harness := cmdtestx.New(t, &knownimport{}).Options(cmdtestx.Standard(t), kong.BindTo(&input, (*cmdopts.Stdin)(nil)))
		require.NoError(t, harness.Run("--database", path))

		db, err := cmdopts.DatabaseCache(ctx, path)
		require.NoError(t, err)
		defer db.Close()

		require.Equal(t, 2, sqltestx.Count(t, db, `SELECT COUNT(*) FROM cache.library_known_media`))
	})
}
