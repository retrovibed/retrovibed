package ddisc_test

import (
	"testing"
	"time"
	"unicode/utf8"

	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/torrenttest"
	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/stretchr/testify/require"
)

func TestDiscoveredInsertWithDefaults(t *testing.T) {
	t.Run("InsertWithDefaults", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		tmpdir := t.TempDir()

		q := sqltestx.Metadatabase(t)

		id := int160.Random()
		info, _, err := torrenttest.Random(tmpdir, 128*bytesx.KiB)
		require.NoError(t, err)

		d := ddisc.NewDiscovered(
			&id,
			ddisc.DiscoveredOptionAutoMagnet,
			ddisc.DiscoveredOptionIndex(true),
			ddisc.DiscoveredOptionMimetype(mimex.Binary),
			ddisc.DiscoveredOptionFromTorrentInfo(info),
		)
		require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, d).Scan(&d))
	})

	t.Run("applies database defaults for unset columns", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		tmpdir := t.TempDir()

		q := sqltestx.Metadatabase(t)

		id := int160.Random()
		info, _, err := torrenttest.Random(tmpdir, 128*bytesx.KiB)
		require.NoError(t, err)

		d := ddisc.NewDiscovered(
			&id,
			ddisc.DiscoveredOptionAutoMagnet,
			ddisc.DiscoveredOptionMimetype(mimex.Binary),
			ddisc.DiscoveredOptionFromTorrentInfo(info),
		)
		require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, d).Scan(&d))

		require.WithinDuration(t, time.Now(), d.CreatedAt, time.Minute)
		require.WithinDuration(t, time.Now(), d.UpdatedAt, time.Minute)
		require.WithinDuration(t, time.Now(), d.NextCheckAt, time.Minute)
		require.True(t, d.TombstonedAt.Equal(timex.Inf()), "tombstoned_at should default to infinity")
		require.True(t, d.ReleasedAt.Equal(timex.Inf()), "released_at should default to infinity")
	})

	t.Run("round trips explicit column values", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		tmpdir := t.TempDir()

		q := sqltestx.Metadatabase(t)

		id := int160.Random()
		info, _, err := torrenttest.Random(tmpdir, 128*bytesx.KiB)
		require.NoError(t, err)

		d := ddisc.NewDiscovered(
			&id,
			ddisc.DiscoveredOptionAutoMagnet,
			ddisc.DiscoveredOptionMimetype(mimex.Binary),
			ddisc.DiscoveredOptionFromTorrentInfo(info),
		)
		d.Attempts = 3
		d.AudioBitrate = 320
		d.AudioDefaultLocale = "en-US"
		d.Collation = "alphabetical"
		d.Description = "a description"
		d.SubtitlesDefaultLocale = "es-ES"
		d.VideoResolution = "1920x1080"
		d.VideoRuntime = 90 * time.Minute

		expected := d
		require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, d).Scan(&d))

		require.Equal(t, expected.Attempts, d.Attempts)
		require.Equal(t, expected.AudioBitrate, d.AudioBitrate)
		require.Equal(t, expected.AudioDefaultLocale, d.AudioDefaultLocale)
		require.Equal(t, expected.Bytes, d.Bytes)
		require.Equal(t, expected.Collation, d.Collation)
		require.Equal(t, expected.Description, d.Description)
		require.Equal(t, expected.ID, d.ID)
		require.Equal(t, expected.Infohash, d.Infohash)
		require.Equal(t, expected.KnownMediaID, d.KnownMediaID)
		require.Equal(t, expected.Mimetype, d.Mimetype)
		require.Equal(t, expected.Partition, d.Partition)
		require.Equal(t, expected.SubtitlesDefaultLocale, d.SubtitlesDefaultLocale)
		require.Equal(t, expected.SyncUID, d.SyncUID)
		require.Equal(t, expected.Title, d.Title)
		require.Equal(t, expected.VideoResolution, d.VideoResolution)
		require.Equal(t, expected.VideoRuntime, d.VideoRuntime)
	})

	t.Run("on conflict a non-empty title overwrites, an empty one leaves the existing title untouched", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		tmpdir := t.TempDir()

		q := sqltestx.Metadatabase(t)

		id := int160.Random()
		info, _, err := torrenttest.Random(tmpdir, 128*bytesx.KiB)
		require.NoError(t, err)

		d := ddisc.NewDiscovered(
			&id,
			ddisc.DiscoveredOptionAutoMagnet,
			ddisc.DiscoveredOptionMimetype(mimex.Binary),
			ddisc.DiscoveredOptionFromTorrentInfo(info),
		)
		d.Title = "original title"
		require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, d).Scan(&d))
		firstUpdatedAt := d.UpdatedAt

		time.Sleep(10 * time.Millisecond)

		changed := d
		changed.Title = "changed title"
		changed.URI = "magnet:?xt=urn:btih:1111111111111111111111111111111111111111"
		require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, changed).Scan(&changed))

		require.Equal(t, "changed title", changed.Title, "a non-empty incoming title overwrites the stored one")
		require.Equal(t, "magnet:?xt=urn:btih:1111111111111111111111111111111111111111", changed.URI, "a non-empty incoming uri overwrites the stored one")
		require.True(t, changed.UpdatedAt.After(firstUpdatedAt))

		blank := changed
		blank.Title = ""
		blank.URI = ""
		require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, blank).Scan(&blank))

		require.Equal(t, "changed title", blank.Title, "an empty incoming title leaves the stored one untouched")
		require.Equal(t, "magnet:?xt=urn:btih:1111111111111111111111111111111111111111", blank.URI, "an empty incoming uri leaves the stored one untouched")
	})

	t.Run("on conflict private is whatever the most recent write says - not sticky", func(t *testing.T) {
		// this is what lets ddisc.DownloadInto clear the
		// default-private flag NewDiscoveredFromImport sets on every
		// unresolved candidate, once the real torrent's info dict says
		// it's actually public.
		ctx, done := testx.Context(t)
		defer done()

		tmpdir := t.TempDir()

		q := sqltestx.Metadatabase(t)

		id := int160.Random()
		info, _, err := torrenttest.Random(tmpdir, 128*bytesx.KiB)
		require.NoError(t, err)

		d := ddisc.NewDiscovered(
			&id,
			ddisc.DiscoveredOptionAutoMagnet,
			ddisc.DiscoveredOptionMimetype(mimex.Binary),
			ddisc.DiscoveredOptionFromTorrentInfo(info),
		)
		require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, d).Scan(&d))
		require.False(t, d.Private)

		private := d
		private.Private = true
		require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, private).Scan(&private))
		require.True(t, private.Private, "a writer that knows a record is private must be able to mark it so")

		reinserted := private
		reinserted.Private = false
		require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, reinserted).Scan(&reinserted))
		require.False(t, reinserted.Private, "the most recent write's private value wins, even to clear it")
	})

	t.Run("on conflict the furthest acquisition state is kept", func(t *testing.T) {
		for _, tc := range []struct {
			name                       string
			stored, incoming, expected ddisc.AcquisitionState
		}{
			{"search results become available", ddisc.AcquisitionStateEphemeral, ddisc.AcquisitionStateAvailable, ddisc.AcquisitionStateAvailable},
			{"available media starts downloading", ddisc.AcquisitionStateAvailable, ddisc.AcquisitionStateDownloading, ddisc.AcquisitionStateDownloading},
			{"downloading media completes", ddisc.AcquisitionStateDownloading, ddisc.AcquisitionStateCompleted, ddisc.AcquisitionStateCompleted},
			{"downloading media found again keeps downloading", ddisc.AcquisitionStateDownloading, ddisc.AcquisitionStateEphemeral, ddisc.AcquisitionStateDownloading},
			{"downloading media synced again keeps downloading", ddisc.AcquisitionStateDownloading, ddisc.AcquisitionStateAvailable, ddisc.AcquisitionStateDownloading},
			{"completed media marked for download stays completed", ddisc.AcquisitionStateCompleted, ddisc.AcquisitionStateDownloading, ddisc.AcquisitionStateCompleted},
		} {
			t.Run(tc.name, func(t *testing.T) {
				ctx, done := testx.Context(t)
				defer done()

				q := sqltestx.Metadatabase(t)

				id := int160.Random()
				d := ddisc.NewDiscovered(&id, ddisc.DiscoveredOptionAutoMagnet, ddisc.DiscoveredOptionAcquisitionState(tc.stored))
				require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, d).Scan(&d))
				require.Equal(t, int32(tc.stored), d.AcquisitionState)

				d.AcquisitionState = int32(tc.incoming)
				require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, d).Scan(&d))
				require.Equal(t, int32(tc.expected), d.AcquisitionState)
			})
		}
	})

	t.Run("rejects corrupted titles from syncing instead of failing the insert", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		tmpdir := t.TempDir()

		q := sqltestx.Metadatabase(t)

		id := int160.Random()
		info, _, err := torrenttest.Random(tmpdir, 128*bytesx.KiB)
		require.NoError(t, err)
		info.Name = string([]byte{0xff, 0xfe, 0x00, 0x80})

		d := ddisc.NewDiscovered(
			&id,
			ddisc.DiscoveredOptionAutoMagnet,
			ddisc.DiscoveredOptionMimetype(mimex.Binary),
			ddisc.DiscoveredOptionFromTorrentInfo(info),
			ddisc.DiscoveredOptionDetectCorrupted,
		)
		require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, d).Scan(&d))
		require.True(t, utf8.ValidString(d.Title))
		require.Equal(t, uuidx.Nil().String(), d.SyncUID)
	})

	t.Run("round trips hidden_at infinity sentinels", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			ts   time.Time
		}{
			{"positive infinity", timex.Inf()},
			{"negative infinity", timex.NegInf()},
		} {
			t.Run(tc.name, func(t *testing.T) {
				ctx, done := testx.Context(t)
				defer done()

				tmpdir := t.TempDir()

				q := sqltestx.Metadatabase(t)

				id := int160.Random()
				info, _, err := torrenttest.Random(tmpdir, 128*bytesx.KiB)
				require.NoError(t, err)

				d := ddisc.NewDiscovered(
					&id,
					ddisc.DiscoveredOptionMimetype(mimex.Binary),
					ddisc.DiscoveredOptionFromTorrentInfo(info),
					ddisc.DiscoveredOptionAutoMagnet,
				)
				d.HiddenAt = tc.ts
				require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, q, d).Scan(&d))
				require.True(t, d.HiddenAt.Equal(tc.ts))
			})
		}
	})
}
