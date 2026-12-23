package store

import (
	"context"
	"fmt"

	"github.com/arthurschuelter/plutus/internal/portfolio"
)

// UpdateUserProfile links a user to an investor profile and returns the
// updated user. An empty userID resolves to the first user in the database.
func (s *Store) UpdateUserProfile(ctx context.Context, userID string, profile portfolio.Profile) (portfolio.User, error) {
	if !portfolio.ValidProfile(profile) {
		return portfolio.User{}, portfolio.ErrInvalidProfile
	}
	uid, err := s.resolveUserID(ctx, userID)
	if err != nil {
		return portfolio.User{}, err
	}
	if _, err := s.db.ExecContext(ctx,
		"UPDATE users SET profile = $1 WHERE id = $2", string(profile), uid,
	); err != nil {
		return portfolio.User{}, fmt.Errorf("update user profile: %w", err)
	}

	var (
		id            int64
		email, stored string
	)
	if err := s.db.QueryRowContext(ctx,
		"SELECT id, email, profile FROM users WHERE id = $1", uid,
	).Scan(&id, &email, &stored); err != nil {
		return portfolio.User{}, fmt.Errorf("query updated user: %w", err)
	}
	return portfolio.User{
		ID:      fmt.Sprintf("%d", id),
		Name:    email,
		Profile: portfolio.NormalizeProfile(portfolio.Profile(stored)),
	}, nil
}
