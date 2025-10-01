package repository

import (
	"context"
	"encoding/json"
	"errors"
	"final_test/internals/models"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type PostRepository struct {
	DB  *pgxpool.Pool
	RDB *redis.Client
}

func NewPostRepository(db *pgxpool.Pool, rdb *redis.Client) *PostRepository {
	return &PostRepository{DB: db, RDB: rdb}
}

func (r *PostRepository) Create(ctx context.Context, post *models.Post) error {
	if post.Content == "" && post.ImageURL == nil {
		return errors.New("content or image_url is required")
	}
	query := `
		INSERT INTO post (user_id, content, image_url)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	return r.DB.QueryRow(ctx, query,
		post.UserID, post.Content, post.ImageURL,
	).Scan(&post.ID, &post.CreatedAt)
}

func (r *PostRepository) GetPostsFromFollowings(ctx context.Context, userID string) ([]models.Post, error) {
	cacheKey := fmt.Sprintf("feed:%s", userID)

	// 1. Cek cache Redis
	cached, err := r.RDB.Get(ctx, cacheKey).Result()
	if err == nil && cached != "" {
		var posts []models.Post
		if err := json.Unmarshal([]byte(cached), &posts); err == nil {
			return posts, nil
		}
	}

	// 2. Ambil daftar followings
	rows, err := r.DB.Query(ctx, `
		SELECT p.id, p.user_id, p.content, p.image_url, p.created_at
		FROM post p
		JOIN follows f ON p.user_id = f.following_id
		WHERE f.follower_id = $1
		ORDER BY p.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Content, &p.ImageURL, &p.CreatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}

	// 3. Simpan hasil ke Redis cache selama 1 menit
	data, _ := json.Marshal(posts)
	r.RDB.Set(ctx, cacheKey, data, time.Minute)

	return posts, nil
}
