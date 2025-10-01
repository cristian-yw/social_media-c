package routers

import (
	"final_test/internals/handlers"
	"final_test/internals/middlewares"
	repository "final_test/internals/repositories"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func InitPostRouter(routers *gin.Engine, db *pgxpool.Pool, rdb *redis.Client) {
	repo := repository.NewPostRepository(db, rdb)
	handler := handlers.NewPostHandler(repo)

	routers.Use(middlewares.AuthMiddleware())
	post := routers.Group("/post")

	// Post: POST /post
	post.POST("", handler.CreatePost)

	post.GET("/feed", handler.GetFeed)

}
