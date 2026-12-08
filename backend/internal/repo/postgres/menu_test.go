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

	// 1. Clean slate (Drop new table first due to foreign key)
	pool.Exec(ctx, `DROP TABLE IF EXISTS item_days;`)
	pool.Exec(ctx, `DROP TABLE IF EXISTS menu_items;`)
	
	// 2. Create the NEW schema
	_, err = pool.Exec(ctx, `
		CREATE TABLE menu_items (
			id BIGSERIAL PRIMARY KEY,
			meal TEXT NOT NULL CHECK (meal IN ('breakfast', 'lunch', 'dinner')),
			name TEXT NOT NULL,
			type TEXT NOT NULL CHECK (type IN ('veg','non-veg')),
			image_url TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE(meal, name)
		);
		
		CREATE TABLE item_days (
			item_id BIGINT REFERENCES menu_items(id) ON DELETE CASCADE,
			day TEXT NOT NULL,
			PRIMARY KEY (item_id, day)
		);
	`)
	if err != nil {
		t.Fatal(err)
	}

	r := NewMenuRepo(pool)
	
	// Create an item with multiple days
	a := domain.MenuItem{
		Day: []domain.Day{domain.Monday, domain.Friday}, 
		Meal: domain.Breakfast, 
		Name: "Pancakes", 
		Type: domain.Veg,
	}
	
	if _, err := r.Create(ctx, a); err != nil {
		t.Fatalf("first create failed: %v", err)
	}
	
	// Try to create the exact same item again (Should fail)
	_, err = r.Create(ctx, a)
	if err != domain.ErrDuplicateItem {
		t.Fatalf("want ErrDuplicateItem, got %v", err)
	}

	// Test Delete Cascade
	createdID := int64(1)
	if err := r.Delete(ctx, createdID); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	
	// Verify days were deleted (ON DELETE CASCADE)
	var count int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM item_days WHERE item_id = $1`, createdID).Scan(&count)
	if count != 0 {
		t.Fatalf("expected item_days to be cascade deleted, but found %d rows", count)
	}
}