package main

import (
	"context"
	"flag"
	"log"
	"os"
	"strings"
	"time"

	"github.com/arthurschuelter/plutus/internal/api"
	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/api/store"
	"github.com/joho/godotenv"
)

const (
	listenAddr         = ":8080"
	defaultDatabaseURL = "postgres://plutus:plutus@localhost:5432/plutus?sslmode=disable"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system environment")
	}

	addr := flag.String("addr", listenAddr, "address to listen on")
	databaseURL := flag.String("database-url", envOrDefault("DATABASE_URL", defaultDatabaseURL), "PostgreSQL connection string")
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

	updated, err := cache.SyncDaily(ctx, st, "cache.json", time.Now())
	if err != nil {
		log.Printf("daily asset prices not updated: %v", err)
	} else if updated {
		log.Println("daily asset prices updated")
	}

	server := api.NewServer(*addr, api.NewHandler(st))
	log.Printf("listening on %s", server.Addr)
	if err := api.Serve(server); err != nil {
		log.Fatal(err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
