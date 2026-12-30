package tracking

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/anacrolix/missinggo/pubsub"
	"github.com/davecgh/go-spew/spew"
	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/metainfo"
	"github.com/james-lawrence/torrent/storage"
	"github.com/retrovibed/retrovibed/retroapi/blockcache"
	rootenv "github.com/retrovibed/retrovibed/retroapi/env"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/env"
	"github.com/retrovibed/retrovibed/shallows/internal/envx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/slicesx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/squirrelx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/internal/torrentx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"golang.org/x/exp/constraints"
	"golang.org/x/time/rate"
)

func MetadataOptionNoop(*Metadata) {}

func MetadataOptionInitiate(md *Metadata) {
	md.InitiatedAt = time.Now()
}

func MetadataOptionFromInfo(i *metainfo.Info) func(*Metadata) {
	return func(m *Metadata) {
		m.Description = strings.ToValidUTF8(i.Name, "\uFFFD")
		m.Bytes = uint64(i.TotalLength())
		m.Private = langx.Autoderef(i.Private)
	}
}

func MetadataOptionFromMagnet(i *metainfo.Magnet) func(*Metadata) {
	return func(m *Metadata) {
		m.Description = strings.ToValidUTF8(i.DisplayName, "\uFFFD")
		MetadataOptionTrackers(i.Trackers...)(m)
	}
}

func MetadataOptionMimetype(d string) func(*Metadata) {
	return func(m *Metadata) {
		m.Mimetype = stringsx.First(d, mimex.Bittorrent)
	}
}

// MetadataOptionAutoMimetype only sets the mimetype when d says something about the content, which
// mimex.Binary doesn't.
func MetadataOptionAutoMimetype(d string) func(*Metadata) {
	return func(m *Metadata) {
		if d == mimex.Binary {
			return
		}

		m.Mimetype = stringsx.First(d, m.Mimetype)
	}
}

func MetadataOptionDescription(d string) func(*Metadata) {
	return func(m *Metadata) {
		m.Description = d
	}
}

// MetadataOptionDescriptionDefault only sets the description when nothing
// has provided one yet (e.g. the torrent's info name or a magnet's display
// name), so a caller's fallback never overrides a more authoritative name.
func MetadataOptionDescriptionDefault(d string) func(*Metadata) {
	return func(m *Metadata) {
		m.Description = stringsx.First(m.Description, d)
	}
}

// trackerSchemePriority ranks tracker announce URLs by scheme so
// MetadataOptionTrackers can prefer https over http over udp; wss is ranked
// lowest since it's unsupported.
func trackerSchemePriority(uri string) int {
	switch {
	case strings.HasPrefix(uri, "https://"):
		return 3
	case strings.HasPrefix(uri, "http://"):
		return 2
	case strings.HasPrefix(uri, "udp://"):
		return 1
	default: // wss/other unspported schemes.
		return 0
	}
}

// Currently will select just the highest priority tracker (by scheme) due
// to poor list support in duckdb.
func MetadataOptionTrackers(d ...string) func(*Metadata) {
	return func(m *Metadata) {
		sorted := slices.Clone(d)
		slices.SortFunc(sorted, func(a, b string) int {
			return trackerSchemePriority(b) - trackerSchemePriority(a)
		})
		m.Tracker = langx.FirstNonZero(sorted...)
	}
}

func MetadataOptionKnownMediaID(d string) func(*Metadata) {
	return func(m *Metadata) {
		m.KnownMediaID = d
	}
}

func MetadataOptionDisableKnownMedia(m *Metadata) {
	m.KnownMediaID = uuidx.Nil().String()
}

func MetadataOptionAutoEntropySeed(d []byte) func(*Metadata) {
	return func(m *Metadata) {
		m.EncryptionSeed = md5x.FormatUUID(md5x.Digest(m.Infohash, d))
	}
}

func MetadataOptionEntropySeed(d ...[]byte) func(*Metadata) {
	return func(m *Metadata) {
		m.EncryptionSeed = md5x.FormatUUID(md5x.Digest(d...))
	}
}

func MetadataOptionEncryptionSeed(seed string) func(*Metadata) {
	return func(m *Metadata) {
		if stringsx.Blank(seed) {
			return
		}
		m.EncryptionSeed = seed
	}
}

func MetadataOptionAutoArchive(b bool) func(*Metadata) {
	return func(m *Metadata) {
		m.Archivable = b
	}
}

func MetadataOptionBytes[T constraints.Integer](b T) func(*Metadata) {
	return func(m *Metadata) {
		m.Bytes = uint64(b)
	}
}

