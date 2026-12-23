// Package store provides PostgreSQL persistence for the API.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the pgx database/sql driver

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

// Store reads portfolio data from PostgreSQL.
type Store struct {
	db *sql.DB
}

// Open connects to PostgreSQL using dsn and verifies the connection.
func Open(ctx context.Context, dsn string) (*Store, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &Store{db: db}, nil
}

// New wraps an existing database connection.
func New(db *sql.DB) *Store {
	return &Store{db: db}
}

// DB returns the underlying database handle.
func (s *Store) DB() *sql.DB {
	return s.db
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// Users returns the configured users. Since the schema only stores email,
// the email is exposed as the display name.
func (s *Store) Users(ctx context.Context) ([]portfolio.User, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, email, profile FROM users ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	defer func() { _ = rows.Close() }()

	users := make([]portfolio.User, 0)
	for rows.Next() {
		var (
			id      int64
			email   string
			profile string
		)
		if err := rows.Scan(&id, &email, &profile); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, portfolio.User{
			ID:      strconv.FormatInt(id, 10),
			Name:    email,
			Profile: portfolio.NormalizeProfile(portfolio.Profile(profile)),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

// Assets aggregates a user's transactions into current holdings.
// An empty userID resolves to the first user in the database.
func (s *Store) Assets(ctx context.Context, userID string) ([]portfolio.Asset, error) {
	uid, err := s.resolveUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT a.id, a.symbol, a.exchange, a.type, a.currency,
		       t.type, t.quantity::double precision,
		       COALESCE(t.price, 0)::double precision,
		       COALESCE(t.fee, 0)::double precision,
		       COALESCE(t.amount, 0)::double precision
		FROM portfolios p
		JOIN transactions t ON t.portfolio_id = p.id
		JOIN assets a ON a.id = t.asset_id
		WHERE p.user_id = $1
		ORDER BY a.id, t.executed_at, t.id`, uid)
	if err != nil {
		return nil, fmt.Errorf("query assets: %w", err)
	}
	defer func() { _ = rows.Close() }()

	holdings := make(map[int64]*holding)
	order := make([]int64, 0)
	for rows.Next() {
		var (
			assetID   int64
			symbol    string
			exchange  string
			assetType string
			currency  string
			txType    string
			quantity  float64
			price     float64
			fee       float64
			amount    float64
		)
		if err := rows.Scan(
			&assetID, &symbol, &exchange, &assetType, &currency,
			&txType, &quantity, &price, &fee, &amount,
		); err != nil {
			return nil, fmt.Errorf("scan asset: %w", err)
		}
		h, ok := holdings[assetID]
		if !ok {
			h = &holding{
				symbol:    symbol,
				exchange:  exchange,
				assetType: assetType,
				currency:  currency,
			}
			holdings[assetID] = h
			order = append(order, assetID)
		}
		applyTransaction(h, txType, quantity, price, fee, amount)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate assets: %w", err)
	}

	assets := make([]portfolio.Asset, 0, len(order))
	for _, assetID := range order {
		h := holdings[assetID]
		if h.quantity <= 0 {
			continue
		}
		quantity := int(math.Round(h.quantity))
		if quantity == 0 {
			continue
		}
		averageCost := 0.0
		if h.quantity != 0 {
			averageCost = h.cost / h.quantity
		}
		assets = append(assets, portfolio.Asset{
			Symbol:      h.symbol,
			Label:       h.symbol,
			Quantity:    quantity,
			TotalCost:   h.cost,
			AverageCost: averageCost,
			Class:       assetClass(h.assetType, h.exchange, h.currency),
		})
	}
	return assets, nil
}

func (s *Store) resolveUserID(ctx context.Context, userID string) (int64, error) {
	if strings.TrimSpace(userID) == "" {
		var id int64
		err := s.db.QueryRowContext(ctx, "SELECT id FROM users ORDER BY id LIMIT 1").Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, portfolio.ErrUserNotFound
		}
		if err != nil {
			return 0, fmt.Errorf("resolve default user: %w", err)
		}
		return id, nil
	}

	id, err := strconv.ParseInt(strings.TrimSpace(userID), 10, 64)
	if err != nil {
		return 0, portfolio.ErrUserNotFound
	}
	var exists bool
	if err := s.db.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)", id,
	).Scan(&exists); err != nil {
		return 0, fmt.Errorf("check user: %w", err)
	}
	if !exists {
		return 0, portfolio.ErrUserNotFound
	}
	return id, nil
}

// HasDailyPrices reports whether asset prices exist for date.
func (s *Store) HasDailyPrices(ctx context.Context, date time.Time) (bool, error) {
	var exists bool
	if err := s.db.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM asset_prices WHERE price_date = $1)", date,
	).Scan(&exists); err != nil {
		return false, fmt.Errorf("check daily prices: %w", err)
	}
	return exists, nil
}

// SaveDailyPrices stores one close price per asset for date.
func (s *Store) SaveDailyPrices(ctx context.Context, date time.Time, symbols []cache.Symbol) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin daily prices: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, symbol := range symbols {
		name := strings.ToUpper(strings.TrimSpace(symbol.Name))
		if name == "" {
			continue
		}
		assetID, err := upsertAsset(ctx, tx, name)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO asset_prices (asset_id, price_date, close)
			VALUES ($1, $2, $3)
			ON CONFLICT (asset_id, price_date) DO NOTHING`,
			assetID, date, symbol.Price,
		); err != nil {
			return fmt.Errorf("save price for %s: %w", name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit daily prices: %w", err)
	}
	return nil
}

func upsertAsset(ctx context.Context, tx *sql.Tx, symbol string) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx,
		"SELECT id FROM assets WHERE UPPER(symbol) = $1 ORDER BY id LIMIT 1", symbol,
	).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("lookup asset %s: %w", symbol, err)
	}

	assetType := inferAssetType(symbol)
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO assets (symbol, exchange, type, currency)
		VALUES ($1, 'B3', $2, 'BRL')
		ON CONFLICT (symbol, exchange) DO UPDATE SET symbol = EXCLUDED.symbol
		RETURNING id`, symbol, assetType,
	).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert asset %s: %w", symbol, err)
	}
	return id, nil
}

func inferAssetType(symbol string) string {
	switch {
	case strings.HasSuffix(symbol, "34"):
		return string(portfolio.ClassGlobal)
	case strings.HasSuffix(symbol, "11"):
		return string(portfolio.ClassETF)
	default:
		return string(portfolio.ClassStock)
	}
}

// Symbols returns the latest close price for each asset that has prices.
func (s *Store) Symbols(ctx context.Context) ([]cache.Symbol, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT UPPER(a.symbol), ap.close::double precision
		FROM assets a
		JOIN asset_prices ap ON ap.asset_id = a.id
		WHERE ap.price_date = (
			SELECT MAX(ap2.price_date)
			FROM asset_prices ap2
			WHERE ap2.asset_id = a.id
		)
		ORDER BY a.id`)
	if err != nil {
		return nil, fmt.Errorf("query symbols: %w", err)
	}
	defer func() { _ = rows.Close() }()

	symbols := make([]cache.Symbol, 0)
	for rows.Next() {
		var symbol cache.Symbol
		if err := rows.Scan(&symbol.Name, &symbol.Price); err != nil {
			return nil, fmt.Errorf("scan symbol: %w", err)
		}
		symbols = append(symbols, symbol)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate symbols: %w", err)
	}
	return symbols, nil
}

