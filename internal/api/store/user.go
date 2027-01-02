package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/arthurschuelter/plutus/internal/portfolio"
)

// UpdateUserProfile links a user to an investor profile and returns the
// updated user. Non-nil targets are validated and stored as the user's custom
// targets, whatever the profile; the custom profile without targets uses the
// stored ones and fails with ErrInvalidTargets when there are none. An empty
// userID resolves to the first user in the database.
func (s *Store) UpdateUserProfile(ctx context.Context, userID string, profile portfolio.Profile, targets portfolio.Targets) (portfolio.User, error) {
	if !portfolio.ValidProfile(profile) {
		return portfolio.User{}, portfolio.ErrInvalidProfile
	}
	var encoded []byte
	if targets != nil {
		if !portfolio.ValidTargets(targets) {
			return portfolio.User{}, portfolio.ErrInvalidTargets
		}
		var err error
		if encoded, err = json.Marshal(targets); err != nil {
			return portfolio.User{}, fmt.Errorf("encode targets: %w", err)
		}
	}
	uid, err := s.resolveUserID(ctx, userID)
	if err != nil {
		return portfolio.User{}, err
	}

	// One statement, so a custom profile never lands without targets.
	var (
		id            int64
		email, stored string
		raw           []byte
	)
	err = s.db.QueryRowContext(ctx, `
		UPDATE users
		SET profile = $1, custom_targets = COALESCE($2::jsonb, custom_targets)
		WHERE id = $3 AND ($1 <> 'custom' OR COALESCE($2::jsonb, custom_targets) IS NOT NULL)
		RETURNING id, email, profile, custom_targets`,
		string(profile), nullableJSON(encoded), uid,
	).Scan(&id, &email, &stored, &raw)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return portfolio.User{}, portfolio.ErrInvalidTargets
	case err != nil:
		return portfolio.User{}, fmt.Errorf("update user profile: %w", err)
	}
	return userFromRow(id, email, stored, raw)
}

func nullableJSON(b []byte) any {
	if b == nil {
		return nil
	}
	return string(b)
}

// userFromRow builds a user from its columns. Stored targets that no longer
// pass validation are dropped rather than served.
func userFromRow(id int64, email, profile string, rawTargets []byte) (portfolio.User, error) {
	user := portfolio.User{
		ID:      strconv.FormatInt(id, 10),
		Name:    email,
		Profile: portfolio.NormalizeProfile(portfolio.Profile(profile)),
	}
	if len(rawTargets) > 0 {
		var targets portfolio.Targets
		if err := json.Unmarshal(rawTargets, &targets); err != nil {
			return portfolio.User{}, fmt.Errorf("decode custom targets: %w", err)
		}
		if portfolio.ValidTargets(targets) {
			user.CustomTargets = targets
		}
	}
	return user, nil
}
