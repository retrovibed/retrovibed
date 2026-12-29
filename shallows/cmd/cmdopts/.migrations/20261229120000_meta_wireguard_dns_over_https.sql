-- +goose Up
-- +goose StatementBegin
ALTER TABLE meta_wireguard ADD COLUMN dns_over_https TEXT DEFAULT '';
UPDATE meta_wireguard SET dns_over_https = DEFAULT;
COMMIT; BEGIN;
ALTER TABLE meta_wireguard ALTER COLUMN dns_over_https SET NOT NULL;
COMMENT ON COLUMN meta_wireguard.dns_over_https IS 'url of the dns over https endpoint used to resolve hostnames inside the tunnel; empty means use the dns servers of the wireguard configuration';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE meta_wireguard DROP COLUMN dns_over_https;
-- +goose StatementEnd
