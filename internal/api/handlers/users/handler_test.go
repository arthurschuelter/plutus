package users

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/arthurschuelter/plutus/internal/portfolio"
)

type fakeStore struct {
	users []portfolio.User
	err   error
}

func (f fakeStore) Users(context.Context) ([]portfolio.User, error) {
	return f.users, f.err
}

func TestHandler(t *testing.T) {
	users := []portfolio.User{
		{ID: "1", Name: "arthur@example.com"},
		{ID: "2", Name: "luiza@example.com"},
	}

	rec := httptest.NewRecorder()
	New(fakeStore{users: users}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var got Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got.Users) != 2 || got.Users[0].ID != "1" || got.Users[1].Name != "luiza@example.com" {
		t.Fatalf("users = %+v", got.Users)
	}
}

func TestHandlerStoreError(t *testing.T) {
	rec := httptest.NewRecorder()
	New(fakeStore{err: errors.New("boom")}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
