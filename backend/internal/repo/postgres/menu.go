package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"canteen-menu/internal/domain"
)

type MenuRepo struct{ pool *pgxpool.Pool }

func NewMenuRepo(pool *pgxpool.Pool) *MenuRepo { return &MenuRepo{pool: pool} }

// --- CREATE ---
func (r *MenuRepo) Create(ctx context.Context, it domain.MenuItem) (domain.MenuItem, error) {
	// 1. Start a transaction
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.MenuItem{}, err
	}
	defer tx.Rollback(ctx)

	// 2. Insert the main item
	err = tx.QueryRow(ctx,
		`INSERT INTO menu_items (meal, name, type, image_url) VALUES ($1,$2,$3,$4) RETURNING id`,
		it.Meal, it.Name, it.Type, it.ImageURL,
	).Scan(&it.ID)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.MenuItem{}, domain.ErrDuplicateItem
		}
		return domain.MenuItem{}, err
	}

	// 3. Insert the days into the item_days table
	for _, day := range it.Day {
		_, err := tx.Exec(ctx, `INSERT INTO item_days (item_id, day) VALUES ($1, $2)`, it.ID, day)
		if err != nil {
			return domain.MenuItem{}, err
		}
	}

	// 4. Commit the transaction
	if err := tx.Commit(ctx); err != nil {
		return domain.MenuItem{}, err
	}

	return it, nil
}

// --- UPDATE ---
func (r *MenuRepo) Update(ctx context.Context, it domain.MenuItem) (domain.MenuItem, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.MenuItem{}, err
	}
	defer tx.Rollback(ctx)

	// 1. Update the main item details
	err = tx.QueryRow(ctx,
		`UPDATE menu_items SET meal=$1, name=$2, type=$3, image_url=$4 WHERE id=$5 RETURNING id`,
		it.Meal, it.Name, it.Type, it.ImageURL, it.ID,
	).Scan(&it.ID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.MenuItem{}, domain.ErrItemNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.MenuItem{}, domain.ErrDuplicateItem
		}
		return domain.MenuItem{}, err
	}

	// 2. Delete all existing days for this item
	_, err = tx.Exec(ctx, `DELETE FROM item_days WHERE item_id = $1`, it.ID)
	if err != nil {
		return domain.MenuItem{}, err
	}

	// 3. Insert the new days
	for _, day := range it.Day {
		_, err := tx.Exec(ctx, `INSERT INTO item_days (item_id, day) VALUES ($1, $2)`, it.ID, day)
		if err != nil {
			return domain.MenuItem{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.MenuItem{}, err
	}

	return it, nil
}

// --- DELETE ---
func (r *MenuRepo) Delete(ctx context.Context, id int64) error {
	// Because of `ON DELETE CASCADE` in the database schema,
	// deleting the main item will automatically delete its days!
	tag, err := r.pool.Exec(ctx, `DELETE FROM menu_items WHERE id=$1`, id)
	if err != nil {
		return err
	}
	
	if tag.RowsAffected() == 0 {
		return domain.ErrItemNotFound
	}
	
	return nil
}

// --- LIST ---
func (r *MenuRepo) List(ctx context.Context, day *domain.Day) ([]domain.MenuItem, error) {
	// We use array_agg to combine multiple days into one Go array!
	query := `
		SELECT m.id, m.meal, m.name, m.type, COALESCE(m.image_url, ''),
		       array_agg(d.day) as days
		FROM menu_items m
		JOIN item_days d ON m.id = d.item_id
	`
	var rows pgx.Rows
	var err error

	if day != nil {
		query += ` WHERE d.day = $1 GROUP BY m.id ORDER BY m.id`
		rows, err = r.pool.Query(ctx, query, *day)
	} else {
		query += ` GROUP BY m.id ORDER BY m.id`
		rows, err = r.pool.Query(ctx, query)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.MenuItem
	for rows.Next() {
		var it domain.MenuItem
		if err := rows.Scan(&it.ID, &it.Meal, &it.Name, &it.Type, &it.ImageURL, &it.Day); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}