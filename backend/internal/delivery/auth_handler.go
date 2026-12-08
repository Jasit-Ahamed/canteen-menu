package delivery

import (
	"net/http"
	"os"
	"strings"
	"time"

	"canteen-menu/internal/domain"
	"canteen-menu/internal/httpx"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func (h *MenuHandler) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		FullName  string `json:"full_name"`
		Email     string `json:"email"`
		StudentID string `json:"student_id"`
		Password  string `json:"password"`
	}

	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteJSON(w, 400, map[string]string{"error": "Invalid JSON body"})
		return
	}

	if strings.TrimSpace(body.Password) == "" {
		httpx.WriteJSON(w, 400, map[string]string{"error": "password is required"})
		return
	}
	if h.userRepo == nil {
		httpx.WriteJSON(w, 500, map[string]string{"error": "User repository is not configured"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.WriteJSON(w, 500, map[string]string{"error": "Failed to hash password"})
		return
	}

	newUser := domain.User{
		FullName:     body.FullName,
		Email:        body.Email,
		StudentID:    body.StudentID,
		PasswordHash: string(hash),
		Role:         "student",
	}

	if err := newUser.Validate(); err != nil {
		httpx.WriteJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	createdUser, err := h.userRepo.Create(r.Context(), newUser)
	if err != nil {
		httpx.WriteJSON(w, 400, map[string]string{"error": "Email or Student ID already exists"})
		return
	}

	httpx.WriteJSON(w, 201, map[string]any{
		"message": "Account created successfully",
		"email":   createdUser.Email,
	})
}
func (h *MenuHandler) Login(w http.ResponseWriter, r *http.Request) {

	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteJSON(w, 400, map[string]string{"error": "Invalid JSON"})
		return
	}

	adminEmail := os.Getenv("ADMIN_EMAIL")
	adminPass := os.Getenv("ADMIN_PASSWORD")

	if body.Email != adminEmail || body.Password != adminPass {
		httpx.WriteJSON(w, 401, map[string]string{"error": "Invalid email or password"})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email": body.Email,
		"role":  "admin",
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	})

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		httpx.WriteJSON(w, 500, map[string]string{"error": "JWT_SECRET is not configured"})
		return
	}
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		httpx.WriteJSON(w, 500, map[string]string{"error": "Could not generate token"})
		return
	}

	httpx.WriteJSON(w, 200, map[string]any{
		"message": "Login successful",
		"token":   tokenString,
		"email":   body.Email,
	})

}
