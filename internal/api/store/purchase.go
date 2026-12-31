package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/arthurschuelter/plutus/internal/portfolio"
)

const defaultCurrency = "BRL"

// AddAsset records a purchase for the user and returns the asset bought and
// the user's updated holdings. The asset may be new to the user, held
// already, or new to the database; a new asset needs purchase.Type. A user
// without a portfolio gets one. An asset with no stored price is given the
// purchase's unit price, so it is valued until a market quote arrives.
func (s *Store) AddAsset(ctx context.Context, userID string, purchase portfolio.AssetPurchase) (portfolio.KnownAsset, []portfolio.Asset, error) {
	if !purchase.Valid() {
		return portfolio.KnownAsset{}, nil, portfolio.ErrInvalidPurchase
	}
	uid, err := s.resolveUserID(ctx, userID)
	if err != nil {
		return portfolio.KnownAsset{}, nil, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return portfolio.KnownAsset{}, nil, fmt.Errorf("begin purchase: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	portfolioID, err := ensurePortfolio(ctx, tx, uid)
	if err != nil {
		return portfolio.KnownAsset{}, nil, err
	}
	assetID, asset, err := ensureAsset(ctx, tx, purchase)
	if err != nil {
		return portfolio.KnownAsset{}, nil, err
	}

	now := time.Now()
	price := purchase.UnitPrice()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO transactions (portfolio_id, asset_id, type, quantity, price, fee, executed_at)
		VALUES ($1, $2, 'buy', $3, $4, 0, $5)`,
		portfolioID, assetID, float64(purchase.Quantity), price, now,
	); err != nil {
		return portfolio.KnownAsset{}, nil, fmt.Errorf("insert purchase: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO asset_prices (asset_id, price_date, close)
		SELECT $1, $2, $3
		WHERE NOT EXISTS (SELECT 1 FROM asset_prices WHERE asset_id = $1)`,
		assetID, time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC), price,
	); err != nil {
		return portfolio.KnownAsset{}, nil, fmt.Errorf("seed price: %w", err)
	}
	if err := tx.QueryRowContext(ctx, `
		SELECT close::double precision FROM asset_prices
		WHERE asset_id = $1 ORDER BY price_date DESC LIMIT 1`, assetID,
	).Scan(&asset.Price); err != nil {
		return portfolio.KnownAsset{}, nil, fmt.Errorf("query price: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return portfolio.KnownAsset{}, nil, fmt.Errorf("commit purchase: %w", err)
	}

	assets, err := s.Assets(ctx, userID)
	if err != nil {
		return portfolio.KnownAsset{}, nil, err
	}
	return asset, assets, nil
}

// ensurePortfolio returns the user's first portfolio, creating one when the
// user has none.
func ensurePortfolio(ctx context.Context, tx *sql.Tx, uid int64) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx,
		"SELECT id FROM portfolios WHERE user_id = $1 ORDER BY id LIMIT 1", uid,
	).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("resolve portfolio: %w", err)
	}
	if err := tx.QueryRowContext(ctx,
		"INSERT INTO portfolios (user_id, name, base_currency) VALUES ($1, 'Main', $2) RETURNING id",
		uid, defaultCurrency,
	).Scan(&id); err != nil {
		return 0, fmt.Errorf("create portfolio: %w", err)
	}
	return id, nil
}

// ensureAsset finds the purchased asset by symbol, preferring a listed (B3)
// one, or creates it from purchase.Type when the database does not know it.
func ensureAsset(ctx context.Context, tx *sql.Tx, purchase portfolio.AssetPurchase) (int64, portfolio.KnownAsset, error) {
	var (
		id                      int64
		symbol, exchange, aType string
		currency, exposure      string
	)
	err := tx.QueryRowContext(ctx, `
		SELECT id, symbol, exchange, type, currency, COALESCE(exposure, '') FROM assets
		WHERE UPPER(TRIM(symbol)) = UPPER(TRIM($1))
		ORDER BY (exchange = 'B3') DESC, id LIMIT 1`, purchase.Symbol,
	).Scan(&id, &symbol, &exchange, &aType, &currency, &exposure)
	switch {
	case err == nil:
		return id, knownAsset(symbol, exchange, aType, currency, exposure, 0), nil
	case !errors.Is(err, sql.ErrNoRows):
		return 0, portfolio.KnownAsset{}, fmt.Errorf("find asset: %w", err)
	}

	aType = strings.ToLower(strings.TrimSpace(purchase.Type))
	exchange, ok := portfolio.ExchangeForType(aType)
	if !ok {
		return 0, portfolio.KnownAsset{}, portfolio.ErrAssetTypeRequired
	}
	// Only an ETF stores its exposure; every other type derives it.
	var storedExposure sql.NullString
	if aType == string(portfolio.ClassETF) {
		if !portfolio.ValidAllocationGroup(purchase.Exposure) {
			return 0, portfolio.KnownAsset{}, portfolio.ErrExposureRequired
		}
		storedExposure = sql.NullString{String: string(purchase.Exposure), Valid: true}
	}
	symbol = strings.TrimSpace(purchase.Symbol)
	if exchange != portfolio.ExchangeFixed {
		symbol = portfolio.PriceKey(symbol)
	}
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO assets (symbol, exchange, type, currency, exposure) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (symbol, exchange) DO UPDATE SET symbol = EXCLUDED.symbol
		RETURNING id`,
		symbol, exchange, aType, defaultCurrency, storedExposure,
	).Scan(&id); err != nil {
		return 0, portfolio.KnownAsset{}, fmt.Errorf("create asset: %w", err)
	}
	return id, knownAsset(symbol, exchange, aType, defaultCurrency, storedExposure.String, 0), nil
}

// KnownAssets lists every asset in the database with its latest stored
// close, listed (B3) assets first, then by symbol.
func (s *Store) KnownAssets(ctx context.Context) ([]portfolio.KnownAsset, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT a.symbol, a.exchange, a.type, a.currency, COALESCE(a.exposure, ''),
		       COALESCE((
		         SELECT ap.close::double precision FROM asset_prices ap
		         WHERE ap.asset_id = a.id ORDER BY ap.price_date DESC LIMIT 1
		       ), 0)
		FROM assets a
		WHERE TRIM(a.symbol) <> ''
		ORDER BY (a.exchange = 'B3') DESC, UPPER(a.symbol)`)
	if err != nil {
		return nil, fmt.Errorf("query known assets: %w", err)
	}
	defer func() { _ = rows.Close() }()

	known := make([]portfolio.KnownAsset, 0)
	for rows.Next() {
		var (
			symbol, exchange, aType string
			currency, exposure      string
			price                   float64
		)
		if err := rows.Scan(&symbol, &exchange, &aType, &currency, &exposure, &price); err != nil {
			return nil, fmt.Errorf("scan known asset: %w", err)
		}
		known = append(known, knownAsset(symbol, exchange, aType, currency, exposure, price))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate known assets: %w", err)
	}
	return known, nil
}

func knownAsset(symbol, exchange, assetType, currency, exposure string, price float64) portfolio.KnownAsset {
	class := assetClass(assetType, exchange, currency)
	return portfolio.KnownAsset{
		Symbol:   strings.TrimSpace(symbol),
		Exchange: exchange,
		Type:     assetType,
		Class:    class,
		Price:    price,
		Exposure: exposureOf(class, exposure),
	}
}
