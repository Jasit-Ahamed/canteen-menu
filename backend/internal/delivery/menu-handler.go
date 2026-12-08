package delivery

import (
	"net/http"

	"canteen-menu/internal/apperr"
	"canteen-menu/internal/domain"
	"canteen-menu/internal/httpx"
	"canteen-menu/internal/repo"
)

type MenuHandler struct {
	repo     repo.MenuRepository
	userRepo repo.UserRepository
}

func NewMenuHandler(r repo.MenuRepository, userRepos ...repo.UserRepository) *MenuHandler {
	h := &MenuHandler{repo: r}
	if len(userRepos) > 0 {
		h.userRepo = userRepos[0]
	}
	return h
}

// Updated struct to accept image_url from the frontend JSON
type itemBody struct {
	Day      string `json:"day"`
	Name     string `json:"name"`
	Meal     string `json:"meal"`
	Type     string `json:"type"`
	ImageURL string `json:"image_url"`
}

func (h *MenuHandler) List(w http.ResponseWriter, r *http.Request) {
	var dayPtr *domain.Day
	if d := r.URL.Query().Get("day"); d != "" {
		day := domain.Day(d)
		if !day.Valid() {
			httpx.WriteError(w, domain.ErrInvalidDay)
			return
		}
		dayPtr = &day
	}
	items, err := h.repo.List(r.Context(), dayPtr)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if items == nil {
		items = []domain.MenuItem{}
	}
	httpx.WriteJSON(w, 200, map[string]any{"items": items})
}

func (h *MenuHandler) Create(w http.ResponseWriter, r *http.Request) {
	var b itemBody
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, apperr.NewValidation("invalid JSON body"))
		return
	}

	// Added ImageURL here
	it := domain.MenuItem{
		Day:      domain.Day(b.Day),
		Name:     b.Name,
		Meal:     domain.Meal(b.Meal),
		Type:     domain.Type(b.Type),
		ImageURL: b.ImageURL,
	}

	if err := it.Validate(); err != nil {
		httpx.WriteError(w, err)
		return
	}

	created, err := h.repo.Create(r.Context(), it)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, 201, created)
}

func (h *MenuHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, apperr.NewValidation("invalid id"))
		return
	}

	var b itemBody
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, apperr.NewValidation("invalid JSON body"))
		return
	}

	// Added ImageURL here as well
	it := domain.MenuItem{
		ID:       id,
		Day:      domain.Day(b.Day),
		Name:     b.Name,
		Meal:     domain.Meal(b.Meal),
		Type:     domain.Type(b.Type),
		ImageURL: b.ImageURL,
	}

	if err := it.Validate(); err != nil {
		httpx.WriteError(w, err)
		return
	}

	updated, err := h.repo.Update(r.Context(), it)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, 200, updated)
}

func (h *MenuHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, apperr.NewValidation("invalid id"))
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
