package assets

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/arthurschuelter/plutus/internal/portfolio"
)

type fakeEditStore struct {
	assets      []portfolio.Asset
	err         error
	userIDs     []string
	updates     []portfolio.AssetUpdate
	snapshotErr error
	snapshots   []string
}

func (f *fakeEditStore) RecordSnapshot(_ context.Context, userID string, _ time.Time) error {
	f.snapshots = append(f.snapshots, userID)
	return f.snapshotErr
}

func (f *fakeEditStore) UpdateAsset(_ context.Context, userID string, update portfolio.AssetUpdate) ([]portfolio.Asset, error) {
	f.userIDs = append(f.userIDs, userID)
	f.updates = append(f.updates, update)
	return f.assets, f.err
}

func TestEditHandlerQuantity(t *testing.T) {
	store := &fakeEditStore{assets: []portfolio.Asset{{Symbol: "PETR4", Quantity: 15, Class: portfolio.ClassStock}}}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/assets?user=1", strings.NewReader(`{"symbol":"PETR4","quantity":15}`))

	NewEdit(store).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if len(store.userIDs) != 1 || store.userIDs[0] != "1" {
		t.Fatalf("userIDs = %v, want [1]", store.userIDs)
	}
	if len(store.updates) != 1 {
		t.Fatalf("updates = %+v", store.updates)
	}
	update := store.updates[0]
	if update.Symbol != "PETR4" || update.Quantity == nil || *update.Quantity != 15 || update.Price != nil || update.AveragePrice != nil {
		t.Fatalf("update = %+v", update)
	}
	var got Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got.Assets) != 1 || got.Assets[0].Quantity != 15 {
		t.Fatalf("assets = %+v", got.Assets)
	}
}

func TestEditHandlerPrice(t *testing.T) {
	store := &fakeEditStore{}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/assets", strings.NewReader(`{"symbol":"CDB Demo","price":1200.5,"averagePrice":1000}`))

	NewEdit(store).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	update := store.updates[0]
	if update.Price == nil || *update.Price != 1200.5 || update.AveragePrice == nil || *update.AveragePrice != 1000 || update.Quantity != nil || update.Liquidate {
		t.Fatalf("update = %+v", update)
	}
}

func TestEditHandlerInvestedValue(t *testing.T) {
	store := &fakeEditStore{}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/assets", strings.NewReader(`{"symbol":"PETR4","quantity":10,"totalCost":250.5}`))

	NewEdit(store).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	update := store.updates[0]
	if update.Symbol != "PETR4" || update.Quantity == nil || *update.Quantity != 10 ||
		update.TotalCost == nil || *update.TotalCost != 250.5 || update.Price != nil || update.AveragePrice != nil || update.Liquidate {
		t.Fatalf("update = %+v", update)
	}
}

func TestEditHandlerLiquidate(t *testing.T) {
	store := &fakeEditStore{assets: []portfolio.Asset{}}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/assets?user=1", strings.NewReader(`{"symbol":"CDB Demo","liquidate":true}`))

	NewEdit(store).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	update := store.updates[0]
	if update.Symbol != "CDB Demo" || !update.Liquidate || update.Quantity != nil || update.Price != nil || update.AveragePrice != nil {
		t.Fatalf("update = %+v", update)
	}
}

func TestEditHandlerValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want int
	}{
		{name: "invalid json", body: `{`, want: http.StatusBadRequest},
		{name: "missing symbol", body: `{"quantity":1}`, want: http.StatusBadRequest},
		{name: "missing fields", body: `{"symbol":"PETR4"}`, want: http.StatusBadRequest},
		{name: "only symbol and zero", body: `{"symbol":"PETR4","price":null}`, want: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPatch, "/assets", strings.NewReader(tc.body))
			NewEdit(&fakeEditStore{}).ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestEditHandlerStoreErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{name: "unknown user", err: portfolio.ErrUserNotFound, want: http.StatusNotFound},
		{name: "unknown asset", err: portfolio.ErrAssetNotFound, want: http.StatusNotFound},
		{name: "invalid update", err: portfolio.ErrInvalidAssetUpdate, want: http.StatusBadRequest},
		{name: "internal", err: errors.New("boom"), want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPatch, "/assets", strings.NewReader(`{"symbol":"PETR4","quantity":1}`))
			NewEdit(&fakeEditStore{err: tc.err}).ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestEditHandlerRecordsSnapshot(t *testing.T) {
	store := &fakeEditStore{assets: []portfolio.Asset{{Symbol: "PETR4", Quantity: 15}}}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/assets?user=2", strings.NewReader(`{"symbol":"PETR4","quantity":15}`))

	NewEdit(store).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if len(store.snapshots) != 1 || store.snapshots[0] != "2" {
		t.Fatalf("snapshots = %v, want [2]", store.snapshots)
	}
}

func TestEditHandlerSnapshotFailureKeepsEdit(t *testing.T) {
	store := &fakeEditStore{
		assets:      []portfolio.Asset{{Symbol: "PETR4", Quantity: 15}},
		snapshotErr: errors.New("db down"),
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/assets?user=1", strings.NewReader(`{"symbol":"PETR4","quantity":15}`))

	NewEdit(store).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var got Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got.Assets) != 1 {
		t.Fatalf("assets = %+v, err = %v", got.Assets, err)
	}
}

func TestEditHandlerFailedEditSkipsSnapshot(t *testing.T) {
	for _, err := range []error{portfolio.ErrAssetNotFound, portfolio.ErrInvalidAssetUpdate} {
		store := &fakeEditStore{err: err}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPatch, "/assets?user=1", strings.NewReader(`{"symbol":"PETR4","quantity":15}`))

		NewEdit(store).ServeHTTP(rec, req)

		if len(store.snapshots) != 0 {
			t.Errorf("%v: snapshots = %v, want none", err, store.snapshots)
		}
	}
}

func TestEditHandlerRunsAfterEditOnlyOnSuccess(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want int
	}{
		"success":     {want: 1},
		"failed edit": {err: portfolio.ErrAssetNotFound, want: 0},
	} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			store := &fakeEditStore{err: tc.err, assets: []portfolio.Asset{{Symbol: "PETR4", Quantity: 15}}}
			req := httptest.NewRequest(http.MethodPatch, "/assets?user=1", strings.NewReader(`{"symbol":"PETR4","quantity":15}`))
			NewEdit(store).AfterEdit(func(context.Context) { calls++ }).ServeHTTP(httptest.NewRecorder(), req)
			if calls != tc.want {
				t.Fatalf("afterEdit calls = %d, want %d", calls, tc.want)
			}
		})
	}
}
