package main

import (
	"context"
	"fmt"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/user/go-backend-task/internal/repository"
	"github.com/user/go-backend-task/internal/routes"
	"github.com/user/go-backend-task/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	// 1. Init Config (Env vars mostly)
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPass := getEnv("DB_PASSWORD", "password")
	dbName := getEnv("DB_NAME", "userdb")
	serverPort := getEnv("SERVER_PORT", ":8080")

	// 2. Init Logger
	logger.Init()
	defer logger.Log.Sync()

	// 3. Connect to DB
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPass, dbHost, dbPort, dbName)
	ctx := context.Background()
	
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		logger.Log.Fatal("Unable to connect to database", zap.Error(err))
	}
	defer pool.Close()
	
	logger.Log.Info("Connected to database")

	// 4. Init Repository
	queries := repository.New(pool)
	
	// 5. Init Fiber App
	app := fiber.New()

	// 6. Setup Routes
	routes.SetupRoutes(app, queries)

	// 7. Start Server
	logger.Log.Info("Starting server", zap.String("port", serverPort))
	if err := app.Listen(serverPort); err != nil {
		logger.Log.Fatal("Server error", zap.Error(err))
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
