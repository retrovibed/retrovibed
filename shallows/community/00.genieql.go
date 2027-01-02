//go:build genieql.generate
// +build genieql.generate

package community

import (
	"context"
	"time"

	genieql "github.com/james-lawrence/genieql/ginterp"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
)

func PublishedContent(gql genieql.Structure) {
	gql.From(
		gql.Table("published_content"),
	)
}

func PublishedContentScanner(gql genieql.Scanner, pattern func(i PublishedContent)) {
	gql.ColumnNamePrefix("published_content.")
}

func IDScanner(gql genieql.Scanner, pattern func(i string)) {}

func PublishedContentInsertWithDefaults(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a PublishedContent) NewPublishedContentScannerStaticRow,
) {
	gql.Into("published_content").Default("id", "created_at", "updated_at", "tombstoned_at", "failed_at").Conflict("ON CONFLICT (community_id, library_id) DO UPDATE SET uri = COALESCE(NULLIF(EXCLUDED.uri, ''), published_content.uri), contentmime = EXCLUDED.contentmime, known_media_id = EXCLUDED.known_media_id, publish_mode = EXCLUDED.publish_mode, oauth_google_id = EXCLUDED.oauth_google_id, lineage_id = EXCLUDED.lineage_id, bytes = EXCLUDED.bytes, published_at = COALESCE(NULLIF(published_at, 'infinity'), EXCLUDED.published_at), tombstoned_at = DEFAULT, failed_at = DEFAULT, updated_at = DEFAULT")
}

// PublishedContentSyncWithID stores content using the provided id and updates the existing row
// when it is already known. content published from this device takes the id deeppool assigned it,
// so it is updated in place when it syncs back. the earliest tombstone wins
// (infinity means live), so a tombstone is never undone by a sync.
func PublishedContentSyncWithID(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a PublishedContent) NewPublishedContentScannerStaticRow,
) {
	gql.Into("published_content").Default("created_at", "updated_at", "tombstoned_at", "failed_at").Conflict("ON CONFLICT (id) DO UPDATE SET uri = COALESCE(NULLIF(EXCLUDED.uri, ''), published_content.uri), contentmime = EXCLUDED.contentmime, title = EXCLUDED.title, description = EXCLUDED.description, mimetype = EXCLUDED.mimetype, known_media_id = EXCLUDED.known_media_id, oauth_google_id = EXCLUDED.oauth_google_id, lineage_id = EXCLUDED.lineage_id, bytes = EXCLUDED.bytes, published_at = COALESCE(NULLIF(published_content.published_at, 'infinity'), EXCLUDED.published_at), tombstoned_at = LEAST(published_content.tombstoned_at, EXCLUDED.tombstoned_at), updated_at = DEFAULT")
}

func PublishedContentFindByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewPublishedContentScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + PublishedContentScannerStaticColumns + ` FROM published_content WHERE "id" = {id}`)
}

func PublishedContentFindByURI(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, uri string) NewPublishedContentScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + PublishedContentScannerStaticColumns + ` FROM published_content WHERE "uri" = {uri}`)
}

func PublishedContentSearchByURIPrefix(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, prefix string) NewPublishedContentScannerStatic,
) {
	gql = gql.Query(`SELECT ` + PublishedContentScannerStaticColumns + ` FROM published_content WHERE "uri" LIKE {prefix}`)
}

func PublishedContentDeleteByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewPublishedContentScannerStaticRow,
) {
	gql = gql.Query(`DELETE FROM published_content WHERE "id" = {id} RETURNING ` + PublishedContentScannerStaticColumns)
}

func PublishedContentFindByLibraryID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, libraryID string) NewPublishedContentScannerStatic,
) {
	gql = gql.Query(`SELECT ` + PublishedContentScannerStaticColumns + ` FROM published_content WHERE "library_id" = {libraryID}`)
}

// PublishedContentUpdateID moves content to the id deeppool assigned when it was published.
// a deletion made while the upload was in flight is cleared, deeppool only knows the new id
// so the content has to be deleted again.
func PublishedContentUpdateID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string, assigned string) NewPublishedContentScannerStaticRow,
) {
	gql = gql.Query(`UPDATE published_content SET "id" = {assigned}, tombstoned_at = 'infinity', updated_at = now() WHERE "id" = {id} RETURNING ` + PublishedContentScannerStaticColumns)
}

