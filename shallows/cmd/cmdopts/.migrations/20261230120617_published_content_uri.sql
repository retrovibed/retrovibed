-- +goose Up
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_published_content_community_library;
DROP INDEX IF EXISTS idx_published_content_community_lineage;
ALTER TABLE published_content RENAME COLUMN magnet_uri TO uri;
-- how the uri is retrieved, the same values as ddisc_media.contentmime.
ALTER TABLE published_content ADD COLUMN contentmime TEXT DEFAULT 'application/x-bittorrent';
UPDATE published_content SET contentmime = DEFAULT;
-- how the community is synced: from deeppool, or from its rss feed.
ALTER TABLE community ADD COLUMN IF NOT EXISTS sync_mimetype TEXT DEFAULT 'application/vnd.retrovibed.community';
UPDATE community SET sync_mimetype = DEFAULT;
UPDATE community SET sync_mimetype = 'application/rss+xml', next_sync_at = '-infinity'
WHERE next_sync_at = 'infinity' AND url != '' AND url NOT LIKE '%.community.retrovibe.space%';
COMMIT;
BEGIN;
ALTER TABLE published_content ALTER COLUMN contentmime SET NOT NULL;
ALTER TABLE community ALTER COLUMN sync_mimetype SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_published_content_community_library ON published_content(community_id, library_id);
CREATE INDEX IF NOT EXISTS idx_published_content_community_lineage ON published_content(community_id, lineage_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_published_content_community_library;
DROP INDEX IF EXISTS idx_published_content_community_lineage;
ALTER TABLE published_content DROP COLUMN IF EXISTS contentmime;
ALTER TABLE published_content RENAME COLUMN uri TO magnet_uri;
ALTER TABLE community DROP COLUMN IF EXISTS sync_mimetype;
CREATE UNIQUE INDEX IF NOT EXISTS idx_published_content_community_library ON published_content(community_id, library_id);
CREATE INDEX IF NOT EXISTS idx_published_content_community_lineage ON published_content(community_id, lineage_id);
-- +goose StatementEnd
