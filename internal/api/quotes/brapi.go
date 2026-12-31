// Package quotes fetches market prices from brapi.dev and stores them.
package quotes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/arthurschuelter/plutus/internal/api/cache"
)

const (
	// DefaultBrapiURL is the brapi.dev quote endpoint base.
	DefaultBrapiURL = "https://brapi.dev/api/quote/"
	fetchWorkers    = 4
	requestTimeout  = 10 * time.Second
	maxErrorBody    = 4 << 10
)

// Brapi fetches quotes from brapi.dev, one symbol per request.
type Brapi struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewBrapi creates a brapi.dev client authenticated with token.
func NewBrapi(token string) *Brapi {
	return NewBrapiAt(DefaultBrapiURL, token)
}

// NewBrapiAt creates a brapi.dev client against baseURL, for tests.
func NewBrapiAt(baseURL, token string) *Brapi {
	return &Brapi{
		baseURL: strings.TrimRight(baseURL, "/") + "/",
		token:   token,
		client:  &http.Client{Timeout: requestTimeout},
	}
}

type brapiResponse struct {
	Results []struct {
		Symbol             string  `json:"symbol"`
		RegularMarketPrice float64 `json:"regularMarketPrice"`
	} `json:"results"`
	Message string `json:"message"`
}

// Fetch returns quotes for every symbol it could fetch. Symbols that failed
// are reported together in the error, so a partial result is still usable.
func (b *Brapi) Fetch(ctx context.Context, symbols []string) ([]cache.Symbol, error) {
	var (
		mu     sync.Mutex
		quotes = make([]cache.Symbol, 0, len(symbols))
		failed = map[string][]string{} // failure reason -> symbols
		wg     sync.WaitGroup
		jobs   = make(chan string)
	)
	for range min(fetchWorkers, len(symbols)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for symbol := range jobs {
				price, err := b.fetchOne(ctx, symbol)
				mu.Lock()
				if err != nil {
					failed[err.Error()] = append(failed[err.Error()], symbol)
				} else {
					quotes = append(quotes, cache.Symbol{Name: symbol, Price: price})
				}
				mu.Unlock()
			}
		}()
	}
	for _, symbol := range symbols {
		jobs <- symbol
	}
	close(jobs)
	wg.Wait()
	return quotes, groupFailures(failed)
}

// groupFailures reports each failure reason once with the symbols it hit, so
// a bad token logs one line instead of one per asset.
func groupFailures(failed map[string][]string) error {
	reasons := make([]string, 0, len(failed))
	for reason := range failed {
		reasons = append(reasons, reason)
	}
	sort.Strings(reasons)
	errs := make([]error, 0, len(reasons))
	for _, reason := range reasons {
		symbols := failed[reason]
		sort.Strings(symbols)
		errs = append(errs, fmt.Errorf("%s (%s)", reason, strings.Join(symbols, ", ")))
	}
	return errors.Join(errs...)
}

func (b *Brapi) fetchOne(ctx context.Context, symbol string) (float64, error) {
	endpoint := b.baseURL + url.PathEscape(symbol) + "?token=" + url.QueryEscape(b.token)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("build request: %w", err)
	}
	resp, err := b.client.Do(req)
	if err != nil {
		// url.Error carries the request URL, which holds the token: keep only the cause.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return 0, fmt.Errorf("request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var data brapiResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&data); err != nil && resp.StatusCode == http.StatusOK {
		return 0, fmt.Errorf("decode: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		if msg := strings.TrimSpace(data.Message); msg != "" {
			return 0, fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(msg))
		}
		return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if len(data.Results) == 0 || data.Results[0].RegularMarketPrice <= 0 {
		return 0, errors.New("no price in response")
	}
	return data.Results[0].RegularMarketPrice, nil
}

func truncate(s string) string {
	if len(s) > maxErrorBody {
		return s[:maxErrorBody]
	}
	return s
}
