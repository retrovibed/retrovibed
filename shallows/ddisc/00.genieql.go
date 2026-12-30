//go:build genieql.generate
// +build genieql.generate

package ddisc

import (
	"context"
	"time"

	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
)

func Discovered(
	gql genieql.Structure,
) {
	gql.From(
		gql.Table("ddisc_media"),
	)
}

func DiscoveredScanner(
	gql genieql.Scanner,
	pattern func(i Discovered),
) {
	gql.ColumnNamePrefix("ddisc_media.")
}

func DiscoveredInsertWithDefaults(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a Discovered) NewDiscoveredScannerStaticRow,
) {
	// private is whatever the caller most recently wrote - not sticky.
	// NewDiscoveredFromImport defaults every unresolved candidate to
	// private, and ddisc.DownloadInto overwrites it with the real
	// value once the torrent's info dict is actually fetched, so a plain
	// overwrite here is what lets that correction take effect.
	gql.Into("ddisc_media").Default("created_at", "updated_at", "released_at", "next_check_at").Conflict("ON CONFLICT (id) DO UPDATE SET updated_at = DEFAULT, title = COALESCE(NULLIF(EXCLUDED.title, ''), ddisc_media.title), uri = COALESCE(NULLIF(EXCLUDED.uri, ''), ddisc_media.uri), infohash = EXCLUDED.infohash, policy_rank = EXCLUDED.policy_rank, policy_rejection = EXCLUDED.policy_rejection, private = EXCLUDED.private, acquisition_state = GREATEST(ddisc_media.acquisition_state, EXCLUDED.acquisition_state), cache_ttl = COALESCE(NULLIF(EXCLUDED.cache_ttl, INTERVAL '0 second'), ddisc_media.cache_ttl)")
}

func DiscoveredFindByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewDiscoveredScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + DiscoveredScannerStaticColumns + ` FROM ddisc_media WHERE "id" = {id}`)
}

func DiscoveredDeleteByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewDiscoveredScannerStaticRow,
) {
	gql = gql.Query(`DELETE FROM ddisc_media WHERE "id" = {id} RETURNING ` + DiscoveredScannerStaticColumns)
}

// DiscoveredTombstoneDownloading tombstones the media being downloaded from the torrent, so its download is never resumed.
func DiscoveredTombstoneDownloading(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, infohash []byte) NewDiscoveredScannerStatic,
) {
	gql = gql.Query(`UPDATE ddisc_media SET updated_at = NOW(), tombstoned_at = NOW() WHERE infohash = {infohash} AND acquisition_state = 3 RETURNING ` + DiscoveredScannerStaticColumns)
}

func DiscoveredFindByNextCheckAt(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer) NewDiscoveredScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + DiscoveredScannerStaticColumns + ` ddisc_media ORDER BY "next_check_at" ASC LIMIT 1`)
}

func DiscoveredIndexed(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, disc Discovered) NewDiscoveredScannerStaticRow,
) {
	gql = gql.Query(`UPDATE ddisc_media SET updated_at = NOW(), next_check_at = 'infinity', known_media_id = {disc.KnownMediaID}, mimetype = {disc.Mimetype}, category = {disc.Category}, acquisition_state = {disc.AcquisitionState} WHERE id = {disc.ID} RETURNING ` + DiscoveredScannerStaticColumns)
}

func DiscoveredCooldown(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a Discovered) NewDiscoveredScannerStaticRow,
) {
	gql.Into("ddisc_media").Default("created_at", "updated_at", "tombstoned_at", "released_at", "next_check_at", "policy_rank", "policy_rejection").Conflict("ON CONFLICT (id) DO UPDATE SET updated_at = DEFAULT, attempts = EXCLUDED.attempts + 1, next_check_at = NOW() + least(to_minutes(CAST(EXCLUDED.attempts AS INT)*2), to_hours(24)), policy_rank = DEFAULT, policy_rejection = DEFAULT, private = ddisc_media.private OR EXCLUDED.private")
}

