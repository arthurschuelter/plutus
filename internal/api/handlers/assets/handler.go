// Package assets provides the HTTP handler for the assets endpoint.
package assets

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/arthurschuelter/plutus/internal/api/internal/httpx"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

// Store provides a user's portfolio assets.
type Store interface {
	Assets(ctx context.Context, userID string) ([]portfolio.Asset, error)
}

// Response is the JSON payload for the assets endpoint.
type Response struct {
	Assets []portfolio.Asset `json:"assets"`
}

// Handler serves a user's portfolio assets.
type Handler struct {
	store Store
}

// New creates a handler for the assets endpoint.
func New(store Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user")
	assets, err := h.store.Assets(r.Context(), userID)
	if errors.Is(err, portfolio.ErrUserNotFound) {
		http.Error(w, "unknown user", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("query assets: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	httpx.WriteJSON(w, Response{Assets: assets})
}
