// Package users provides the HTTP handler for the users endpoint.
package users

import (
	"context"
	"log"
	"net/http"

	"github.com/arthurschuelter/plutus/internal/api/internal/httpx"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

// Store provides the configured users.
type Store interface {
	Users(ctx context.Context) ([]portfolio.User, error)
}

// Response is the JSON payload for the users endpoint.
type Response struct {
	Users []portfolio.User `json:"users"`
}

// Handler serves the configured portfolio users.
type Handler struct {
	store Store
}

// New creates a handler for the users endpoint.
func New(store Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	users, err := h.store.Users(r.Context())
	if err != nil {
		log.Printf("query users: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	httpx.WriteJSON(w, Response{Users: users})
}
