-- +goose Up
-- +goose StatementBegin
ALTER TABLE library_known_media ADD COLUMN partition UUID DEFAULT '00000000-0000-0000-0000-000000000000';
UPDATE library_known_media SET partition = DEFAULT;
COMMIT; BEGIN;
ALTER TABLE library_known_media ALTER COLUMN partition SET NOT NULL;
COMMENT ON COLUMN library_known_media.partition IS 'ddisc partition of the record as reported by the deeppool golden copy; nil uuid when the record did not come from the golden copy';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE library_known_media DROP COLUMN IF EXISTS partition;
-- +goose StatementEnd
