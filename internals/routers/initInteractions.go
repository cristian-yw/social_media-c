package routers

import (
	"final_test/internals/handlers"
	"final_test/internals/middlewares"
	repository "final_test/internals/repositories"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitInteractionsRouter(routers *gin.Engine, db *pgxpool.Pool) {
	repo := repository.NewInteractionsRepository(db)
	handler := handlers.NewInteractionHandler(repo)

	routers.Use(middlewares.AuthMiddleware())
	post := routers.Group("/post")

	post.POST("/:id/like", handler.LikePost)
	post.DELETE("/:id/like", handler.UnlikePost)
	post.POST("/:id/comment", handler.AddComment)
}