func PublishedContentUpdatePublishedAt(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string, publishedAt time.Time) NewPublishedContentScannerStaticRow,
) {
	gql = gql.Query(`UPDATE published_content SET published_at = {publishedAt}, failed_at = 'infinity', updated_at = now() WHERE id = {id} RETURNING ` + PublishedContentScannerStaticColumns)
}

func PublishedContentUpdateFailedAt(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string, failedAt time.Time) NewPublishedContentScannerStaticRow,
) {
	gql = gql.Query(`UPDATE published_content SET failed_at = {failedAt}, updated_at = now() WHERE id = {id} RETURNING ` + PublishedContentScannerStaticColumns)
}

func PublishedContentTombstone(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewPublishedContentScannerStaticRow,
) {
	gql = gql.Query(`UPDATE published_content SET tombstoned_at = now(), updated_at = now() WHERE id = {id} RETURNING ` + PublishedContentScannerStaticColumns)
}

// PublishedContentTombstoneSuperseded tombstones every other live entry in the
// lineage, returning them so the caller can propagate the tombstones. the nil
// lineage means content has none, and never supersedes or is superseded.
func PublishedContentTombstoneSuperseded(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, communityID string, lineageID string, id string) NewPublishedContentScannerStatic,
) {
	gql = gql.Query(`UPDATE published_content SET tombstoned_at = now(), updated_at = now() WHERE "community_id" = {communityID} AND "lineage_id" = {lineageID} AND "lineage_id" != '00000000-0000-0000-0000-000000000000' AND "id" != {id} AND tombstoned_at = 'infinity' RETURNING ` + PublishedContentScannerStaticColumns)
}

func PublishedContentFindByPendingSync(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer) NewPublishedContentScannerStatic,
) {
	gql = gql.Query(`SELECT ` + PublishedContentScannerStaticColumns + ` FROM published_content WHERE published_at >= 'infinity' AND tombstoned_at = 'infinity'`)
}

func PublishedContentFindByCommunityIDForFeed(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, communityID string) NewPublishedContentScannerStatic,
) {
	gql = gql.Query(`SELECT ` + PublishedContentScannerStaticColumns + ` FROM published_content WHERE "community_id" = {communityID} AND publish_mode > 0 AND published_at < 'infinity' AND tombstoned_at = 'infinity' ORDER BY published_at DESC`)
}

func PublishedContentUpdateURI(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string, uri string) NewPublishedContentScannerStaticRow,
) {
	gql = gql.Query(`UPDATE published_content SET uri = {uri}, updated_at = now() WHERE id = {id} RETURNING ` + PublishedContentScannerStaticColumns)
}

func CommunityMetric(gql genieql.Structure) {
	gql.From(
		gql.Table("community_metrics"),
	)
}

func CommunityMetricScanner(gql genieql.Scanner, pattern func(i CommunityMetric)) {
	gql.ColumnNamePrefix("community_metrics.")
}

func CommunityMetricInsertWithDefaults(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a CommunityMetric) NewCommunityMetricScannerStaticRow,
) {
	gql.Into("community_metrics").Default("id", "created_at", "updated_at").Conflict("ON CONFLICT (community_id, period_start) DO UPDATE SET updated_at = DEFAULT, subscribers = GREATEST(community_metrics.subscribers, EXCLUDED.subscribers)")
}

func CommunityMetricFindByCommunityIDAndPeriod(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, communityID string, periodStart, periodEnd time.Time) NewCommunityMetricScannerStatic,
) {
	gql = gql.Query(`SELECT ` + CommunityMetricScannerStaticColumns + ` FROM community_metrics WHERE community_id = {communityID} AND period_start >= {periodStart} AND period_start <= {periodEnd} ORDER BY period_start DESC`)
}

func PublishedCASMetric(gql genieql.Structure) {
	gql.From(
		gql.Table("published_cas_metrics"),
	)
}

func PublishedCASMetricScanner(gql genieql.Scanner, pattern func(i PublishedCASMetric)) {
	gql.ColumnNamePrefix("published_cas_metrics.")
}

