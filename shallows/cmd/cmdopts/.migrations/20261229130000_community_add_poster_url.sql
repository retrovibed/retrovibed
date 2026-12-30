-- +goose Up
-- +goose StatementBegin
ALTER TABLE community ADD COLUMN IF NOT EXISTS poster_url TEXT DEFAULT '';
-- +goose StatementEnd
-- +goose StatementBegin
COMMIT; BEGIN;
ALTER TABLE community ALTER COLUMN poster_url SET NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE community DROP COLUMN IF EXISTS poster_url;
-- +goose StatementEnd
