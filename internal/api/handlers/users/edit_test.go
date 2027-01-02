package users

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

type fakeEditStore struct {
	user     portfolio.User
	err      error
	userIDs  []string
	profiles []portfolio.Profile
	targets  []portfolio.Targets
}

func (f *fakeEditStore) UpdateUserProfile(_ context.Context, userID string, profile portfolio.Profile, targets portfolio.Targets) (portfolio.User, error) {
	f.userIDs = append(f.userIDs, userID)
	f.profiles = append(f.profiles, profile)
	f.targets = append(f.targets, targets)
	return f.user, f.err
}

func TestEditHandlerProfile(t *testing.T) {
	store := &fakeEditStore{
		user: portfolio.User{ID: "2", Name: "luiza@example.com", Profile: portfolio.ProfileAggressive},
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/users?user=2", strings.NewReader(`{"profile":"aggressive"}`))

	NewEdit(store).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if len(store.userIDs) != 1 || store.userIDs[0] != "2" {
		t.Fatalf("userIDs = %v, want [2]", store.userIDs)
	}
	if len(store.profiles) != 1 || store.profiles[0] != portfolio.ProfileAggressive {
		t.Fatalf("profiles = %v, want [aggressive]", store.profiles)
	}
	var got UserResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.User.ID != "2" || got.User.Profile != portfolio.ProfileAggressive {
		t.Fatalf("user = %+v", got.User)
	}
}

func TestEditHandlerValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want int
	}{
		{name: "invalid json", body: `{`, want: http.StatusBadRequest},
		{name: "missing profile", body: `{}`, want: http.StatusBadRequest},
		{name: "unknown profile", body: `{"profile":"yolo"}`, want: http.StatusBadRequest},
		// Covers AE5: custom targets that add up to 99.
		{name: "targets sum 99", body: `{"profile":"custom","customTargets":{"stocks":29,"fiis":20,"fixed_income":17,"treasure":17,"international":13,"crypto":3}}`, want: http.StatusBadRequest},
		{name: "targets missing a group", body: `{"profile":"custom","customTargets":{"stocks":100}}`, want: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPatch, "/users", strings.NewReader(tc.body))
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
		{name: "invalid profile", err: portfolio.ErrInvalidProfile, want: http.StatusBadRequest},
		// Covers AE5: custom with no stored targets.
		{name: "custom without targets", err: portfolio.ErrInvalidTargets, want: http.StatusBadRequest},
		{name: "internal", err: errors.New("boom"), want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPatch, "/users?user=1", strings.NewReader(`{"profile":"balanced"}`))
			NewEdit(&fakeEditStore{err: tc.err}).ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestEditHandlerCustomTargets(t *testing.T) {
	targets := portfolio.Targets{"stocks": 50, "fiis": 10, "fixed_income": 10, "treasure": 10, "international": 15, "crypto": 5}
	store := &fakeEditStore{user: portfolio.User{ID: "1", Profile: portfolio.ProfileCustom, CustomTargets: targets}}
	rec := httptest.NewRecorder()
	body := `{"profile":"custom","customTargets":{"stocks":50,"fiis":10,"fixed_income":10,"treasure":10,"international":15,"crypto":5}}`
	NewEdit(store).ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/users?user=1", strings.NewReader(body)))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if len(store.targets) != 1 || store.targets[0]["stocks"] != 50 {
		t.Fatalf("store got targets %v, want the request's", store.targets)
	}
	var got UserResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got.User.CustomTargets["stocks"] != 50 {
		t.Fatalf("response user = %+v (%v), want the custom targets", got.User, err)
	}

	// A fixed profile without targets passes nil, so the stored ones stay.
	store = &fakeEditStore{}
	NewEdit(store).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPatch, "/users?user=1", strings.NewReader(`{"profile":"aggressive"}`)))
	if len(store.targets) != 1 || store.targets[0] != nil {
		t.Fatalf("a profile-only update should pass no targets, got %v", store.targets)
	}
}
