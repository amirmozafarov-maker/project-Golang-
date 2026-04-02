package main

import (
	"log"
	"net/http"

	"tic_tac_toe/internal/di"
)

func main() {
	// Создаём контейнер зависимостей
	container := di.NewContainer()

	// Получаем настроенный роутер
	router := container.GetRouter()

	log.Println("🚀 Tic-Tac-Toe Server starting on :8080")
	log.Println("📌 Using net/http")
	log.Println("🎮 POST /game/{UUID} - make a move")

	// Запускаем сервер
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
