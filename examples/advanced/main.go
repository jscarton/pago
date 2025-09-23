package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/jscarton/pago"
)

// This example demonstrates advanced usage of the Pago package with
// environment variable configuration and custom server setup.
func main() {
	// Get configuration from environment variables
	config := pago.Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnvAsInt("DB_PORT", 5432),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "password"),
		DBName:   getEnv("DB_NAME", "postgres"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	}

	// Create database connection
	db, err := pago.NewDB(config)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Log discovered tables
	tables := db.GetTables()
	log.Printf("Discovered %d tables and views:", len(tables))
	for name, table := range tables {
		log.Printf("  - %s (%s)", name, table.Type)
	}

	// Create API
	api := pago.NewAPI(db)

	// Create server with custom port
	port := getEnvAsInt("PORT", 8080)
	server := pago.NewServer(api, port)

	// Add custom middleware or routes if needed
	router := server.GetRouter()

	// Example: Add a custom endpoint
	router.HandleFunc("/custom/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"status": "custom endpoint working"}`)); err != nil {
			log.Printf("Error writing response: %v", err)
		}
	}).Methods("GET")

	log.Printf("Starting Pago server on port %d...", port)
	log.Printf("Database: %s@%s:%d/%s", config.User, config.Host, config.Port, config.DBName)
	log.Printf("API endpoints available at http://localhost:%d/api/v1", port)
	log.Printf("Custom endpoint available at http://localhost:%d/custom/status", port)

	// Start server
	if err := server.Start(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// Helper functions for environment variables
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
