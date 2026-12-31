package assets

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/arthurschuelter/plutus/internal/api/response"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

const maxUpdateBody = 1 << 20

// EditStore updates a user's holdings and records the portfolio's history.
type EditStore interface {
	UpdateAsset(ctx context.Context, userID string, update portfolio.AssetUpdate) ([]portfolio.Asset, error)
	RecordSnapshot(ctx context.Context, userID string, now time.Time) error
}

// EditHandler serves updates to individual holdings.
type EditHandler struct {
	store     EditStore
	afterEdit func(context.Context)
}

// NewEdit creates a handler for updating a user's assets.
func NewEdit(store EditStore) *EditHandler {
	return &EditHandler{store: store}
}

// AfterEdit registers fn to run after each successful update, before the
// response is written. It is used to refresh cached prices.
func (h *EditHandler) AfterEdit(fn func(context.Context)) *EditHandler {
	h.afterEdit = fn
	return h
}

func (h *EditHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var update portfolio.AssetUpdate
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxUpdateBody)).Decode(&update); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(update.Symbol) == "" || (update.Quantity == nil && update.TotalCost == nil && update.Price == nil && update.AveragePrice == nil && !update.Liquidate) {
		http.Error(w, "symbol and at least one of quantity, totalCost, price, averagePrice or liquidate are required", http.StatusBadRequest)
		return
	}

	userID := r.URL.Query().Get("user")
	assets, err := h.store.UpdateAsset(r.Context(), userID, update)
	switch {
	case errors.Is(err, portfolio.ErrUserNotFound):
		http.Error(w, "unknown user", http.StatusNotFound)
		return
	case errors.Is(err, portfolio.ErrAssetNotFound):
		http.Error(w, "unknown asset", http.StatusNotFound)
		return
	case errors.Is(err, portfolio.ErrInvalidAssetUpdate):
		http.Error(w, "invalid asset update", http.StatusBadRequest)
		return
	case err != nil:
		log.Printf("update asset: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	// The edit already succeeded; a missing history point must not undo it.
	if err := h.store.RecordSnapshot(r.Context(), userID, time.Now()); err != nil {
		log.Printf("record snapshot after edit: %v", err)
	}
	if h.afterEdit != nil {
		h.afterEdit(r.Context())
	}
	response.WriteJSON(w, Response{Assets: assets})
}
