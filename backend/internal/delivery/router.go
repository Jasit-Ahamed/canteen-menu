package delivery

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"net/http"
)

// Notice the change to []string here
func NewRouter(h *MenuHandler, allowedOrigins []string) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: false,
	}))

	// Serve images
	fileServer := http.FileServer(http.Dir("./uploads"))
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", fileServer))

	// Public routes
	r.Get("/api/menu", h.List)
	r.Get("/api/menu/", h.List)
	r.Post("/api/register", h.Register)
	r.Post("/api/login", h.Login)

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(h.AdminOnly)
		r.Post("/api/menu", h.Create)
		r.Put("/api/menu/{id}", h.Update)
		r.Delete("/api/menu/{id}", h.Delete)
		r.Post("/api/upload", h.UploadImage)
	})

	return r
}
