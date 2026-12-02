package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"inventory/internal/db"
	"inventory/internal/models"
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

	// Инициализируем репозиторий
	compRepo := repo.NewComputerRepo(pool)

	// 1. Создаем тестовый компьютер
	newComp := &models.Computer{
		InventoryNumber: "INV-001",
		Hostname:        "PC-DEV-01",
		Status:          "in_use",
	}
	id, err := compRepo.Create(ctx, newComp)
	if err != nil {
		log.Printf("⚠️ Ошибка создания (возможно, запись уже существует): %v", err)
	} else {
		log.Printf("✅ Создан компьютер с ID: %d", id)
	}

	// 2. Получаем список всех компьютеров
	comps, err := compRepo.List(ctx)
	if err != nil {
		log.Fatalf("list: %v", err)
	}

	log.Printf("📊 Всего компьютеров в базе: %d", len(comps))
	for _, c := range comps {
		log.Printf("   - [%d] %s (%s), статус: %s", c.ID, c.Hostname, c.InventoryNumber, c.Status)
	}

	<-ctx.Done()
	log.Println("👋 shutting down")
}