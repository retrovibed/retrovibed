-- +goose Up
-- +goose StatementBegin
ALTER TABLE library_known_media ADD COLUMN resync BOOLEAN DEFAULT false;
UPDATE library_known_media SET resync = DEFAULT;
COMMIT; BEGIN;
ALTER TABLE library_known_media ALTER COLUMN resync SET NOT NULL;
COMMENT ON COLUMN library_known_media.resync IS 'marks the record to be fetched again from its source';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE library_known_media DROP COLUMN IF EXISTS resync;
-- +goose StatementEnd
