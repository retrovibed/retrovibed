-- +goose Up
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_published_content_community_library;
ALTER TABLE published_content ADD COLUMN lineage_id UUID DEFAULT '00000000-0000-0000-0000-000000000000';
UPDATE published_content SET lineage_id = DEFAULT;
COMMIT;
BEGIN;
ALTER TABLE published_content ALTER COLUMN lineage_id SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_published_content_community_library ON published_content(community_id, library_id);
-- not unique: duckdb has no partial indexes, so a unique index would also cover tombstoned rows.
CREATE INDEX IF NOT EXISTS idx_published_content_community_lineage ON published_content(community_id, lineage_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_published_content_community_lineage;
ALTER TABLE published_content DROP COLUMN IF EXISTS lineage_id;
-- +goose StatementEnd
