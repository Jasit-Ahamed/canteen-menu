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

func (r *MenuRepo) List(ctx context.Context, day *domain.Day) ([]domain.MenuItem, error) {
	var (
		rows pgx.Rows
		err  error
	)
	if day == nil {
		rows, err = r.pool.Query(ctx, `SELECT id, day, name, type FROM menu_items ORDER BY id`)
	} else {
		rows, err = r.pool.Query(ctx, `SELECT id, day, name, type FROM menu_items WHERE day=$1 ORDER BY id`, *day)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.MenuItem
	for rows.Next() {
		var it domain.MenuItem
		if err := rows.Scan(&it.ID, &it.Day, &it.Name, &it.Type); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *MenuRepo) Create(ctx context.Context, it domain.MenuItem) (domain.MenuItem, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO menu_items (day, name, type) VALUES ($1,$2,$3)
		 RETURNING id, day, name, type`,
		it.Day, it.Name, it.Type,
	).Scan(&it.ID, &it.Day, &it.Name, &it.Type)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.MenuItem{}, domain.ErrDuplicateItem
	}
	return it, err
}

func (r *MenuRepo) Update(ctx context.Context, it domain.MenuItem) (domain.MenuItem, error) {
	err := r.pool.QueryRow(ctx,
		`UPDATE menu_items SET day=$1, name=$2, type=$3 WHERE id=$4
		 RETURNING id, day, name, type`,
		it.Day, it.Name, it.Type, it.ID,
	).Scan(&it.ID, &it.Day, &it.Name, &it.Type)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.MenuItem{}, domain.ErrItemNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.MenuItem{}, domain.ErrDuplicateItem
	}
	return it, err
}

func (r *MenuRepo) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM menu_items WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrItemNotFound
	}
	return nil
}
