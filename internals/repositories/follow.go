package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FollowRepository struct {
	DB *pgxpool.Pool
}

func NewFollowRepository(db *pgxpool.Pool) *FollowRepository {
	return &FollowRepository{DB: db}
}

// Create follow
func (r *FollowRepository) CreateFollow(ctx context.Context, followerID, followingID uuid.UUID) error {
	_, err := r.DB.Exec(ctx, `
        INSERT INTO follows (follower_id, following_id) VALUES ($1, $2)
    `, followerID, followingID)
	return err
}

// Delete follow
func (r *FollowRepository) DeleteFollow(ctx context.Context, followerID, followingID uuid.UUID) error {
	_, err := r.DB.Exec(ctx, `
		DELETE FROM follows WHERE follower_id = $1 AND following_id = $2
	`, followerID, followingID)
	return err
}