// MetadataOptionAutoBytes sets Bytes only when it hasn't already been
// determined from an authoritative source (e.g. a downloaded torrent's info
// dict). Useful for magnet uris, where the real size is unknown until the
// info dict is fetched and an approximate size (e.g. from an rss enclosure)
// is the best available hint.
func MetadataOptionAutoBytes[T constraints.Integer](b T) func(*Metadata) {
	return func(m *Metadata) {
		m.Bytes = langx.FirstNonZero(m.Bytes, uint64(b))
	}
}

func MetadataOptionDownloaded[T constraints.Integer](b T) func(*Metadata) {
	return func(m *Metadata) {
		m.Downloaded = uint64(b)
	}
}

// MetadataOptionAvailable sets the number of bytes verified present on disk,
// regardless of source (peer transfer, local authoring, resume
// verification). Distinct from Downloaded, which counts only bytes actually
// fetched from peers.
func MetadataOptionAvailable[T constraints.Integer](b T) func(*Metadata) {
	return func(m *Metadata) {
		m.Available = uint64(b)
	}
}

func MetadataOptionUploaded[T constraints.Integer](b T) func(*Metadata) {
	return func(m *Metadata) {
		m.Uploaded = uint64(b)
	}
}

// mark the torrent as seeding if we have all the bytes available locally.
func MetadataOptionAutoSeeding(m *Metadata) {
	m.Seeding = m.Available == m.Bytes
}

func MetadataOptionTestDefaults(m *Metadata) {
	*m = NewMetadata(
		new(int160.Random()),
		MetadataOptionBytes(max(m.Bytes, 1)),
		MetadataOptionDownloaded(max(m.Downloaded, 1)),
		MetadataOptionAvailable(max(m.Available, 1)),
		MetadataOptionUploaded(max(m.Uploaded, 1)),
	)
}

func MetadataOptionAutoDescription(m *Metadata) {
	m.AutoDescription = library.NormalizedDescription(m.Description)
}

func MetadataOptionAutoHidden(m *Metadata) {
	_, ok := slicesx.Find(func(mime string) bool {
		return m.Mimetype == mime
	}, mimex.RetrovibedMediaArchive, mimex.RetrovibedNeural, mimex.RetrovibedDiscoverySearch, mimex.RetrovibedPublishModule, mimex.RetrovibedModuleCommunity)

	if !ok {
		return
	}

	m.HiddenAt = time.Now()
}

func MetadataOptionExpiresAt(ts time.Time) func(*Metadata) {
	return func(m *Metadata) {
		m.ExpiresAt = langx.FirstNonZero(ts, timex.Inf())
	}
}

// sets expired at to be now().add(duration).
func MetadataOptionExpiresAtTTL(d time.Duration) func(*Metadata) {
	return func(m *Metadata) {
		if d == 0 {
			return
		}

		m.ExpiresAt = time.Now().Add(d)
	}
}

func MetadataOptionCompleted(m *Metadata) {
	m.CompletedAt = time.Now()
}

func NewMetadata(md *int160.T, options ...func(*Metadata)) (m Metadata) {
	r := langx.Clone(Metadata{
		ID:             torrentx.HashUID(md),
		Infohash:       md.Bytes(),
		InitiatedAt:    timex.Inf(),
		CompletedAt:    timex.Inf(),
		ImportedAt:     timex.Inf(),
		HiddenAt:       timex.Inf(),
		PausedAt:       timex.Inf(),
		VerifyAt:       timex.Inf(),
		ExpiresAt:      timex.Inf(),
		TombstonedAt:   timex.Inf(),
		NextAnnounceAt: timex.NegInf(),
		KnownMediaID:   uuidx.Max().String(),
		EncryptionSeed: uuidx.NewV4().String(),
		Mimetype:       mimex.Bittorrent,
	}, options...)
	return r
}

func MetadataQueryNotInitiated() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.initiated_at = 'infinity'")
}

func MetadataQueryInitiated() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.initiated_at < NOW()")
}

func MetadataQueryIncomplete() squirrel.Sqlizer {
	return squirrel.Expr("(torrents_metadata.completed_at == 'infinity')")
}

func MetadataQueryCompleted(b bool) squirrel.Sqlizer {
	if b {
		return squirrel.Expr("torrents_metadata.completed_at < 'infinity'")
	}

	return squirrel.Expr("torrents_metadata.completed_at == 'infinity'")
}

