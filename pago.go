// Package pago provides a REST API for CRUD operations on PostgreSQL tables and views.
//
// Pago (Postgres API to GO) automatically introspects your PostgreSQL database schemas
// and generates REST endpoints for all tables and views across all schemas, allowing you to perform
// Create, Read, Update, and Delete operations through HTTP requests.
//
// Basic Usage:
//
//	package main
//
//	import (
//		"log"
//		"github.com/jscarton/pago"
//	)
//
//	func main() {
//		// Configure database connection
//		config := pago.Config{
//			Host:     "localhost",
//			Port:     5432,
//			User:     "postgres",
//			Password: "password",
//			DBName:   "mydb",
//			SSLMode:  "disable",
//		}
//
//		// Create database connection
//		db, err := pago.NewDB(config)
//		if err != nil {
//			log.Fatal(err)
//		}
//		defer db.Close()
//
//		// Create API
//		api := pago.NewAPI(db)
//
//		// Create and start server
//		server := pago.NewServer(api, 8080)
//		log.Fatal(server.Start())
//	}
//
// API Endpoints:
//
// The package automatically generates the following REST endpoints:
//
//	GET    /api/v1/tables           - List all tables and views
//	GET    /api/v1/tables/info      - Get table/view information
//	GET    /api/v1/records          - List records (with pagination and filtering)
//	POST   /api/v1/records          - Create a new record
//	GET    /api/v1/records          - Get a specific record by primary key
//	PUT    /api/v1/records          - Update a record by primary key
//	DELETE /api/v1/records          - Delete a record by primary key
//
// Query Parameters:
//
// All endpoints accept a 'table' parameter to specify which table to operate on.
// Table names can be specified as 'table' or 'schema.table' format.
// For record operations, primary key values are passed as query parameters.
// List operations support 'limit', 'offset', and 'where' parameters for pagination and filtering.
//
// Example API Calls:
//
//	List all tables:
//	GET /api/v1/tables
//
//	Get table information:
//	GET /api/v1/tables/info?table=users
//	GET /api/v1/tables/info?table=schema.users
//
//	List users with pagination:
//	GET /api/v1/records?table=users&limit=10&offset=0
//	GET /api/v1/records?table=schema.users&limit=10&offset=0
//
//	Get specific user:
//	GET /api/v1/records?table=users&id=123
//	GET /api/v1/records?table=schema.users&id=123
//
//	Create new user:
//	POST /api/v1/records?table=users
//	Content-Type: application/json
//	{"name": "John Doe", "email": "john@example.com"}
//
//	Update user:
//	PUT /api/v1/records?table=users&id=123
//	Content-Type: application/json
//	{"name": "Jane Doe"}
//
//	Delete user:
//	DELETE /api/v1/records?table=users&id=123
package pago
