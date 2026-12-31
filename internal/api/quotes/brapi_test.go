package quotes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func brapiServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":true,"message":"invalid token"}`))
			return
		}
		switch strings.TrimPrefix(r.URL.Path, "/") {
		case "BBAS3":
			_, _ = w.Write([]byte(`{"results":[{"symbol":"BBAS3","regularMarketPrice":14.82}]}`))
		case "PETR4":
			_, _ = w.Write([]byte(`{"results":[{"symbol":"PETR4","regularMarketPrice":31.5}]}`))
		case "EMPTY3":
			_, _ = w.Write([]byte(`{"results":[]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":true,"message":"not found"}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestBrapiFetch(t *testing.T) {
	srv := brapiServer(t)
	got, err := NewBrapiAt(srv.URL, "secret").Fetch(context.Background(), []string{"BBAS3", "PETR4"})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	prices := map[string]float64{}
	for _, q := range got {
		prices[q.Name] = q.Price
	}
	if prices["BBAS3"] != 14.82 || prices["PETR4"] != 31.5 || len(prices) != 2 {
		t.Fatalf("prices = %v", prices)
	}
}

func TestBrapiFetchPartialFailure(t *testing.T) {
	srv := brapiServer(t)
	got, err := NewBrapiAt(srv.URL, "secret").Fetch(context.Background(), []string{"BBAS3", "NOPE3", "EMPTY3"})
	if len(got) != 1 || got[0].Name != "BBAS3" {
		t.Fatalf("quotes = %+v, want only BBAS3", got)
	}
	if err == nil || !strings.Contains(err.Error(), "HTTP 404: not found (NOPE3)") || !strings.Contains(err.Error(), "EMPTY3") {
		t.Fatalf("err = %v, want NOPE3 and EMPTY3 failures", err)
	}
}

func TestBrapiErrorsHideToken(t *testing.T) {
	_, err := NewBrapiAt("http://127.0.0.1:1", "secret").Fetch(context.Background(), []string{"BBAS3"})
	if err == nil {
		t.Fatal("Fetch error = nil, want connection error")
	}
	if strings.Contains(err.Error(), "secret") {
		t.Fatalf("error leaks token: %v", err)
	}
}

func TestBrapiBadTokenGroupsFailures(t *testing.T) {
	srv := brapiServer(t)
	_, err := NewBrapiAt(srv.URL, "wrong").Fetch(context.Background(), []string{"PETR4", "BBAS3"})
	if err == nil || err.Error() != "HTTP 401: invalid token (BBAS3, PETR4)" {
		t.Fatalf("err = %v, want one grouped 401 line", err)
	}
}
