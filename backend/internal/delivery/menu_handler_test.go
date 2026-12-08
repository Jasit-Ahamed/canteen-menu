package delivery

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"canteen-menu/internal/domain"
)

// --- FAKE REPOSITORIES ---

type fakeRepo struct{ items []domain.MenuItem }

func (f *fakeRepo) List(_ context.Context, day *domain.Day) ([]domain.MenuItem, error) {
	if day == nil {
		return f.items, nil
	}
	var out []domain.MenuItem
	for _, it := range f.items {
		for _, d := range it.Day {
			if d == *day {
				out = append(out, it)
				break // Found it for this day, move to next item
			}
		}
	}
	return out, nil
}

func (f *fakeRepo) Create(_ context.Context, it domain.MenuItem) (domain.MenuItem, error) {
	for _, x := range f.items {
		// Duplicate rule: Same Meal + Same Name (Days don't matter)
		if x.Meal == it.Meal && x.Name == it.Name {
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
			for j, y := range f.items {
				// Check if renaming it causes a duplicate
				if j != i && y.Meal == it.Meal && y.Name == it.Name {
					return domain.MenuItem{}, domain.ErrDuplicateItem
				}
			}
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

// Fake User Repo (Needed so NewMenuHandler doesn't crash)
type fakeUserRepo struct{}

func (f *fakeUserRepo) Create(_ context.Context, u domain.User) (domain.User, error) {
	return u, nil
}
func (f *fakeUserRepo) FindByEmail(_ context.Context, email string) (domain.User, error) {
	return domain.User{}, domain.ErrItemNotFound
}

func setupHandler() *MenuHandler {
	return NewMenuHandler(&fakeRepo{}, &fakeUserRepo{})
}

// --- TESTS ---

func TestCreate_Success_Returns201(t *testing.T) {
	h := setupHandler()
	
	// JSON updated to use "days" array
	body := `{"days":["monday", "tuesday"],"meal":"breakfast","name":"Pancakes","type":"veg"}`
	req := httptest.NewRequest("POST", "/api/menu", strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d (body: %s)", rec.Code, rec.Body.String())
	}
}

func TestCreate_Duplicate_Returns409(t *testing.T) {
	menuRepo := &fakeRepo{items: []domain.MenuItem{
		// Setup requires a Meal + Name
		{ID: 1, Day: []domain.Day{domain.Monday}, Meal: domain.Breakfast, Name: "Pancakes", Type: domain.Veg},
	}}
	h := NewMenuHandler(menuRepo, &fakeUserRepo{})

	// Attempting to create the same Meal + Name on a DIFFERENT day. Should still fail!
	body := `{"days":["friday"],"meal":"breakfast","name":"Pancakes","type":"veg"}`
	req := httptest.NewRequest("POST", "/api/menu", strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d (body: %s)", rec.Code, rec.Body.String())
	}
}

func TestCreate_EmptyDays_Returns400(t *testing.T) {
	h := setupHandler()
	
	// Sending an empty array for days should be rejected by Validate()
	body := `{"days":[],"meal":"breakfast","name":"Pancakes","type":"veg"}`
	req := httptest.NewRequest("POST", "/api/menu", strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestDelete_Missing_Returns404(t *testing.T) {
	h := setupHandler()
	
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