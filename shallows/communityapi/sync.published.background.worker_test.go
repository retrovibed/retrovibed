package communityapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/james-lawrence/torrent/torrenttest"
	"github.com/retrovibed/retrovibed/retroapi/blockcache"
	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/publishplugin"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

type mockMetrics struct {
	published []*deeppool.PublishContentRequest
	deleted   []string
	assigned  string // the id given to the last publish, as deeppool does.
}

func (m *mockMetrics) Publish(ctx context.Context, req *deeppool.PublishContentRequest, torrent io.Reader) (*deeppool.PublishContentResponse, error) {
	m.published = append(m.published, req)
	m.assigned = uuidx.NewV7().String()
	return &deeppool.PublishContentResponse{PublishedContent: &deeppool.PublishedContent{Id: m.assigned}}, nil
}

func (m *mockMetrics) Delete(ctx context.Context, id string) (*deeppool.PublishContentDeleteResponse, error) {
	m.deleted = append(m.deleted, id)
	return &deeppool.PublishContentDeleteResponse{}, nil
}

type mockFeedPublisher struct {
	feeds []string
}

func (m *mockFeedPublisher) Find(ctx context.Context, communityID string) (*deeppool.Community, error) {
	return &deeppool.Community{Id: communityID}, nil
}

func (m *mockFeedPublisher) UploadFeed(ctx context.Context, communityID string, feed io.Reader) error {
	m.feeds = append(m.feeds, communityID)
	return nil
}

type mockArchiver struct {
	archiveID string
	err       error
}

func (m *mockArchiver) Upload(ctx context.Context, mimetype string, r io.Reader) (*deeppool.Media, error) {
	if _, err := io.Copy(io.Discard, r); err != nil {
		return nil, err
	}
	return &deeppool.Media{Id: m.archiveID}, m.err
}

