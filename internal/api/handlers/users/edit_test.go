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
}

func (f *fakeEditStore) UpdateUserProfile(_ context.Context, userID string, profile portfolio.Profile) (portfolio.User, error) {
	f.userIDs = append(f.userIDs, userID)
	f.profiles = append(f.profiles, profile)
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
