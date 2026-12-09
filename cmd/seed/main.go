package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"inventory/internal/db"
	"inventory/internal/repo"
)

func createUser(ctx context.Context, userRepo *repo.UserRepo, username, password, role string) {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	err := userRepo.Create(ctx, username, string(hash), role)
	if err != nil {
		log.Printf("⚠️ Пользователь %s уже существует или ошибка: %v", username, err)
	} else {
		log.Printf("✅ Создан пользователь: %s (пароль: %s, роль: %s)", username, password, role)
	}
}

func main() {
	_ = godotenv.Load()
	dsn := os.Getenv("DATABASE_URL")
	ctx := context.Background()

	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	userRepo := repo.NewUserRepo(pool)

	// Создаем админа
	createUser(ctx, userRepo, "admin", "admin123", "admin")
	
	// Создаем обычного пользователя
	createUser(ctx, userRepo, "user", "user123", "viewer")
}