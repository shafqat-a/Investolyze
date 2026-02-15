package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/shafqat-a/Investolyze/backend/internal/api"
	"github.com/shafqat-a/Investolyze/backend/internal/config"
	"github.com/shafqat-a/Investolyze/backend/internal/scraper"
	"github.com/shafqat-a/Investolyze/backend/internal/scraper/providers/flippa"
	mongostore "github.com/shafqat-a/Investolyze/backend/internal/store/mongo"
	pgstore "github.com/shafqat-a/Investolyze/backend/internal/store/postgres"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()
	gin.SetMode(cfg.GinMode)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Connect to PostgreSQL
	pgPool, err := pgstore.NewPool(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer pgPool.Close()
	log.Println("Connected to PostgreSQL")

	// Connect to MongoDB
	mongoClient, err := mongostore.NewClient(ctx, cfg.MongoURI)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer func() {
		if err := mongoClient.Disconnect(context.Background()); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
	}()
	log.Println("Connected to MongoDB")

	mongoDB := mongoClient.Database(cfg.MongoDB)

	// Run migrations
	if err := runMigrations(cfg.PostgresDSN, cfg.MigrationsDir); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Setup scrape engine with providers
	engine := scraper.NewEngine(pgPool, mongoDB)
	engine.Register(flippa.New(cfg.FlippaEmail, cfg.FlippaPassword))

	// Setup router
	router := api.NewRouter(pgPool, mongoDB, engine)

	srv := &http.Server{
		Addr:    "0.0.0.0:" + cfg.ServerPort,
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		log.Printf("Server starting on :%s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited")
}
