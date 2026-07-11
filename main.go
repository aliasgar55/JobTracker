package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ali/linkedin-jobs/internal/config"
	"github.com/ali/linkedin-jobs/internal/database"
	"github.com/ali/linkedin-jobs/internal/models"
	"github.com/ali/linkedin-jobs/internal/repository"
	"github.com/ali/linkedin-jobs/internal/router"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Auto migrate all models
  if err := db.AutoMigrate(&models.Company{}, &models.Job{}, &models.ScrapeParams{}, &models.ScrapeStats{}, &models.AppError{}, &models.JobStats{}, &models.JobStageHistory{}, &models.JobNote{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	repository.InitAppErrorRepo(db)

	r := router.New(db)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("server starting on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}
	log.Println("server stopped")
}
