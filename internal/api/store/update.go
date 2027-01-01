package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/arthurschuelter/plutus/internal/portfolio"
)

// UpdateAsset applies update to a single holding and returns the user's
// updated portfolio assets. Variable income holdings record buy/sell
// transactions. Fixed income holdings update their latest price, record a
// cost-basis adjustment for average price changes, or are liquidated by
// selling the entire position.
func (s *Store) UpdateAsset(ctx context.Context, userID string, update portfolio.AssetUpdate) ([]portfolio.Asset, error) {
	uid, err := s.resolveUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	assets, err := s.Assets(ctx, userID)
	if err != nil {
		return nil, err
	}
	asset, ok := findAsset(assets, update.Symbol)
	if !ok {
		return nil, portfolio.ErrAssetNotFound
	}

	hasQuantity := update.Quantity != nil
	hasTotalCost := update.TotalCost != nil
	hasPrice := update.Price != nil
	hasAveragePrice := update.AveragePrice != nil
	hasLiquidate := update.Liquidate
	fixed := isFixedIncome(asset.Class)
	switch {
	case !hasQuantity && !hasTotalCost && !hasPrice && !hasAveragePrice && !hasLiquidate:
		return nil, portfolio.ErrInvalidAssetUpdate
	case hasLiquidate && (hasQuantity || hasTotalCost || hasPrice || hasAveragePrice):
		return nil, portfolio.ErrInvalidAssetUpdate
	case hasLiquidate && !fixed:
		return nil, portfolio.ErrInvalidAssetUpdate
	case fixed && !hasLiquidate && (hasQuantity || hasTotalCost || (!hasPrice && !hasAveragePrice)):
		return nil, portfolio.ErrInvalidAssetUpdate
	case !fixed && (hasPrice || hasAveragePrice || (!hasQuantity && !hasTotalCost)):
		return nil, portfolio.ErrInvalidAssetUpdate
	}

	portfolioID, assetID, err := s.holdingIDs(ctx, uid, asset.Symbol)
	if err != nil {
		return nil, err
	}

	if hasLiquidate {
		price, err := s.latestPrice(ctx, assetID, asset)
		if err != nil {
			return nil, err
		}
		if _, err := s.db.ExecContext(ctx, `
			INSERT INTO transactions (portfolio_id, asset_id, type, quantity, price, fee, executed_at)
			VALUES ($1, $2, 'sell', $3, $4, 0, $5)`,
			portfolioID, assetID, -asset.Quantity, price, time.Now(),
		); err != nil {
			return nil, fmt.Errorf("insert liquidation: %w", err)
		}
	}

	quantityChanged := false
	if hasQuantity {
		if *update.Quantity < 0 || (*update.Quantity > 0 && *update.Quantity < portfolio.MinQuantity) {
			return nil, portfolio.ErrInvalidAssetUpdate
		}
		delta := *update.Quantity - asset.Quantity
		if math.Abs(delta) > quantityDust {
			quantityChanged = true
			price, err := s.latestPrice(ctx, assetID, asset)
			if err != nil {
				return nil, err
			}
			txType := "buy"
			if delta < 0 {
				txType = "sell"
			}
			if _, err := s.db.ExecContext(ctx, `
				INSERT INTO transactions (portfolio_id, asset_id, type, quantity, price, fee, executed_at)
				VALUES ($1, $2, $3, $4, $5, 0, $6)`,
				portfolioID, assetID, txType, float64(delta), price, time.Now(),
			); err != nil {
				return nil, fmt.Errorf("insert transaction: %w", err)
			}
		}
	}

	if hasTotalCost {
		if *update.TotalCost < 0 {
			return nil, portfolio.ErrInvalidAssetUpdate
		}
		currentCost := asset.TotalCost
		if quantityChanged {
			updated, err := s.Assets(ctx, userID)
			if err != nil {
				return nil, err
			}
			if current, ok := findAsset(updated, update.Symbol); ok {
				currentCost = current.TotalCost
			} else if *update.TotalCost == 0 {
				currentCost = 0
			} else {
				return nil, portfolio.ErrInvalidAssetUpdate
			}
		}
		delta := *update.TotalCost - currentCost
		if math.Abs(delta) >= 0.0001 {
			if _, err := s.db.ExecContext(ctx, `
				INSERT INTO transactions (portfolio_id, asset_id, type, quantity, price, amount, fee, executed_at)
				VALUES ($1, $2, 'adjust', 0, 0, $3, 0, $4)`,
				portfolioID, assetID, delta, time.Now(),
			); err != nil {
				return nil, fmt.Errorf("insert cost adjustment: %w", err)
			}
		}
	}

	if hasPrice {
		if *update.Price < 0 {
			return nil, portfolio.ErrInvalidAssetUpdate
		}
		if err := s.saveCurrentPrice(ctx, assetID, *update.Price, time.Now()); err != nil {
			return nil, err
		}
	}

	if hasAveragePrice {
		if *update.AveragePrice < 0 {
			return nil, portfolio.ErrInvalidAssetUpdate
		}
		quantity := asset.Quantity
		if quantity <= 0 {
			quantity = 1
		}
		targetCost := *update.AveragePrice * quantity
		delta := targetCost - asset.TotalCost
		if math.Abs(delta) >= 0.0001 {
			if _, err := s.db.ExecContext(ctx, `
				INSERT INTO transactions (portfolio_id, asset_id, type, quantity, price, amount, fee, executed_at)
				VALUES ($1, $2, 'adjust', 0, 0, $3, 0, $4)`,
				portfolioID, assetID, delta, time.Now(),
			); err != nil {
				return nil, fmt.Errorf("insert adjustment: %w", err)
			}
		}
	}

	return s.Assets(ctx, userID)
}

