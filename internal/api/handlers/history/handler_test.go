package history

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arthurschuelter/plutus/internal/portfolio"
)

type fakeStore struct {
	points  []portfolio.HistoryPoint
	err     error
	userIDs []string
}

func (f *fakeStore) History(_ context.Context, userID string) ([]portfolio.HistoryPoint, error) {
	f.userIDs = append(f.userIDs, userID)
	return f.points, f.err
}

func TestHandlerReturnsHistory(t *testing.T) {
	points := []portfolio.HistoryPoint{
		{Date: "2026-12-01", Value: 1000, Contributed: 900},
		{Date: "2026-12-04", Value: 1100, Contributed: 950},
	}
	store := &fakeStore{points: points}
	rec := httptest.NewRecorder()

	New(store).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/history?user=3", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if len(store.userIDs) != 1 || store.userIDs[0] != "3" {
		t.Fatalf("userIDs = %v, want [3]", store.userIDs)
	}
	var got Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got.History) != 2 || got.History[1] != points[1] {
		t.Fatalf("history = %+v", got.History)
	}
}

func TestHandlerEmptyHistoryIsArray(t *testing.T) {
	rec := httptest.NewRecorder()

	New(&fakeStore{points: []portfolio.HistoryPoint{}}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/history", nil))

	if !strings.Contains(rec.Body.String(), `"history":[]`) {
		t.Fatalf("body = %s, want an empty history array", rec.Body.String())
	}
}

func TestHandlerErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{
		{portfolio.ErrUserNotFound, http.StatusNotFound},
		{errors.New("boom"), http.StatusInternalServerError},
	} {
		rec := httptest.NewRecorder()
		New(&fakeStore{err: tc.err}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/history?user=9", nil))
		if rec.Code != tc.want {
			t.Errorf("%v: status = %d, want %d", tc.err, rec.Code, tc.want)
		}
	}
}