func MetadataQueryHidden(b bool) squirrel.Sqlizer {
	if b {
		return squirrel.Expr("torrents_metadata.hidden_at < 'infinity'")
	}

	return squirrel.Expr("torrents_metadata.hidden_at = 'infinity'")
}

func MetadataQueryMimetypes(mimes ...string) squirrel.Sqlizer {
	return squirrelx.In("torrents_metadata.mimetype", mimes...)
}

func MetadataQueryNotTombstoned() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.tombstoned_at = 'infinity'")
}

func MetadataQueryNotPaused() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.paused_at = 'infinity'")
}

func MetadataQueryNeedsVerification() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.verify_at < NOW()")
}

func MetadataQuerySeeding() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.seeding")
}

func MetadataQueryHasTracker() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.tracker != ''")
}

func MetadataQueryNeedsAnnounce() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.next_announce_at < NOW()")
}

func MetadataQueryAnnounceable() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.next_announce_at < 'infinity'")
}

func MetadataQueryNeedsKnownMediaID() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.known_media_id = 'FFFFFFFF-FFFF-FFFF-FFFF-FFFFFFFFFFFF'")
}

func MetadataQueryMediaArchive() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.mimetype = ?", mimex.RetrovibedMediaArchive)
}

func MetadataQueryNotMediaArchive() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.mimetype != ?", mimex.RetrovibedMediaArchive)
}

func MetadataQueryNeural() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.mimetype = ?", mimex.RetrovibedNeural)
}

func MetadataQueryNotNeural() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.mimetype != ?", mimex.RetrovibedNeural)
}

func MetadataQueryDiscoverySearch() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.mimetype = ?", mimex.RetrovibedDiscoverySearch)
}

func MetadataQueryNotDiscoverySearch() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.mimetype != ?", mimex.RetrovibedDiscoverySearch)
}

func MetadataQueryPublishModule() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.mimetype = ?", mimex.RetrovibedPublishModule)
}

func MetadataQueryNotPublishModule() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.mimetype != ?", mimex.RetrovibedPublishModule)
}

func MetadataQueryCommunityModule() squirrel.Sqlizer {
	return squirrel.Eq{"torrents_metadata.mimetype": mimex.RetrovibedModuleCommunity}
}

func MetadataQueryCreatedAfter(ts time.Time) squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.created_at BETWEEN ? AND NOW()", timex.RFC3339NanoMin(ts))
}

func MetadataQueryNotImported() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.imported_at = 'infinity'")
}

func MetadataQueryNotHidden() squirrel.Sqlizer {
	return squirrel.Expr("torrents_metadata.hidden_at = 'infinity'")
}

func MetadataSearch(ctx context.Context, q sqlx.Queryer, b squirrel.SelectBuilder) MetadataScanner {
	return NewMetadataScannerStatic(b.RunWith(q).QueryContext(ctx))
}

func MetadataSearchBuilder() squirrel.SelectBuilder {
	return squirrelx.PSQL.Select(sqlx.Columns(MetadataScannerStaticColumns)...).From("torrents_metadata")
}

func Verify(ctx context.Context, t torrent.Torrent) error {
	log.Println("verify initiated", t.Metadata().DisplayName)
	defer log.Println("verify completed", t.Metadata().DisplayName, spew.Sdump(t.Stats()))
	return torrent.Verify(ctx, t)
}

// clears out data from storage and resets any torrent data to zero.
func Reset(ctx context.Context, q sqlx.Queryer, vfs fsx.Virtual, md *Metadata) (err error) {
	mediavfs := fsx.DirVirtual(vfs.Path(rootenv.MediaDirName))
	torrentvfs := fsx.DirVirtual(vfs.Path(rootenv.TorrentDirName))

	log.Println("removing torrent initiated", md.ID, int160.FromBytes(md.Infohash).String())
	defer log.Println("removing torrent completed", md.ID, int160.FromBytes(md.Infohash).String())

	if err = sqlx.Discard(sqlx.Scan(library.MetadataTombstoneByTorrentID(ctx, q, md.ID))); err != nil {
		return err
	}

	if err = MetadataResetByID(ctx, q, md.ID).Scan(md); err != nil {
		return err
	}

	ls := sqlx.Scan(library.MetadataSearch(ctx, q, library.MetadataSearchBuilder().Where(
		library.MetadataQueryByTorrentID(md.ID),
	)))

	for lmd := range ls.Iter() {
		log.Println("removing library content", lmd.ID)
		if err = os.RemoveAll(mediavfs.Path(lmd.ID)); err != nil {
			return err
		}
	}

	matches, err := fs.Glob(os.DirFS(torrentvfs.Path()), int160.FromBytes(md.Infohash).String()+"*")
	if err != nil {
		return err
	}

	for _, m := range matches {
		// the torrent file is the source of the torrent's metadata (info, trackers, webseeds),
		// none of which can be recovered from peers, keep it so the torrent can start again.
		if strings.HasSuffix(m, TorrentSuffix) {
			continue
		}

		p := torrentvfs.Path(m)
		log.Println("removing torrent content", m, "->", p)
		if err = os.RemoveAll(p); err != nil {
			return err
		}
	}

	return nil
}

