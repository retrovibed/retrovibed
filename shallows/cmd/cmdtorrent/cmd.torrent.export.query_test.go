package cmdtorrent

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/alecthomas/kong"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	cmdtestx "github.com/retrovibed/retrovibed/shallows/cmd/cmdtestx/v2"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
	"github.com/retrovibed/retrovibed/shallows/media"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestExportQuery(t *testing.T) {
	t.Run("media format emits known match requests for unidentified torrents", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		metapath := filepath.Join(t.TempDir(), "meta.db")
		db, err := cmdopts.DatabaseMetaCustom(ctx, metapath)
		require.NoError(t, err)

		var unidentified, identified tracking.Metadata
		require.NoError(t, testx.Fake(&unidentified, tracking.MetadataOptionTestDefaults))
		unidentified.Description = "Some Show S01E02"
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, db, unidentified).Scan(&unidentified))
		require.NoError(t, testx.Fake(&identified, tracking.MetadataOptionTestDefaults))
		identified.Description = "Already Identified"
		identified.KnownMediaID = uuidx.NewV4().String()
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, db, identified).Scan(&identified))
		require.NoError(t, db.Close())

		var out bytes.Buffer
		require.NoError(t, cmdtestx.New(t, &struct {
			Query exportQuery `cmd:""`
		}{}).Options(
			cmdtestx.Standard(t),
			kong.BindTo(&out, (*cmdopts.Stdout)(nil)),
		).Run("query", "--database", metapath, "--format", "media"))

		var queries []string
		seq := jsonl.Iter[*media.KnownMatchRequest](jsonl.NewDecoder(&out))
		for rec := range seq.Each(context.Background()) {
			queries = append(queries, rec.Query)
		}
		require.NoError(t, seq.Err())
		require.Equal(t, []string{"Some Show S01E02"}, queries)
	})

	t.Run("no-unidentified includes identified torrents", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		metapath := filepath.Join(t.TempDir(), "meta.db")
		db, err := cmdopts.DatabaseMetaCustom(ctx, metapath)
		require.NoError(t, err)

		var unidentified, identified tracking.Metadata
		require.NoError(t, testx.Fake(&unidentified, tracking.MetadataOptionTestDefaults))
		unidentified.Description = "Some Show S01E02"
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, db, unidentified).Scan(&unidentified))
		require.NoError(t, testx.Fake(&identified, tracking.MetadataOptionTestDefaults))
		identified.Description = "Already Identified"
		identified.KnownMediaID = uuidx.NewV4().String()
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, db, identified).Scan(&identified))
		require.NoError(t, db.Close())

		var out bytes.Buffer
		require.NoError(t, cmdtestx.New(t, &struct {
			Query exportQuery `cmd:""`
		}{}).Options(
			cmdtestx.Standard(t),
			kong.BindTo(&out, (*cmdopts.Stdout)(nil)),
		).Run("query", "--database", metapath, "--no-unidentified"))

		var queries []string
		seq := jsonl.Iter[*media.KnownMatchRequest](jsonl.NewDecoder(&out))
		for rec := range seq.Each(context.Background()) {
			queries = append(queries, rec.Query)
		}
		require.NoError(t, seq.Err())
		require.ElementsMatch(t, []string{"Some Show S01E02", "Already Identified"}, queries)
	})

	t.Run("magnet format emits torrent records", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		metapath := filepath.Join(t.TempDir(), "meta.db")
		db, err := cmdopts.DatabaseMetaCustom(ctx, metapath)
		require.NoError(t, err)

		var md tracking.Metadata
		require.NoError(t, testx.Fake(&md, tracking.MetadataOptionTestDefaults))
		md.Description = "Some Show S01E02"
		md.EncryptionSeed = "550e8400-e29b-41d4-a716-446655440000"
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, db, md).Scan(&md))
		require.NoError(t, db.Close())

		var out bytes.Buffer
		require.NoError(t, cmdtestx.New(t, &struct {
			Query exportQuery `cmd:""`
		}{}).Options(
			cmdtestx.Standard(t),
			kong.BindTo(&out, (*cmdopts.Stdout)(nil)),
		).Run("query", "--database", metapath, "--format", "magnet"))

		var records []*media.Media
		seq := jsonl.Iter[*media.Media](jsonl.NewDecoder(&out))
		for rec := range seq.Each(context.Background()) {
			records = append(records, rec)
		}
		require.NoError(t, seq.Err())
		require.Len(t, records, 1)
		require.Contains(t, records[0].Uri, "xt=urn:btih:")
		require.Contains(t, records[0].Uri, "dn=Some+Show+S01E02")
		require.Equal(t, md.EncryptionSeed, records[0].EncryptionSeed)
		require.Equal(t, md.ID, records[0].Id)
	})

	t.Run("completed is tri-state", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		metapath := filepath.Join(t.TempDir(), "meta.db")
		db, err := cmdopts.DatabaseMetaCustom(ctx, metapath)
		require.NoError(t, err)

		var complete, incomplete tracking.Metadata
		require.NoError(t, testx.Fake(&complete, tracking.MetadataOptionTestDefaults))
		complete.Description = "complete"
		tracking.MetadataOptionCompleted(&complete)
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, db, complete).Scan(&complete))
		require.NoError(t, testx.Fake(&incomplete, tracking.MetadataOptionTestDefaults))
		incomplete.Description = "incomplete"
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, db, incomplete).Scan(&incomplete))
		require.NoError(t, db.Close())

		for args, expected := range map[string][]string{
			"":               {"complete", "incomplete"},
			"--completed":    {"complete"},
			"--no-completed": {"incomplete"},
		} {
			var out bytes.Buffer
			cmdargs := []string{"query", "--database", metapath}
			if args != "" {
				cmdargs = append(cmdargs, args)
			}

			require.NoError(t, cmdtestx.New(t, &struct {
				Query exportQuery `cmd:""`
			}{}).Options(
				cmdtestx.Standard(t),
				kong.BindTo(&out, (*cmdopts.Stdout)(nil)),
			).Run(cmdargs...), args)

			var queries []string
			seq := jsonl.Iter[*media.KnownMatchRequest](jsonl.NewDecoder(&out))
			for rec := range seq.Each(context.Background()) {
				queries = append(queries, rec.Query)
			}
			require.NoError(t, seq.Err())
			require.ElementsMatch(t, expected, queries, args)
		}
	})

	t.Run("hidden is tri-state", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		metapath := filepath.Join(t.TempDir(), "meta.db")
		db, err := cmdopts.DatabaseMetaCustom(ctx, metapath)
		require.NoError(t, err)

		var hidden, visible tracking.Metadata
		require.NoError(t, testx.Fake(&hidden, tracking.MetadataOptionTestDefaults))
		hidden.Description = "hidden"
		hidden.HiddenAt = time.Now()
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, db, hidden).Scan(&hidden))
		require.NoError(t, testx.Fake(&visible, tracking.MetadataOptionTestDefaults))
		visible.Description = "visible"
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, db, visible).Scan(&visible))
		require.NoError(t, db.Close())

		for args, expected := range map[string][]string{
			"":            {"hidden", "visible"},
			"--hidden":    {"hidden"},
			"--no-hidden": {"visible"},
		} {
			var out bytes.Buffer
			cmdargs := []string{"query", "--database", metapath}
			if args != "" {
				cmdargs = append(cmdargs, args)
			}

			require.NoError(t, cmdtestx.New(t, &struct {
				Query exportQuery `cmd:""`
			}{}).Options(
				cmdtestx.Standard(t),
				kong.BindTo(&out, (*cmdopts.Stdout)(nil)),
			).Run(cmdargs...), args)

			var queries []string
			seq := jsonl.Iter[*media.KnownMatchRequest](jsonl.NewDecoder(&out))
			for rec := range seq.Each(context.Background()) {
				queries = append(queries, rec.Query)
			}
			require.NoError(t, seq.Err())
			require.ElementsMatch(t, expected, queries, args)
		}
	})

	t.Run("limit caps the number of torrents", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		metapath := filepath.Join(t.TempDir(), "meta.db")
		db, err := cmdopts.DatabaseMetaCustom(ctx, metapath)
		require.NoError(t, err)

		for i := 0; i < 3; i++ {
			var md tracking.Metadata
			require.NoError(t, testx.Fake(&md, tracking.MetadataOptionTestDefaults))
			md.Description = "torrent"
			require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, db, md).Scan(&md))
		}
		require.NoError(t, db.Close())

		var out bytes.Buffer
		require.NoError(t, cmdtestx.New(t, &struct {
			Query exportQuery `cmd:""`
		}{}).Options(
			cmdtestx.Standard(t),
			kong.BindTo(&out, (*cmdopts.Stdout)(nil)),
		).Run("query", "--database", metapath, "--limit", "2"))

		var count int
		seq := jsonl.Iter[*media.KnownMatchRequest](jsonl.NewDecoder(&out))
		for range seq.Each(context.Background()) {
			count++
		}
		require.NoError(t, seq.Err())
		require.Equal(t, 2, count)
	})

	t.Run("created-after excludes older torrents", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		metapath := filepath.Join(t.TempDir(), "meta.db")
		db, err := cmdopts.DatabaseMetaCustom(ctx, metapath)
		require.NoError(t, err)

		var md tracking.Metadata
		require.NoError(t, testx.Fake(&md, tracking.MetadataOptionTestDefaults))
		md.Description = "torrent"
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, db, md).Scan(&md))
		require.NoError(t, db.Close())

		var out bytes.Buffer
		require.NoError(t, cmdtestx.New(t, &struct {
			Query exportQuery `cmd:""`
		}{}).Options(
			cmdtestx.Standard(t),
			kong.BindTo(&out, (*cmdopts.Stdout)(nil)),
		).Run("query", "--database", metapath, "--created-after", time.Now().Add(time.Hour).UTC().Format(time.RFC3339)))
		require.Empty(t, out.String())
	})

	t.Run("excludes media archives", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		metapath := filepath.Join(t.TempDir(), "meta.db")
		db, err := cmdopts.DatabaseMetaCustom(ctx, metapath)
		require.NoError(t, err)

		var md tracking.Metadata
		require.NoError(t, testx.Fake(&md, tracking.MetadataOptionTestDefaults))
		md.Description = "archive"
		md.Mimetype = mimex.RetrovibedMediaArchive
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, db, md).Scan(&md))
		require.NoError(t, db.Close())

		var out bytes.Buffer
		require.NoError(t, cmdtestx.New(t, &struct {
			Query exportQuery `cmd:""`
		}{}).Options(
			cmdtestx.Standard(t),
			kong.BindTo(&out, (*cmdopts.Stdout)(nil)),
		).Run("query", "--database", metapath))
		require.Empty(t, out.String())
	})
}
