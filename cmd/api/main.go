package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/arthurschuelter/plutus/internal/api"
	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/api/quotes"
	"github.com/arthurschuelter/plutus/internal/api/store"
	"github.com/joho/godotenv"
)

const (
	listenAddr         = ":8080"
	defaultDatabaseURL = "postgres://plutus:plutus@localhost:5432/plutus?sslmode=disable"
	defaultRedisAddr   = "localhost:6379"
	priceFetchTimeout  = time.Minute
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system environment")
	}

	addr := flag.String("addr", listenAddr, "address to listen on")
	databaseURL := flag.String("database-url", envOrDefault("DATABASE_URL", defaultDatabaseURL), "PostgreSQL connection string")
	redisAddr := flag.String("redis-addr", envOrDefault("REDIS_ADDR", defaultRedisAddr), "Redis address")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	st, err := store.Open(ctx, *databaseURL)
	if err != nil {
		log.Fatal("Error connecting to database: ", err)
	}
	defer func() { _ = st.Close() }()

	if err := api.Migrate(ctx, st.DB()); err != nil {
		log.Fatal("Error migrating database: ", err)
	}

	quoteCache := connectRedis(ctx, *redisAddr)
	defer closeRedis(quoteCache)

	symbols := cache.NewCachedSymbols(st, quoteCache)
	prices := quotes.NewRefresher(st, quoteProvider(), symbols)

	fetchCtx, cancelFetch := context.WithTimeout(context.Background(), priceFetchTimeout)
	prices.FetchStalePrices(fetchCtx) // at most once a day per asset
	cancelFetch()

	logPriceUpdate(ctx, st)
	refreshQuoteCache(ctx, quoteCache)
	recordSnapshots(ctx, st)

	server := api.NewServer(*addr, api.NewHandler(st, symbols, prices))
	log.Printf("listening on %s", server.Addr)
	if err := api.Serve(server); err != nil {
		log.Fatal(err)
	}
}

// quoteProvider returns the brapi.dev client when API_TOKEN is set. Without a
// token the API runs on the prices already stored.
func quoteProvider() quotes.Provider {
	token := strings.TrimSpace(os.Getenv("API_TOKEN"))
	if token == "" {
		return nil
	}
	return quotes.NewBrapi(token)
}

func connectRedis(ctx context.Context, addr string) cache.RedisCache {
	quoteCache, err := cache.ConnectRedis(ctx, addr, os.Getenv("REDIS_PASSWORD"), cache.DefaultSymbolsTTL)
	if err != nil {
		log.Printf("redis unavailable, continuing without symbol cache: %v", err)
		return nil
	}
	return quoteCache
}

func closeRedis(quoteCache cache.RedisCache) {
	if quoteCache != nil {
		_ = quoteCache.Close()
	}
}

// logPriceUpdate reports when asset prices were last stored, so a stale
// price set is visible in the startup log.
func logPriceUpdate(ctx context.Context, st *store.Store) {
	update, ok, err := st.LatestPriceUpdate(ctx)
	switch {
	case err != nil:
		log.Printf("asset prices last update unknown: %v", err)
	case !ok:
		log.Println("asset prices never updated: no prices stored")
	default:
		log.Printf("asset prices last updated %s (%d assets, %s)",
			updatedAt(update), update.Assets, priceAge(update.Date, time.Now()))
	}
}

// updatedAt formats when prices were last updated: the fetch time in local
// time when known, else just the price date.
func updatedAt(update store.PriceUpdate) string {
	if update.FetchedAt.IsZero() {
		return update.Date.Format("2006-01-02")
	}
	return update.FetchedAt.Local().Format("2006-01-02 15:04")
}

// priceAge describes how many whole days separate date from now.
func priceAge(date, now time.Time) string {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	days := int(today.Sub(date.UTC().Truncate(24*time.Hour)).Hours() / 24)
	switch {
	case days <= 0:
		return "today"
	case days == 1:
		return "1 day ago"
	default:
		return fmt.Sprintf("%d days ago", days)
	}
}

// refreshQuoteCache drops cached quotes on start so Redis is refilled from
// PostgreSQL on the first request instead of serving a previous run's prices.
func refreshQuoteCache(ctx context.Context, quoteCache cache.RedisCache) {
	if quoteCache == nil {
		return
	}
	if err := quoteCache.InvalidateSymbols(ctx); err != nil {
		log.Printf("invalidate symbol cache: %v", err)
	}
}

// recordSnapshots stores today's history point for every user. Failures are
// logged so a history problem never keeps the API from starting.
func recordSnapshots(ctx context.Context, st *store.Store) {
	users, err := st.Users(ctx)
	if err != nil {
		log.Printf("portfolio snapshots not recorded: %v", err)
		return
	}
	now := time.Now()
	for _, user := range users {
		if err := st.RecordSnapshot(ctx, user.ID, now); err != nil {
			log.Printf("portfolio snapshot for user %s not recorded: %v", user.ID, err)
		}
	}
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
