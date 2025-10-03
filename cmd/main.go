package main

import (
	"os"

	router "github.com/egortolbaev/todo-api/internal"
	"github.com/egortolbaev/todo-api/internal/storage"
)

func main() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "host=localhost port=5432 user=todo_user password=todo_pass dbname=todo_db sslmode=disable"
	}

	storage.InitDB(dsn)

	// Инициализация роутера (настройка маршрутов)
	r := router.SetupRouter()
	// Запуск HTTP сервера на порту 8080
	r.Run(":8080")
}
