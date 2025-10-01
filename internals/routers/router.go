package routers

import (
	"final_test/internals/middlewares"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func InitRouter(db *pgxpool.Pool, rdb *redis.Client) *gin.Engine {
	router := gin.Default()
	router.Use(middlewares.CORSMiddleware)

	router.Static("/uploads", "public/uploads")

	InitAuthRouter(router, db)
	InitPostRouter(router, db, rdb)
	InitFollowRouter(router, db)
	InitInteractionsRouter(router, db)
	for _, ri := range router.Routes() {
		fmt.Printf("Registered route: %s %s\n", ri.Method, ri.Path)
	}

	return router
}
