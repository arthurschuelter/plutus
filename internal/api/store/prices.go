package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/arthurschuelter/plutus/internal/api/cache"
)

// QuotedSymbols lists the symbols of exchange-listed assets, the ones a
// market quote provider can price. Fixed-income assets are left out.
func (s *Store) QuotedSymbols(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT UPPER(TRIM(symbol))
		FROM assets
		WHERE exchange = 'B3' AND TRIM(symbol) <> ''
		ORDER BY 1`)
	if err != nil {
		return nil, fmt.Errorf("query quoted symbols: %w", err)
	}
	defer func() { _ = rows.Close() }()

	symbols := make([]string, 0)
	for rows.Next() {
		var symbol string
		if err := rows.Scan(&symbol); err != nil {
			return nil, fmt.Errorf("scan quoted symbol: %w", err)
		}
		symbols = append(symbols, symbol)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate quoted symbols: %w", err)
	}
	return symbols, nil
}

// SavePrices stores each quote as date's close for the matching B3 asset,
// replacing a price already stored for that day.
func (s *Store) SavePrices(ctx context.Context, date time.Time, quotes []cache.Symbol) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin save prices: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, quote := range quotes {
		symbol := strings.ToUpper(strings.TrimSpace(quote.Name))
		if symbol == "" || quote.Price <= 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO asset_prices (asset_id, price_date, close)
			SELECT id, $2, $3 FROM assets
			WHERE exchange = 'B3' AND UPPER(TRIM(symbol)) = $1
			ON CONFLICT (asset_id, price_date) DO UPDATE SET close = EXCLUDED.close`,
			symbol, date, quote.Price,
		); err != nil {
			return fmt.Errorf("save price for %s: %w", symbol, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit prices: %w", err)
	}
	return nil
}