// NewResumableMetadata builds the torrent metadata used to start the torrent for md.
//
// every place that starts a torrent must build its metadata with this function. the first
// start of a torrent determines its info, later starts only merge the display name and
// trackers, so any variance between callers changes the torrent depending on who won the race.
func NewResumableMetadata(vfs fsx.Virtual, tstore storage.ClientImpl, md Metadata, trackers []string) (torrent.Metadata, error) {
	id := metainfo.Hash(md.Infohash)

	return torrent.New(
		id,
		torrent.OptionStorage(tstore),
		torrent.OptionTrackers(md.Tracker),
		torrentx.OptionInfoFromFile(vfs.Path(rootenv.TorrentDirName, fmt.Sprintf("%s.torrent", id))),
		torrent.OptionPublicTrackers(md.Private, trackers...),
		torrent.OptionDisplayName(md.Description),
	)
}

// Resume starts the torrent on the client and, when it was newly added, runs the download
// to completion in the background. whoever adds a torrent to the client is responsible for
// running DownloadInto (it is what marks the metadata completed), so callers that find the
// torrent already running (added == false) must not start it again.
func Resume(ctx context.Context, q sqlx.Queryer, vfs fsx.Virtual, mc library.QueryCleaner, tclient *torrent.Client, tstore storage.ClientImpl, md Metadata, pub *asyncx.Wakeup, trackers []string, options ...torrent.Tuner) (dl torrent.Torrent, added bool, err error) {
	t, err := NewResumableMetadata(vfs, tstore, md, trackers)
	if err != nil {
		return nil, false, errorsx.Wrapf(err, "unable to create metadata from %s - %s", md.ID, md.Description)
	}

	if dl, added, err = tclient.Start(t, options...); err != nil {
		return nil, false, errorsx.Wrapf(err, "unable to start download %s - %s", md.ID, md.Description)
	}

	if !added {
		return dl, false, nil
	}

	// DownloadInto updates the metadata as it makes progress, so it is given its own copy
	// to avoid racing with the caller's use of md.
	go func(md Metadata) {
		log.Println("running download into", md.ID, md.Description)
		err := DownloadInto(ctx, q, vfs, mc, &md, dl, md5.New(), pub)
		if err == nil {
			return
		}

		log.Println(errorsx.Wrap(err, "download failed"))

		// shutdown or reload cancels ctx, the download is resumed by the next start so only
		// record failures that happen while the daemon is still running.
		if ctx.Err() != nil {
			return
		}

		// the download is dead (idle unload, import failure), stop the torrent so anything watching it,
		// such as the frontend's websocket, fails and restarts the download. the row is left untouched
		// so it is not treated as paused.
		errorsx.Log(errorsx.Wrap(tclient.Stop(t), "unable to stop failed download"))
	}(md)

	return dl, true, nil
}

