package users

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/arthurschuelter/plutus/internal/api/response"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

const maxEditBody = 1 << 20

const errTargets = "customTargets must give every allocation group a whole percentage from 0 to 100, adding up to 100; the custom profile needs them"

// EditStore links a user to an investor profile.
type EditStore interface {
	UpdateUserProfile(ctx context.Context, userID string, profile portfolio.Profile, targets portfolio.Targets) (portfolio.User, error)
}

// UpdateRequest is the JSON payload for updating a user's investor profile.
type UpdateRequest struct {
	Profile portfolio.Profile `json:"profile"`
	// CustomTargets, when present, replace the user's custom targets.
	CustomTargets portfolio.Targets `json:"customTargets,omitempty"`
}

// UserResponse is the JSON payload containing a single user.
type UserResponse struct {
	User portfolio.User `json:"user"`
}

// EditHandler serves updates to a user's linked investor profile.
type EditHandler struct {
	store EditStore
}

// NewEdit creates a handler for updating a user's investor profile.
func NewEdit(store EditStore) *EditHandler {
	return &EditHandler{store: store}
}

func (h *EditHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var update UpdateRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxEditBody)).Decode(&update); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if !portfolio.ValidProfile(update.Profile) {
		http.Error(w, "profile must be conservative, balanced, aggressive or custom", http.StatusBadRequest)
		return
	}
	if update.CustomTargets != nil && !portfolio.ValidTargets(update.CustomTargets) {
		http.Error(w, errTargets, http.StatusBadRequest)
		return
	}

	userID := r.URL.Query().Get("user")
	user, err := h.store.UpdateUserProfile(r.Context(), userID, update.Profile, update.CustomTargets)
	switch {
	case errors.Is(err, portfolio.ErrUserNotFound):
		http.Error(w, "unknown user", http.StatusNotFound)
		return
	case errors.Is(err, portfolio.ErrInvalidProfile):
		http.Error(w, "invalid profile", http.StatusBadRequest)
		return
	case errors.Is(err, portfolio.ErrInvalidTargets):
		http.Error(w, errTargets, http.StatusBadRequest)
		return
	case err != nil:
		log.Printf("update user profile: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	response.WriteJSON(w, UserResponse{User: user})
}
