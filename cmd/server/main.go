package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gitdock/gitdock/internal/config"
	"github.com/gitdock/gitdock/internal/api"
	"github.com/gitdock/gitdock/internal/repository"
	"github.com/gitdock/gitdock/internal/repository/postgres"
	"github.com/gitdock/gitdock/internal/repository/mssql"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database repository
	var repo repository.Repository
	switch cfg.Database.Type {
	case "postgres":
		repo, err = postgres.NewRepository(cfg.Database.PostgreSQL)
		if err != nil {
			log.Fatalf("Failed to initialize PostgreSQL: %v", err)
		}
	case "mssql":
		repo, err = mssql.NewRepository(cfg.Database.MSSQL)
		if err != nil {
			log.Fatalf("Failed to initialize MSSQL: %v", err)
		}
	default:
		log.Fatalf("Unsupported database type: %s", cfg.Database.Type)
	}
	defer repo.Close()

	// Initialize HTTP server
	router := api.NewRouter(cfg, repo)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("GitDock server starting on port %d (DB: %s)", cfg.Server.Port, cfg.Database.Type)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
