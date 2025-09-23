package pago

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// API provides REST API handlers for database operations.
type API struct {
	db *DB
}

// NewAPI creates a new API instance.
func NewAPI(db *DB) *API {
	return &API{db: db}
}

// ErrorResponse represents an error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// SuccessResponse represents a successful response.
type SuccessResponse struct {
	Data    interface{} `json:"data"`
	Message string      `json:"message,omitempty"`
}

// WriteJSON writes a JSON response.
func (api *API) WriteJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

// WriteError writes an error response.
func (api *API) WriteError(w http.ResponseWriter, statusCode int, message string) {
	api.WriteJSON(w, statusCode, ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
	})
}

// normalizeTableName converts table names to schema.table format
func (api *API) normalizeTableName(tableName string) string {
	// If already contains schema, return as is
	if strings.Contains(tableName, ".") {
		return tableName
	}

	// Try to find the table in any schema
	tables := api.db.GetTables()
	for key, table := range tables {
		if table.Name == tableName {
			return key // Return the full schema.table key
		}
	}

	// If not found, assume public schema
	return fmt.Sprintf("public.%s", tableName)
}

// ListTables returns all available tables and views.
func (api *API) ListTables(w http.ResponseWriter, r *http.Request) {
	tables := api.db.GetTables()
	api.WriteJSON(w, http.StatusOK, SuccessResponse{
		Data:    tables,
		Message: "Tables retrieved successfully",
	})
}

// GetTable returns information about a specific table.
func (api *API) GetTable(w http.ResponseWriter, r *http.Request) {
	tableName := r.URL.Query().Get("table")
	if tableName == "" {
		api.WriteError(w, http.StatusBadRequest, "table parameter is required")
		return
	}

	// Handle both schema.table and table formats
	tableKey := api.normalizeTableName(tableName)
	table, exists := api.db.GetTable(tableKey)
	if !exists {
		api.WriteError(w, http.StatusNotFound, fmt.Sprintf("Table '%s' not found", tableName))
		return
	}

	api.WriteJSON(w, http.StatusOK, SuccessResponse{
		Data:    table,
		Message: "Table information retrieved successfully",
	})
}

// ListRecords returns all records from a table with optional pagination and filtering.
func (api *API) ListRecords(w http.ResponseWriter, r *http.Request) {
	tableName := r.URL.Query().Get("table")
	if tableName == "" {
		api.WriteError(w, http.StatusBadRequest, "table parameter is required")
		return
	}

	// Handle both schema.table and table formats
	tableKey := api.normalizeTableName(tableName)
	_, exists := api.db.GetTable(tableKey)
	if !exists {
		api.WriteError(w, http.StatusNotFound, fmt.Sprintf("Table '%s' not found", tableName))
		return
	}

	// Parse pagination parameters
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	whereClause := r.URL.Query().Get("where")

	limit := 100 // default limit
	offset := 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	// Build and execute query
	query, args := api.db.BuildSelectQuery(tableKey, whereClause, limit, offset)
	rows, err := api.db.conn.Query(query, args...)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("Database query failed: %v", err))
		return
	}
	defer rows.Close()

	// Get column names
	columns, err := rows.Columns()
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get columns: %v", err))
		return
	}

	// Scan results
	var records []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			api.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to scan row: %v", err))
			return
		}

		record := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			if b, ok := val.([]byte); ok {
				record[col] = string(b)
			} else {
				record[col] = val
			}
		}
		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		api.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("Row iteration error: %v", err))
		return
	}

	api.WriteJSON(w, http.StatusOK, SuccessResponse{
		Data:    records,
		Message: fmt.Sprintf("Retrieved %d records from %s", len(records), tableName),
	})
}

// GetRecord returns a specific record by primary key.
func (api *API) GetRecord(w http.ResponseWriter, r *http.Request) {
	tableName := r.URL.Query().Get("table")
	if tableName == "" {
		api.WriteError(w, http.StatusBadRequest, "table parameter is required")
		return
	}

	// Handle both schema.table and table formats
	tableKey := api.normalizeTableName(tableName)
	table, exists := api.db.GetTable(tableKey)
	if !exists {
		api.WriteError(w, http.StatusNotFound, fmt.Sprintf("Table '%s' not found", tableName))
		return
	}

	// Get primary key values from query parameters
	whereParts := []string{}
	args := []interface{}{}
	argIndex := 1

	for _, pkCol := range table.PKey {
		value := r.URL.Query().Get(pkCol)
		if value == "" {
			api.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Primary key parameter '%s' is required", pkCol))
			return
		}
		whereParts = append(whereParts, fmt.Sprintf("%s = $%d", pkCol, argIndex))
		args = append(args, value)
		argIndex++
	}

	whereClause := strings.Join(whereParts, " AND ")
	query, queryArgs := api.db.BuildSelectQuery(tableKey, whereClause, 1, 0)
	args = append(args, queryArgs...)

	row := api.db.conn.QueryRow(query, args...)

	// Get table info to know column names
	tableInfo, exists := api.db.GetTable(tableName)
	if !exists {
		api.WriteError(w, http.StatusNotFound, fmt.Sprintf("Table '%s' not found", tableName))
		return
	}

	// Get column names from table schema
	columns := make([]string, len(tableInfo.Columns))
	for i, col := range tableInfo.Columns {
		columns[i] = col.Name
	}

	// Scan result
	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	if err := row.Scan(valuePtrs...); err != nil {
		if err == sql.ErrNoRows {
			api.WriteError(w, http.StatusNotFound, "Record not found")
			return
		}
		api.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to scan row: %v", err))
		return
	}

	record := make(map[string]interface{})
	for i, col := range columns {
		val := values[i]
		if b, ok := val.([]byte); ok {
			record[col] = string(b)
		} else {
			record[col] = val
		}
	}

	api.WriteJSON(w, http.StatusOK, SuccessResponse{
		Data:    record,
		Message: "Record retrieved successfully",
	})
}

