package ddisc

import (
	"context"
	"io"
	"log"

	"github.com/Masterminds/squirrel"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

// DownloadEnqueue requests the download of d in the background.
func DownloadEnqueue(ctx context.Context, wq eqx.Queue, d Discovered) error {
	return eqx.Enqueue(ctx, wq, langx.Clone(d, timex.JSONSafeEncodeOption))
}

// DownloadResume requests the downloads which haven't completed again.
func DownloadResume(ctx context.Context, q sqlx.Queryer, wq eqx.Queue) error {
	downloading := sqlx.Scan(DiscoveredSearch(ctx, q, DiscoveredSearchBuilder().Where(squirrel.And{
		DiscoveredQueryAcquisitionState(AcquisitionStateDownloading),
		DiscoveredQueryNotTombstoned(),
	})))
	for d := range downloading.Iter() {
		if err := DownloadEnqueue(ctx, wq, d); err != nil {
			return errorsx.Wrapf(err, "unable to queue %s", d.ID)
		}
	}

	return downloading.Err()
}

// NewDownloadWorker downloads queued requests using dl.
func NewDownloadWorker(db sqlx.Queryer, dl Downloader, options ...DownloadWorkerOption) DownloadWorker {
	return langx.Clone(DownloadWorker{db: db, dl: dl, completed: func(context.Context, Discovered) error { return nil }}, options...)
}

// DownloadWorkerOption customizes a DownloadWorker.
type DownloadWorkerOption func(*DownloadWorker)

// DownloadWorkerOptionCompleted calls fn with the content after its download completes. a failure is
// returned, so the queue's redelivery retries it.
func DownloadWorkerOptionCompleted(fn func(context.Context, Discovered) error) DownloadWorkerOption {
	return func(t *DownloadWorker) {
		t.completed = fn
	}
}

// DownloadWorker processes queued downloads. downloads which outlast the queue's redelivery timeout are
// delivered again, which follows the running transfer.
type DownloadWorker struct {
	db        sqlx.Queryer
	dl        Downloader
	completed func(context.Context, Discovered) error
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

	downloaded, err := DownloadInto(ctx, t.db, t.dl, io.Discard, langx.Clone(d, timex.JSONSafeDecodeOption), AcquisitionStateDownloading)
	if err != nil {
		return err
	}

	// torrents return while they're still transferring, the record states whether the download completed.
	if err := DiscoveredFindByID(ctx, t.db, downloaded.ID).Scan(&downloaded); err != nil {
		return errorsx.Wrapf(err, "unable to lookup %s", downloaded.ID)
	}

	if downloaded.AcquisitionState != int32(AcquisitionStateCompleted) {
		return nil
	}

	return t.completed(ctx, downloaded)
}
