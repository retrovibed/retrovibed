package ddisc

import (
	"context"
	"crypto/md5"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/blockcache"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/iox"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/library"
)

// DownloadHTTP downloads sources that are not torrents (mimex.HTTP) with c
// straight into storage.
func DownloadHTTP(c *http.Client, storage fsx.Virtual) Downloader {
	return httpDownloader{client: c, storage: storage}
}

type httpDownloader struct {
	client  *http.Client
	storage fsx.Virtual
}

func (t httpDownloader) handles(d Discovered) bool {
	return d.Contentmime == mimex.HTTP
}

// resolve has nothing to do, there is no torrent metadata for an http source.
func (t httpDownloader) resolve(ctx context.Context, db sqlx.Queryer, d Discovered) (Discovered, error) {
	return d, nil
}

// download fetches d in the background and marks it completed once it lands; a
// failure is logged and leaves d marked downloading, there is no retry
// machinery for http sources yet.
func (t httpDownloader) download(ctx context.Context, db sqlx.Queryer, d Discovered) error {
	log.Println("http download started", d.ID, d.URI)
	go func(ctx context.Context) {
		// recommended media is not in any catalog, record it as local known media so the
		// downloaded file keeps its title, poster and the rest of what was recommended.
		known, err := library.KnownFromTemporary(ctx, db, d.KnownMediaID, KnownMediaFromDownload(d))
		if err != nil {
			log.Println(errorsx.Wrapf(err, "unable to record known media for %s", d.ID))
			return
		}

		lmd, err := FetchHTTP(
			ctx,
			db,
			t.client,
			t.storage,
			d.URI,
			library.MetadataOptionDescription(d.Title),
			library.MetadataOptionAutoDescription(library.NormalizedDescription(d.Title)),
			library.MetadataOptionKnownMediaID(known),
		)
		if err != nil {
			log.Println(errorsx.Wrapf(err, "unable to download %s", d.ID))
			return
		}

		completed := langx.Clone(d, DiscoveredOptionAcquisitionState(AcquisitionStateCompleted), DiscoveredOptionKnownMedia(known))
		if err := DiscoveredIndexed(ctx, db, completed).Scan(&completed); err != nil {
			log.Println(errorsx.Wrapf(err, "unable to mark %s completed", d.ID))
			return
		}

		log.Println("downloaded", d.ID, lmd.ID, lmd.Description)
	}(context.WithoutCancel(ctx))

	return nil
}

// FetchHTTP downloads the media an http(s) uri serves into storage and
// records it as library metadata (see mimex.HTTP, sources that are not
// torrents). It lays the file out the same way the library upload endpoint
// does: content addressed by its md5 under storage, so downloading the same
// bytes twice converges on one record. storage is where the media lands, the
// library's media directory for long term storage or a temporary cache.
// options are applied after the defaults (unknown media, content type, byte
// count), so a caller can override any of them.
func FetchHTTP(ctx context.Context, db sqlx.Queryer, c *http.Client, storage fsx.Virtual, uri string, options ...library.MetadataOption) (lmd library.Metadata, err error) {
	ctx, done := context.WithCancel(ctx)
	defer done()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return lmd, errorsx.Wrap(err, "unable to build request")
	}

	resp, err := httpx.AsError(c.Do(req))
	if err != nil {
		return lmd, errorsx.Wrap(err, "unable to retrieve uri")
	}
	defer resp.Body.Close()

	tmp, err := os.MkdirTemp(storage.Path(), "retrovibed.download.*")
	if err != nil {
		return lmd, errorsx.Wrap(err, "unable to create temporary directory")
	}
	defer func() {
		if err == nil {
			return
		}

		errorsx.Log(errorsx.Wrap(os.RemoveAll(tmp), "unable to remove failed download"))
	}()

	bcache, err := blockcache.NewDirectoryCache(tmp)
	if err != nil {
		return lmd, errorsx.Wrap(err, "unable to create block cache")
	}

	mhash := md5.New()
	// rolling timeout: the download is cancelled when no data arrives for a while.
	dst := iox.NewTimeoutWriter(done, 30*time.Second, io.MultiWriter(io.NewOffsetWriter(bcache, 0), mhash))
	written, err := io.Copy(dst, resp.Body)
	if err != nil {
		return lmd, errorsx.Wrap(err, "unable to store download")
	}

	lmd = library.NewMetadata(
		md5x.FormatUUID(mhash),
		library.MetadataOptionBytes(uint64(written)),
		library.MetadataOptionMimetype(resp.Header.Get("Content-Type")),
		library.MetadataOptionKnownMediaID(uuidx.Max().String()),
		library.MetadataOptionCompose(options...),
	)

	if err = library.MetadataInsertWithDefaults(ctx, db, lmd).Scan(&lmd); err != nil {
		return lmd, errorsx.Wrap(err, "unable to record library metadata record")
	}

	if err = os.RemoveAll(storage.Path(lmd.ID)); err != nil && !os.IsNotExist(err) {
		return lmd, errorsx.Wrap(err, "unable to remove existing media")
	}

	if err = fsx.Rename(storage, tmp, lmd.ID); err != nil {
		return lmd, errorsx.Wrap(err, "unable to store media")
	}

	log.Println("http download recorded", lmd.ID, lmd.Description)
	return lmd, nil
}
