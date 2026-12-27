package ddisc

import (
	"context"
	"io"
	"log"
	"net/http"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

// DownloadEnqueue requests the download of d, media served over http (see mimex.HTTP), in the background.
func DownloadEnqueue(ctx context.Context, wq eqx.Queue, d Discovered) error {
	return eqx.Enqueue(ctx, wq, langx.Clone(d, timex.JSONSafeEncodeOption))
}

// NewDownloadWorker downloads queued requests into storage. the transfers run in x, sharing it with
// everything else that downloads into storage is what prevents two transfers writing the same partial download.
func NewDownloadWorker(c *http.Client, db sqlx.Queryer, storage fsx.Virtual, x *Transfers) DownloadWorker {
	return DownloadWorker{db: db, dl: DownloadHTTP(c, storage, DownloadHTTPOptionTransfers(x))}
}

// DownloadWorker processes queued downloads. downloads which outlast the queue's redelivery timeout are
// delivered again, which follows the running transfer.
type DownloadWorker struct {
	db sqlx.Queryer
	dl Downloader
}

func (t DownloadWorker) Message(ctx context.Context, m []byte) error {
	var d, existing Discovered
	if err := jsonx.Unmarshal(m, &d); err != nil {
		return err
	}

	if err := sqlx.IgnoreNoRows(DiscoveredFindByID(ctx, t.db, d.ID).Scan(&existing)); err != nil {
		return errorsx.Wrapf(err, "unable to lookup %s", d.ID)
	}

	if existing.AcquisitionState == int32(AcquisitionStateCompleted) {
		log.Println("already downloaded", existing.ID, existing.URI)
		return nil
	}

	_, err := DownloadInto(ctx, t.db, t.dl, io.Discard, langx.Clone(d, timex.JSONSafeDecodeOption), AcquisitionStateDownloading)
	return err
}
