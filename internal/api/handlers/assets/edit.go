package assets

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/arthurschuelter/plutus/internal/api/internal/httpx"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

const maxUpdateBody = 1 << 20

// EditStore updates a user's holdings.
type EditStore interface {
	UpdateAsset(ctx context.Context, userID string, update portfolio.AssetUpdate) ([]portfolio.Asset, error)
}

// EditHandler serves updates to individual holdings.
type EditHandler struct {
	store EditStore
}

// NewEdit creates a handler for updating a user's assets.
func NewEdit(store EditStore) *EditHandler {
	return &EditHandler{store: store}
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
	httpx.WriteJSON(w, Response{Assets: assets})
}
