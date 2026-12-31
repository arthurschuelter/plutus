-- +goose Up
-- What an ETF holds, for allocation: an ETF counts toward the group of its
-- underlying assets instead of a group of its own. Other asset types derive
-- their group from their type, so the column stays NULL for them.
ALTER TABLE assets ADD COLUMN exposure TEXT
  CHECK (exposure IN ('stocks', 'fiis', 'fixed_income', 'international', 'crypto'));

-- Well-known B3 ETFs. Rows that do not exist are simply not updated.
UPDATE assets SET exposure = 'stocks'
  WHERE type = 'etf' AND UPPER(symbol) IN ('BOVA11', 'BOVV11', 'BOVX11', 'SMAL11', 'DIVO11', 'BTER11', 'PIBB11');
UPDATE assets SET exposure = 'international'
  WHERE type = 'etf' AND UPPER(symbol) IN ('IVVB11', 'WRLD11', 'NASD11', 'QQQI11', 'SPXI11', 'ACWI11', 'EURP11');
UPDATE assets SET exposure = 'fixed_income'
  WHERE type = 'etf' AND UPPER(symbol) IN ('AUPO11', 'IMAB11', 'B5P211', 'FIXA11', 'IRFM11', 'LFTS11', 'IB5M11');
UPDATE assets SET exposure = 'crypto'
  WHERE type = 'etf' AND UPPER(symbol) IN ('HASH11', 'BITH11', 'QBTC11', 'ETHE11');

-- +goose Down
ALTER TABLE assets DROP COLUMN exposure;
