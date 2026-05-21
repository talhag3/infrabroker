package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/talhag3/infrabroker/internal/api"
	"github.com/talhag3/infrabroker/internal/infra/db"
)

func main() {
	// 1. Connect to Database
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgresql://infrabroker_user:infrabroker_password@localhost:5432/infrabroker?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Unable to ping database: %v\n", err)
	}
	log.Println("Connected to the database!")

	// 2. Initialize Repositories
	repo := db.NewPostgresRepo(pool)

	// 3. Setup Fiber HTTP Server
	app := fiber.New(fiber.Config{
		IdleTimeout: 5 * time.Second,
	})

	// Health Check
	app.Get("/health", func(c *fiber.Ctx) error {
		if err := pool.Ping(c.Context()); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "unhealthy"})
		}
		return c.JSON(fiber.Map{"status": "healthy"})
	})

	// OSB API Routes
	app.Put("/v2/service_instances/:instance_id", api.ProvisionResource(repo))
	app.Get("/v2/service_instances/:instance_id/last_operation", api.GetLastOperation(repo))

	// 4. Graceful Shutdown Setup
	go func() {
		if err := app.Listen(":3000"); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited properly")
}
