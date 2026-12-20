package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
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

var API_URL = "https://api.hgbrasil.com/finance/stock_price?key=%s&symbol=%s"

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system environment")
	}

	assetsPath := flag.String("assets", "assets.json", "path to the portfolio assets file")
	flag.Parse()

	apiToken := os.Getenv("API_TOKEN")
	if apiToken == "" {
		log.Fatal("API_TOKEN is not set")
	}

	personalAssets, err := LoadAssets(*assetsPath)
	if err != nil {
		log.Fatal("Error loading assets: ", err)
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

	mux := newMux(symbols, personalAssets)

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
func newMux(symbols []cache.Symbol, assets []portfolio.Asset) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /symbols", HandleSymbols(symbols))
	mux.HandleFunc("GET /assets", HandleAssets(assets))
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

// HandleAssets serves the portfolio assets as JSON.
func HandleAssets(assets []portfolio.Asset) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(AssetsResponse{Assets: assets}); err != nil {
			log.Printf("write assets response: %v", err)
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
	return assets, nil
}
