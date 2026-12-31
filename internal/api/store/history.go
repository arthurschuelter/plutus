package store

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/arthurschuelter/plutus/internal/portfolio"
)

// cashFlow is the part of a transaction that moves money in or out of a
// portfolio.
type cashFlow struct {
	txType   string
	quantity float64
	price    float64
	fee      float64
	amount   float64
}

// netContributions sums the money put into a portfolio: buys add what they
// cost, sales subtract their proceeds, and cost corrections add their amount.
// Dividends, standalone fees and splits move no contributed money.
func netContributions(flows []cashFlow) float64 {
	var total float64
	for _, flow := range flows {
		switch flow.txType {
		case "buy":
			total += flow.quantity*flow.price + flow.fee
		case "sell":
			total -= math.Abs(flow.quantity)*flow.price - flow.fee
		case "adjust":
			total += flow.amount
		}
	}
	return total
}

// RecordSnapshot stores today's portfolio value and net contributions for the
// user, replacing any snapshot already recorded for the same day.
func (s *Store) RecordSnapshot(ctx context.Context, userID string, now time.Time) error {
	uid, err := s.resolveUserID(ctx, userID)
	if err != nil {
		return err
	}
	assets, err := s.Assets(ctx, userID)
	if err != nil {
		return err
	}
	symbols, err := s.Symbols(ctx)
	if err != nil {
		return err
	}
	prices := make(map[string]float64, len(symbols))
	for _, symbol := range symbols {
		prices[portfolio.PriceKey(symbol.Name)] = symbol.Price
	}
	flows, err := s.cashFlows(ctx, uid)
	if err != nil {
		return err
	}

	date := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO portfolio_snapshots (user_id, snapshot_date, value, contributed, recorded_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, snapshot_date) DO UPDATE
		SET value = EXCLUDED.value, contributed = EXCLUDED.contributed, recorded_at = EXCLUDED.recorded_at`,
		uid, date, portfolio.TotalValue(assets, prices), netContributions(flows), now,
	); err != nil {
		return fmt.Errorf("save snapshot: %w", err)
	}
	return nil
}

func (s *Store) cashFlows(ctx context.Context, uid int64) ([]cashFlow, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.type, t.quantity::double precision,
		       COALESCE(t.price, 0)::double precision,
		       COALESCE(t.fee, 0)::double precision,
		       COALESCE(t.amount, 0)::double precision
		FROM portfolios p
		JOIN transactions t ON t.portfolio_id = p.id
		WHERE p.user_id = $1`, uid)
	if err != nil {
		return nil, fmt.Errorf("query cash flows: %w", err)
	}
	defer func() { _ = rows.Close() }()

	flows := make([]cashFlow, 0)
	for rows.Next() {
		var flow cashFlow
		if err := rows.Scan(&flow.txType, &flow.quantity, &flow.price, &flow.fee, &flow.amount); err != nil {
			return nil, fmt.Errorf("scan cash flow: %w", err)
		}
		flows = append(flows, flow)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate cash flows: %w", err)
	}
	return flows, nil
}

// History returns the user's daily snapshots, oldest first.
func (s *Store) History(ctx context.Context, userID string) ([]portfolio.HistoryPoint, error) {
	uid, err := s.resolveUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT snapshot_date, value::double precision, contributed::double precision
		FROM portfolio_snapshots
		WHERE user_id = $1
		ORDER BY snapshot_date`, uid)
	if err != nil {
		return nil, fmt.Errorf("query history: %w", err)
	}
	defer func() { _ = rows.Close() }()

	points := make([]portfolio.HistoryPoint, 0)
	for rows.Next() {
		var (
			date  time.Time
			point portfolio.HistoryPoint
		)
		if err := rows.Scan(&date, &point.Value, &point.Contributed); err != nil {
			return nil, fmt.Errorf("scan history: %w", err)
		}
		point.Date = date.Format(portfolio.HistoryDateLayout)
		points = append(points, point)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate history: %w", err)
	}
	return points, nil
}