// CreateRecord creates a new record in the specified table.
func (api *API) CreateRecord(w http.ResponseWriter, r *http.Request) {
	tableName := r.URL.Query().Get("table")
	if tableName == "" {
		api.WriteError(w, http.StatusBadRequest, "table parameter is required")
		return
	}

	// Handle both schema.table and table formats
	tableKey := api.normalizeTableName(tableName)
	table, exists := api.db.GetTable(tableKey)
	if !exists {
		api.WriteError(w, http.StatusNotFound, fmt.Sprintf("Table '%s' not found", tableName))
		return
	}

	// Parse JSON body
	var data map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		api.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	// Build and execute insert query
	query, args := api.db.BuildInsertQuery(tableKey, data)
	row := api.db.conn.QueryRow(query, args...)

	// Get column names from table schema
	columns := make([]string, len(table.Columns))
	for i, col := range table.Columns {
		columns[i] = col.Name
	}

	// Scan result
	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	if err := row.Scan(valuePtrs...); err != nil {
		api.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create record: %v", err))
		return
	}

	record := make(map[string]interface{})
	for i, col := range columns {
		val := values[i]
		if b, ok := val.([]byte); ok {
			record[col] = string(b)
		} else {
			record[col] = val
		}
	}

	api.WriteJSON(w, http.StatusCreated, SuccessResponse{
		Data:    record,
		Message: "Record created successfully",
	})
}

// UpdateRecord updates an existing record in the specified table.
func (api *API) UpdateRecord(w http.ResponseWriter, r *http.Request) {
	tableName := r.URL.Query().Get("table")
	if tableName == "" {
		api.WriteError(w, http.StatusBadRequest, "table parameter is required")
		return
	}

	// Handle both schema.table and table formats
	tableKey := api.normalizeTableName(tableName)
	table, exists := api.db.GetTable(tableKey)
	if !exists {
		api.WriteError(w, http.StatusNotFound, fmt.Sprintf("Table '%s' not found", tableName))
		return
	}

	// Parse JSON body
	var data map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		api.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	// Get primary key values from query parameters for WHERE clause
	whereParts := []string{}
	args := []interface{}{}
	argIndex := 1

	for _, pkCol := range table.PKey {
		value := r.URL.Query().Get(pkCol)
		if value == "" {
			api.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Primary key parameter '%s' is required", pkCol))
			return
		}
		whereParts = append(whereParts, fmt.Sprintf("%s = $%d", pkCol, argIndex))
		args = append(args, value)
		argIndex++
	}

	whereClause := strings.Join(whereParts, " AND ")

	// Build and execute update query
	query, queryArgs := api.db.BuildUpdateQuery(tableKey, data, whereClause)
	args = append(args, queryArgs...)

	row := api.db.conn.QueryRow(query, args...)

	// Get column names from table schema
	columns := make([]string, len(table.Columns))
	for i, col := range table.Columns {
		columns[i] = col.Name
	}

	// Scan result
	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	if err := row.Scan(valuePtrs...); err != nil {
		if err == sql.ErrNoRows {
			api.WriteError(w, http.StatusNotFound, "Record not found")
			return
		}
		api.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to update record: %v", err))
		return
	}

	record := make(map[string]interface{})
	for i, col := range columns {
		val := values[i]
		if b, ok := val.([]byte); ok {
			record[col] = string(b)
		} else {
			record[col] = val
		}
	}

	api.WriteJSON(w, http.StatusOK, SuccessResponse{
		Data:    record,
		Message: "Record updated successfully",
	})
}

// DeleteRecord deletes a record from the specified table.
func (api *API) DeleteRecord(w http.ResponseWriter, r *http.Request) {
	tableName := r.URL.Query().Get("table")
	if tableName == "" {
		api.WriteError(w, http.StatusBadRequest, "table parameter is required")
		return
	}

	// Handle both schema.table and table formats
	tableKey := api.normalizeTableName(tableName)
	table, exists := api.db.GetTable(tableKey)
	if !exists {
		api.WriteError(w, http.StatusNotFound, fmt.Sprintf("Table '%s' not found", tableName))
		return
	}

	// Get primary key values from query parameters for WHERE clause
	whereParts := []string{}
	args := []interface{}{}
	argIndex := 1

	for _, pkCol := range table.PKey {
		value := r.URL.Query().Get(pkCol)
		if value == "" {
			api.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Primary key parameter '%s' is required", pkCol))
			return
		}
		whereParts = append(whereParts, fmt.Sprintf("%s = $%d", pkCol, argIndex))
		args = append(args, value)
		argIndex++
	}

	whereClause := strings.Join(whereParts, " AND ")

	// Build and execute delete query
	query, queryArgs := api.db.BuildDeleteQuery(tableKey, whereClause)
	args = append(args, queryArgs...)

	result, err := api.db.conn.Exec(query, args...)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to delete record: %v", err))
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get affected rows: %v", err))
		return
	}

	if rowsAffected == 0 {
		api.WriteError(w, http.StatusNotFound, "Record not found")
		return
	}

	api.WriteJSON(w, http.StatusOK, SuccessResponse{
		Data:    map[string]int64{"rows_affected": rowsAffected},
		Message: "Record deleted successfully",
	})
}
