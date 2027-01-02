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
	rows, err := s.db.QueryContext(ctx, "SELECT id, email, profile, custom_targets FROM users ORDER BY id")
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
			targets []byte
		)
		if err := rows.Scan(&id, &email, &profile, &targets); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		user, err := userFromRow(id, email, profile, targets)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

// Assets aggregates a user's transactions into current holdings.
// An empty userID resolves to the first user in the database.
// quantityDust is the largest remaining quantity treated as zero: decimal
// transactions summed as floats can leave a trace after selling everything.
const quantityDust = 1e-9

func (s *Store) Assets(ctx context.Context, userID string) ([]portfolio.Asset, error) {
	uid, err := s.resolveUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT a.id, a.symbol, a.exchange, a.type, a.currency, COALESCE(a.exposure, ''),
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
			exposure  string
			txType    string
			quantity  float64
			price     float64
			fee       float64
			amount    float64
		)
		if err := rows.Scan(
			&assetID, &symbol, &exchange, &assetType, &currency, &exposure,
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
				exposure:  exposure,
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
		// Sums of decimal transactions can leave dust after a full sale.
		if h.quantity <= quantityDust {
			continue
		}
		averageCost := 0.0
		if h.quantity != 0 {
			averageCost = h.cost / h.quantity
		}
		class := assetClass(h.assetType, h.exchange, h.currency)
		assets = append(assets, portfolio.Asset{
			Symbol:      h.symbol,
			Label:       h.symbol,
			Quantity:    h.quantity,
			TotalCost:   h.cost,
			AverageCost: averageCost,
			Class:       class,
			Exposure:    exposureOf(class, h.exposure),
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

// PriceUpdate describes the most recent day asset prices were stored.
type PriceUpdate struct {
	Date   time.Time
	Assets int
	// FetchedAt is when that day's newest price came from the quote
	// provider; zero when none of them did (prices set by hand or seeded).
	FetchedAt time.Time
}

// LatestPriceUpdate reports the newest price date, how many assets have a
// price on that date, and when the newest of them was fetched. ok is false
// when no prices are stored yet.
func (s *Store) LatestPriceUpdate(ctx context.Context) (update PriceUpdate, ok bool, err error) {
	var date, fetchedAt sql.NullTime
	if err := s.db.QueryRowContext(ctx, `
		SELECT price_date, COUNT(*), MAX(fetched_at)
		FROM asset_prices
		WHERE price_date = (SELECT MAX(price_date) FROM asset_prices)
		GROUP BY price_date`,
	).Scan(&date, &update.Assets, &fetchedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return PriceUpdate{}, false, nil
		}
		return PriceUpdate{}, false, fmt.Errorf("query latest price update: %w", err)
	}
	update.Date = date.Time
	if fetchedAt.Valid {
		update.FetchedAt = fetchedAt.Time
	}
	return update, date.Valid, nil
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
	exposure  string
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

// exposureOf is the allocation group an asset counts toward, or "" when it
// has none (an ETF without a known exposure).
func exposureOf(class portfolio.AssetClass, stored string) portfolio.AllocationGroup {
	group, ok := portfolio.Exposure(class, portfolio.AllocationGroup(stored))
	if !ok {
		return ""
	}
	return group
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
