-- +goose Up
-- +goose StatementBegin
ALTER TABLE ddisc_media ADD COLUMN IF NOT EXISTS cache_ttl INTERVAL DEFAULT INTERVAL '0 second';
-- +goose StatementEnd
-- +goose StatementBegin
COMMIT; BEGIN;
ALTER TABLE ddisc_media ALTER COLUMN cache_ttl SET NOT NULL;
-- +goose StatementEnd
-- +goose StatementBegin
COMMENT ON COLUMN ddisc_media.cache_ttl IS 'how long the media is kept once it has been downloaded; zero keeps it until deleted';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE ddisc_media DROP COLUMN IF EXISTS cache_ttl;
-- +goose StatementEnd
