package repository

import (
	"context"
	"errors"
	"final_test/internals/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	DB *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{DB: db}
}

// Insert user baru
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (email, password, name, avatar, bio) 
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`
	return r.DB.QueryRow(ctx, query,
		user.Email, user.Password, user.Name, user.Avatar, user.Bio,
	).Scan(&user.ID, &user.CreatedAt)
}

// Cari user by email
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	user := models.User{}
	query := `SELECT id, email, password, name, avatar, bio, created_at FROM users WHERE email=$1`
	err := r.DB.QueryRow(ctx, query, email).
		Scan(&user.ID, &user.Email, &user.Password, &user.Name, &user.Avatar, &user.Bio, &user.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}
