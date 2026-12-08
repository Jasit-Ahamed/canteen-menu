package delivery

import (
	"canteen-menu/internal/domain"
	"canteen-menu/internal/httpx"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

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
		httpx.WriteJSON(w, 400, map[string]string{"error": "Invalid JSON"})
		return
	}

	adminEmail := os.Getenv("ADMIN_EMAIL")
	adminHash := os.Getenv("ADMIN_PASSWORD_HASH")

	log.Printf("DEBUG: Email from frontend: '%s'", body.Email)
	log.Printf("DEBUG: Admin email from .env: '%s'", adminEmail)
	log.Printf("DEBUG: Hash from .env: '%s'", adminHash)
	log.Printf("DEBUG: Password typed: '%s'", body.Password)

	var role string
	var validPassword bool

	if body.Email == adminEmail {
		// Compare the plain text typed password with the hash in .env
		err := bcrypt.CompareHashAndPassword([]byte(adminHash), []byte(body.Password))

		// --- DEBUG LOG ---
		log.Printf("DEBUG: Bcrypt error result: %v", err)
		// -----------------

		if err == nil {
			role = "admin"
			validPassword = true
		}
	} else {
		// Check Database for Student
		user, err := h.userRepo.FindByEmail(r.Context(), body.Email)
		if err == nil {
			err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(body.Password))
			if err == nil {
				role = user.Role
				validPassword = true
			}
		}
	}

	if !validPassword {
		httpx.WriteJSON(w, 401, map[string]string{"error": "Invalid email or password"})
		return
	}

	// Simple check (Assuming you already set up bcrypt comparison as discussed)
	//if body.Email != adminEmail || bcrypt.CompareHashAndPassword([]byte(adminHash), []byte(body.Password)) != nil {
	//	httpx.WriteJSON(w, 401, map[string]string{"error": "Invalid email or password"})
	//	return
	//}

	// 1. Create the Token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email": body.Email,
		"role":  role,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	})
	secret := os.Getenv("JWT_SECRET")
	tokenString, _ := token.SignedString([]byte(secret))

	// SET THE HTTP-ONLY COOKIE
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    tokenString,
		Path:     "/",
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteNoneMode,
	})

	// Return success (No token in the JSON!)
	httpx.WriteJSON(w, 200, map[string]any{
		"message": "Login successful",
		"email":   body.Email,
		"role":    role,
		"token":   tokenString,
	})
}