func (s *Store) saveCurrentPrice(ctx context.Context, assetID int64, price float64, now time.Time) error {
	date := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO asset_prices (asset_id, price_date, close)
		VALUES ($1, $2, $3)
		ON CONFLICT (asset_id, price_date) DO UPDATE SET close = EXCLUDED.close`,
		assetID, date, price,
	); err != nil {
		return fmt.Errorf("save current price: %w", err)
	}
	return nil
}

func findAsset(assets []portfolio.Asset, symbol string) (portfolio.Asset, bool) {
	want := strings.TrimSpace(symbol)
	for _, asset := range assets {
		if strings.EqualFold(strings.TrimSpace(asset.Symbol), want) && want != "" {
			return asset, true
		}
		if strings.TrimSpace(asset.Symbol) == "" && strings.EqualFold(strings.TrimSpace(asset.Label), want) {
			return asset, true
		}
	}
	return portfolio.Asset{}, false
}

func (s *Store) holdingIDs(ctx context.Context, uid int64, symbol string) (portfolioID, assetID int64, err error) {
	err = s.db.QueryRowContext(ctx,
		"SELECT id FROM portfolios WHERE user_id = $1 ORDER BY id LIMIT 1", uid,
	).Scan(&portfolioID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, portfolio.ErrUserNotFound
	}
	if err != nil {
		return 0, 0, fmt.Errorf("resolve portfolio: %w", err)
	}

	err = s.db.QueryRowContext(ctx, `
		SELECT a.id
		FROM assets a
		JOIN transactions t ON t.asset_id = a.id
		WHERE t.portfolio_id = $1 AND UPPER(a.symbol) = UPPER($2)
		ORDER BY a.id LIMIT 1`, portfolioID, symbol,
	).Scan(&assetID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, portfolio.ErrAssetNotFound
	}
	if err != nil {
		return 0, 0, fmt.Errorf("resolve asset: %w", err)
	}
	return portfolioID, assetID, nil
}

func (s *Store) latestPrice(ctx context.Context, assetID int64, asset portfolio.Asset) (float64, error) {
	var price float64
	err := s.db.QueryRowContext(ctx, `
		SELECT close::double precision
		FROM asset_prices
		WHERE asset_id = $1
		ORDER BY price_date DESC
		LIMIT 1`, assetID,
	).Scan(&price)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("query latest price: %w", err)
	}
	if err == nil && price > 0 {
		return price, nil
	}
	if asset.Quantity > 0 && asset.TotalCost > 0 {
		return asset.TotalCost / asset.Quantity, nil
	}
	return 0, nil
}

func isFixedIncome(class portfolio.AssetClass) bool {
	switch class {
	case portfolio.ClassFix, portfolio.ClassCDB, portfolio.ClassLCA, portfolio.ClassLCI, portfolio.ClassTreasure:
		return true
	default:
		return false
	}
}
