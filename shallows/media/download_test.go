package media_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/james-lawrence/torrent/storage"
	"github.com/james-lawrence/torrent/torrenttest"
	"github.com/james-lawrence/torrent/torrenttestx"
	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/media"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestDownloadOptionFromTorrent(t *testing.T) {
	tclient := torrenttestx.QuickClient(t)

	t.Run("single file torrent reports correct bytes", func(t *testing.T) {
		info := &metainfo.Info{
			PieceLength: 256 * 1024,
			Length:      2 * 1024 * 1024,
			Pieces:      make([]byte, 20*8),
		}
		tmd, err := torrent.NewFromInfo(info)
		require.NoError(t, err)

		dl, _, err := tclient.Start(tmd)
		require.NoError(t, err)

		result := langx.Clone(
			media.Download{},
			media.DownloadOptionFromTorrentMetadata(tracking.NewMetadata(new(tmd.ID))),
			media.DownloadOptionFromTorrent(dl),
		)

		require.EqualValues(t, 2*1024*1024, result.Bytes)
	})

	t.Run("multi file torrent reports correct bytes", func(t *testing.T) {
		info := &metainfo.Info{
			PieceLength: 256 * 1024,
			Pieces:      make([]byte, 20*8),
			Files: []metainfo.FileInfo{
				{Length: 1024 * 1024, Path: []string{"a.txt"}},
				{Length: 1024 * 1024, Path: []string{"b.txt"}},
			},
		}
		tmd, err := torrent.NewFromInfo(info)
		require.NoError(t, err)

		dl, _, err := tclient.Start(tmd)
		require.NoError(t, err)

		result := langx.Clone(
			media.Download{},
			media.DownloadOptionFromTorrentMetadata(tracking.NewMetadata(new(tmd.ID))),
			media.DownloadOptionFromTorrent(dl),
		)

		require.EqualValues(t, 2*1024*1024, result.Bytes, "multi-file torrent bytes should be sum of all file lengths")
	})

	t.Run("reports completed once every piece is verified on disk", func(t *testing.T) {
		seedir := t.TempDir()
		info, err := torrenttest.RandomMulti(seedir, 3, 16*bytesx.KiB, 64*bytesx.KiB)
		require.NoError(t, err)

		tmd, err := torrent.NewFromInfo(info, torrent.OptionStorage(storage.NewFile(seedir)))
		require.NoError(t, err)
		dl, _, err := tclient.Start(tmd)
		require.NoError(t, err)
		require.NoError(t, torrent.Verify(t.Context(), dl))

		result := langx.Clone(media.Download{}, media.DownloadOptionFromTorrent(dl))

		require.NotEmpty(t, result.CompletedAt)
		require.EqualValues(t, info.TotalLength(), result.Bytes)
	})

	t.Run("does not report completed when nothing has been downloaded", func(t *testing.T) {
		info := &metainfo.Info{
			PieceLength: 256 * 1024,
			Length:      2 * 1024 * 1024,
			Pieces:      make([]byte, 20*8),
		}
		tmd, err := torrent.NewFromInfo(info)
		require.NoError(t, err)
		dl, _, err := tclient.Start(tmd)
		require.NoError(t, err)

		result := langx.Clone(media.Download{}, media.DownloadOptionFromTorrent(dl))

		require.Empty(t, result.CompletedAt)
	})

	t.Run("does not report completed when the final piece fails verification", func(t *testing.T) {
		seedir := t.TempDir()
		info, err := torrenttest.RandomMulti(seedir, 3, 16*bytesx.KiB, 64*bytesx.KiB)
		require.NoError(t, err)

		tmd, err := torrent.NewFromInfo(info, torrent.OptionStorage(storage.NewFile(seedir)))
		require.NoError(t, err)

		// corrupt the last bytes of the torrent so the final piece fails its digest.
		last := info.Files[len(info.Files)-1]
		corrupt, err := os.OpenFile(filepath.Join(append([]string{seedir, tmd.ID.String()}, last.Path...)...), os.O_WRONLY, 0600)
		require.NoError(t, err)
		_, err = corrupt.WriteAt([]byte{0xff, 0xfe, 0xfd, 0xfc}, last.Length-4)
		require.NoError(t, err)
		require.NoError(t, corrupt.Close())

		dl, _, err := tclient.Start(tmd)
		require.NoError(t, err)
		require.NoError(t, torrent.Verify(t.Context(), dl))

		result := langx.Clone(media.Download{}, media.DownloadOptionFromTorrent(dl))

		require.Empty(t, result.CompletedAt)
		require.Less(t, result.Downloaded, result.Bytes)
	})
}
