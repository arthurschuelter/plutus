// Package history provides the HTTP handler for a user's portfolio history.
package history

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/arthurschuelter/plutus/internal/api/response"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

// Store provides a user's daily portfolio snapshots.
type Store interface {
	History(ctx context.Context, userID string) ([]portfolio.HistoryPoint, error)
}

// Response is the JSON payload for the history endpoint.
type Response struct {
	History []portfolio.HistoryPoint `json:"history"`
}

// Handler serves a user's portfolio history, oldest first.
type Handler struct {
	store Store
}

// New creates a handler for the history endpoint.
func New(store Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	points, err := h.store.History(r.Context(), r.URL.Query().Get("user"))
	if errors.Is(err, portfolio.ErrUserNotFound) {
		http.Error(w, "unknown user", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("query history: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if points == nil {
		points = []portfolio.HistoryPoint{}
	}
	response.WriteJSON(w, Response{History: points})
}
