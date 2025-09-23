package pago_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jscarton/pago"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestErrorResponse(t *testing.T) {
	errorResp := pago.ErrorResponse{
		Error:   "Bad Request",
		Message: "Invalid input",
	}

	assert.Equal(t, "Bad Request", errorResp.Error)
	assert.Equal(t, "Invalid input", errorResp.Message)
}

func TestSuccessResponse(t *testing.T) {
	data := map[string]string{"key": "value"}
	successResp := pago.SuccessResponse{
		Data:    data,
		Message: "Success",
	}

	assert.Equal(t, data, successResp.Data)
	assert.Equal(t, "Success", successResp.Message)
}

func TestAPIWriteJSON(t *testing.T) {
	api := &pago.API{}

	w := httptest.NewRecorder()
	data := map[string]string{"test": "value"}

	api.WriteJSON(w, http.StatusOK, data)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "value", response["test"])
}

func TestAPIWriteError(t *testing.T) {
	api := &pago.API{}

	w := httptest.NewRecorder()
	api.WriteError(w, http.StatusBadRequest, "Invalid input")

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var response pago.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Bad Request", response.Error)
	assert.Equal(t, "Invalid input", response.Message)
}

func TestListTables(t *testing.T) {
	// Create mock database with tables
	table1 := &pago.Table{Name: "users", Type: "table"}
	table2 := &pago.Table{Name: "orders", Type: "table"}

	db := pago.NewDBForTesting(map[string]*pago.Table{
		"users":  table1,
		"orders": table2,
	})

	api := pago.NewAPI(db)

	req := httptest.NewRequest("GET", "/api/v1/tables", nil)
	w := httptest.NewRecorder()

	api.ListTables(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var response pago.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	tables, ok := response.Data.(map[string]interface{})
	require.True(t, ok)
	assert.Len(t, tables, 2)
	assert.Contains(t, tables, "users")
	assert.Contains(t, tables, "orders")
}

func TestGetTableAPI(t *testing.T) {
	table := &pago.Table{Name: "users", Type: "table"}

	db := pago.NewDBForTesting(map[string]*pago.Table{
		"users": table,
	})

	api := pago.NewAPI(db)

	tests := []struct {
		name           string
		tableParam     string
		expectedStatus int
		expectError    bool
	}{
		{
			name:           "valid table",
			tableParam:     "users",
			expectedStatus: http.StatusOK,
			expectError:    false,
		},
		{
			name:           "missing table parameter",
			tableParam:     "",
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name:           "non-existent table",
			tableParam:     "nonexistent",
			expectedStatus: http.StatusNotFound,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/v1/tables/info?table="+tt.tableParam, nil)
			w := httptest.NewRecorder()

			api.GetTable(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectError {
				var response pago.ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotEmpty(t, response.Error)
			} else {
				var response pago.SuccessResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotNil(t, response.Data)
			}
		})
	}
}

func TestListRecords(t *testing.T) {
	table := &pago.Table{
		Name: "users",
		Type: "table",
		Columns: []pago.Column{
			{Name: "id", Type: "integer"},
			{Name: "name", Type: "character varying"},
		},
	}

	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users": table,
		},
	}

	api := pago.NewAPI(db)

	tests := []struct {
		name           string
		tableParam     string
		expectedStatus int
		expectError    bool
	}{
		{
			name:           "missing table parameter",
			tableParam:     "",
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name:           "non-existent table",
			tableParam:     "nonexistent",
			expectedStatus: http.StatusNotFound,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/v1/records?table="+tt.tableParam, nil)
			w := httptest.NewRecorder()

			api.ListRecords(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectError {
				var response pago.ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotEmpty(t, response.Error)
			} else {
				var response pago.SuccessResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotNil(t, response.Data)
			}
		})
	}
}

func TestCreateRecord(t *testing.T) {
	table := &pago.Table{
		Name: "users",
		Type: "table",
		Columns: []pago.Column{
			{Name: "id", Type: "integer"},
			{Name: "name", Type: "character varying"},
		},
	}

	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users": table,
		},
	}

	api := pago.NewAPI(db)

	tests := []struct {
		name           string
		tableParam     string
		body           interface{}
		expectedStatus int
		expectError    bool
	}{
		{
			name:           "missing table parameter",
			tableParam:     "",
			body:           map[string]interface{}{},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name:           "non-existent table",
			tableParam:     "nonexistent",
			body:           map[string]interface{}{},
			expectedStatus: http.StatusNotFound,
			expectError:    true,
		},
		{
			name:           "invalid JSON",
			tableParam:     "users",
			body:           "invalid json",
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var bodyBytes []byte
			var err error

			if str, ok := tt.body.(string); ok {
				bodyBytes = []byte(str)
			} else {
				bodyBytes, err = json.Marshal(tt.body)
				require.NoError(t, err)
			}

			req := httptest.NewRequest("POST", "/api/v1/records?table="+tt.tableParam, bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			api.CreateRecord(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectError {
				var response pago.ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotEmpty(t, response.Error)
			} else {
				var response pago.SuccessResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotNil(t, response.Data)
			}
		})
	}
}

