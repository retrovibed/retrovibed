package ddisc

import (
	"context"
	"io"
	"log"
	"time"

	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/torrentx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/tracking"
)

// Downloader retrieves the content a candidate points at, there is one per
// kind of source (see Discovered.Contentmime).
type Downloader interface {
	// handles reports whether this downloader can download d.
	handles(d Discovered) bool
	// resolve creates any supplemental records needed to download d and
	// returns d corrected by what it learned.
	resolve(ctx context.Context, db sqlx.Queryer, d Discovered) (Discovered, error)
	// download retrieves d's content, blocking until it has landed when the source
	// is transferred by us (http), or marking it for the download machinery when
	// something else transfers it (torrents). dst receives the bytes as they are
	// transferred, it is how callers observe progress.
	download(ctx context.Context, db sqlx.Queryer, d Discovered, dst io.Writer) error
}

// NewDownloader combines downloaders, a candidate is handled by the first
// one that handles it.
func NewDownloader(impls ...Downloader) Downloader {
	return downloaders(impls)
}

type downloaders []Downloader

func (t downloaders) pick(d Discovered) (Downloader, error) {
	for _, impl := range t {
		if impl.handles(d) {
			return impl, nil
		}
	}

	return nil, errorsx.Errorf("no downloader for %s content: %s", d.Contentmime, d.ID)
}

func (t downloaders) handles(d Discovered) bool {
	_, err := t.pick(d)
	return err == nil
}

func (t downloaders) resolve(ctx context.Context, db sqlx.Queryer, d Discovered) (Discovered, error) {
	impl, err := t.pick(d)
	if err != nil {
		return d, err
	}

	return impl.resolve(ctx, db, d)
}

func (t downloaders) download(ctx context.Context, db sqlx.Queryer, d Discovered, dst io.Writer) error {
	impl, err := t.pick(d)
	if err != nil {
		return err
	}

	return impl.download(ctx, db, d, dst)
}

// DownloadTorrent downloads torrents (and magnets) resolved by importer.
func DownloadTorrent(importer tracking.URIImport, options ...TorrentDownloadOption) Downloader {
	return langx.Clone(torrentDownloader{importer: importer, resume: asyncx.NewWakeup(context.Background())}, options...)
}

type TorrentDownloadOption func(*torrentDownloader)

// DownloadTorrentOptionResume wakes w whenever a torrent is ready to be started.
func DownloadTorrentOptionResume(w *asyncx.Wakeup) TorrentDownloadOption {
	return func(t *torrentDownloader) {
		t.resume = w
	}
}

type torrentDownloader struct {
	importer tracking.URIImport
	resume   *asyncx.Wakeup
}

func (t torrentDownloader) handles(d Discovered) bool {
	return d.Contentmime == mimex.Bittorrent || d.Contentmime == mimex.Magnet
}

// resolve the uri into torrent metadata and record it, correcting d's
// placeholder infohash and default-private flag (see NewDiscoveredFromImport)
// to what the torrent actually says - the only point BEP 27 privacy becomes
// known.
func (t torrentDownloader) resolve(ctx context.Context, db sqlx.Queryer, d Discovered) (Discovered, error) {
	lmd, err := t.importer.Resolve(
		ctx,
		d.URI,
		tracking.MetadataOptionKnownMediaID(d.KnownMediaID),
		tracking.MetadataOptionAutoMimetype(d.Mimetype),
		tracking.MetadataOptionDescriptionDefault(d.Title),
		tracking.MetadataOptionAutoBytes(d.Bytes),
		tracking.MetadataOptionAutoEntropySeed(uuidx.FromStringOrNil(d.Entropy).Bytes()),
		tracking.MetadataOptionAutoDescription,
		tracking.MetadataOptionAutoHidden,
	)
	if err != nil {
		return d, errorsx.Wrapf(err, "unable to resolve uri for download %s", d.ID)
	}

	if err = tracking.MetadataInsertWithDefaults(ctx, db, lmd).Scan(&lmd); err != nil {
		return d, errorsx.Wrapf(err, "unable to record torrent metadata for %s", d.ID)
	}

	return langx.Clone(
		d,
		DiscoveredOptionInfoHash(lmd.Infohash),
		DiscoveredOptionPrivate(lmd.Private),
	), nil
}

// download marks the torrent for auto-download and leaves it to the normal
// download/resume machinery (see daemons.ResumeDownloads) - same as every other
// ingestion path (RSS, Locate, etc.). d is completed once its torrent is.
func (t torrentDownloader) download(ctx context.Context, db sqlx.Queryer, d Discovered, _ io.Writer) error {
	var lmd tracking.Metadata
	if err := tracking.MetadataAutoDownloadByID(ctx, db, torrentx.HashUID(new(int160.FromBytes(d.Infohash)))).Scan(&lmd); err != nil {
		return errorsx.Wrapf(err, "unable to mark torrent for download from uri %s", d.ID)
	}

	if lmd.CompletedAt.Before(time.Now()) {
		completed := langx.Clone(d, DiscoveredOptionAcquisitionState(AcquisitionStateCompleted))
		return errorsx.Wrapf(DiscoveredIndexed(ctx, db, completed).Scan(&completed), "unable to mark %s completed", d.ID)
	}

	log.Println("marked for download", lmd.ID, lmd.Description)
	t.resume.Broadcast()
	return nil
}

// DownloadInto resolves d and persists it (correcting whatever
// placeholder infohash it carried until now), then either downloads it
// or records a Recommendation for later review. How it resolves and downloads
// is up to dl. Sources we transfer ourselves (http) are transferred before this
// returns, with the bytes copied into dst as they arrive; callers that don't
// observe progress pass io.Discard.
func DownloadInto(ctx context.Context, db sqlx.Queryer, dl Downloader, dst io.Writer, d Discovered, acquisition AcquisitionState, options ...DiscoveredOption) (Discovered, error) {
	d, err := dl.resolve(ctx, db, d)
	if err != nil {
		return d, err
	}

	d = langx.Clone(
		d,
		DiscoveredOptionAcquisitionState(acquisition),
		langx.Compose(options...),
	)
	if err := DiscoveredInsertWithDefaults(ctx, db, d).Scan(&d); err != nil {
		return d, errorsx.Wrapf(err, "unable to persist discovered candidate %s", d.ID)
	}

	switch acquisition {
	case AcquisitionStateDownloading:
		if err := dl.download(ctx, db, d, dst); err != nil {
			return d, err
		}
	default:
		var rec library.Recommendation
		if err := library.RecommendationInsertWithDefaults(ctx, db, RecommendationFromDiscovered(d)).Scan(&rec); err != nil {
			return d, errorsx.Wrap(err, "unable to record recommendation for discovered media")
		}
		log.Println("recommendation created", rec.ID, rec.Title)
	}

	return d, nil
}
