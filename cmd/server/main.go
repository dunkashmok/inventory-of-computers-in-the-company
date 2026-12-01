package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"inventory/internal/db"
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

	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM computers").Scan(&count); err != nil {
		log.Fatalf("query: %v", err)
	}
	log.Printf("📊 computers in db: %d", count)

	<-ctx.Done()
	log.Println("👋 shutting down")
}