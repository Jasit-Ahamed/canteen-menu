package delivery

import (
	// "net/http"
	// "os"
	// "strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func NewRouter(h *MenuHandler) *chi.Mux {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://192.168.3.248:5173"}, 
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true, // REQUIRED FOR COOKIES
	}))

	// --- PUBLIC ROUTES ---
	// Auth routes
	r.Post("/api/register", h.Register)
	r.Post("/api/login", h.Login)
	r.Post("/api/logout", h.Logout)

	// Read-only Menu route (Anyone can view)
	r.Get("/api/menu", h.List)
	r.Get("/api/menu/", h.List) // Handles trailing slash

	// --- PROTECTED ROUTES (Admin Only) ---
	// We use a Group to protect these routes with the AdminOnly middleware
	r.Group(func(r chi.Router) {
		r.Use(h.AdminOnly) // <-- THE SECURITY GUARD APPLIES TO ALL ROUTES BELOW

		r.Post("/api/menu", h.Create)
		r.Post("/api/menu/", h.Create)
		r.Put("/api/menu/{id}", h.Update)
		r.Delete("/api/menu/{id}", h.Delete)
		r.Post("/api/upload", h.UploadImage) // Don't forget your upload route!
	})

	return r
}