func TestSyncPublishedBackgroundWorker(t *testing.T) {
	t.Run("skips content without archive", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
		)
		defer done()

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
			library.MetadataOptionArchiveID(uuidx.Max().String()),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33"
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(t.TempDir()), fsx.DirVirtual(t.TempDir()))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Empty(t, feeds.feeds)
		require.Empty(t, mock.published)
	})

	t.Run("syncs archived content to deeppool", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
			archiveID   = uuidx.NewV7().String()
		)
		defer done()

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
			library.MetadataOptionArchiveID(archiveID),
			library.MetadataOptionMimetype("video/mp4"),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33"
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(t.TempDir()), fsx.DirVirtual(t.TempDir()))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Contains(t, feeds.feeds, communityID)
		require.Len(t, mock.published, 1)
		require.Empty(t, mock.published[0].PublishedContent.Id)
		require.Equal(t, archiveID, mock.published[0].PublishedContent.ArchivedId)

		var updated community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, mock.assigned).Scan(&updated))
		require.True(t, updated.PublishedAt.Before(time.Now()))
		require.True(t, updated.PublishedAt.After(time.Now().Add(-time.Minute)))
	})

	t.Run("generates torrent for content with empty magnet uri", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
			archiveID   = uuidx.NewV7().String()
			mediaDir    = t.TempDir()
			torrentDir  = t.TempDir()
			testContent = []byte("test media content for torrent generation")
		)
		defer done()

		mediaPath := filepath.Join(mediaDir, libraryID)
		require.NoError(t, os.MkdirAll(mediaPath, 0700))
		require.NoError(t, os.WriteFile(filepath.Join(mediaPath, "0"), testContent, 0600))

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
			library.MetadataOptionArchiveID(archiveID),
			library.MetadataOptionBytes(uint64(len(testContent))),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = ""
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(mediaDir), fsx.DirVirtual(torrentDir))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Contains(t, feeds.feeds, communityID)
		require.Len(t, mock.published, 1)
		require.True(t, strings.HasPrefix(mock.published[0].PublishedContent.Uri, "magnet:?"))

		var updated community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, mock.assigned).Scan(&updated))
		require.True(t, strings.HasPrefix(updated.URI, "magnet:?"))
	})

	t.Run("full async flow: publish without torrent then sync generates and archives", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
			mediaDir    = t.TempDir()
			torrentDir  = t.TempDir()
			testContent = []byte("test media content for full async flow")
		)
		defer done()

		mediaPath := filepath.Join(mediaDir, libraryID)
		require.NoError(t, os.MkdirAll(mediaPath, 0700))
		require.NoError(t, os.WriteFile(filepath.Join(mediaPath, "0"), testContent, 0600))

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media for async"),
			library.MetadataOptionArchiveID(uuidx.Max().String()),
			library.MetadataOptionBytes(uint64(len(testContent))),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = ""
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(mediaDir), fsx.DirVirtual(torrentDir))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Empty(t, feeds.feeds)
		require.Empty(t, mock.published)

		var afterFirstSync community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc.ID).Scan(&afterFirstSync))
		require.True(t, strings.HasPrefix(afterFirstSync.URI, "magnet:?"))

		archiveID := uuidx.NewV7().String()
		require.NoError(t, library.MetadataArchivedByID(ctx, q, libraryID, archiveID, 0).Scan(&lmd))

		worker = NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(mediaDir), fsx.DirVirtual(torrentDir))
		encoded, err = jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Contains(t, feeds.feeds, communityID)
		require.Len(t, mock.published, 1)
		require.Equal(t, archiveID, mock.published[0].PublishedContent.ArchivedId)
		require.True(t, strings.HasPrefix(mock.published[0].PublishedContent.Uri, "magnet:?"))

		var finalPC community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, mock.assigned).Scan(&finalPC))
		require.True(t, finalPC.PublishedAt.Before(time.Now()))
	})

	t.Run("uses existing torrent when torrent_id is set", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
			archiveID   = uuidx.NewV7().String()
			torrentDir  = t.TempDir()
			ih          = int160.FromBytes([]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x00, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb, 0xcc, 0xdd})
		)
		defer done()

		tmd := tracking.NewMetadata(
			&ih,
			tracking.MetadataOptionDescription("existing torrent"),
			tracking.MetadataOptionKnownMediaID(uuidx.Nil().String()),
			tracking.MetadataOptionBytes(1024),
			tracking.MetadataOptionDownloaded(1024),
			tracking.MetadataOptionAvailable(1024),
			tracking.MetadataOptionCompleted,
			tracking.MetadataOptionAutoSeeding,
		)
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, tmd).Scan(&tmd))

		torrentFile, err := os.Create(filepath.Join(torrentDir, ih.String()+tracking.TorrentSuffix))
		require.NoError(t, err)
		mi := metainfo.MetaInfo{}
		require.NoError(t, mi.Write(torrentFile))
		require.NoError(t, torrentFile.Close())

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media with existing torrent"),
			library.MetadataOptionArchiveID(archiveID),
			library.MetadataOptionTorrentID(tmd.ID),
			library.MetadataOptionBytes(1024),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = ""
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(t.TempDir()), fsx.DirVirtual(torrentDir))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Contains(t, feeds.feeds, communityID)
		require.Len(t, mock.published, 1)

		var updated community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, mock.assigned).Scan(&updated))
		require.Contains(t, updated.URI, "aabbccddeeff00112233445566778899aabbccdd")
	})

	t.Run("skips unlisted content", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
			archiveID   = uuidx.NewV7().String()
		)
		defer done()

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
			library.MetadataOptionArchiveID(archiveID),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33"
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_UNLISTED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(t.TempDir()), fsx.DirVirtual(t.TempDir()))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Empty(t, feeds.feeds)
		require.Empty(t, mock.published)
	})

	t.Run("marks existing torrent as completed and seeding", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
			archiveID   = uuidx.NewV7().String()
			tvfs        = fsx.DirVirtual(t.TempDir())
		)
		defer done()

		// generate torrent data using the standard test helper
		dataDir := t.TempDir()
		info, _, err := torrenttest.Random(dataDir, 128*bytesx.KiB)
		require.NoError(t, err)

		infobytes, err := metainfo.Encode(*info)
		require.NoError(t, err)

		mi := metainfo.MetaInfo{InfoBytes: infobytes}
		infohash := mi.HashInfoBytes()
		ih := int160.FromByteArray(infohash)
		infohashHex := ih.String()

		// write the .torrent file into tvfs
		f, err := os.Create(tvfs.Path(infohashHex + tracking.TorrentSuffix))
		require.NoError(t, err)
		require.NoError(t, mi.Write(f))
		require.NoError(t, f.Close())

		// copy the flat torrent file into the block cache in tvfs
		src, err := os.Open(filepath.Join(dataDir, infohashHex))
		require.NoError(t, err)
		defer src.Close()
		bc, err := blockcache.NewDirectoryCache(tvfs.Path(infohashHex))
		require.NoError(t, err)
		_, err = io.Copy(io.NewOffsetWriter(bc, 0), src)
		require.NoError(t, err)

		// create tracking metadata that is not yet seeding
		tmd := tracking.NewMetadata(&ih, tracking.MetadataOptionBytes(info.TotalLength()))
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, tmd).Scan(&tmd))
		require.False(t, tmd.Seeding)
		require.Equal(t, timex.Inf(), tmd.CompletedAt)

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media with incomplete torrent"),
			library.MetadataOptionArchiveID(archiveID),
			library.MetadataOptionTorrentID(tmd.ID),
			library.MetadataOptionBytes(uint64(info.TotalLength())),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = ""
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(t.TempDir()), tvfs)
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		var afterSync tracking.Metadata
		require.NoError(t, tracking.MetadataFindByID(ctx, q, tmd.ID).Scan(&afterSync))
		require.True(t, afterSync.Seeding)
		require.NotEqual(t, timex.Inf(), afterSync.CompletedAt)
	})

	t.Run("same content produces same magnet uri", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
			mediaDir    = t.TempDir()
			torrentDir  = t.TempDir()
			testContent = []byte("test media content for idempotency check")
		)
		defer done()

		mediaPath := filepath.Join(mediaDir, libraryID)
		require.NoError(t, os.MkdirAll(mediaPath, 0700))
		require.NoError(t, os.WriteFile(filepath.Join(mediaPath, "0"), testContent, 0600))

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
			library.MetadataOptionArchiveID(uuidx.Max().String()),
			library.MetadataOptionBytes(uint64(len(testContent))),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = ""
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		mvfs := fsx.DirVirtual(mediaDir)
		tvfs := fsx.DirVirtual(torrentDir)

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, mvfs, tvfs)
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		var afterFirst community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc.ID).Scan(&afterFirst))
		require.NotEmpty(t, afterFirst.URI)

		worker = NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, mvfs, tvfs)
		encoded, err = jsonx.Marshal(langx.Clone(afterFirst, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		var afterSecond community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc.ID).Scan(&afterSecond))
		require.Equal(t, afterFirst.URI, afterSecond.URI)
		require.True(t, afterSecond.UpdatedAt.After(afterFirst.UpdatedAt))
	})

	t.Run("different content produces different magnet uri", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
			mediaDir    = t.TempDir()
			torrentDir  = t.TempDir()
			testContent = []byte("test media content for description change test")
		)
		defer done()

		mediaPath := filepath.Join(mediaDir, libraryID)
		require.NoError(t, os.MkdirAll(mediaPath, 0700))
		require.NoError(t, os.WriteFile(filepath.Join(mediaPath, "0"), testContent, 0600))

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("description alpha"),
			library.MetadataOptionArchiveID(uuidx.Max().String()),
			library.MetadataOptionBytes(uint64(len(testContent))),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		mvfs := fsx.DirVirtual(mediaDir)
		tvfs := fsx.DirVirtual(torrentDir)

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, mvfs, tvfs)
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM torrents_metadata"))
		require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM library_metadata"))

		var afterFirst community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc.ID).Scan(&afterFirst))
		require.NotEmpty(t, afterFirst.URI)

		require.NoError(t, library.MetadataUpdateDescriptionByID(ctx, q, libraryID, "description beta").Scan(&lmd))

		worker = NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, mvfs, tvfs)
		encoded, err = jsonx.Marshal(langx.Clone(afterFirst, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM torrents_metadata"))
		require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM library_metadata"))

		var afterSecond community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc.ID).Scan(&afterSecond))
		require.NotEmpty(t, afterSecond.URI)
		require.NotEqual(t, afterFirst.URI, afterSecond.URI)
	})

	t.Run("syncs listed content without metrics publish", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
		)
		defer done()

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33"
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_LISTED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(t.TempDir()), fsx.DirVirtual(t.TempDir()))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Contains(t, feeds.feeds, communityID)
		require.Empty(t, mock.published)

		var updated community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc.ID).Scan(&updated))
		require.True(t, updated.PublishedAt.Before(time.Now()))
		require.True(t, updated.PublishedAt.After(time.Now().Add(-time.Minute)))
	})

	t.Run("prefers known mimetype over library mimetype", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
			archiveID   = uuidx.NewV7().String()
		)
		defer done()

		var known library.Known
		require.NoError(t, testx.Fake(&known, library.KnownOptionTestDefaults))
		known.Mimetype = mimex.Video
		require.NoError(t, library.KnownInsertWithDefaults(ctx, q, known).Scan(&known))

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
			library.MetadataOptionArchiveID(archiveID),
			library.MetadataOptionMimetype("video/mp4"),
			library.MetadataOptionKnownMediaID(known.UID),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = known.UID
			p.URI = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33"
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(t.TempDir()), fsx.DirVirtual(t.TempDir()))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Contains(t, feeds.feeds, communityID)
		require.Len(t, mock.published, 1)
		require.Equal(t, mimex.Video, mock.published[0].PublishedContent.Mimetype)
	})

	t.Run("passes encryption_seed from library metadata", func(t *testing.T) {
		var (
			ctx, done      = testx.Context(t)
			q              = sqltestx.Metadatabase(t)
			mock           = &mockMetrics{}
			feeds          = &mockFeedPublisher{}
			communityID    = uuidx.NewV7().String()
			libraryID      = uuidx.NewV7().String()
			archiveID      = uuidx.NewV7().String()
			encryptionSeed = uuidx.NewV4().String()
		)
		defer done()

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
			library.MetadataOptionArchiveID(archiveID),
			library.MetadataOptionMimetype("video/mp4"),
			library.MetadataOptionEncryptionSeed(encryptionSeed),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33"
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(t.TempDir()), fsx.DirVirtual(t.TempDir()))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Contains(t, feeds.feeds, communityID)
		require.Len(t, mock.published, 1)
		require.Equal(t, encryptionSeed, mock.published[0].PublishedContent.EncryptionSeed)
	})

	t.Run("skips syndicated content with archival in progress", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
		)
		defer done()

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
			library.MetadataOptionArchiveID(uuidx.Max().String()),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33"
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(t.TempDir()), fsx.DirVirtual(t.TempDir()))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Empty(t, feeds.feeds)
		require.Empty(t, mock.published)

		// published_at must remain unset (item is still pending)
		var updated community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc.ID).Scan(&updated))
		require.True(t, updated.PublishedAt.Equal(timex.Inf()))
	})

	t.Run("archives content with nil archive_id then publishes to deeppool", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			archiveID   = uuidx.NewV7().String()
			archiver    = &mockArchiver{archiveID: archiveID}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
			mediaDir    = t.TempDir()
			torrentDir  = t.TempDir()
			testContent = []byte("test media content for inline archival")
		)
		defer done()

		mediaPath := filepath.Join(mediaDir, libraryID)
		require.NoError(t, os.MkdirAll(mediaPath, 0700))
		require.NoError(t, os.WriteFile(filepath.Join(mediaPath, "0"), testContent, 0600))

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
			library.MetadataOptionBytes(uint64(len(testContent))),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = ""
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, archiver, fsx.DirVirtual(mediaDir), fsx.DirVirtual(torrentDir))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))

		require.Contains(t, feeds.feeds, communityID)
		require.Len(t, mock.published, 1)
		require.Equal(t, archiveID, mock.published[0].PublishedContent.ArchivedId)

		// library metadata must have the archive_id set
		var updatedLMD library.Metadata
		require.NoError(t, library.MetadataFindByID(ctx, q, libraryID).Scan(&updatedLMD))
		require.Equal(t, archiveID, updatedLMD.ArchiveID)

		// published_at must be set
		var updatedPC community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, mock.assigned).Scan(&updatedPC))
		require.True(t, updatedPC.PublishedAt.Before(time.Now()))
		require.True(t, updatedPC.PublishedAt.After(time.Now().Add(-time.Minute)))
	})

	t.Run("does not leak a still-pending sibling into a feed regenerated mid-sync", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			feeds       = &mockFeedPublisher{}
			communityID = uuidx.NewV7().String()
			mediaDir    = t.TempDir()
			torrentDir  = t.TempDir()
			testContent = []byte("test media content for mid-sync feed race")
		)
		defer done()

		// pc1: fully resolvable, completes within this sync pass and
		// triggers a feed regeneration for communityID.
		var lmd1 library.Metadata
		require.NoError(t, testx.Fake(&lmd1, library.MetadataOptionTestDefaults, func(m *library.Metadata) {
			m.ID = uuidx.NewV7().String()
			m.Description = "ready media"
			m.Bytes = uint64(len(testContent))
		}))
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd1).Scan(&lmd1))

		mediaPath := filepath.Join(mediaDir, lmd1.ID)
		require.NoError(t, os.MkdirAll(mediaPath, 0700))
		require.NoError(t, os.WriteFile(filepath.Join(mediaPath, "0"), testContent, 0600))

		var pc1 community.PublishedContent
		require.NoError(t, testx.Fake(&pc1, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.URI = ""
			p.LibraryID = lmd1.ID
			p.PublishMode = int32(deeppool.PublishMode_LISTED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc1).Scan(&pc1))

		// pc2: same community, but its media is never written to mediaDir,
		// so ensureTorrent fails every pass and it never reaches
		// published_at - it stays permanently pending, exactly like a
		// sibling row mid-flight when a regeneration fires.
		var lmd2 library.Metadata
		require.NoError(t, testx.Fake(&lmd2, library.MetadataOptionTestDefaults, func(m *library.Metadata) {
			m.ID = uuidx.NewV7().String()
			m.Description = "pending media"
			m.Bytes = bytesx.KiB
		}))
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd2).Scan(&lmd2))

		var pc2 community.PublishedContent
		require.NoError(t, testx.Fake(&pc2, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.URI = ""
			p.LibraryID = lmd2.ID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc2).Scan(&pc2))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(mediaDir), fsx.DirVirtual(torrentDir))

		// pc2 is processed first so it is mid-flight, still pending, when
		// pc1 completes and regenerates the feed.
		encoded2, err := jsonx.Marshal(langx.Clone(pc2, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.Error(t, worker.Message(ctx, encoded2))

		encoded1, err := jsonx.Marshal(langx.Clone(pc1, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded1))

		require.Contains(t, feeds.feeds, communityID)

		// pc2 must still be pending: this is the state a mid-sync feed
		// regeneration would have observed for it.
		var updatedPC2 community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc2.ID).Scan(&updatedPC2))
		require.True(t, updatedPC2.PublishedAt.Equal(timex.Inf()))

		items, err := buildFeedItems(ctx, q, &deeppool.Community{Id: communityID})
		require.NoError(t, err)
		require.Len(t, items, 1)
		require.Equal(t, pc1.ID, items[0].Guid)
	})

	t.Run("treats 404 from deeppool delete as success", func(t *testing.T) {
		var (
			ctx, done = testx.Context(t)
			q         = sqltestx.Metadatabase(t)
			metrics   = NewMetrics(httpx.NewFixedStatusClient(http.StatusNotFound))
			feeds     = &mockFeedPublisher{}
		)
		defer done()

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.TombstonedAt = time.Now()
		}))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, metrics, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(t.TempDir()), fsx.DirVirtual(t.TempDir()))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.NoError(t, worker.Message(ctx, encoded))
	})

	t.Run("records a rejected deeppool upload as failed", func(t *testing.T) {
		var (
			ctx, done  = testx.Context(t)
			q          = sqltestx.Metadatabase(t)
			metrics    = NewMetrics(httpx.NewFixedStatusClient(http.StatusBadRequest))
			feeds      = &mockFeedPublisher{}
			libraryID  = uuidx.NewV7().String()
			torrentDir = t.TempDir()
		)
		defer done()

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
			library.MetadataOptionArchiveID(uuidx.NewV7().String()),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = uuidx.NewV7().String()
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33"
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, metrics, feeds, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(t.TempDir()), fsx.DirVirtual(torrentDir))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.Error(t, worker.Message(ctx, encoded))

		var updated community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc.ID).Scan(&updated))
		require.True(t, updated.FailedAt.Before(time.Now()))
		require.True(t, updated.FailedAt.After(time.Now().Add(-time.Minute)))
		require.False(t, updated.PublishedAt.Before(time.Now()))
		require.Empty(t, feeds.feeds)
	})

	t.Run("records a failed media archive as failed", func(t *testing.T) {
		var (
			ctx, done  = testx.Context(t)
			q          = sqltestx.Metadatabase(t)
			mock       = &mockMetrics{}
			archiver   = &mockArchiver{err: errors.New("archive rejected")}
			libraryID  = uuidx.NewV7().String()
			mediaDir   = t.TempDir()
			torrentDir = t.TempDir()
		)
		defer done()

		mediaPath := filepath.Join(mediaDir, libraryID)
		require.NoError(t, os.MkdirAll(mediaPath, 0700))
		require.NoError(t, os.WriteFile(filepath.Join(mediaPath, "0"), []byte("test media content"), 0600))

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
			library.MetadataOptionBytes(uint64(len("test media content"))),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = uuidx.NewV7().String()
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = ""
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, &mockFeedPublisher{}, publishplugin.Unimplemented{}, archiver, fsx.DirVirtual(mediaDir), fsx.DirVirtual(torrentDir))
		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)
		require.Error(t, worker.Message(ctx, encoded))

		var updated community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc.ID).Scan(&updated))
		require.True(t, updated.FailedAt.Before(time.Now()))
		require.Empty(t, mock.published)
	})

	t.Run("clears a deletion made while the upload was in flight", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			mock        = &mockMetrics{}
			communityID = uuidx.NewV7().String()
			libraryID   = uuidx.NewV7().String()
			torrentDir  = t.TempDir()
			mediaDir    = t.TempDir()
		)
		defer done()

		require.NoError(t, os.MkdirAll(filepath.Join(mediaDir, libraryID), 0700))
		require.NoError(t, os.WriteFile(filepath.Join(mediaDir, libraryID, "0"), []byte("deleted while uploading"), 0600))

		lmd := library.NewMetadata(
			libraryID,
			library.MetadataOptionDescription("test media"),
			library.MetadataOptionArchiveID(uuidx.NewV7().String()),
			library.MetadataOptionBytes(23),
		)
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV7().String()
			p.URI = ""
			p.LibraryID = libraryID
			p.PublishMode = int32(deeppool.PublishMode_SYNDICATED)
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		encoded, err := jsonx.Marshal(langx.Clone(pc, timex.JSONSafeEncodeOption))
		require.NoError(t, err)

		var tombstoned community.PublishedContent
		require.NoError(t, community.PublishedContentTombstone(ctx, q, pc.ID).Scan(&tombstoned))

		worker := NewSyncPublishedBackgroundWorker(q, http.DefaultClient, mock, &mockFeedPublisher{}, publishplugin.Unimplemented{}, nil, fsx.DirVirtual(mediaDir), fsx.DirVirtual(torrentDir))
		require.NoError(t, worker.Message(ctx, encoded))

		var updated community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, mock.assigned).Scan(&updated))
		require.True(t, updated.TombstonedAt.Equal(timex.Inf()))
		require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM published_content"))
	})
}
