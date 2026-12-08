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

// Register handles student account creation.
func (h *MenuHandler) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		FullName  string `json:"full_name"`
		Email     string `json:"email"`
		StudentID string `json:"student_id"`
		Password  string `json:"password"`
	}

	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteJSON(w, 400, map[string]string{
			"error": "Invalid JSON body",
		})
		return
	}

	body.Email = strings.TrimSpace(body.Email)

	if body.Email == "" || strings.TrimSpace(body.Password) == "" {
		httpx.WriteJSON(w, 400, map[string]string{
			"error": "Email and password are required",
		})
		return
	}

	if h.userRepo == nil {
		httpx.WriteJSON(w, 500, map[string]string{
			"error": "User repository is not configured",
		})
		return
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(body.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		httpx.WriteJSON(w, 500, map[string]string{
			"error": "Failed to hash password",
		})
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
		httpx.WriteJSON(w, 400, map[string]string{
			"error": err.Error(),
		})
		return
	}

	createdUser, err := h.userRepo.Create(r.Context(), newUser)
	if err != nil {
		httpx.WriteJSON(w, 400, map[string]string{
			"error": "Email or Student ID already exists",
		})
		return
	}

	httpx.WriteJSON(w, 201, map[string]any{
		"message": "Account created successfully",
		"email":   createdUser.Email,
	})
}

// Login supports both Admin and Student authentication.
func (h *MenuHandler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteJSON(w, 400, map[string]string{
			"error": "Invalid JSON",
		})
		return
	}

	body.Email = strings.TrimSpace(body.Email)

	if body.Email == "" || body.Password == "" {
		httpx.WriteJSON(w, 400, map[string]string{
			"error": "Email and password are required",
		})
		return
	}

	var role string

	// Admin authentication
	adminEmail := os.Getenv("ADMIN_EMAIL")
	adminPassword := os.Getenv("ADMIN_PASSWORD")

	if adminEmail != "" &&
		body.Email == adminEmail &&
		body.Password == adminPassword {
		role = "admin"
	} else {
		// Student authentication
		if h.userRepo == nil {
			httpx.WriteJSON(w, 500, map[string]string{
				"error": "User repository is not configured",
			})
			return
		}

		user, err := h.userRepo.FindByEmail(
			r.Context(),
			body.Email,
		)

		if err != nil || user.Role != "student" {
			httpx.WriteJSON(w, 401, map[string]string{
				"error": "Invalid email or password",
			})
			return
		}

		// Compare entered password with stored bcrypt hash.
		err = bcrypt.CompareHashAndPassword(
			[]byte(user.PasswordHash),
			[]byte(body.Password),
		)

		if err != nil {
			httpx.WriteJSON(w, 401, map[string]string{
				"error": "Invalid email or password",
			})
			return
		}

		role = "student"
	}

	// Generate JWT
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		httpx.WriteJSON(w, 500, map[string]string{
			"error": "JWT_SECRET is not configured",
		})
		return
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"email": body.Email,
			"role":  role,
			"exp":   time.Now().Add(24 * time.Hour).Unix(),
		},
	)

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		httpx.WriteJSON(w, 500, map[string]string{
			"error": "Could not generate token",
		})
		return
	}

	httpx.WriteJSON(w, 200, map[string]any{
		"message": "Login successful",
		"token":   tokenString,
		"email":   body.Email,
		"role":    role,
	})
}
