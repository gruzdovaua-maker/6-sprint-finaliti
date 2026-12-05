package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создаём логгер. Пишем в stdout, с префиксом и датой/временем
	logger := log.New(os.Stdout, "morse: ", log.LstdFlags)

	// Создаём сервер через функцию. Внутри создаётся роутер, регистрируются хендлеры,
	// настраиваются таймауты
	srv := server.New(logger)

	// Запускаем сервер. ListenAndServe блокирует выполнение,
	// код ниже выполнится только если сервер упадёт
	logger.Println("starting server on :8080")
	if err := srv.ListenAndServe(); err != nil {
		// Тут по ТЗ- «Если при запуске сервера возникают ошибки,
		// выведите их с помощью логгера на уровне Fatal»
		logger.Fatalf("server failed: %v", err)
	}
}
