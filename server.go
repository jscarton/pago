package pago

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// Server represents the HTTP server for the Pago API.
type Server struct {
	api    *API
	router *mux.Router
	port   int
}

// NewServer creates a new HTTP server instance.
func NewServer(api *API, port int) *Server {
	router := mux.NewRouter()

	server := &Server{
		api:    api,
		router: router,
		port:   port,
	}

	server.setupRoutes()
	return server
}

// setupRoutes configures all the API routes.
func (s *Server) setupRoutes() {
	// Health check endpoint
	s.router.HandleFunc("/health", s.HealthCheck).Methods("GET")

	// API routes
	api := s.router.PathPrefix("/api/v1").Subrouter()

	// Table management
	api.HandleFunc("/tables", s.api.ListTables).Methods("GET")
	api.HandleFunc("/tables/info", s.api.GetTable).Methods("GET")

	// CRUD operations
	api.HandleFunc("/records", s.api.ListRecords).Methods("GET")
	api.HandleFunc("/records", s.api.CreateRecord).Methods("POST")
	api.HandleFunc("/records", s.api.GetRecord).Methods("GET")
	api.HandleFunc("/records", s.api.UpdateRecord).Methods("PUT")
	api.HandleFunc("/records", s.api.DeleteRecord).Methods("DELETE")

	// CORS middleware
	s.router.Use(s.CorsMiddleware)

	// Logging middleware
	s.router.Use(s.LoggingMiddleware)
}

// healthCheck provides a simple health check endpoint.
func (s *Server) HealthCheck(w http.ResponseWriter, r *http.Request) {
	s.api.WriteJSON(w, http.StatusOK, map[string]string{
		"status":  "healthy",
		"service": "pago",
	})
}

// corsMiddleware adds CORS headers to responses.
func (s *Server) CorsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware logs HTTP requests.
func (s *Server) LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

// Start starts the HTTP server.
func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.port)
	log.Printf("Starting Pago server on port %d", s.port)
	log.Printf("API endpoints available at http://localhost%s/api/v1", addr)

	server := &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return server.ListenAndServe()
}

// StartTLS starts the HTTP server with TLS.
func (s *Server) StartTLS(certFile, keyFile string) error {
	addr := fmt.Sprintf(":%d", s.port)
	log.Printf("Starting Pago server with TLS on port %d", s.port)
	log.Printf("API endpoints available at https://localhost%s/api/v1", addr)

	server := &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return server.ListenAndServeTLS(certFile, keyFile)
}

// GetRouter returns the underlying router for custom route registration.
func (s *Server) GetRouter() *mux.Router {
	return s.router
}

// GetRouter returns the underlying router for custom route registration.
func (s *Server) GetApi() *API {
	return s.api
}

// GetRouter returns the underlying router for custom route registration.
func (s *Server) GetPort() int {
	return s.port
}
