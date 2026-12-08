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

func NewMenuHandler(r repo.MenuRepository, u repo.UserRepository) *MenuHandler {
	return &MenuHandler{repo: r, userRepo: u}
}

// Updated struct: Days is now an array of strings
type itemBody struct {
	Days     []string `json:"days"`
	Meal     string   `json:"meal"`
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	ImageURL string   `json:"image_url"`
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
	
	// Convert []string to []domain.Day
	var domainDays []domain.Day
	for _, d := range b.Days {
		domainDays = append(domainDays, domain.Day(d))
	}

	it := domain.MenuItem{
		Day:     domainDays,
		Meal:     domain.Meal(b.Meal), 
		Name:     b.Name, 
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
	
	// Convert []string to []domain.Day
	var domainDays []domain.Day
	for _, d := range b.Days {
		domainDays = append(domainDays, domain.Day(d))
	}

	it := domain.MenuItem{
		ID:       id, 
		Day:     domainDays, 
		Meal:     domain.Meal(b.Meal), 
		Name:     b.Name, 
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