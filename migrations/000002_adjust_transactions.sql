-- +goose Up
ALTER TABLE transactions DROP CONSTRAINT IF EXISTS transactions_type_check;
ALTER TABLE transactions ADD CONSTRAINT transactions_type_check
  CHECK (type IN ('buy','sell','dividend','split','fee','adjust'));

-- +goose Down
DELETE FROM transactions WHERE type = 'adjust';
ALTER TABLE transactions DROP CONSTRAINT IF EXISTS transactions_type_check;
ALTER TABLE transactions ADD CONSTRAINT transactions_type_check
  CHECK (type IN ('buy','sell','dividend','split','fee'));
