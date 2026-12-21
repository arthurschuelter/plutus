-- +goose Up
CREATE TABLE users (
  id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  email       TEXT NOT NULL UNIQUE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE portfolios (
  id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id        BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name           TEXT NOT NULL,
  base_currency  CHAR(3) NOT NULL
);

CREATE TABLE assets (
  id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  symbol    TEXT NOT NULL,
  exchange  TEXT NOT NULL,
  type      TEXT NOT NULL,
  currency  CHAR(3) NOT NULL,
  UNIQUE (symbol, exchange)
);

CREATE TABLE transactions (
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  portfolio_id  BIGINT NOT NULL REFERENCES portfolios(id) ON DELETE CASCADE,
  asset_id      BIGINT NOT NULL REFERENCES assets(id),
  type          TEXT NOT NULL CHECK (type IN ('buy','sell','dividend','split','fee')),
  quantity      NUMERIC(28,10) NOT NULL,
  price         NUMERIC(28,10),
  amount        NUMERIC(28,10),
  fee           NUMERIC(28,10) NOT NULL DEFAULT 0,
  executed_at   TIMESTAMPTZ NOT NULL
);
CREATE INDEX ON transactions (portfolio_id, asset_id, executed_at);

CREATE TABLE asset_prices (
  asset_id    BIGINT NOT NULL REFERENCES assets(id),
  price_date  DATE NOT NULL,
  close       NUMERIC(28,10) NOT NULL,
  PRIMARY KEY (asset_id, price_date)
);

-- +goose Down
DROP TABLE IF EXISTS asset_prices;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS assets;
DROP TABLE IF EXISTS portfolios;
DROP TABLE IF EXISTS users;
