-- +goose Up
-- +goose StatementBegin
ALTER TABLE meta_wireguard ADD COLUMN autoheal_expiry BIGINT DEFAULT 0;
UPDATE meta_wireguard SET autoheal_expiry = DEFAULT;
COMMIT; BEGIN;
ALTER TABLE meta_wireguard ALTER COLUMN autoheal_expiry SET NOT NULL;
COMMENT ON COLUMN meta_wireguard.autoheal_expiry IS 'nanoseconds (a time.Duration) autoheal waits for a handshake after a start or recovery before declaring the tunnel dead; 0 means use the built in default';

ALTER TABLE meta_wireguard ADD COLUMN autoheal_max BIGINT DEFAULT 0;
UPDATE meta_wireguard SET autoheal_max = DEFAULT;
COMMIT; BEGIN;
ALTER TABLE meta_wireguard ALTER COLUMN autoheal_max SET NOT NULL;
COMMENT ON COLUMN meta_wireguard.autoheal_max IS 'nanoseconds (a time.Duration), the cap autoheal backs off to between recoveries; 0 means use the environment default';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE meta_wireguard DROP COLUMN autoheal_max;
ALTER TABLE meta_wireguard DROP COLUMN autoheal_expiry;
-- +goose StatementEnd
