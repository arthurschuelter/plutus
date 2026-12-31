package api

import (
	"context"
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

// NewHandler builds the HTTP router for the API.
func NewHandler(store Store, symbols symbolshandler.Store) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /symbols", symbolshandler.New(symbols))
	mux.Handle("GET /assets", assetshandler.New(store))
	mux.Handle("PATCH /assets", assetshandler.NewEdit(store))
	mux.Handle("GET /history", historyhandler.New(store))
	mux.Handle("GET /users", usershandler.New(store))
	mux.Handle("PATCH /users", usershandler.NewEdit(store))
	return mux
}
