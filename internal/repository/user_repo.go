package repository

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"hotelBook/internal/model"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(
	ctx context.Context,
	email string,
	passwordHash string,
	role string,
) (*model.User, error) {

	query := `
		INSERT INTO users (email, password_hash, role)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	user := &model.User{
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
	}

	err := r.pool.QueryRow(ctx, query, email, passwordHash, role).
		Scan(&user.ID, &user.CreatedAt)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*model.User, error) {

	query := `
		SELECT id, email, password_hash, role, created_at
		FROM users
		WHERE email = $1
	`

	user := &model.User{}

	err := r.pool.QueryRow(ctx, query, email).
		Scan(
			&user.ID,
			&user.Email,
			&user.PasswordHash,
			&user.Role,
			&user.CreatedAt,
		)

	if err != nil {
		return nil, err
	}

	return user, nil
}
