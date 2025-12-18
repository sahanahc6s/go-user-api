package main

import (
	"context"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/sahanahc6s/go-user-api/db/sqlc"
	"github.com/sahanahc6s/go-user-api/internal/handler"
	"github.com/sahanahc6s/go-user-api/internal/logger"
	"github.com/sahanahc6s/go-user-api/internal/middleware"
	"github.com/sahanahc6s/go-user-api/internal/repository"
	"github.com/sahanahc6s/go-user-api/internal/routes"
	"github.com/sahanahc6s/go-user-api/internal/service"
)

func main() {
	// ---- Database config ----
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL not set")
	}

	// ---- pgx pool ----
	pgxPool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pgxPool.Close()

	// ---- Convert pgx pool to *sql.DB (IMPORTANT) ----
	sqlDB := stdlib.OpenDBFromPool(pgxPool)
	defer sqlDB.Close()

	// ---- SQLC ----
	queries := sqlc.New(sqlDB)

	// ---- Logger ----
	appLogger := logger.InitLogger()
	defer appLogger.Sync()

	// ---- Fiber app ----
	app := fiber.New()

	// ---- Middleware ----
	app.Use(middleware.RequestLogger(appLogger))

	// ---- Dependency wiring ----
	userRepo := repository.NewUserRepository(queries)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// ---- Routes ----
	routes.RegisterRoutes(app, userHandler)

	// ---- Start server ----
	log.Fatal(app.Listen(":3000"))
}
