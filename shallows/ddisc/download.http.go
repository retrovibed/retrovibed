package ddisc

import (
	"cmp"
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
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
func DownloadHTTP(c *http.Client, storage fsx.Virtual, options ...HTTPDownloadOption) Downloader {
	return langx.Clone(httpDownloader{client: c, storage: storage, transfers: NewTransfers()}, options...)
}

type HTTPDownloadOption func(*httpDownloader)

// DownloadHTTPOptionTransfers runs the downloads in x, so that whoever else holds x
// can watch them. by default the downloader has a registry of its own.
func DownloadHTTPOptionTransfers(x *Transfers) HTTPDownloadOption {
	return func(t *httpDownloader) {
		t.transfers = x
	}
}

type httpDownloader struct {
	client    *http.Client
	storage   fsx.Virtual
	transfers *Transfers
}

// TransferKey identifies the transfer, and the partial download, of an http uri.
func TransferKey(uri string) string {
	return md5x.FormatUUID(md5x.Digest(uri))
}

// partialDir is where the partial download of uri is kept, keyed by the uri so a later attempt finds it.
func partialDir(storage fsx.Virtual, uri string) string {
	return storage.Path("retrovibed.download." + TransferKey(uri))
}

func (t httpDownloader) handles(d Discovered) bool {
	return d.Contentmime == mimex.HTTP
}

// resolve has nothing to do, there is no torrent metadata for an http source.
func (t httpDownloader) resolve(ctx context.Context, db sqlx.Queryer, d Discovered) (Discovered, error) {
	return d, nil
}

// download fetches d, copying the bytes into dst as they arrive, and marks it
// completed once it lands. it blocks until the transfer ended. the transfer is
// owned by t.transfers, one per uri: a caller that leaves (ctx done) doesn't stop it,
// and a caller that arrives while it runs follows it. only the caller that started
// the transfer has its dst fed, the others watch it through the registry.
func (t httpDownloader) download(ctx context.Context, db sqlx.Queryer, d Discovered, dst io.Writer) error {
	partial, err := partialLength(partialDir(t.storage, d.URI))
	if err != nil {
		return errorsx.Wrap(err, "unable to inspect partial download")
	}

	x := t.transfers.Join(ctx, TransferKey(d.URI), uint64(partial), func(ctx context.Context, w io.Writer) error {
		return t.run(ctx, db, d, io.MultiWriter(w, dst))
	})

	select {
	case <-x.Done():
		return x.Err()
	case <-ctx.Done():
		return ctx.Err()
	}
}

// run is the transfer itself, a failure moves the row out of downloading so it doesn't look
// in flight forever; a resumable partial download is kept, the next attempt continues from it.
func (t httpDownloader) run(ctx context.Context, db sqlx.Queryer, d Discovered, dst io.Writer) error {
	log.Println("http download started", d.ID, d.URI)

	// recommended media is not in any catalog, record it as local known media so the
	// downloaded file keeps its title, poster and the rest of what was recommended.
	known, err := library.KnownFromTemporary(ctx, db, d.KnownMediaID, KnownMediaFromDownload(d))
	if err != nil {
		return t.failed(ctx, db, d, errorsx.Wrapf(err, "unable to record known media for %s", d.ID))
	}

	lmd, err := fetchHTTP(
		ctx,
		db,
		t.client,
		t.storage,
		d.URI,
		dst,
		library.MetadataOptionDescription(d.Title),
		library.MetadataOptionAutoDescription(library.NormalizedDescription(d.Title)),
		library.MetadataOptionKnownMediaID(known),
		library.MetadataOptionCacheTTL(d.CacheTTL),
	)
	if err != nil {
		return t.failed(ctx, db, d, errorsx.Wrapf(err, "unable to download %s", d.ID))
	}

	completed := langx.Clone(d, DiscoveredOptionAcquisitionState(AcquisitionStateCompleted), DiscoveredOptionKnownMedia(known))
	if err := DiscoveredIndexed(ctx, db, completed).Scan(&completed); err != nil {
		return errorsx.Wrapf(err, "unable to mark %s completed", d.ID)
	}

	log.Println("downloaded", d.ID, lmd.ID, lmd.Description)
	return nil
}

// failed moves d back to available so a failed download stops reporting as in flight,
// and returns cause.
func (t httpDownloader) failed(ctx context.Context, db sqlx.Queryer, d Discovered, cause error) error {
	// the caller's context may be why the transfer failed, the row must be corrected regardless.
	reset := langx.Clone(d, DiscoveredOptionAcquisitionState(AcquisitionStateAvailable))
	if err := DiscoveredIndexed(context.WithoutCancel(ctx), db, reset).Scan(&reset); err != nil {
		log.Println(errorsx.Wrapf(err, "unable to reset %s after failed download", d.ID))
	}

	return cause
}

// fetchHTTP downloads the media an http(s) uri serves into storage and
// records it as library metadata (see mimex.HTTP, sources that are not
// torrents). It lays the file out the same way the library upload endpoint
// does: content addressed by its md5 under storage, so downloading the same
// bytes twice converges on one record. storage is where the media lands, the
// library's media directory for long term storage or a temporary cache.
// the downloaded bytes are copied into dst as they arrive, resumed bytes excluded.
// options are applied after the defaults (unknown media, content type, byte
// count), so a caller can override any of them.
// a download that fails while the server supports range requests keeps its partial
// data, the next attempt for the same uri continues from where it stopped instead of
// starting over. it is stateless, callers running the same uri concurrently must be
// serialised (see Transfers).
func fetchHTTP(ctx context.Context, db sqlx.Queryer, c *http.Client, storage fsx.Virtual, uri string, dst io.Writer, options ...library.MetadataOption) (lmd library.Metadata, err error) {
	ctx, done := context.WithCancel(ctx)
	defer done()

	tmp := partialDir(storage, uri)
	validator := tmp + ".validator"

	offset, err := partialLength(tmp)
	if err != nil {
		return lmd, errorsx.Wrap(err, "unable to inspect partial download")
	}

	get := func(offset int64) (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
		if err != nil {
			return nil, errorsx.Wrap(err, "unable to build request")
		}

		if offset > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
			// only continue when the server still has the content we started, otherwise it replies 200 with everything.
			if v, err := os.ReadFile(validator); err == nil && len(v) > 0 {
				req.Header.Set("If-Range", string(v))
			}
		}

		resp, err := httpx.AsError(c.Do(req))
		if err != nil && resp != nil {
			errorsx.Log(resp.Body.Close())
		}

		return resp, err
	}

	resp, err := get(offset)
	if herr := new(httpx.Error); offset > 0 && errors.As(err, &herr) && herr.Code == http.StatusRequestedRangeNotSatisfiable {
		// the partial download is not part of what the server has, start over.
		errorsx.Log(os.RemoveAll(tmp))
		offset = 0
		resp, err = get(offset)
	}
	if err != nil {
		return lmd, errorsx.Wrap(err, "unable to retrieve uri")
	}
	defer resp.Body.Close()

	var (
		start     int64
		resumable = strings.Contains(resp.Header.Get("Accept-Ranges"), "bytes") || resp.StatusCode == http.StatusPartialContent
	)
	// a 206 whose range doesn't begin where the partial download ends can't be appended.
	if resp.StatusCode == http.StatusPartialContent {
		var end, total int64
		if n, _ := fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-%d/%d", &start, &end, &total); n < 2 {
			return lmd, errorsx.Errorf("unable to resume, invalid content range %q", resp.Header.Get("Content-Range"))
		}
	}

	if resp.StatusCode != http.StatusPartialContent || start != offset {
		// the server sent everything (or something we can't append to), discard what we had.
		errorsx.Log(os.RemoveAll(tmp))
		offset = 0
	}

	defer func() {
		if err == nil {
			errorsx.Log(os.RemoveAll(validator))
			return
		}

		// the partial download survives when the server can continue it.
		if resumable {
			if v := cmp.Or(resp.Header.Get("ETag"), resp.Header.Get("Last-Modified")); v != "" {
				errorsx.Log(os.WriteFile(validator, []byte(v), 0600))
			}
			return
		}

		errorsx.Log(errorsx.Wrap(os.RemoveAll(tmp), "unable to remove failed download"))
		errorsx.Log(os.RemoveAll(validator))
	}()

	bcache, err := blockcache.NewDirectoryCache(tmp)
	if err != nil {
		return lmd, errorsx.Wrap(err, "unable to create block cache")
	}

	// the md5 is the identity of the media, it must cover the bytes we already have as well.
	mhash := md5.New()
	if _, err = io.Copy(mhash, io.NewSectionReader(bcache, 0, offset)); err != nil {
		return lmd, errorsx.Wrap(err, "unable to read partial download")
	}

	// rolling timeout: the download is cancelled when no data arrives for a while.
	out := iox.NewTimeoutWriter(done, 30*time.Second, io.MultiWriter(io.NewOffsetWriter(bcache, offset), mhash, dst))
	written, err := io.Copy(out, resp.Body)
	if err != nil {
		return lmd, errorsx.Wrap(err, "unable to store download")
	}
	written += offset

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

// partialLength is how many bytes of a download the block cache directory dir already holds,
// zero when there is no partial download. blocks are written front to back so the sizes add up
// to the contiguous prefix that was received.
func partialLength(dir string) (n int64, err error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return 0, nil
	} else if err != nil {
		return 0, err
	}

	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			return 0, err
		}

		n += info.Size()
	}

	return n, nil
}