type holding struct {
	symbol    string
	exchange  string
	assetType string
	currency  string
	quantity  float64
	cost      float64
}

func applyTransaction(h *holding, txType string, quantity, price, fee, amount float64) {
	switch txType {
	case "buy":
		h.quantity += quantity
		h.cost += quantity*price + fee
	case "sell":
		if quantity >= 0 {
			return
		}
		if h.quantity <= 0 {
			h.quantity += quantity
			return
		}
		sold := math.Min(-quantity, h.quantity)
		average := h.cost / h.quantity
		h.quantity += quantity
		h.cost -= average * sold
		if h.quantity <= 0 {
			h.quantity = 0
			h.cost = 0
		}
		if h.cost < 0 {
			h.cost = 0
		}
	case "split":
		h.quantity += quantity
	case "adjust":
		h.cost += amount
		if h.cost < 0 {
			h.cost = 0
		}
	case "dividend", "fee":
	default:
		h.quantity += quantity
	}
}

func assetClass(assetType, exchange, currency string) portfolio.AssetClass {
	normalized := strings.ToLower(strings.TrimSpace(assetType))
	switch normalized {
	case "stock":
		if isBrazilianMarket(exchange, currency) {
			return portfolio.ClassStock
		}
		return portfolio.ClassGlobal
	case "stock-bdr", "bdr":
		return portfolio.ClassGlobal
	case "etf":
		return portfolio.ClassETF
	case "fii":
		return portfolio.ClassFII
	case "cdb":
		return portfolio.ClassCDB
	case "lca":
		return portfolio.ClassLCA
	case "lci":
		return portfolio.ClassLCI
	case "treasure":
		return portfolio.ClassTreasure
	case "bond", "fix", "fixed_income":
		return portfolio.ClassFix
	case "crypto":
		return portfolio.ClassCrypto
	default:
		return portfolio.AssetClass(normalized)
	}
}

func isBrazilianMarket(exchange, currency string) bool {
	if strings.EqualFold(strings.TrimSpace(currency), "BRL") {
		return true
	}
	switch strings.ToUpper(strings.TrimSpace(exchange)) {
	case "B3", "BVMF", "SAO":
		return true
	default:
		return false
	}
}
