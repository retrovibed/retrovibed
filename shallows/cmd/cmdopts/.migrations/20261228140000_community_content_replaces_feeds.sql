-- +goose Up
-- +goose StatementBegin
-- communities sync their own content, their feeds would download it a second time.
DELETE FROM torrents_feed_rss WHERE url IN (SELECT url FROM community WHERE subscribed_at < 'infinity');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
