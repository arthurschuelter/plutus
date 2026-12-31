// Package symbols provides the HTTP handler for the symbols endpoint.
package symbols

import (
	"context"
	"log"
	"net/http"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/api/response"
)

// Store provides symbol prices.
type Store interface {
	Symbols(ctx context.Context) ([]cache.Symbol, error)
}

// Response is the JSON payload for the symbols endpoint.
type Response struct {
	Symbols []cache.Symbol `json:"symbols"`
}

// Handler serves the current symbol prices.
type Handler struct {
	store Store
}

// New creates a handler for the symbols endpoint.
func New(store Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	symbols, err := h.store.Symbols(r.Context())
	if err != nil {
		log.Printf("query symbols: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	response.WriteJSON(w, Response{Symbols: symbols})
}

// Refresher reloads symbol prices from the source of truth, bypassing caches.
type Refresher interface {
	Refresh(ctx context.Context) ([]cache.Symbol, error)
}

// RefreshHandler forces a reload of the current symbol prices.
type RefreshHandler struct {
	refresher Refresher
}

// NewRefresh creates a handler that refreshes symbol prices.
func NewRefresh(refresher Refresher) *RefreshHandler {
	return &RefreshHandler{refresher: refresher}
}

func (h *RefreshHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	symbols, err := h.refresher.Refresh(r.Context())
	if err != nil {
		log.Printf("refresh symbols: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	log.Printf("asset prices refreshed (%d symbols)", len(symbols))
	response.WriteJSON(w, Response{Symbols: symbols})
}