func PublishedCASMetricInsertWithDefaults(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a PublishedCASMetric) NewPublishedCASMetricScannerStaticRow,
) {
	gql.Into("published_cas_metrics").Default("id", "created_at", "updated_at").Conflict("ON CONFLICT (published_content_id, period_start) DO UPDATE SET updated_at = DEFAULT, archivers = EXCLUDED.archivers, bytes = EXCLUDED.bytes, revenue = EXCLUDED.revenue")
}

func PublishedCASMetricFindByCommunityIDAndPeriod(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, communityID string, periodStart, periodEnd time.Time) NewPublishedCASMetricScannerStatic,
) {
	gql = gql.Query(`SELECT ` + PublishedCASMetricScannerStaticColumns + ` FROM published_cas_metrics JOIN published_content ON published_cas_metrics.published_content_id = published_content.id WHERE published_content.community_id = {communityID} AND published_cas_metrics.period_start >= {periodStart} AND published_cas_metrics.period_start <= {periodEnd} ORDER BY published_cas_metrics.period_start DESC`)
}

func Community(gql genieql.Structure) {
	gql.From(
		gql.Table("community"),
	)
}

func CommunityScanner(gql genieql.Scanner, pattern func(i Community)) {
	gql.ColumnNamePrefix("community.")
}

// genres and the poster are only known to this device, when empty the ones already recorded are kept. the autodownload window and
// cache ttl only apply when the community is created.
func CommunityInsertWithDefaults(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a Community) NewCommunityScannerStaticRow,
) {
	gql.Into("community").Default("created_at", "updated_at", "sync_feed_at", "subscribed_at", "next_content_at").Conflict("ON CONFLICT (id) DO UPDATE SET updated_at = DEFAULT, account_id = EXCLUDED.account_id, mimetype = EXCLUDED.mimetype, domain = EXCLUDED.domain, description = EXCLUDED.description, entropy = EXCLUDED.entropy, bytes = EXCLUDED.bytes, default_publish_mode = EXCLUDED.default_publish_mode, hidden = EXCLUDED.hidden, url = EXCLUDED.url, adult = EXCLUDED.adult, default_ttl = EXCLUDED.default_ttl, default_language = EXCLUDED.default_language, auto_download = EXCLUDED.auto_download, next_sync_at = EXCLUDED.next_sync_at, genres = COALESCE(NULLIF(EXCLUDED.genres, '00000000-0000-0000-0000-000000000000'), community.genres), poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), community.poster_url), sync_cursor_published_content = GREATEST(sync_cursor_published_content, EXCLUDED.sync_cursor_published_content)")
}

func CommunityFindByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, cid string) NewCommunityScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + CommunityScannerStaticColumns + ` FROM community WHERE id = {cid}`)
}

// CommunityUpdateFromFeed records what the feed of a custom community says about it.
func CommunityUpdateFromFeed(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, c Community) NewCommunityScannerStaticRow,
) {
	gql = gql.Query(`UPDATE community SET genres = {c.Genres}, poster_url = {c.PosterURL}, entropy = {c.Entropy}, updated_at = now() WHERE id = {c.ID} RETURNING ` + CommunityScannerStaticColumns)
}

func CommunityDeleteByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, cid string) NewCommunityScannerStaticRow,
) {
	gql = gql.Query(`DELETE FROM community WHERE id = {cid} RETURNING ` + CommunityScannerStaticColumns)
}

func CommunityUpdateNextSyncAt(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, c Community) NewCommunityScannerStaticRow,
) {
	gql.Into("community").Default("created_at", "updated_at", "auto_download", "account_id", "sync_cursor_published_content", "subscribed_at", "genres", "autodownload_window", "cache_ttl", "poster_url", "next_content_at", "sync_mimetype").Conflict("ON CONFLICT (id) DO UPDATE SET updated_at = DEFAULT, next_sync_at = EXCLUDED.next_sync_at")
}

func CommunityUpdateNextContentAt(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, c Community) NewCommunityScannerStaticRow,
) {
	gql = gql.Query(`UPDATE community SET next_content_at = {c.NextContentAt}, updated_at = now() WHERE id = {c.ID} RETURNING ` + CommunityScannerStaticColumns)
}