func DownloadInto(ctx context.Context, q sqlx.Queryer, vfs fsx.Virtual, mc library.QueryCleaner, md *Metadata, t torrent.Torrent, dst io.Writer, pub *asyncx.Wakeup, options ...torrent.Tuner) (err error) {
	pctx, done := context.WithCancel(ctx)
	defer done()

	// update the progress.
	go DownloadProgress(pctx, q, md, t)

	mediavfs := fsx.DirVirtual(vfs.Path(rootenv.MediaDirName))
	torrentvfs := fsx.DirVirtual(vfs.Path(rootenv.TorrentDirName))
	bcache, err := blockcache.NewDirectoryCache(torrentvfs.Path(int160.FromBytes(md.Infohash).String()))
	if err != nil {
		return err
	}

	// just copying as we receive data to block until done.
	if _, err = torrent.DownloadInto(ctx, dst, t, torrent.TuneAnnounceUntilComplete, torrent.TuneNewConns, langx.ComposeErr(options...)); err != nil {
		return errorsx.Wrap(err, "download failed")
	}

	log.Println("content transfer to library initiated", t.Metadata().ID.String())
	defer log.Println("content transfer to library completed", t.Metadata().ID.String())

	archive, op := detectImportStrategy(t, bcache, torrentvfs, mediavfs)
	identifier := library.NewKnownIdentifier(q, mc)

	for tx, cause := range library.ImportFilesystem(ctx, op, archive, ".") {
		if cause != nil {
			log.Println("import failed", cause)
			err = errorsx.Compact(err, cause)
			continue
		}

		fallback := GenerateDescription(tx.Path, md)
		_, desc, auto, cause := identifier.Describe(ctx, tx.Mimetype.String(), IdentificationInput(md, tx.Path), fallback)
		if cause != nil {
			log.Println("unable to identify", tx.Path, cause)
		}
		log.Println("------------------------------------------- cleaned", desc, "->", md.Description, tx.Path)

		lmd := library.NewMetadata(
			md5x.FormatUUID(tx.MD5),
			library.MetadataOptionDescription(desc),
			library.MetadataOptionAutoDescription(auto),
			library.MetadataOptionBytes(tx.Bytes),
			library.MetadataOptionOffset(tx.Offset),
			library.MetadataOptionTorrentID(md.ID),
			library.MetadataOptionKnownMediaID(md.KnownMediaID),
			library.MetadataOptionMimetype(tx.Mimetype.String()),
			library.MetadataOptionEncryptionSeed(md.EncryptionSeed),
			library.MetadataOptionArchivable(md.Archivable),
			library.MetadataOptionHidden(md.HiddenAt.Before(time.Now())),
		)

		if err := library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd); err != nil {
			return errorsx.Wrap(err, "unable to record library metadata")
		}

		log.Println("new library content", lmd.ID, lmd.Description, lmd.TorrentID)
	}

	if err != nil {
		return errorsx.Wrap(err, "failed to transfer files into library")
	}

	stats := t.Stats()
	bytes := uint64(0)
	if i := t.Info(); i != nil {
		bytes = uint64(i.TotalLength())
	}

	log.Println("download stats", spew.Sdump(stats))
	if err := MetadataCompleteByID(ctx, q, md.ID, 0, bytes, uint64(stats.Downloaded), uint64(stats.Downloaded)).Scan(md); err != nil {
		return errorsx.Wrap(err, "unable to mark completed")
	}

	pub.Broadcast()

	return nil
}

func DescriptionFromPath(md *Metadata, path string) string {
	tmp := filepath.Base(path)
	if tmp == hex.EncodeToString(md.Infohash) {
		return ""
	}

	if tmp == md.Description {
		return ""
	}

	return tmp
}

// IdentificationInput is "{torrent name}\u00a0{file name}", the form the cleaner reads.
// A non-breaking space survives stringsx.CompactWhitespace and displays as a space.
func IdentificationInput(md *Metadata, path string) string {
	const separator = "\u00a0"

	// only the separator may be a non-breaking space.
	name := stringsx.CompactWhitespace(strings.ReplaceAll(md.Description, separator, " "))
	file := stringsx.CompactWhitespace(strings.ReplaceAll(DescriptionFromPath(md, path), separator, " "))

	// trims the separator when either part is missing.
	return strings.TrimSpace(stringsx.Join(separator, name, file))
}

