package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server структура для HTTP сервера
type Server struct {
	logger *log.Logger
	server *http.Server
}

// New создает и настраивает новый HTTP сервер
func New(logger *log.Logger) *Server {
	// Создаем роутер
	router := createRouter()

	// Создаем и настраиваем HTTP сервер
	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		logger: logger,
		server: httpServer,
	}
}

// createRouter создает и настраивает HTTP роутер с хендлерами
func createRouter() *http.ServeMux {
	router := http.NewServeMux()

	// Регистрируем хендлеры
	router.HandleFunc("/", handlers.RootHandler)
	router.HandleFunc("/upload", handlers.UploadHandler)

	return router
}

// Start запускает HTTP сервер
func (s *Server) Start() error {
	s.logger.Printf("Starting server on %s", s.server.Addr)
	return s.server.ListenAndServe()
}

// Shutdown gracefully останавливает сервер
func (s *Server) Shutdown() error {
	s.logger.Println("Shutting down server...")
	// Здесь можно добавить graceful shutdown при необходимости
	return nil
}
