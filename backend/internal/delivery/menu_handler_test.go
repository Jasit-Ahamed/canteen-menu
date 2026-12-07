package delivery

import (
	"canteen-menu/internal/domain"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

type fakeRepo struct{ items []domain.MenuItem }

func (f *fakeRepo) List(_ context.Context, day *domain.Day) ([]domain.MenuItem, error) {
	if day == nil {
		return f.items, nil
	}
	var out []domain.MenuItem
	for _, it := range f.items {
		if it.Day == *day {
			out = append(out, it)
		}
	}
	return out, nil
}

func (f *fakeRepo) Create(_ context.Context, it domain.MenuItem) (domain.MenuItem, error) {
	for _, x := range f.items {
		if x.Day == it.Day && x.Name == it.Name {
			return domain.MenuItem{}, domain.ErrDuplicateItem
		}
	}
	it.ID = int64(len(f.items) + 1)
	f.items = append(f.items, it)
	return it, nil
}

func (f *fakeRepo) Update(_ context.Context, it domain.MenuItem) (domain.MenuItem, error) {
	for i, x := range f.items {
		if x.ID == it.ID {
			f.items[i] = it
			return it, nil
		}
	}
	return domain.MenuItem{}, domain.ErrItemNotFound
}

func (f *fakeRepo) Delete(_ context.Context, id int64) error {
	for i, x := range f.items {
		if x.ID == id {
			f.items = append(f.items[:i], f.items[i+1:]...)
			return nil
		}
	}
	return domain.ErrItemNotFound
}

func TestCreate_Duplicate_Returns409(t *testing.T) {
	repo := &fakeRepo{items: []domain.MenuItem{{ID: 1, Day: domain.Monday, Name: "Paneer", Type: domain.Veg}}}
	h := NewMenuHandler(repo)
	body := `{"day":"monday","name":"Paneer","type":"veg"}`
	req := httptest.NewRequest("POST", "/api/menu", strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d", rec.Code)
	}
}

func TestDelete_Missing_Returns404(t *testing.T) {
	h := NewMenuHandler(&fakeRepo{})
	req := httptest.NewRequest("DELETE", "/api/menu/99", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "99")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.Delete(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
}

func TestRouter_AllowsConfiguredOrigins(t *testing.T) {
	router := NewRouter(NewMenuHandler(&fakeRepo{}), []string{
		"http://localhost:5173",
		"http://192.168.3.248:5173",
	})

	for _, origin := range []string{"http://localhost:5173", "http://192.168.3.248:5173"} {
		req := httptest.NewRequest(http.MethodGet, "/api/menu/", nil)
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != origin {
			t.Errorf("origin %q: want Access-Control-Allow-Origin %q, got %q", origin, origin, got)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/menu/", nil)
	req.Header.Set("Origin", "http://192.168.3.249:5173")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("unlisted origin should not be allowed, got %q", got)
	}
}
