package store

import (
	"context"
	"database/sql"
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
	return scanSymbols(rows)
}

func scanSymbols(rows *sql.Rows) ([]string, error) {
	defer func() { _ = rows.Close() }()

	symbols := make([]string, 0)
	for rows.Next() {
		var symbol string
		if err := rows.Scan(&symbol); err != nil {
			return nil, fmt.Errorf("scan symbol: %w", err)
		}
		symbols = append(symbols, symbol)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate symbols: %w", err)
	}
	return symbols, nil
}

// StaleSymbols lists the quoted symbols (see QuotedSymbols) whose price was
// not fetched from the quote provider since since: never fetched, or fetched
// before it. Prices set by hand or seeded from a purchase do not count.
func (s *Store) StaleSymbols(ctx context.Context, since time.Time) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT UPPER(TRIM(a.symbol))
		FROM assets a
		WHERE a.exchange = 'B3' AND TRIM(a.symbol) <> ''
		  AND NOT EXISTS (
		    SELECT 1 FROM asset_prices ap
		    WHERE ap.asset_id = a.id AND ap.fetched_at >= $1
		  )
		ORDER BY 1`, since)
	if err != nil {
		return nil, fmt.Errorf("query stale symbols: %w", err)
	}
	return scanSymbols(rows)
}

// SavePrices stores each quote as date's close for the matching B3 asset,
// replacing a price already stored for that day, and marks it as fetched now.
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
			INSERT INTO asset_prices (asset_id, price_date, close, fetched_at)
			SELECT id, $2, $3, now() FROM assets
			WHERE exchange = 'B3' AND UPPER(TRIM(symbol)) = $1
			ON CONFLICT (asset_id, price_date)
			DO UPDATE SET close = EXCLUDED.close, fetched_at = EXCLUDED.fetched_at`,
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