func TestGetRecord(t *testing.T) {
	table := &pago.Table{
		Name: "users",
		Type: "table",
		Columns: []pago.Column{
			{Name: "id", Type: "integer"},
			{Name: "name", Type: "character varying"},
		},
		PKey: []string{"id"},
	}

	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users": table,
		},
	}

	api := pago.NewAPI(db)

	tests := []struct {
		name           string
		tableParam     string
		idParam        string
		expectedStatus int
		expectError    bool
	}{
		{
			name:           "missing table parameter",
			tableParam:     "",
			idParam:        "123",
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name:           "missing id parameter",
			tableParam:     "users",
			idParam:        "",
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name:           "non-existent table",
			tableParam:     "nonexistent",
			idParam:        "123",
			expectedStatus: http.StatusNotFound,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/api/v1/records?table=" + tt.tableParam
			if tt.idParam != "" {
				url += "&id=" + tt.idParam
			}

			req := httptest.NewRequest("GET", url, nil)
			w := httptest.NewRecorder()

			api.GetRecord(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectError {
				var response pago.ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotEmpty(t, response.Error)
			} else {
				var response pago.SuccessResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotNil(t, response.Data)
			}
		})
	}
}

func TestUpdateRecord(t *testing.T) {
	table := &pago.Table{
		Name: "users",
		Type: "table",
		Columns: []pago.Column{
			{Name: "id", Type: "integer"},
			{Name: "name", Type: "character varying"},
		},
		PKey: []string{"id"},
	}

	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users": table,
		},
	}

	api := pago.NewAPI(db)

	tests := []struct {
		name           string
		tableParam     string
		idParam        string
		body           interface{}
		expectedStatus int
		expectError    bool
	}{
		{
			name:           "missing table parameter",
			tableParam:     "",
			idParam:        "123",
			body:           map[string]interface{}{},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name:           "missing id parameter",
			tableParam:     "users",
			idParam:        "",
			body:           map[string]interface{}{},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name:           "non-existent table",
			tableParam:     "nonexistent",
			idParam:        "123",
			body:           map[string]interface{}{},
			expectedStatus: http.StatusNotFound,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, err := json.Marshal(tt.body)
			require.NoError(t, err)

			url := "/api/v1/records?table=" + tt.tableParam
			if tt.idParam != "" {
				url += "&id=" + tt.idParam
			}

			req := httptest.NewRequest("PUT", url, bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			api.UpdateRecord(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectError {
				var response pago.ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotEmpty(t, response.Error)
			} else {
				var response pago.SuccessResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotNil(t, response.Data)
			}
		})
	}
}

func TestDeleteRecord(t *testing.T) {
	table := &pago.Table{
		Name: "users",
		Type: "table",
		Columns: []pago.Column{
			{Name: "id", Type: "integer"},
			{Name: "name", Type: "character varying"},
		},
		PKey: []string{"id"},
	}

	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users": table,
		},
	}

	api := pago.NewAPI(db)

	tests := []struct {
		name           string
		tableParam     string
		idParam        string
		expectedStatus int
		expectError    bool
	}{
		{
			name:           "missing table parameter",
			tableParam:     "",
			idParam:        "123",
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name:           "missing id parameter",
			tableParam:     "users",
			idParam:        "",
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name:           "non-existent table",
			tableParam:     "nonexistent",
			idParam:        "123",
			expectedStatus: http.StatusNotFound,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/api/v1/records?table=" + tt.tableParam
			if tt.idParam != "" {
				url += "&id=" + tt.idParam
			}

			req := httptest.NewRequest("DELETE", url, nil)
			w := httptest.NewRecorder()

			api.DeleteRecord(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectError {
				var response pago.ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotEmpty(t, response.Error)
			} else {
				var response pago.SuccessResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotNil(t, response.Data)
			}
		})
	}
}
