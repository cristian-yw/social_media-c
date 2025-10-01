package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InteractionsRepository struct {
	DB *pgxpool.Pool
}

func NewInteractionsRepository(db *pgxpool.Pool) *InteractionsRepository {
	return &InteractionsRepository{DB: db}
}

func (r *InteractionsRepository) LikePost(ctx context.Context, userID, postID uuid.UUID) error {
	_, err := r.DB.Exec(ctx, `
		INSERT INTO likes (user_id, post_id) VALUES ($1, $2)
	`, userID, postID)
	return err
}

func (r *InteractionsRepository) UnlikePost(ctx context.Context, userID, postID uuid.UUID) error {
	_, err := r.DB.Exec(ctx, `
		DELETE FROM likes WHERE user_id = $1 AND post_id = $2
	`, userID, postID)
	return err
}

func (r *InteractionsRepository) AddComment(ctx context.Context, userID, postID uuid.UUID, comment string) (uuid.UUID, error) {
	id := uuid.New()
	_, err := r.DB.Exec(ctx, `
		INSERT INTO comments (id, user_id, post_id, comment, created_at)
		VALUES ($1, $2, $3, $4, now())
	`, id, userID, postID, comment)
	return id, err
}
