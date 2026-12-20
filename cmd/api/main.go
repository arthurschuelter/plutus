package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/arthurschuelter/plutus/cmd/api/cache"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/joho/godotenv"
)

type Quote struct {
	Symbol             string
	LongName           string
	RegularMarketPrice float64
	Currency           string
	LogoUrl            string
}

type QuoteResponse struct {
	Results []Quote `json:"results"`
}

type SymbolsResponse struct {
	Symbols []cache.Symbol `json:"symbols"`
}

type AssetsResponse struct {
	Assets []portfolio.Asset `json:"assets"`
}

type UsersResponse struct {
	Users []portfolio.User `json:"users"`
}

type userConfig struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Assets string `json:"assets"`
}

var API_URL = "https://api.hgbrasil.com/finance/stock_price?key=%s&symbol=%s"

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system environment")
	}

	usersPath := flag.String("users", "users.json", "path to the users configuration file")
	flag.Parse()

	apiToken := os.Getenv("API_TOKEN")
	if apiToken == "" {
		log.Fatal("API_TOKEN is not set")
	}

	users, portfolios, err := LoadPortfolios(*usersPath)
	if err != nil {
		log.Fatal("Error loading users: ", err)
	}

	var personalAssets []portfolio.Asset
	for _, user := range users {
		personalAssets = append(personalAssets, portfolios[user.ID]...)
	}

	symbols, err := GetSymbols(apiToken, personalAssets)
	if err != nil {
		log.Fatal("Error getting symbols: ", err)
	}
	prices := make(map[string]float64, len(symbols))
	for _, symbol := range symbols {
		prices[symbol.Name] = symbol.Price
	}

	for _, curAsset := range personalAssets {
		curAsset.AverageCost = curAsset.TotalCost / float64(curAsset.Quantity)
		if strings.TrimSpace(curAsset.Symbol) == "" {
			fmt.Printf("SKIP %s\n", curAsset.Label)
			continue
		}
		price, ok := prices[curAsset.Symbol]
		if !ok {
			price, ok = prices[strings.ToUpper(curAsset.Symbol)]
		}
		if !ok {
			fmt.Printf("Couldn't find %s\n", curAsset.Symbol)
			continue
		}
		PrintSymbol(Quote{Symbol: strings.ToUpper(curAsset.Symbol), RegularMarketPrice: price}, curAsset)
	}

	mux := newMux(symbols, users, portfolios)

	s := http.Server{
		Addr:         ":8080",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 90 * time.Second,
		IdleTimeout:  120 * time.Second,
		Handler:      mux,
	}

	log.Printf("listening on %s", s.Addr)
	err = s.ListenAndServe()
	if err != nil {
		if err != http.ErrServerClosed {
			panic(err)
		}
	}
}

// API Routes
func newMux(symbols []cache.Symbol, users []userConfig, portfolios map[string][]portfolio.Asset) *http.ServeMux {
	mux := http.NewServeMux()
	defaultUser := ""
	if len(users) > 0 {
		defaultUser = users[0].ID
	}
	mux.HandleFunc("GET /symbols", HandleSymbols(symbols))
	mux.HandleFunc("GET /assets", HandleAssets(portfolios, defaultUser))
	mux.HandleFunc("GET /users", HandleUsers(users))
	return mux
}

// HandleSymbols serves the current symbol prices as JSON.
func HandleSymbols(symbols []cache.Symbol) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(SymbolsResponse{Symbols: symbols}); err != nil {
			log.Printf("write symbols response: %v", err)
		}
	}
}

// HandleAssets serves a user's portfolio assets as JSON.
func HandleAssets(portfolios map[string][]portfolio.Asset, defaultUser string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.URL.Query().Get("user")
		if userID == "" {
			userID = defaultUser
		}
		assets, ok := portfolios[userID]
		if !ok {
			http.Error(w, "unknown user", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(AssetsResponse{Assets: assets}); err != nil {
			log.Printf("write assets response: %v", err)
		}
	}
}

// HandleUsers serves the configured portfolio users as JSON.
func HandleUsers(users []userConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp := UsersResponse{Users: make([]portfolio.User, 0, len(users))}
		for _, user := range users {
			resp.Users = append(resp.Users, portfolio.User{ID: user.ID, Name: user.Name})
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Printf("write users response: %v", err)
		}
	}
}

