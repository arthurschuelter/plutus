-- +goose Up
ALTER TABLE users
  ADD COLUMN profile TEXT NOT NULL DEFAULT 'balanced'
  CHECK (profile IN ('conservative', 'balanced', 'aggressive'));

-- +goose Down
ALTER TABLE users DROP COLUMN profile;
