-- +goose Up
-- +goose StatementBegin
ALTER TABLE ddisc_media ADD COLUMN IF NOT EXISTS entropy TEXT DEFAULT '';
-- +goose StatementEnd
-- +goose StatementBegin
COMMIT; BEGIN;
ALTER TABLE ddisc_media ALTER COLUMN entropy SET NOT NULL;
-- +goose StatementEnd
-- +goose StatementBegin
COMMENT ON COLUMN ddisc_media.entropy IS 'mixed into the encryption seed of the torrent, never shared with peers; empty when the source has none';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE ddisc_media DROP COLUMN IF EXISTS entropy;
-- +goose StatementEnd
