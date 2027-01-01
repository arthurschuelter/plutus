-- +goose Up
-- Treasure (Tesouro Direto) is an allocation group of its own, apart from
-- fixed income. ETFs that hold only government bonds count toward it.
ALTER TABLE assets DROP CONSTRAINT assets_exposure_check;
ALTER TABLE assets ADD CONSTRAINT assets_exposure_check
  CHECK (exposure IN ('stocks', 'fiis', 'fixed_income', 'treasure', 'international', 'crypto'));

UPDATE assets SET exposure = 'treasure'
  WHERE type = 'etf' AND UPPER(symbol) IN ('AUPO11', 'IMAB11', 'IRFM11', 'LFTS11', 'B5P211', 'IB5M11');

-- +goose Down
UPDATE assets SET exposure = 'fixed_income' WHERE exposure = 'treasure';
ALTER TABLE assets DROP CONSTRAINT assets_exposure_check;
ALTER TABLE assets ADD CONSTRAINT assets_exposure_check
  CHECK (exposure IN ('stocks', 'fiis', 'fixed_income', 'international', 'crypto'));