func DiscoveredSinceSync(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, sync string) NewDiscoveredScannerStatic,
) {
	gql = gql.Query(`SELECT ` + DiscoveredScannerStaticColumns + ` FROM ddisc_media WHERE sync_uid > {sync} AND known_media_id IN ('FFFFFFFF-FFFF-FFFF-FFFF-FFFFFFFFFFFF'::uuid, '00000000-0000-0000-0000-000000000000'::uuid) AND private = false ORDER BY "sync_uid" ASC`)
}

func DiscoveredPartitionSync(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, sync, partition string) NewDiscoveredScannerStatic,
) {
	gql = gql.Query(`SELECT ` + DiscoveredScannerStaticColumns + ` FROM ddisc_media WHERE sync_uid > {sync} AND partition = {partition} AND private = false ORDER BY "sync_uid" ASC`)
}

func DiscoveredByKnownID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, kid string) NewDiscoveredScannerStatic,
) {
	gql = gql.Query(`SELECT ` + DiscoveredScannerStaticColumns + ` FROM ddisc_media WHERE known_media_id = {kid} AND private = false`)
}

// DiscoveredRank persists the result of running a ranking Policy against a
// Discovered row: its computed health, policy_rank, and policy_rejection.
func DiscoveredRank(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string, health uint32, rank uint16, rejection string) NewDiscoveredScannerStaticRow,
) {
	gql = gql.Query(`UPDATE ddisc_media SET updated_at = NOW(), health = {health}, policy_rank = {rank}, policy_rejection = {rejection} WHERE "id" = {id} RETURNING ` + DiscoveredScannerStaticColumns)
}

func Locate(
	gql genieql.Structure,
) {
	gql.From(
		gql.Table("ddisc_locate"),
	)
}

func LocateScanner(
	gql genieql.Scanner,
	pattern func(i Locate),
) {
	gql.ColumnNamePrefix("ddisc_locate.")
}

func LocateInsertWithDefaults(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a Locate) NewLocateScannerStaticRow,
) {
	gql.Into("ddisc_locate").Default("created_at", "updated_at", "tombstoned_at", "located_torrent_id", "attempts", "next_check_at").Conflict(
		"ON CONFLICT (id) DO UPDATE SET updated_at = NOW(), tombstoned_at = EXCLUDED.tombstoned_at, located_torrent_id = EXCLUDED.located_torrent_id, adult = EXCLUDED.adult, autodownload = EXCLUDED.autodownload, attempts = GREATEST(ddisc_locate.attempts, EXCLUDED.attempts), next_check_at = EXCLUDED.next_check_at",
	)
}

func LocateFindByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewLocateScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + LocateScannerStaticColumns + ` FROM ddisc_locate WHERE "id" = {id}`)
}

func LocateDeleteByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewLocateScannerStaticRow,
) {
	gql = gql.Query(`DELETE FROM ddisc_locate WHERE "id" = {id} RETURNING ` + LocateScannerStaticColumns)
}

// LocateRetry clears the tombstone and cooldown so the request is picked up
// on the daemon's next pass, optionally resetting the backoff attempts.
func LocateRetry(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string, resetAttempts bool) NewLocateScannerStaticRow,
) {
	gql = gql.Query(`UPDATE ddisc_locate SET updated_at = NOW(), tombstoned_at = 'infinity', next_check_at = NOW(), attempts = CASE WHEN {resetAttempts} THEN 0 ELSE attempts END WHERE "id" = {id} RETURNING ` + LocateScannerStaticColumns)
}

// LocateLocated records which torrent was picked for this request. Does not
// close the request out - a better candidate may still show up later.
func LocateLocated(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id, tid string) NewLocateScannerStaticRow,
) {
	gql = gql.Query(`UPDATE ddisc_locate SET updated_at = NOW(), located_torrent_id = {tid} WHERE "id" = {id} RETURNING ` + LocateScannerStaticColumns)
}

// LocateCompleted tombstones the request once its located torrent has
// actually finished downloading (not merely been picked/initiated).
func LocateCompleted(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewLocateScannerStaticRow,
) {
	gql = gql.Query(`UPDATE ddisc_locate SET updated_at = NOW(), tombstoned_at = NOW() WHERE "id" = {id} RETURNING ` + LocateScannerStaticColumns)
}

