package main

import (
	"log"
	"os"
	"strconv"

	"github.com/jscarton/pago"
)

func main() {
	// Get database configuration from environment variables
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

	// Create API
	api := pago.NewAPI(db)

	// Create and start server
	port := getEnvAsInt("PORT", 8080)
	server := pago.NewServer(api, port)

	log.Printf("Starting Pago server...")
	log.Printf("Database: %s@%s:%d/%s", config.User, config.Host, config.Port, config.DBName)
	log.Printf("Server will be available at http://localhost:%d", port)
	log.Printf("API documentation available at http://localhost:%d/api/v1/tables", port)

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
