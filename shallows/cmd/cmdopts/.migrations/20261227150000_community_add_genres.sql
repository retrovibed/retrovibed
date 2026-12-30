-- +goose Up
-- +goose StatementBegin
-- the genres of the community, see ddiscapi.GenreSet. only known to this device.
ALTER TABLE community ADD COLUMN IF NOT EXISTS genres UUID DEFAULT '00000000-0000-0000-0000-000000000000';
-- +goose StatementEnd
-- +goose StatementBegin
COMMIT; BEGIN;
ALTER TABLE community ALTER COLUMN genres SET NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE community DROP COLUMN IF EXISTS genres;
-- +goose StatementEnd
