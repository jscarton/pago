# Pago - Postgres Api for GO

[![Go Report Card](https://goreportcard.com/badge/github.com/jscarton/pago)](https://goreportcard.com/report/github.com/jscarton/pago)
[![GoDoc](https://godoc.org/github.com/jscarton/pago?status.svg)](https://godoc.org/github.com/jscarton/pago)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

Pago (Postgres API to GO) is a Go package that automatically generates REST API endpoints for all tables and views across all schemas in your PostgreSQL database. It provides a complete CRUD (Create, Read, Update, Delete) interface without requiring any code generation or manual endpoint definitions.

## Features

- 🔍 **Automatic Schema Introspection** - Discovers all tables and views across all schemas in your database
- 🚀 **Zero Configuration** - Works out of the box with minimal setup
- 📝 **Full CRUD Operations** - Create, Read, Update, Delete for all tables
- 🔒 **Primary Key Support** - Automatic handling of primary keys for record operations
- 📊 **Pagination & Filtering** - Built-in support for pagination and WHERE clauses
- 🌐 **RESTful API** - Clean, intuitive REST endpoints
- 🛡️ **CORS Support** - Cross-origin resource sharing enabled by default
- 📚 **Comprehensive Documentation** - Full GoDoc documentation
- ✅ **Well Tested** - Extensive unit test coverage
- 🔧 **Extensible** - Easy to add custom endpoints and middleware

## Installation

```bash
go get github.com/jscarton/pago
```

## Quick Setup

1. **Set up environment configuration:**
   ```bash
   # Interactive setup
   make setup-env
   
   # Or manually copy and edit
   cp env.example .env
   # Edit .env with your database configuration
   ```

2. **Start the server:**
   ```bash
   go run cmd/example/main.go
   ```

## Quick Start

```go
package main

import (
    "log"
    "github.com/jscarton/pago"
)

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
        log.Fatal(err)
    }
    defer db.Close()

    // Create API and start server
    api := pago.NewAPI(db)
    server := pago.NewServer(api, 8080)
    log.Fatal(server.Start())
}
```

## API Endpoints

Pago automatically generates the following REST endpoints for all tables and views:

### Table Management
- `GET /api/v1/tables` - List all tables and views
- `GET /api/v1/tables/info?table={name}` - Get table/view information

### CRUD Operations
- `GET /api/v1/records?table={name}` - List records (with pagination and filtering)
- `POST /api/v1/records?table={name}` - Create a new record
- `GET /api/v1/records?table={name}&{pk}={value}` - Get a specific record by primary key
- `PUT /api/v1/records?table={name}&{pk}={value}` - Update a record by primary key
- `DELETE /api/v1/records?table={name}&{pk}={value}` - Delete a record by primary key

### Health Check
- `GET /health` - Server health check

## Usage Examples

### List All Tables
```bash
curl http://localhost:8080/api/v1/tables
```

### Get Table Information
```bash
# From public schema (default)
curl "http://localhost:8080/api/v1/tables/info?table=users"

# From specific schema
curl "http://localhost:8080/api/v1/tables/info?table=schema.users"
```

### List Records with Pagination
```bash
# From public schema (default)
curl "http://localhost:8080/api/v1/records?table=users&limit=10&offset=0"

# From specific schema
curl "http://localhost:8080/api/v1/records?table=schema.users&limit=10&offset=0"
```

### Filter Records
```bash
# From public schema (default)
curl "http://localhost:8080/api/v1/records?table=users&where=age%20%3E%2025"

# From specific schema
curl "http://localhost:8080/api/v1/records?table=schema.users&where=age%20%3E%2025"
```

### Get Specific Record
```bash
# From public schema (default)
curl "http://localhost:8080/api/v1/records?table=users&id=123"

# From specific schema
curl "http://localhost:8080/api/v1/records?table=schema.users&id=123"
```

### Create New Record
```bash
curl -X POST "http://localhost:8080/api/v1/records?table=users" \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "email": "john@example.com"}'
```

### Update Record
```bash
curl -X PUT "http://localhost:8080/api/v1/records?table=users&id=123" \
  -H "Content-Type: application/json" \
  -d '{"name": "Jane Doe"}'
```

### Delete Record
```bash
curl -X DELETE "http://localhost:8080/api/v1/records?table=users&id=123"
```

## Configuration

### Database Configuration
```go
config := pago.Config{
    Host:     "localhost",    // Database host
    Port:     5432,          // Database port
    User:     "postgres",    // Database user
    Password: "password",    // Database password
    DBName:   "mydb",        // Database name
    SSLMode:  "disable",     // SSL mode (disable, require, verify-full, etc.)
}
```

### Environment Variables
You can also configure the database using environment variables:

```bash
# Copy the example environment file
cp env.example .env

# Edit .env with your configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=mydb
DB_SSLMODE=disable
PORT=8080
```

For detailed environment configuration options, see [ENVIRONMENT.md](ENVIRONMENT.md).

## Advanced Usage

### Custom Server Configuration
```go
// Create server with custom port
server := pago.NewServer(api, 8080)

// Add custom routes
router := server.GetRouter()
router.HandleFunc("/custom/endpoint", customHandler).Methods("GET")

// Start server
server.Start()
```

### TLS Support
```go
// Start server with TLS
server.StartTLS("cert.pem", "key.pem")
```

### Custom Middleware
```go
// The server includes CORS and logging middleware by default
// You can access the router to add custom middleware
router := server.GetRouter()
router.Use(customMiddleware)
```

## Response Format

### Success Response
```json
{
  "data": { ... },
  "message": "Operation completed successfully"
}
```

### Error Response
```json
{
  "error": "Bad Request",
  "message": "Invalid input"
}
```

## Query Parameters

### List Records
- `table` (required) - Table or view name
- `limit` (optional) - Maximum number of records to return (default: 100)
- `offset` (optional) - Number of records to skip (default: 0)
- `where` (optional) - SQL WHERE clause for filtering

### CRUD Operations
- `table` (required) - Table or view name
- Primary key parameters (required for GET, PUT, DELETE) - Values for primary key columns

## Error Handling

Pago provides comprehensive error handling with appropriate HTTP status codes:

- `400 Bad Request` - Invalid request parameters
- `404 Not Found` - Table or record not found
- `500 Internal Server Error` - Database or server errors

## Testing

Run the test suite:

```bash
go test ./...
```

Run tests with coverage:

```bash
go test -cover ./...
```

## Examples

Check out the `examples/` directory for complete working examples:

- `examples/basic/` - Basic usage example
- `examples/advanced/` - Advanced configuration example

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

If you encounter any issues or have questions, please:

1. Check the [documentation](https://godoc.org/github.com/jscarton/pago)
2. Search existing [issues](https://github.com/jscarton/pago/issues)
3. Create a new issue if needed

## Changelog

### v1.0.0
- Initial release
- Automatic schema introspection
- Full CRUD operations
- REST API endpoints
- Comprehensive test coverage
- GoDoc documentation