func DownloadProgress(ctx context.Context, q sqlx.Queryer, md *Metadata, dl torrent.Torrent) {
	var (
		statsfreq = envx.Duration(1*time.Minute, env.TorrentDownloadStats)
		sub       pubsub.Subscription
	)

	log.Println("monitoring download progress initiated", md.ID, md.Description, md.Tracker, statsfreq)
	defer log.Println("monitoring download progress completed", md.ID, md.Description, md.Tracker)

	// Revisit once resume is working.
	if err := dl.Tune(torrent.TuneSubscribe(&sub)); err != nil {
		log.Println("unable to subscribe", err)
		return
	}
	defer sub.Close()

	statst := time.NewTicker(statsfreq)
	l := rate.NewLimiter(rate.Every(time.Second), 1)

	for {
		select {
		case <-statst.C:
			stats := dl.Stats()
			info := dl.Info()

			log.Printf(
				"%s - %s - %s: info(%t) %s\n", md.ID, hex.EncodeToString(md.Infohash), md.Description, info != nil, stats,
			)

			if err := dl.Tune(torrent.TuneNewConns); err != nil {
				log.Println("unable to request new connections", err)
				continue
			}

			current := uint64(stats.Downloaded)
			if md.Available == current || info == nil {
				continue
			}

			uctx, done := context.WithTimeout(context.Background(), time.Second)
			if err := MetadataProgressByID(uctx, q, md.ID, uint16(stats.ActivePeers), uint64(info.TotalLength()), current, current).Scan(md); err != nil {
				done()
				log.Println("failed to update progress", err)
			}
			done()
		case evt, ok := <-sub.Values:
			// the subscription closes when the torrent is stopped, nothing more to monitor.
			if !ok {
				return
			}

			switch evt.(type) {
			case torrent.TorrentComplete:
				// when torrent is complete should should trigger emit a final event.
			default:
				if !l.Allow() {
					continue
				}
			}

			stats := dl.Stats()
			info := dl.Info()
			current := uint64(stats.Downloaded)
			if md.Available == current || info == nil {
				continue
			}

			statst.Reset(statsfreq)

			log.Printf(
				"progress %s - %s - %s: info(%t) %s\n", md.ID, hex.EncodeToString(md.Infohash), md.Description, true, stats,
			)

			if err := MetadataProgressByID(ctx, q, md.ID, uint16(stats.ActivePeers), uint64(info.TotalLength()), current, current).Scan(md); err != nil {
				log.Println("failed to update progress", err)
			}
		case <-ctx.Done():
			return
		}
	}
}

func detectBluray(archive fs.StatFS) error {
	_, err := archive.Stat("BDMV/index.bdmv")
	if err == nil {
		return nil
	}

	return errors.ErrUnsupported
}

func detectDVD(archive fs.StatFS) error {
	_, err := archive.Stat("VIDEO_TS/VIDEO_TS.IFO")
	if err == nil {
		return nil
	}

	return errors.ErrUnsupported
}

func detectImportStrategy(md torrent.Torrent, bcache *blockcache.DirCache, srcvfs, vfs fsx.Virtual) (fs.StatFS, library.ImportOp) {
	id := md.Metadata().ID
	archive := blockcache.TorrentFilesystem(bcache, md.Info())

	if detectBluray(archive) == nil {
		return blockcache.TorrentSingleFile(bcache, md.Info()), ImportSymlink(id, srcvfs, vfs)
	}

	if detectDVD(archive) == nil {
		return blockcache.TorrentSingleFile(bcache, md.Info()), ImportSymlink(id, srcvfs, vfs)
	}

	return archive, ImportSymlink(id, srcvfs, vfs)
}

func ImportSymlink(id int160.T, srcvfs, vfs fsx.Virtual) library.ImportOp {
	critical := &sync.Mutex{}
	return func(ctx context.Context, root fs.StatFS, path string) (*library.Transfered, error) {
		tx, err := library.TransferedFromPath(root, path)
		if err != nil {
			return nil, err
		}

		src, err := root.Open(path)
		if err != nil {
			return nil, err
		}
		defer src.Close()

		if n, ok := src.(*blockcache.File); ok {
			tx.Offset = n.Offset
		}

		if n, err := io.Copy(tx.MD5, src); err != nil {
			return nil, err
		} else {
			tx.Bytes = uint64(n)
		}

		uid := md5x.FormatUUID(tx.MD5)

		critical.Lock()
		defer critical.Unlock()
		if err := os.Remove(vfs.Path(uid)); fsx.IgnoreIsNotExist(err) != nil {
			return nil, errorsx.Wrap(err, "unable to ensure symlink destination is available")
		}

		if err := os.Symlink(srcvfs.Path(id.String()), vfs.Path(uid)); err != nil {
			return nil, errorsx.Wrapf(err, "unable to symlink to original location: %s -> %s", srcvfs.Path(id.String()), vfs.Path(uid))
		}

		log.Printf("symlinked: %s -> %s\n", srcvfs.Path(id.String()), vfs.Path(uid))

		return tx, nil
	}
}

// GenerateDescription names a file from the torrent and file names alone.
func GenerateDescription(path string, md *Metadata) string {
	pathdesc := DescriptionFromPath(md, path)
	metadesc := md.Description

	n := stringsx.FirstDiff(metadesc, pathdesc)
	// small ratio to determine if the metadata desc is repeated within the filename.
	// improvements to this should happen upstream in the cleaning functions.
	if r := float64(float64(n) / float64(len(metadesc))); r > 0.4 {
		return stringsx.CompactWhitespace(pathdesc)
	}

	return stringsx.CompactWhitespace(stringsx.Join(" ", md.Description, pathdesc))
}
