package postgres

import (
	"canteen-menu/internal/domain"
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct{ pool *pgxpool.Pool }

func NewUserRepo(pool *pgxpool.Pool) *UserRepo { return &UserRepo{pool: pool} }

func (r *UserRepo) Create(ctx context.Context, u domain.User) (domain.User, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO users (full_name, email, student_id, password_hash, role) 
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, full_name, email, student_id, role`,
		u.FullName, u.Email, u.StudentID, u.PasswordHash, u.Role,
	).Scan(&u.ID, &u.FullName, &u.Email, &u.StudentID, &u.Role)

	return u, err
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx,
		`SELECT id, full_name, email, student_id, password_hash, role 
		 FROM users WHERE email = $1`, email,
	).Scan(&u.ID, &u.FullName, &u.Email, &u.StudentID, &u.PasswordHash, &u.Role)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrItemNotFound
	}
	return u, err
}
