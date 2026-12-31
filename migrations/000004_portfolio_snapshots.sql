-- +goose Up
CREATE TABLE portfolio_snapshots (
  user_id        BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  snapshot_date  DATE NOT NULL,
  value          NUMERIC(28,10) NOT NULL,
  contributed    NUMERIC(28,10) NOT NULL,
  recorded_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, snapshot_date)
);

-- +goose Down
DROP TABLE IF EXISTS portfolio_snapshots;