func CommunitySubscribe(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, cid string) NewCommunityScannerStaticRow,
) {
	gql = gql.Query(`UPDATE community SET subscribed_at = now(), next_content_at = '-infinity', updated_at = now() WHERE id = {cid} RETURNING ` + CommunityScannerStaticColumns)
}

func CommunityUnsubscribe(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, cid string) NewCommunityScannerStaticRow,
) {
	gql = gql.Query(`UPDATE community SET subscribed_at = 'infinity', updated_at = now() WHERE id = {cid} RETURNING ` + CommunityScannerStaticColumns)
}

func CommunityUpsertAutoDownload(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a Community) NewCommunityScannerStaticRow,
) {
	gql.Into("community").Default("created_at", "updated_at", "sync_feed_at", "next_sync_at", "account_id", "sync_cursor_published_content", "subscribed_at", "genres", "autodownload_window", "cache_ttl", "poster_url", "next_content_at", "sync_mimetype").Conflict("ON CONFLICT (id) DO UPDATE SET updated_at = DEFAULT, auto_download = EXCLUDED.auto_download")
}

func CommunityRequestFeedSync(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a Community) NewCommunityScannerStaticRow,
) {
	gql.Into("community").Default("created_at", "updated_at", "next_sync_at", "auto_download", "account_id", "sync_cursor_published_content", "subscribed_at", "genres", "autodownload_window", "cache_ttl", "poster_url", "next_content_at", "sync_mimetype").Conflict("ON CONFLICT (id) DO UPDATE SET updated_at = DEFAULT, sync_feed_at = EXCLUDED.sync_feed_at")
}

func CommunityLookupFeedSyncRequests(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer) NewCommunityScannerStatic,
) {
	gql = gql.Query(`SELECT ` + CommunityScannerStaticColumns + ` FROM community WHERE sync_feed_at < NOW()`)
}

func CommunityRequestFeedSyncCompleted(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, cid string) NewCommunityScannerStaticRow,
) {
	gql = gql.Query(`UPDATE community SET sync_feed_at = DEFAULT, updated_at = NOW() WHERE id = {cid} RETURNING ` + CommunityScannerStaticColumns)
}

func CommunitySyncState(gql genieql.Structure) {
	gql.From(
		gql.Table("community_sync_state"),
	)
}

func CommunitySyncStateScanner(gql genieql.Scanner, pattern func(i CommunitySyncState)) {
	gql.ColumnNamePrefix("community_sync_state.")
}

func CommunitySyncStateInsertWithDefaults(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a CommunitySyncState) NewCommunitySyncStateScannerStaticRow,
) {
	gql.Into("community_sync_state").Default("id", "created_at", "updated_at", "sync_feed_at").Conflict("ON CONFLICT (community_id) DO UPDATE SET updated_at = DEFAULT, last_sync_at = EXCLUDED.last_sync_at")
}

func CommunitySyncStateFindByCommunityID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, communityID string) NewCommunitySyncStateScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + CommunitySyncStateScannerStaticColumns + ` FROM community_sync_state WHERE community_id = {communityID}`)
}

func CommunitySyncStateRequestFeedSync(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a CommunitySyncState) NewCommunitySyncStateScannerStaticRow,
) {
	gql.Into("community_sync_state").Default("id", "created_at", "updated_at", "last_sync_at").Conflict("ON CONFLICT (community_id) DO UPDATE SET updated_at = DEFAULT, sync_feed_at = EXCLUDED.sync_feed_at")
}

func CommunitySyncStateLookupFeedSyncRequests(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer) NewCommunitySyncStateScannerStatic,
) {
	gql = gql.Query(`SELECT ` + CommunitySyncStateScannerStaticColumns + ` FROM community_sync_state WHERE sync_feed_at < NOW()`)
}

func CommunitySyncStateRequestFeedSyncCompleted(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, cid string) NewCommunitySyncStateScannerStaticRow,
) {
	gql = gql.Query(`UPDATE community_sync_state SET sync_feed_at = DEFAULT, updated_at = NOW() WHERE community_id = {cid} RETURNING ` + CommunitySubscriptionScannerStaticColumns)
}

