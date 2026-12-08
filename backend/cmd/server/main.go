package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"canteen-menu/internal/delivery"
	"canteen-menu/internal/repo/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	frontend := os.Getenv("FRONTEND_ORIGIN")
	if frontend == "" {
		frontend = "http://localhost:5173"
	}
	frontendOrigins := make([]string, 0)
	for _, origin := range strings.Split(frontend, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			frontendOrigins = append(frontendOrigins, origin)
		}
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal("db connect: ", err)
	}
	defer pool.Close()

	// Auto-run migration on startup
	sqlBytes, err := os.ReadFile("migrations/0001_init.sql")
	if err != nil {
		log.Fatal("read migration: ", err)
	}
	if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil {
		log.Fatal("migrate: ", err)
	}

	menuRepo := postgres.NewMenuRepo(pool)
	userRepo := postgres.NewUserRepo(pool)
	handler := delivery.NewMenuHandler(menuRepo, userRepo)
	router := delivery.NewRouter(handler, frontendOrigins)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	log.Println("listening on :" + port)
	log.Fatal(srv.ListenAndServe())
}
