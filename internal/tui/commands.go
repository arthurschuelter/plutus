package tui

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/arthurschuelter/plutus/internal/portfolio"
	tea "github.com/charmbracelet/bubbletea"
)

// endpoint joins the API base URL with an endpoint path.
func endpoint(baseURL, path string) string {
	return strings.TrimRight(baseURL, "/") + path
}

// getJSON performs a GET request against url and decodes the JSON response.
func getJSON(url string, out any) error {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	return nil
}

func fetchAssets(baseURL, userID string) tea.Cmd {
	return func() tea.Msg {
		var data assetsResponse
		path := "/assets?user=" + url.QueryEscape(userID)
		if err := getJSON(endpoint(baseURL, path), &data); err != nil {
			return assetsMsg{err: fmt.Errorf("fetch assets: %w", err)}
		}
		return assetsMsg{assets: data.Assets}
	}
}

func fetchUsers(baseURL string) tea.Cmd {
	return func() tea.Msg {
		var data usersResponse
		if err := getJSON(endpoint(baseURL, "/users"), &data); err != nil {
			return usersMsg{err: fmt.Errorf("fetch users: %w", err)}
		}
		return usersMsg{users: data.Users}
	}
}

func updateAsset(baseURL, userID string, update portfolio.AssetUpdate) tea.Cmd {
	return func() tea.Msg {
		body, err := json.Marshal(update)
		if err != nil {
			return assetUpdatedMsg{err: fmt.Errorf("encode update: %w", err)}
		}
		path := "/assets?user=" + url.QueryEscape(userID)
		req, err := http.NewRequest(http.MethodPatch, endpoint(baseURL, path), bytes.NewReader(body))
		if err != nil {
			return assetUpdatedMsg{err: fmt.Errorf("build update: %w", err)}
		}
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return assetUpdatedMsg{err: fmt.Errorf("update asset: %w", err)}
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return assetUpdatedMsg{err: fmt.Errorf("update asset: HTTP %s", resp.Status)}
		}
		var data assetsResponse
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return assetUpdatedMsg{err: fmt.Errorf("decode: %w", err)}
		}
		return assetUpdatedMsg{assets: data.Assets}
	}
}

func updateProfile(baseURL, userID string, profile portfolio.Profile) tea.Cmd {
	return func() tea.Msg {
		body, err := json.Marshal(map[string]portfolio.Profile{"profile": profile})
		if err != nil {
			return profileUpdatedMsg{err: fmt.Errorf("encode profile: %w", err)}
		}
		path := "/users?user=" + url.QueryEscape(userID)
		req, err := http.NewRequest(http.MethodPatch, endpoint(baseURL, path), bytes.NewReader(body))
		if err != nil {
			return profileUpdatedMsg{err: fmt.Errorf("build profile update: %w", err)}
		}
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return profileUpdatedMsg{err: fmt.Errorf("update profile: %w", err)}
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return profileUpdatedMsg{err: fmt.Errorf("update profile: HTTP %s", resp.Status)}
		}
		var data userResponse
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return profileUpdatedMsg{err: fmt.Errorf("decode: %w", err)}
		}
		return profileUpdatedMsg{user: data.User}
	}
}

func fetchSymbols(baseURL string) tea.Cmd {
	return func() tea.Msg {
		var data symbolsResponse
		if err := getJSON(endpoint(baseURL, "/symbols"), &data); err != nil {
			return symbolsMsg{err: fmt.Errorf("fetch symbols: %w", err)}
		}
		return symbolsMsg{symbols: data.Symbols}
	}
}

func fetchHistory(baseURL, userID string) tea.Cmd {
	return func() tea.Msg {
		var data historyResponse
		path := "/history?user=" + url.QueryEscape(userID)
		if err := getJSON(endpoint(baseURL, path), &data); err != nil {
			return historyMsg{userID: userID, err: fmt.Errorf("fetch history: %w", err)}
		}
		return historyMsg{userID: userID, points: data.History}
	}
}

// refreshSymbols asks the API to fetch fresh market prices and returns them.
// The API fetches every quote first, so it gets a longer timeout.
func refreshSymbols(baseURL string) tea.Cmd {
	return func() tea.Msg {
		client := &http.Client{Timeout: 30 * time.Second}
		resp, err := client.Post(endpoint(baseURL, "/symbols/refresh"), "application/json", nil)
		if err != nil {
			return symbolsMsg{err: fmt.Errorf("refresh symbols: %w", err)}
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return symbolsMsg{err: fmt.Errorf("refresh symbols: HTTP %s", resp.Status)}
		}
		var data symbolsResponse
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return symbolsMsg{err: fmt.Errorf("decode: %w", err)}
		}
		return symbolsMsg{symbols: data.Symbols}
	}
}

type knownAssetsResponse struct {
	Assets []portfolio.KnownAsset `json:"assets"`
}

type knownAssetsMsg struct {
	assets []portfolio.KnownAsset
	err    error
}

// fetchKnownAssets loads every asset the API knows, for purchase suggestions.
func fetchKnownAssets(baseURL string) tea.Cmd {
	return func() tea.Msg {
		var data knownAssetsResponse
		if err := getJSON(endpoint(baseURL, "/assets/known"), &data); err != nil {
			return knownAssetsMsg{err: fmt.Errorf("fetch known assets: %w", err)}
		}
		return knownAssetsMsg{assets: data.Assets}
	}
}

type addAssetResponse struct {
	Asset  portfolio.KnownAsset `json:"asset"`
	Assets []Asset              `json:"assets"`
}

// addAsset records a purchase. Buying a listed asset makes the API fetch its
// quote first, so it gets a longer timeout than other requests.
func addAsset(baseURL, userID string, purchase portfolio.AssetPurchase) tea.Cmd {
	return func() tea.Msg {
		body, err := json.Marshal(purchase)
		if err != nil {
			return assetAddedMsg{err: fmt.Errorf("encode purchase: %w", err)}
		}
		path := "/assets?user=" + url.QueryEscape(userID)
		client := &http.Client{Timeout: 30 * time.Second}
		resp, err := client.Post(endpoint(baseURL, path), "application/json", bytes.NewReader(body))
		if err != nil {
			return assetAddedMsg{err: fmt.Errorf("add asset: %w", err)}
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusCreated {
			// The API explains client errors in plain text; show that to the user.
			reason, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
			if msg := strings.TrimSpace(string(reason)); resp.StatusCode < 500 && msg != "" {
				return assetAddedMsg{err: errors.New(msg)}
			}
			return assetAddedMsg{err: fmt.Errorf("add asset: HTTP %s", resp.Status)}
		}
		var data addAssetResponse
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return assetAddedMsg{err: fmt.Errorf("decode: %w", err)}
		}
		return assetAddedMsg{asset: data.Asset, assets: data.Assets}
	}
}
