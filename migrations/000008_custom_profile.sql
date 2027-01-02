-- +goose Up
-- A user can set their own allocation targets: the "custom" profile. The
-- targets are kept while another profile is active, so switching back
-- restores them.
ALTER TABLE users DROP CONSTRAINT users_profile_check;
ALTER TABLE users ADD CONSTRAINT users_profile_check
  CHECK (profile IN ('conservative', 'balanced', 'aggressive', 'custom'));
ALTER TABLE users ADD COLUMN custom_targets JSONB;

-- +goose Down
UPDATE users SET profile = 'balanced' WHERE profile = 'custom';
ALTER TABLE users DROP COLUMN custom_targets;
ALTER TABLE users DROP CONSTRAINT users_profile_check;
ALTER TABLE users ADD CONSTRAINT users_profile_check
  CHECK (profile IN ('conservative', 'balanced', 'aggressive'));
