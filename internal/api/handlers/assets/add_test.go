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

type fakeAddStore struct {
	asset     portfolio.KnownAsset
	assets    []portfolio.Asset
	err       error
	purchases []portfolio.AssetPurchase
	userIDs   []string
	snapshots []string
	order     *[]string
}

func (f *fakeAddStore) AddAsset(_ context.Context, userID string, p portfolio.AssetPurchase) (portfolio.KnownAsset, []portfolio.Asset, error) {
	f.userIDs = append(f.userIDs, userID)
	f.purchases = append(f.purchases, p)
	return f.asset, f.assets, f.err
}

func (f *fakeAddStore) RecordSnapshot(_ context.Context, userID string, _ time.Time) error {
	f.snapshots = append(f.snapshots, userID)
	if f.order != nil {
		*f.order = append(*f.order, "snapshot")
	}
	return nil
}

func postAdd(h http.Handler, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/assets?user=3", strings.NewReader(body)))
	return rec
}

func TestAddHandlerRecordsPurchase(t *testing.T) {
	var order []string
	store := &fakeAddStore{
		asset:  portfolio.KnownAsset{Symbol: "BBAS3", Exchange: "B3", Type: "stock", Class: portfolio.ClassStock, Price: 14.82},
		assets: []portfolio.Asset{{Symbol: "BBAS3", Quantity: 10, TotalCost: 148.2, Class: portfolio.ClassStock}},
		order:  &order,
	}
	var hooked portfolio.KnownAsset
	h := NewAdd(store).AfterAdd(func(_ context.Context, asset portfolio.KnownAsset) {
		hooked = asset
		order = append(order, "afterAdd")
	})

	rec := postAdd(h, `{"symbol":"BBAS3","quantity":10,"totalCost":148.2}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	want := portfolio.AssetPurchase{Symbol: "BBAS3", Quantity: 10, TotalCost: 148.2}
	if len(store.purchases) != 1 || store.purchases[0] != want || store.userIDs[0] != "3" {
		t.Fatalf("purchases = %+v for users %v", store.purchases, store.userIDs)
	}
	if hooked.Symbol != "BBAS3" {
		t.Errorf("afterAdd got %+v", hooked)
	}
	if strings.Join(order, ",") != "afterAdd,snapshot" {
		t.Errorf("order = %v, want the price hook before the snapshot", order)
	}
	var got AddResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Asset.Symbol != "BBAS3" || len(got.Assets) != 1 || got.Assets[0].Quantity != 10 {
		t.Fatalf("response = %+v", got)
	}
}

func TestAddHandlerAcceptsFractionalQuantity(t *testing.T) {
	store := &fakeAddStore{}
	rec := postAdd(NewAdd(store), `{"symbol":"IPCA+ 2032","quantity":1.35,"totalCost":4949.60}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	if len(store.purchases) != 1 || store.purchases[0].Quantity != 1.35 {
		t.Fatalf("purchases = %+v, want 1.35 units", store.purchases)
	}
}

func TestAddHandlerValidation(t *testing.T) {
	for _, body := range []string{
		`{`,
		`{"quantity":10,"totalCost":100}`,
		`{"symbol":"BBAS3","quantity":0,"totalCost":100}`,
		`{"symbol":"BBAS3","quantity":10,"totalCost":0}`,
		`{"symbol":"BBAS3","quantity":-1,"totalCost":100}`,
		`{"symbol":"BBAS3","quantity":0.000000001,"totalCost":100}`,
	} {
		store := &fakeAddStore{}
		if rec := postAdd(NewAdd(store), body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", body, rec.Code)
		}
		if len(store.purchases) != 0 {
			t.Errorf("%s: store called", body)
		}
	}
}

func TestAddHandlerStoreErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
		body string
	}{
		{portfolio.ErrUserNotFound, http.StatusNotFound, "unknown user"},
		{portfolio.ErrAssetTypeRequired, http.StatusBadRequest, "type must be one of stock"},
		{portfolio.ErrExposureRequired, http.StatusBadRequest, "exposure must be one of stocks, fiis, fixed_income, treasure, international, crypto"},
		{portfolio.ErrInvalidPurchase, http.StatusBadRequest, "invalid purchase"},
		{errors.New("boom"), http.StatusInternalServerError, "internal server error"},
	} {
		store := &fakeAddStore{err: tc.err}
		hooked := false
		h := NewAdd(store).AfterAdd(func(context.Context, portfolio.KnownAsset) { hooked = true })
		rec := postAdd(h, `{"symbol":"NEW3","quantity":1,"totalCost":10}`)
		if rec.Code != tc.want || !strings.Contains(rec.Body.String(), tc.body) {
			t.Errorf("%v: status = %d body = %q, want %d containing %q", tc.err, rec.Code, rec.Body.String(), tc.want, tc.body)
		}
		if hooked || len(store.snapshots) != 0 {
			t.Errorf("%v: hook or snapshot ran after a failed purchase", tc.err)
		}
	}
}

type fakeKnownStore struct {
	known []portfolio.KnownAsset
	err   error
}

func (f fakeKnownStore) KnownAssets(context.Context) ([]portfolio.KnownAsset, error) {
	return f.known, f.err
}

func TestKnownHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	NewKnown(fakeKnownStore{known: []portfolio.KnownAsset{{Symbol: "BBAS3", Exchange: "B3", Price: 14.82}}}).
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/known", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"symbol":"BBAS3"`) {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	NewKnown(fakeKnownStore{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/known", nil))
	if body := strings.TrimSpace(rec.Body.String()); body != `{"assets":[]}` {
		t.Errorf("empty body = %s, want an empty list", body)
	}

	rec = httptest.NewRecorder()
	NewKnown(fakeKnownStore{err: errors.New("db")}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/known", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("error status = %d, want 500", rec.Code)
	}
}
