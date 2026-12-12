-- +goose Up
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_published_content_community_library;
DROP INDEX IF EXISTS idx_published_content_community_lineage;
-- infinity means the item has not failed to sync.
ALTER TABLE published_content ADD COLUMN failed_at TIMESTAMPTZ DEFAULT 'infinity';
UPDATE published_content SET failed_at = DEFAULT;
COMMIT;
BEGIN;
ALTER TABLE published_content ALTER COLUMN failed_at SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_published_content_community_library ON published_content(community_id, library_id);
CREATE INDEX IF NOT EXISTS idx_published_content_community_lineage ON published_content(community_id, lineage_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_published_content_community_library;
DROP INDEX IF EXISTS idx_published_content_community_lineage;
ALTER TABLE published_content DROP COLUMN IF EXISTS failed_at;
CREATE UNIQUE INDEX IF NOT EXISTS idx_published_content_community_library ON published_content(community_id, library_id);
CREATE INDEX IF NOT EXISTS idx_published_content_community_lineage ON published_content(community_id, lineage_id);
-- +goose StatementEnd