func GetSymbols(apiToken string, assets []portfolio.Asset) ([]cache.Symbol, error) {
	if symbols, fresh, err := cache.ReadFreshCache("cache.json", time.Now()); err != nil {
		log.Printf("Ignoring invalid cache: %v", err)
	} else if fresh {
		return symbols, nil
	}

	symbols := make([]cache.Symbol, 0, len(assets))
	client := &http.Client{Timeout: 10 * time.Second}
	for _, asset := range assets {
		if strings.TrimSpace(asset.Symbol) == "" {
			continue
		}
		url := fmt.Sprintf("https://brapi.dev/api/quote/%s?token=%s", asset.Symbol, apiToken)
		resp, err := client.Get(url)
		if err != nil {
			return nil, fmt.Errorf("fetch %s: %w", asset.Symbol, err)
		}
		var data QuoteResponse
		decodeErr := json.NewDecoder(resp.Body).Decode(&data)
		_ = resp.Body.Close()
		if decodeErr != nil {
			return nil, fmt.Errorf("decode %s response: %w", asset.Symbol, decodeErr)
		}
		if len(data.Results) == 0 {
			return nil, fmt.Errorf("API returned no results for %s", asset.Symbol)
		}
		quote := data.Results[0]
		symbols = append(symbols, cache.Symbol{Name: quote.Symbol, Price: quote.RegularMarketPrice})
	}
	if err := cache.WriteCache("cache.json", symbols); err != nil {
		return nil, fmt.Errorf("write cache: %w", err)
	}
	return symbols, nil
}

func PrintSymbol(quote Quote, asset portfolio.Asset) {
	// fmt.Printf("Name: %s (%s)\n", quote.LongName, quote.Symbol)
	fmt.Printf("Symbol: %s\n", quote.Symbol)
	// fmt.Printf("Currency: %s\n", quote.Currency)
	fmt.Printf("Quantity: %.d\n", asset.Quantity)
	fmt.Printf("Average Price: %.2f\n", asset.AverageCost)
	fmt.Printf("Stock Price: %.2f\n", quote.RegularMarketPrice)
	fmt.Printf("Variation: R$ %.2f (%.4f%%)\n", quote.RegularMarketPrice*float64(asset.Quantity)-asset.TotalCost, 100*quote.RegularMarketPrice/asset.AverageCost)
	// fmt.Printf("Logo URL: %s\n", quote.LogoUrl)

	fmt.Println()
}

// LoadAssets loads the user's portfolio from a JSON file.
func LoadAssets(path string) ([]portfolio.Asset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var assets []portfolio.Asset
	if err := json.Unmarshal(data, &assets); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if assets == nil {
		assets = []portfolio.Asset{}
	}
	return assets, nil
}

// LoadPortfolios loads the user list and each user's assets from JSON files.
func LoadPortfolios(usersPath string) ([]userConfig, map[string][]portfolio.Asset, error) {
	data, err := os.ReadFile(usersPath)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", usersPath, err)
	}
	var users []userConfig
	if err := json.Unmarshal(data, &users); err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", usersPath, err)
	}

	portfolios := make(map[string][]portfolio.Asset, len(users))
	for _, user := range users {
		if strings.TrimSpace(user.ID) == "" {
			return nil, nil, fmt.Errorf("%s: user with empty id", usersPath)
		}
		assetsPath := user.Assets
		if !filepath.IsAbs(assetsPath) {
			assetsPath = filepath.Join(filepath.Dir(usersPath), assetsPath)
		}
		assets, err := LoadAssets(assetsPath)
		if err != nil {
			return nil, nil, fmt.Errorf("user %s: %w", user.ID, err)
		}
		portfolios[user.ID] = assets
	}
	return users, portfolios, nil
}
