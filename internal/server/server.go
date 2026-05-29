package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Структура сервера по ТЗ
type Server struct {
	Logger *log.Logger
	Server *http.Server
}

// NewServer создает http-роутер, регистрирует хендлеры и настраивает http.Server
func NewServer(logger *log.Logger) *Server {
	// Создаем http-роутер
	mux := http.NewServeMux()

	// Зарегистрируйте ваши хендлеры в http-роутере
	mux.HandleFunc("/", handlers.IndexHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)

	// Настройка http.Server по ТЗ
	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// Верните ссылку на ваш сервер
	return &Server{
		Logger: logger,
		Server: httpServer,
	}
}

// Start запускает сервер
func (s *Server) Start() error {
	s.Logger.Printf("Сервер запущен на http://localhost%s", s.Server.Addr)
	return s.Server.ListenAndServe()
}