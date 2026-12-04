package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server это обёртка над http.Server, хранит логгер для удобства
type Server struct {
	logger *log.Logger
	server *http.Server
}

// New создаёт роутер, регистрирует в нём хендлеры,
// настраивает http.Server с таймаутами по ТЗ и возвращает обёртку
func New(logger *log.Logger) *Server {
	// Создаём роутер стандартный http.ServeMux из net/http
	mux := http.NewServeMux()

	// Создаём Handler с логгером и регистрируем два маршрута
	h := handlers.New(logger)
	mux.HandleFunc("/", h.Index)        // отдать форму
	mux.HandleFunc("/upload", h.Upload) // принять файл и конвертировать

	// Настраиваю http.Server по ТЗ
	srv := &http.Server{
		Addr:         ":8080",          // слушаем порт 8080 на всех интерфейсах
		Handler:      mux,              // роутер
		ErrorLog:     logger,           // логгер для внутренних ошибок сервера
		ReadTimeout:  5 * time.Second,  // максимум на чтение запроса
		WriteTimeout: 10 * time.Second, // максимум на запись ответа
		IdleTimeout:  15 * time.Second, // максимум на ожидание следующего запроса (keep-alive)
	}

	return &Server{
		logger: logger,
		server: srv,
	}
}

// ListenAndServe запускает сервер. Возвращает ошибку, если не удалось запуститься или если сервер аварийно завершился
func (s *Server) ListenAndServe() error {
	return s.server.ListenAndServe()
}
