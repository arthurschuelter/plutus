-- +goose Up
-- When the price was fetched from the market quote provider. NULL for prices
-- that did not come from it (set by hand or seeded from a purchase).
ALTER TABLE asset_prices ADD COLUMN fetched_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE asset_prices DROP COLUMN fetched_at;
