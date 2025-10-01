package routers

import (
	"final_test/internals/handlers"
	"final_test/internals/pkg"
	repository "final_test/internals/repositories"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitAuthRouter(routers *gin.Engine, db *pgxpool.Pool) {
	repo := repository.NewUserRepository(db)

	// hash config wajib di-set
	hashCfg := pkg.NewHashConfig()
	hashCfg.UseRecommended()

	handler := handlers.NewAuthHandler(repo, hashCfg)

	auth := routers.Group("/auth")

	// Login: POST /auth/login
	auth.POST("/login", handler.Login)

	// Register: POST /auth/register
	auth.POST("/register", handler.Register)
}
