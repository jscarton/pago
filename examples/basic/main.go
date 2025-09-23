package main

import (
	"log"

	"github.com/jscarton/pago"
)

// This example demonstrates the basic usage of the Pago package.
// It creates a database connection, sets up the API, and starts a server.
func main() {
	// Configure database connection
	config := pago.Config{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "password",
		DBName:   "mydb",
		SSLMode:  "disable",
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
	server := pago.NewServer(api, 8080)

	log.Println("Starting Pago server on port 8080...")
	log.Println("API endpoints available at http://localhost:8080/api/v1")
	log.Println("Health check available at http://localhost:8080/health")

	if err := server.Start(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
