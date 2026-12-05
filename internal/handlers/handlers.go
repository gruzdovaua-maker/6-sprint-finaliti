package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

type Handler struct {
	logger *log.Logger
}

// New создаёт Handler с переданным логгером
func New(logger *log.Logger) *Handler {
	return &Handler{logger: logger}
}

// Index отдаёт HTML-страницу с формой (index.html)
// Это хендлер для корневого пути "/"
func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	// http.ServeFile сам откроет файл, определит Content-Type,
	// отдаст его клиенту и обработает ошибки (404 и т.д.)
	http.ServeFile(w, r, "index.html")
}

// Upload принимает файл из формы, определяет его тип, конвертирует содержимое и возвращает результат
// Это хендлер для пути "/upload"
func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	// Парсим multipart-форму. Аргумент- максимальный размер
	//    в памяти (10 МБ); всё, что больше, будет писаться во временные файлы
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		h.logger.Printf("parse form: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Достаю файл из формы по имени поля. В index.html поле называется "myFile"
	//    header содержит метаданные (имя файла, размер и тд)
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// Закрываем файл, когда закончим. defer сработает при выходе из функции
	defer file.Close()

	// Читаем всё содержимое файла в память
	//    io.ReadAll читает до конца и возвращает []byte
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Передаём содержимое в service.Convert ам определяется тип и конвертация
	result, err := service.Convert(string(data))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Готовим имя для локального файла с результатом
	//    Расширение берём у исходного файла (filepath.Ext вернёт ".txt", ".morse" и т.п.).
	//    Если расширения нет, то используем ".txt" по умолчанию
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".txt"
	}
	filename := fmt.Sprintf("%s%s", time.Now().UTC().String(), ext)

	// Создаём локальный файл и записываем результат
	out, err := os.Create(filename)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer out.Close()

	if _, err := out.WriteString(result); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Логируем факт конвертации
	h.logger.Printf("converted %q -> %q", header.Filename, filename)

	// 7. Возвращаем результат конвертации клиенту
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, result)
}
