package main

import (
	"CatCafe/internal/middleware"
	"fmt"
	"log"
	"net/http"
	"os"

	"CatCafe/internal/database"
	"CatCafe/internal/domain"
	"CatCafe/internal/handlers"
	"CatCafe/internal/repository"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Успешное подключение к PostgreSQL!")

	err = db.AutoMigrate(
		&domain.Cat{},
		&domain.Session{},
		&domain.User{},
		&domain.Booking{},
	)
	if err != nil {
		log.Fatal("Ошибка создания таблиц: ", err)
	}

	fmt.Println("Все таблицы успешно созданы!")

	catRepo := repository.NewCatRepository(db)
	catHandler := handlers.NewCatHandler(catRepo)

	sessionRepo := repository.NewSessionRepository(db)
	sessionHandler := handlers.NewSessionHandler(sessionRepo)

	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET не настроен")
	}

	userRepo := repository.NewUserRepository(db)
	authHandler := handlers.NewAuthHandler(userRepo, []byte(secret))

	authMiddleware := middleware.NewAuthMiddleware(userRepo, []byte(secret))

	mux := http.NewServeMux()

	mux.HandleFunc("GET /cats", catHandler.List)
	mux.HandleFunc("GET /cats/{id}", catHandler.Get)
	mux.HandleFunc("POST /cats", authMiddleware.RequireAdmin(catHandler.Create))
	mux.HandleFunc("PATCH /cats/{id}", authMiddleware.RequireAdmin(catHandler.Update))
	mux.HandleFunc("DELETE /cats/{id}", authMiddleware.RequireAdmin(catHandler.Delete))

	mux.HandleFunc("GET /sessions", sessionHandler.List)
	mux.HandleFunc("GET /sessions/{id}", sessionHandler.Get)
	mux.HandleFunc("POST /sessions", authMiddleware.RequireAdmin(sessionHandler.Create))
	mux.HandleFunc("PATCH /sessions/{id}", authMiddleware.RequireAdmin(sessionHandler.Update))
	mux.HandleFunc("DELETE /sessions/{id}", authMiddleware.RequireAdmin(sessionHandler.Delete))

	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)

	mux.HandleFunc("GET /auth/me", authMiddleware.RequireUser(authHandler.Me))

	fmt.Println("Сервер запущен на http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