// LocateCooldown prevents frequent attempts by blocking with a cooldown.
func LocateCooldown(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string, nextAt time.Time) NewLocateScannerStaticRow,
) {
	gql = gql.Query(`UPDATE ddisc_locate SET updated_at = NOW(), attempts = attempts + 1, next_check_at = {nextAt} WHERE "id" = {id} RETURNING ` + LocateScannerStaticColumns)
}

func SearchQueue(
	gql genieql.Structure,
) {
	gql.From(
		gql.Table("ddisc_search_queue"),
	)
}

func SearchQueueScanner(
	gql genieql.Scanner,
	pattern func(i SearchQueue),
) {
	gql.ColumnNamePrefix("ddisc_search_queue.")
}

// SearchQueueEnqueue records a known_media_id as needing external search
// plugin discovery. Idempotent: re-enqueuing an already-pending id just
// touches updated_at.
func SearchQueueEnqueue(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a SearchQueue) NewSearchQueueScannerStaticRow,
) {
	gql.Into("ddisc_search_queue").Default("id", "created_at", "updated_at", "next_check_at", "attempts").Conflict("ON CONFLICT (known_media_id) DO UPDATE SET updated_at = NOW()")
}

func SearchQueuePending(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer) NewSearchQueueScannerStatic,
) {
	gql = gql.Query(`SELECT ` + SearchQueueScannerStaticColumns + ` FROM ddisc_search_queue WHERE next_check_at <= NOW() LIMIT 32`)
}

// SearchQueueResolve removes a known_media_id from the queue once at least
// one Discovered row has been persisted for it.
func SearchQueueResolve(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, kid string) NewSearchQueueScannerStaticRow,
) {
	gql = gql.Query(`DELETE FROM ddisc_search_queue WHERE "known_media_id" = {kid} RETURNING ` + SearchQueueScannerStaticColumns)
}

// SearchQueueCooldown bumps attempts and pushes next_check_at out after a
// drain attempt found nothing, same backoff shape as DiscoveredCooldown.
func SearchQueueCooldown(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, kid string) NewSearchQueueScannerStaticRow,
) {
	gql = gql.Query(`UPDATE ddisc_search_queue SET updated_at = NOW(), attempts = attempts + 1, next_check_at = NOW() + least(to_minutes(CAST(attempts AS INT)*2), to_hours(24)) WHERE "known_media_id" = {kid} RETURNING ` + SearchQueueScannerStaticColumns)
}

// SearchQueuePurge deletes entries older than maxAge (measured from
// created_at) that have never resolved, so the queue doesn't grow unbounded
// with known-media-ids no plugin will ever find.
func SearchQueuePurge(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, maxAge time.Duration) NewSearchQueueScannerStatic,
) {
	gql = gql.Query(`DELETE FROM ddisc_search_queue WHERE created_at <= NOW() - to_seconds(CAST({maxAge} AS BIGINT) / 1000000000) RETURNING ` + SearchQueueScannerStaticColumns)
}

func RecommendationDefaults(
	gql genieql.Structure,
) {
	gql.From(
		gql.Table("ddisc_recommendation_defaults"),
	)
}

func RecommendationDefaultsScanner(
	gql genieql.Scanner,
	pattern func(i RecommendationDefaults),
) {
	gql.ColumnNamePrefix("ddisc_recommendation_defaults.")
}

func RecommendationDefaultsInsertWithDefaults(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a RecommendationDefaults) NewRecommendationDefaultsScannerStaticRow,
) {
	gql.Into("ddisc_recommendation_defaults").Default("id", "created_at", "updated_at").Conflict("ON CONFLICT (profile_id) DO UPDATE SET language = EXCLUDED.language, adult = EXCLUDED.adult, rlimit = EXCLUDED.rlimit, updated_at = DEFAULT")
}

func RecommendationDefaultsFindByProfileID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, pid string) NewRecommendationDefaultsScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + RecommendationDefaultsScannerStaticColumns + ` FROM ddisc_recommendation_defaults WHERE "profile_id" = {pid}`)
}
