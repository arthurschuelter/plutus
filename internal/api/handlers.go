package api

import (
	"context"
	"log"
	"net/http"
	"time"

	assetshandler "github.com/arthurschuelter/plutus/internal/api/handlers/assets"
	historyhandler "github.com/arthurschuelter/plutus/internal/api/handlers/history"
	symbolshandler "github.com/arthurschuelter/plutus/internal/api/handlers/symbols"
	usershandler "github.com/arthurschuelter/plutus/internal/api/handlers/users"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

// Store is the data source used by the API handlers.
type Store interface {
	Assets(ctx context.Context, userID string) ([]portfolio.Asset, error)
	Users(ctx context.Context) ([]portfolio.User, error)
	UpdateUserProfile(ctx context.Context, userID string, profile portfolio.Profile) (portfolio.User, error)
	UpdateAsset(ctx context.Context, userID string, update portfolio.AssetUpdate) ([]portfolio.Asset, error)
	RecordSnapshot(ctx context.Context, userID string, now time.Time) error
	History(ctx context.Context, userID string) ([]portfolio.HistoryPoint, error)
}

// Symbols serves symbol prices and can reload them past the quote cache.
type Symbols interface {
	symbolshandler.Store
	symbolshandler.Refresher
}

// NewHandler builds the HTTP router for the API. symbols serves cached quotes;
// prices fetches fresh market prices for POST /symbols/refresh.
func NewHandler(store Store, symbols Symbols, prices symbolshandler.Refresher) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /symbols", symbolshandler.New(symbols))
	mux.Handle("POST /symbols/refresh", symbolshandler.NewRefresh(prices))
	mux.Handle("GET /assets", assetshandler.New(store))
	mux.Handle("PATCH /assets", assetshandler.NewEdit(store).AfterEdit(func(ctx context.Context) {
		// An edit can save a new price; refresh so the cache does not hide it.
		if _, err := symbols.Refresh(ctx); err != nil {
			log.Printf("refresh symbols after edit: %v", err)
		}
	}))
	mux.Handle("GET /history", historyhandler.New(store))
	mux.Handle("GET /users", usershandler.New(store))
	mux.Handle("PATCH /users", usershandler.NewEdit(store))
	return mux
}
