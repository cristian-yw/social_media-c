package routers

import (
	"final_test/internals/handlers"
	"final_test/internals/middlewares"
	repository "final_test/internals/repositories"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitFollowRouter(routers *gin.Engine, db *pgxpool.Pool) {
	repo := repository.NewFollowRepository(db)
	handler := handlers.NewFollowHandler(repo)

	routers.Use(middlewares.AuthMiddleware())
	router := routers.Group("/follow")

	{
		router.POST("/", handler.FollowUser)
		router.DELETE("/", handler.UnfollowUser)
	}
}
