
package delivery

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"canteen-menu/internal/httpx"
)

func (h *MenuHandler) AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Get the Authorization header
		authHeader := r.Header.Get("Authorization")
		
		// 2. Check if it exists and starts with "Bearer "
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			httpx.WriteJSON(w, 401, map[string]any{
				"statusCode": 401,
				"message":    "Missing authorization token",
				"error":      "Unauthorized",
			})
			return
		}

		// 3. Extract the token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// 4. Verify the token
		secret := os.Getenv("JWT_SECRET")
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			httpx.WriteJSON(w, 401, map[string]any{
				"statusCode": 401,
				"message":    "Invalid or expired token",
				"error":      "Unauthorized",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}
func (h *MenuHandler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    "",
		Path:     "/",
		Expires:  time.Now().Add(-1 * time.Hour), // Expire it immediately
		HttpOnly: true,
	})
	httpx.WriteJSON(w, 200, map[string]string{"message": "Logged out"})
}