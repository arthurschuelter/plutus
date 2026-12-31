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

// AddStore records purchases and the portfolio's history.
type AddStore interface {
	AddAsset(ctx context.Context, userID string, purchase portfolio.AssetPurchase) (portfolio.KnownAsset, []portfolio.Asset, error)
	RecordSnapshot(ctx context.Context, userID string, now time.Time) error
}

// AddResponse is the JSON payload after a purchase: the asset bought and the
// user's updated holdings.
type AddResponse struct {
	Asset  portfolio.KnownAsset `json:"asset"`
	Assets []portfolio.Asset    `json:"assets"`
}

// AddHandler serves purchases of assets, new or already held.
type AddHandler struct {
	store    AddStore
	afterAdd func(context.Context, portfolio.KnownAsset)
}

// NewAdd creates a handler for recording purchases.
func NewAdd(store AddStore) *AddHandler {
	return &AddHandler{store: store}
}

// AfterAdd registers fn to run after each successful purchase, before the
// snapshot is recorded. It is used to fetch the asset's market price and
// refresh cached prices, so the snapshot values the new holding.
func (h *AddHandler) AfterAdd(fn func(context.Context, portfolio.KnownAsset)) *AddHandler {
	h.afterAdd = fn
	return h
}

func (h *AddHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var purchase portfolio.AssetPurchase
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxUpdateBody)).Decode(&purchase); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if !purchase.Valid() {
		http.Error(w, "symbol, a whole quantity above zero and a totalCost above zero are required", http.StatusBadRequest)
		return
	}

	userID := r.URL.Query().Get("user")
	asset, assets, err := h.store.AddAsset(r.Context(), userID, purchase)
	switch {
	case errors.Is(err, portfolio.ErrUserNotFound):
		http.Error(w, "unknown user", http.StatusNotFound)
		return
	case errors.Is(err, portfolio.ErrAssetTypeRequired):
		http.Error(w, "unknown asset: type must be one of "+strings.Join(portfolio.AssetTypes, ", "), http.StatusBadRequest)
		return
	case errors.Is(err, portfolio.ErrExposureRequired):
		http.Error(w, "new ETF: exposure must be one of "+joinGroups(portfolio.AllocationGroups), http.StatusBadRequest)
		return
	case errors.Is(err, portfolio.ErrInvalidPurchase):
		http.Error(w, "invalid purchase", http.StatusBadRequest)
		return
	case err != nil:
		log.Printf("add asset: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if h.afterAdd != nil {
		h.afterAdd(r.Context(), asset)
	}
	// The purchase already succeeded; a missing history point must not undo it.
	if err := h.store.RecordSnapshot(r.Context(), userID, time.Now()); err != nil {
		log.Printf("record snapshot after purchase: %v", err)
	}
	response.WriteJSONStatus(w, http.StatusCreated, AddResponse{Asset: asset, Assets: assets})
}

func joinGroups(groups []portfolio.AllocationGroup) string {
	names := make([]string, len(groups))
	for i, group := range groups {
		names[i] = string(group)
	}
	return strings.Join(names, ", ")
}

// KnownStore lists the assets the database knows.
type KnownStore interface {
	KnownAssets(ctx context.Context) ([]portfolio.KnownAsset, error)
}

// KnownResponse is the JSON payload for the known assets endpoint.
type KnownResponse struct {
	Assets []portfolio.KnownAsset `json:"assets"`
}

// KnownHandler serves every asset the database knows, for clients that
// suggest symbols when recording a purchase.
type KnownHandler struct {
	store KnownStore
}

// NewKnown creates a handler for the known assets endpoint.
func NewKnown(store KnownStore) *KnownHandler {
	return &KnownHandler{store: store}
}

func (h *KnownHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	known, err := h.store.KnownAssets(r.Context())
	if err != nil {
		log.Printf("query known assets: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if known == nil {
		known = []portfolio.KnownAsset{}
	}
	response.WriteJSON(w, KnownResponse{Assets: known})
}
