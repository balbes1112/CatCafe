package main

import (
	"fmt"
	"log"

	"CatCafe/internal/database"
	"CatCafe/internal/domain"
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
}
