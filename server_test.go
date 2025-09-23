package pago_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jscarton/pago"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewServer(t *testing.T) {
	// Create mock database
	table := &pago.Table{Name: "users", Type: "table"}
	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users": table,
		},
	}

	api := pago.NewAPI(db)
	server := pago.NewServer(api, 8080)

	assert.NotNil(t, server)
	assert.Equal(t, api, server.GetApi())
	assert.Equal(t, 8080, server.GetPort())
	assert.NotNil(t, server.GetRouter())
}

func TestHealthCheck(t *testing.T) {
	// Create mock database
	table := &pago.Table{Name: "users", Type: "table"}
	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users": table,
		},
	}

	api := pago.NewAPI(db)
	server := pago.NewServer(api, 8080)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	server.HealthCheck(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "healthy", response["status"])
	assert.Equal(t, "pago", response["service"])
}

func TestCorsMiddleware(t *testing.T) {
	// Create mock database
	table := &pago.Table{Name: "users", Type: "table"}
	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users": table,
		},
	}

	api := pago.NewAPI(db)
	server := pago.NewServer(api, 8080)

	// Test CORS headers
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	server.CorsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "GET, POST, PUT, DELETE, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
	assert.Equal(t, "Content-Type, Authorization", w.Header().Get("Access-Control-Allow-Headers"))
}

func TestCorsMiddlewareOptions(t *testing.T) {
	// Create mock database
	table := &pago.Table{Name: "users", Type: "table"}
	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users": table,
		},
	}

	api := pago.NewAPI(db)
	server := pago.NewServer(api, 8080)

	// Test OPTIONS request
	req := httptest.NewRequest("OPTIONS", "/health", nil)
	w := httptest.NewRecorder()

	server.CorsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
}

func TestLoggingMiddleware(t *testing.T) {
	// Create mock database
	table := &pago.Table{Name: "users", Type: "table"}
	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users": table,
		},
	}

	api := pago.NewAPI(db)
	server := pago.NewServer(api, 8080)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	server.LoggingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetRouter(t *testing.T) {
	// Create mock database
	table := &pago.Table{Name: "users", Type: "table"}
	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users": table,
		},
	}

	api := pago.NewAPI(db)
	server := pago.NewServer(api, 8080)

	router := server.GetRouter()
	assert.NotNil(t, router)
}

func TestServerRoutes(t *testing.T) {
	// Create mock database
	table := &pago.Table{Name: "users", Type: "table"}
	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users": table,
		},
	}

	api := pago.NewAPI(db)
	server := pago.NewServer(api, 8080)

	// Test health endpoint
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	server.GetRouter().ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Test tables endpoint
	req = httptest.NewRequest("GET", "/api/v1/tables", nil)
	w = httptest.NewRecorder()
	server.GetRouter().ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Test table info endpoint
	req = httptest.NewRequest("GET", "/api/v1/tables/info?table=users", nil)
	w = httptest.NewRecorder()
	server.GetRouter().ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Test records endpoint with missing table parameter (should return error)
	req = httptest.NewRequest("GET", "/api/v1/records", nil)
	w = httptest.NewRecorder()
	server.GetRouter().ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
