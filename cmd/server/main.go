package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"inventory/internal/db"
	"inventory/internal/handlers"
	"inventory/internal/repo"
)

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()
	log.Println("✅ connected to PostgreSQL")

	compRepo := repo.NewComputerRepo(pool)
	compHandler := handlers.NewComputerHandler(compRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", compHandler.ListHTML)
	mux.HandleFunc("GET /search", compHandler.SearchHTML)
	mux.HandleFunc("GET /computers/new", compHandler.NewForm)
	mux.HandleFunc("GET /computers/{id}", compHandler.Details)
	mux.HandleFunc("POST /computers", compHandler.Create)
	mux.HandleFunc("DELETE /computers/{id}", compHandler.Delete)
	mux.HandleFunc("GET /computers/{id}/edit", compHandler.EditForm)
	mux.HandleFunc("PUT /computers/{id}", compHandler.Update)

	server := &http.Server{
		Addr:    os.Getenv("SERVER_ADDR"),
		Handler: mux,
	}

	go func() {
		log.Printf("🚀 Веб-сервер запущен на http://localhost%s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("👋 shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("http shutdown: %v", err)
	}
}