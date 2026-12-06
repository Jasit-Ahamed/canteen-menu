package postgres

import (
	"canteen-menu/internal/domain"
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCreate_Duplicate_MapsToDomainError(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	pool.Exec(ctx, `DROP TABLE IF EXISTS menu_items;`)
	pool.Exec(ctx, `
		CREATE TABLE menu_items (
			id BIGSERIAL PRIMARY KEY, day TEXT NOT NULL, name TEXT NOT NULL,
			type TEXT NOT NULL CHECK (type IN ('veg','non-veg')),
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(), UNIQUE(day, name)
		);`)

	r := NewMenuRepo(pool)
	a := domain.MenuItem{Day: domain.Monday, Name: "Paneer", Type: domain.Veg}

	r.Create(ctx, a)
	_, err = r.Create(ctx, a)
	if err != domain.ErrDuplicateItem {
		t.Fatalf("want ErrDuplicateItem, got %v", err)
	}
}
