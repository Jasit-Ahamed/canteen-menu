package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"canteen-menu/internal/domain"
)

func TestCreate_Duplicate_MapsToDomainError(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run this test")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	// Clean slate
	pool.Exec(ctx, `DROP TABLE IF EXISTS menu_items;`)
	
	// Create table with the NEW meal constraint
	_, err = pool.Exec(ctx, `
		CREATE TABLE menu_items (
			id BIGSERIAL PRIMARY KEY,
			day TEXT NOT NULL,
			meal TEXT NOT NULL CHECK (meal IN ('breakfast', 'lunch', 'dinner')),
			name TEXT NOT NULL,
			type TEXT NOT NULL CHECK (type IN ('veg','non-veg')),
			image_url TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE(day, meal, name)
		);`)
	if err != nil {
		t.Fatal(err)
	}

	r := NewMenuRepo(pool)
	
	// Create an item
	a := domain.MenuItem{Day: domain.Monday, Meal: domain.Breakfast, Name: "Pancakes", Type: domain.Veg}
	if _, err := r.Create(ctx, a); err != nil {
		t.Fatalf("first create failed: %v", err)
	}
	
	// 1. Try to create the EXACT same item (Should fail)
	_, err = r.Create(ctx, a)
	if err != domain.ErrDuplicateItem {
		t.Fatalf("want ErrDuplicateItem, got %v", err)
	}

	// 2. Create the same item for LUNCH (Should succeed)
	b := domain.MenuItem{Day: domain.Monday, Meal: domain.Lunch, Name: "Pancakes", Type: domain.Veg}
	if _, err := r.Create(ctx, b); err != nil {
		t.Fatalf("should allow same name on different meal, got: %v", err)
	}
}