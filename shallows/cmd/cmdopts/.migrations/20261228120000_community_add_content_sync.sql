-- +goose Up
-- +goose StatementBegin
-- how far back from now content is automatically downloaded. the default is the longest whole hour
-- duration golang can represent, meaning everything.
ALTER TABLE community ADD COLUMN IF NOT EXISTS autodownload_window INTERVAL DEFAULT INTERVAL '2562047 hours';
-- +goose StatementEnd
-- +goose StatementBegin
COMMIT; BEGIN;
ALTER TABLE community ALTER COLUMN autodownload_window SET NOT NULL;
-- +goose StatementEnd
-- +goose StatementBegin
-- how long downloaded media is kept, zero keeps it until deleted.
ALTER TABLE community ADD COLUMN IF NOT EXISTS cache_ttl INTERVAL DEFAULT INTERVAL '0 second';
-- +goose StatementEnd
-- +goose StatementBegin
COMMIT; BEGIN;
ALTER TABLE community ALTER COLUMN cache_ttl SET NOT NULL;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE community ADD COLUMN IF NOT EXISTS next_content_at TIMESTAMPTZ DEFAULT '-infinity';
-- +goose StatementEnd
-- +goose StatementBegin
COMMIT; BEGIN;
ALTER TABLE community ALTER COLUMN next_content_at SET NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE community DROP COLUMN IF EXISTS next_content_at;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE community DROP COLUMN IF EXISTS cache_ttl;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE community DROP COLUMN IF EXISTS autodownload_window;
-- +goose StatementEnd
