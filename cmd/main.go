package main

import (
	"context"
	"final_test/internals/configs"
	"final_test/internals/routers"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// Load ENV (fallback kalau tidak ada file .env)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	// Init Database
	db, err := configs.InitDB()
	if err != nil {
		log.Printf("DB ERROR: %s", err.Error())
	}

	// Ping Database
	if err := configs.PingDB(db); err != nil {
		log.Printf("DB ERROR: %s", err.Error())
	}
	log.Println("Database Connected")

	// Init Redis
	rdb := configs.InitRedis()
	if cmd := rdb.Ping(context.Background()); cmd.Err() != nil {
		log.Println("Ping to Redis failed\nCause: ", cmd.Err().Error())
		return
	}
	log.Println("Redis Connected")
	defer rdb.Close()

	// Gunakan port dari ENV (default 8080)
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	router := routers.InitRouter(db, rdb)
	router.Run(":8080")
}
