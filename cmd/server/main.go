package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/sessions"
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

	// Создаем хранилище сессий (в проде ключ должен быть длинным и секретным!)
	store := sessions.NewCookieStore([]byte("super-secret-key-change-in-prod"))

	// Инициализируем репозитории
	compRepo := repo.NewComputerRepo(pool)
	userRepo := repo.NewUserRepo(pool)

	// Инициализируем обработчики
	compHandler := handlers.NewComputerHandler(compRepo)
	authHandler := handlers.NewAuthHandler(userRepo, store)

	mux := http.NewServeMux()

	// Публичные маршруты (доступны без входа)
	mux.HandleFunc("GET /login", authHandler.LoginPage)
	mux.HandleFunc("POST /login", authHandler.LoginSubmit)
	mux.HandleFunc("GET /logout", authHandler.Logout)

	// Настраиваем middleware
	auth := handlers.AuthMiddleware(store)
	admin := handlers.AdminMiddleware(store)

	// Защищенные маршруты (доступны только после входа)
	mux.Handle("GET /", auth(http.HandlerFunc(compHandler.ListHTML)))
	mux.Handle("GET /search", auth(http.HandlerFunc(compHandler.SearchHTML)))
	mux.Handle("GET /computers/{id}", auth(http.HandlerFunc(compHandler.Details)))
	
	// Маршруты только для Администратора (добавление, изменение, удаление)
	mux.Handle("GET /computers/new", auth(admin(http.HandlerFunc(compHandler.NewForm))))
	mux.Handle("POST /computers", auth(admin(http.HandlerFunc(compHandler.Create))))
	mux.Handle("DELETE /computers/{id}", auth(admin(http.HandlerFunc(compHandler.Delete))))
	mux.Handle("GET /computers/{id}/edit", auth(admin(http.HandlerFunc(compHandler.EditForm))))
	mux.Handle("PUT /computers/{id}", auth(admin(http.HandlerFunc(compHandler.Update))))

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