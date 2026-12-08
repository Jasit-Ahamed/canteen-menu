package delivery

import (
	"canteen-menu/internal/apperr"
	"canteen-menu/internal/domain"
	"canteen-menu/internal/httpx"
	"canteen-menu/internal/repo"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"time"
)

type MenuHandler struct{ repo repo.MenuRepository }

func NewMenuHandler(r repo.MenuRepository) *MenuHandler { return &MenuHandler{repo: r} }

type itemBody struct {
	Day  string `json:"day"`
	Name string `json:"name"`
	Type string `json:"type"`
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
	it := domain.MenuItem{Day: domain.Day(b.Day), Name: b.Name, Type: domain.Type(b.Type)}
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
	it := domain.MenuItem{ID: id, Day: domain.Day(b.Day), Name: b.Name, Type: domain.Type(b.Type)}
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

type loginBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// signToken produces an HMAC-SHA256 hex token: "role.timestamp.sig"
func signToken(role, secret string) string {
	payload := fmt.Sprintf("%s.%d", role, time.Now().Unix())
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return payload + "." + hex.EncodeToString(mac.Sum(nil))
}

func (h *MenuHandler) Login(w http.ResponseWriter, r *http.Request) {
	var b loginBody
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, apperr.NewValidation("invalid JSON body"))
		return
	}

	adminEmail := os.Getenv("ADMIN_EMAIL")
	adminPassword := os.Getenv("ADMIN_PASSWORD")
	secret := os.Getenv("TOKEN_SECRET")
	if secret == "" {
		secret = "canteen-secret-key"
	}

	role := "student"
	if b.Email == adminEmail {
		if b.Password != adminPassword {
			httpx.WriteError(w, apperr.NewUnauthorized("invalid credentials"))
			return
		}
		role = "admin"
	}

	token := signToken(role, secret)
	httpx.WriteJSON(w, 200, map[string]string{
		"token": token,
		"role":  role,
	})
}
