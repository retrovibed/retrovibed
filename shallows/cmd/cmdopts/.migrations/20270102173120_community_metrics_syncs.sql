-- +goose Up
-- +goose StatementBegin
-- the indexes are dropped while the column is renamed, duckdb won't alter a table they depend on.
DROP INDEX IF EXISTS idx_community_metrics_community_id;
DROP INDEX IF EXISTS idx_community_metrics_period;
ALTER TABLE community_metrics RENAME COLUMN subscribers TO syncs;
CREATE INDEX idx_community_metrics_community_id ON community_metrics(community_id);
CREATE INDEX idx_community_metrics_period ON community_metrics(period_start, period_end);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_community_metrics_community_id;
DROP INDEX IF EXISTS idx_community_metrics_period;
ALTER TABLE community_metrics RENAME COLUMN syncs TO subscribers;
CREATE INDEX idx_community_metrics_community_id ON community_metrics(community_id);
CREATE INDEX idx_community_metrics_period ON community_metrics(period_start, period_end);
-- +goose StatementEnd
