package server

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"

	"go-service/internal/server/student"
)

// Server represents the HTTP server and router
type Server struct {
	httpServer *http.Server
	router     *httprouter.Router
}

// Config holds server configuration
type Config struct {
	Port           string
	BackendAPIURL  string
	JWTAccessToken string
}

// New creates a new Server instance with configured routes
func New(cfg Config) *Server {
	router := httprouter.New()
	router.PanicHandler = panicHandler

	studentClient := student.NewClient(cfg.BackendAPIURL, cfg.JWTAccessToken)
	studentHandler := student.NewHandler(studentClient)
	studentHandler.RegisterRoutes(router)

	router.GET("/health", healthCheck)

	httpServer := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		httpServer: httpServer,
		router:     router,
	}
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func (s *Server) Addr() string {
	return s.httpServer.Addr
}

func healthCheck(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "go-pdf-report-service",
	})
}

func panicHandler(w http.ResponseWriter, r *http.Request, panicValue interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":   "Internal server error",
		"message": "An unexpected error occurred",
	})
}