func CommunitySubscription(gql genieql.Structure) {
	gql.From(
		gql.Table("community_subscription"),
	)
}

func CommunitySubscriptionScanner(gql genieql.Scanner, pattern func(i CommunitySubscription)) {
	gql.ColumnNamePrefix("community_subscription.")
}

func CommunitySubscriptionInsertWithDefaults(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a CommunitySubscription) NewCommunitySubscriptionScannerStaticRow,
) {
	gql.Into("community_subscription").Default("id", "created_at", "updated_at").Conflict("ON CONFLICT (community_id) DO UPDATE SET updated_at = DEFAULT, auto_download = EXCLUDED.auto_download")
}

func CommunitySubscriptionFindByCommunityID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, communityID string) NewCommunitySubscriptionScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + CommunitySubscriptionScannerStaticColumns + ` FROM community_subscription WHERE community_id = {communityID}`)
}

func CommunitySubscriptionDeleteByCommunityID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, communityID string) NewCommunitySubscriptionScannerStaticRow,
) {
	gql = gql.Query(`DELETE FROM community_subscription WHERE community_id = {communityID} RETURNING ` + CommunitySubscriptionScannerStaticColumns)
}

func CommunitySubscriptionFindAll(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer) NewCommunitySubscriptionScannerStatic,
) {
	gql = gql.Query(`SELECT ` + CommunitySubscriptionScannerStaticColumns + ` FROM community_subscription ORDER BY created_at DESC`)
}

func CommunitySubscriptionUpdateLastSyncAt(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, communityID string, lastSyncAt time.Time) NewCommunitySubscriptionScannerStaticRow,
) {
	gql = gql.Query(`UPDATE community_subscription SET last_sync_at = {lastSyncAt}, updated_at = now() WHERE community_id = {communityID} RETURNING ` + CommunitySubscriptionScannerStaticColumns)
}

func OAuth2Google(gql genieql.Structure) {
	gql.From(
		gql.Table("oauth2_google"),
	)
}

func OAuth2GoogleScanner(gql genieql.Scanner, pattern func(i OAuth2Google)) {
	gql.ColumnNamePrefix("oauth2_google.")
}

func OAuth2GoogleInsertWithDefaults(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a OAuth2Google) NewOAuth2GoogleScannerStaticRow,
) {
	gql.Into("oauth2_google").Default("id", "created_at", "updated_at").Conflict("ON CONFLICT (id) DO UPDATE SET access_token = EXCLUDED.access_token, refresh_token = EXCLUDED.refresh_token, token_type = EXCLUDED.token_type, expiry = EXCLUDED.expiry, scopes = EXCLUDED.scopes, updated_at = DEFAULT")
}

func OAuth2GoogleFindByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewOAuth2GoogleScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + OAuth2GoogleScannerStaticColumns + ` FROM oauth2_google WHERE "id" = {id}`)
}

func OAuth2GoogleFindFirst(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer) NewOAuth2GoogleScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + OAuth2GoogleScannerStaticColumns + ` FROM oauth2_google LIMIT 1`)
}

func OAuth2GoogleDeleteAll(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer) NewOAuth2GoogleScannerStaticRow,
) {
	gql = gql.Query(`DELETE FROM oauth2_google RETURNING ` + OAuth2GoogleScannerStaticColumns)
}

func PluginPublisher(gql genieql.Structure) {
	gql.From(
		gql.Table("plugin_publishers"),
	)
}

func PluginPublisherScanner(gql genieql.Scanner, pattern func(i PluginPublisher)) {
	gql.ColumnNamePrefix("plugin_publishers.")
}

func PluginPublisherInsertWithDefaults(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a PluginPublisher) NewPluginPublisherScannerStaticRow,
) {
	// on conflict the stored description and mimetype win outright: an insert
	// only ever labels a row it creates, and PluginPublisherUpdateByID is the
	// single path that relabels one afterwards. the reconcile in
	// PublishPluginImport upserts every installed module on every pass and
	// derives its label from the filename - a clone is a symlink under a stem
	// that can never equal its own id, so anything else here would overwrite
	// what an operator typed with that stem on the very next pass.
	gql.Into("plugin_publishers").Default("created_at", "updated_at").Conflict("ON CONFLICT (id) DO UPDATE SET updated_at = DEFAULT, path = EXCLUDED.path, description = plugin_publishers.description, mimetype = plugin_publishers.mimetype")
}

func PluginPublisherFindByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewPluginPublisherScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + PluginPublisherScannerStaticColumns + ` FROM plugin_publishers WHERE "id" = {id}`)
}

func PluginPublisherFindAll(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer) NewPluginPublisherScannerStatic,
) {
	gql = gql.Query(`SELECT ` + PluginPublisherScannerStaticColumns + ` FROM plugin_publishers ORDER BY created_at DESC`)
}

// PluginPublisherUpdateByID records the columns an operator owns. id and path
// describe what is installed on disk and are derived from it, so they are not
// among them - the catalog follows the filesystem, never the other way around.
func PluginPublisherUpdateByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string, a PluginPublisher) NewPluginPublisherScannerStaticRow,
) {
	gql = gql.Query(`UPDATE plugin_publishers SET updated_at = NOW(), description = {a.Description}, mimetype = {a.Mimetype} WHERE id = {id} RETURNING ` + PluginPublisherScannerStaticColumns)
}

func PluginPublisherDeleteByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewPluginPublisherScannerStaticRow,
) {
	gql = gql.Query(`DELETE FROM plugin_publishers WHERE "id" = {id} RETURNING ` + PluginPublisherScannerStaticColumns)
}

func CommunityPublisher(gql genieql.Structure) {
	gql.From(
		gql.Table("community_publisher"),
	)
}

func CommunityPublisherScanner(gql genieql.Scanner, pattern func(i CommunityPublisher)) {
	gql.ColumnNamePrefix("community_publisher.")
}

func CommunityPublisherInsertWithDefaults(
	gql genieql.Insert,
	pattern func(ctx context.Context, q sqlx.Queryer, a CommunityPublisher) NewCommunityPublisherScannerStaticRow,
) {
	gql.Into("community_publisher").Default("created_at", "updated_at").Conflict("ON CONFLICT (community_id, publisher_id) DO UPDATE SET updated_at = DEFAULT, template_title = EXCLUDED.template_title, template_description = EXCLUDED.template_description")
}

func CommunityPublisherFindByCommunityID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, communityID string) NewCommunityPublisherScannerStatic,
) {
	gql = gql.Query(`SELECT ` + CommunityPublisherScannerStaticColumns + ` FROM community_publisher WHERE "community_id" = {communityID}`)
}

func CommunityPublisherFindByCommunityAndPublisherID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, cid, pid string) NewCommunityPublisherScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + CommunityPublisherScannerStaticColumns + ` FROM community_publisher WHERE "community_id" = {cid} AND "publisher_id" = {pid}`)
}

func CommunityPublisherFindByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewCommunityPublisherScannerStaticRow,
) {
	gql = gql.Query(`SELECT ` + CommunityPublisherScannerStaticColumns + ` FROM community_publisher WHERE "id" = {id}`)
}

func CommunityPublisherDeleteByID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, id string) NewCommunityPublisherScannerStaticRow,
) {
	gql = gql.Query(`DELETE FROM community_publisher WHERE "id" = {id} RETURNING ` + CommunityPublisherScannerStaticColumns)
}

// CommunityPublisherDeleteByPublisherID forgets a plugin everywhere it was
// enabled. uninstalling a module leaves nothing to publish through, and a
// selection pointing at a plugin that is gone only surfaces as a failed lookup
// on every subsequent publish.
func CommunityPublisherDeleteByPublisherID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, publisherID string) NewCommunityPublisherScannerStatic,
) {
	gql = gql.Query(`DELETE FROM community_publisher WHERE "publisher_id" = {publisherID} RETURNING ` + CommunityPublisherScannerStaticColumns)
}

func CommunityFindByAccountID(
	gql genieql.Function,
	pattern func(ctx context.Context, q sqlx.Queryer, accountID string) NewCommunityScannerStatic,
) {
	gql = gql.Query(`SELECT ` + CommunityScannerStaticColumns + ` FROM community WHERE "account_id" = {accountID}`)
}
