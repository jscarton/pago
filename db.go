// Package pago provides a REST API for CRUD operations on PostgreSQL tables and views.
// It automatically introspects database schema and generates REST endpoints for all tables and views.
package pago

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/lib/pq"
)

// DB represents a PostgreSQL database connection with schema introspection capabilities.
type DB struct {
	conn   *sql.DB
	Schema map[string]*Table
}

// Table represents a database table or view with its columns and metadata.
type Table struct {
	Schema  string   `json:"schema"`
	Name    string   `json:"name"`
	Type    string   `json:"type"` // "table" or "view"
	Columns []Column `json:"columns"`
	PKey    []string `json:"primary_key,omitempty"`
}

// Column represents a database column with its metadata.
type Column struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Nullable     bool   `json:"nullable"`
	DefaultValue string `json:"default_value,omitempty"`
	IsPrimaryKey bool   `json:"is_primary_key"`
}

// Config holds database connection configuration.
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// NewDBForTesting creates a new DB instance for testing with a mock schema.
func NewDBForTesting(schema map[string]*Table) *DB {
	return &DB{
		Schema: schema,
	}
}

// NewDB creates a new database connection and introspects the schema.
func NewDB(config Config) (*DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.User, config.Password, config.DBName, config.SSLMode)

	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{
		conn:   conn,
		Schema: make(map[string]*Table),
	}

	if err := db.introspectSchema(); err != nil {
		return nil, fmt.Errorf("failed to introspect schema: %w", err)
	}

	return db, nil
}

// Close closes the database connection.
func (db *DB) Close() error {
	return db.conn.Close()
}

// GetTables returns all tables and views in the database.
func (db *DB) GetTables() map[string]*Table {
	return db.Schema
}

// GetTable returns a specific table or view by name.
func (db *DB) GetTable(name string) (*Table, bool) {
	table, exists := db.Schema[name]
	return table, exists
}

// introspectSchema queries the database to discover all tables and views.
func (db *DB) introspectSchema() error {
	// Query to get all tables and views from all schemas
	query := `
		SELECT 
			t.table_schema,
			t.table_name,
			t.table_type,
			c.column_name,
			c.data_type,
			c.is_nullable,
			c.column_default,
			CASE WHEN pk.column_name IS NOT NULL THEN true ELSE false END as is_primary_key
		FROM information_schema.tables t
		LEFT JOIN information_schema.columns c ON t.table_name = c.table_name AND t.table_schema = c.table_schema
		LEFT JOIN (
			SELECT ku.table_schema, ku.table_name, ku.column_name
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage ku ON tc.constraint_name = ku.constraint_name AND tc.table_schema = ku.table_schema
			WHERE tc.constraint_type = 'PRIMARY KEY'
		) pk ON t.table_name = pk.table_name AND t.table_schema = pk.table_schema AND c.column_name = pk.column_name
		WHERE t.table_schema NOT IN ('information_schema', 'pg_catalog', 'pg_toast')
		ORDER BY t.table_schema, t.table_name, c.ordinal_position
	`

	rows, err := db.conn.Query(query)
	if err != nil {
		return fmt.Errorf("failed to query schema: %w", err)
	}
	defer rows.Close()

	currentTable := ""
	var table *Table

	for rows.Next() {
		var tableSchema, tableName, tableType, columnName, dataType, isNullable, columnDefault sql.NullString
		var isPrimaryKey bool

		err := rows.Scan(&tableSchema, &tableName, &tableType, &columnName, &dataType, &isNullable, &columnDefault, &isPrimaryKey)
		if err != nil {
			return fmt.Errorf("failed to scan schema row: %w", err)
		}

		// Create a unique key for schema.table
		tableKey := fmt.Sprintf("%s.%s", tableSchema.String, tableName.String)

		// If this is a new table, create it
		if tableKey != currentTable {
			if table != nil {
				db.Schema[currentTable] = table
			}
			currentTable = tableKey
			table = &Table{
				Schema:  tableSchema.String,
				Name:    tableName.String,
				Type:    tableType.String,
				Columns: []Column{},
				PKey:    []string{},
			}
		}

		// Add column if it exists
		if columnName.Valid {
			column := Column{
				Name:         columnName.String,
				Type:         dataType.String,
				Nullable:     isNullable.String == "YES",
				DefaultValue: columnDefault.String,
				IsPrimaryKey: isPrimaryKey,
			}
			table.Columns = append(table.Columns, column)

			if isPrimaryKey {
				table.PKey = append(table.PKey, columnName.String)
			}
		}
	}

	// Don't forget the last table
	if table != nil {
		db.Schema[currentTable] = table
	}

	return rows.Err()
}

// buildSelectQuery constructs a SELECT query for a table with optional WHERE clause.
func (db *DB) BuildSelectQuery(tableName string, whereClause string, limit, offset int) (string, []interface{}) {
	table, exists := db.Schema[tableName]
	if !exists {
		return "", nil
	}

	var columns []string
	for _, col := range table.Columns {
		columns = append(columns, col.Name)
	}

	query := fmt.Sprintf("SELECT %s FROM %s", strings.Join(columns, ", "), tableName)
	args := []interface{}{}

	if whereClause != "" {
		query += " WHERE " + whereClause
	}

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}

	if offset > 0 {
		query += fmt.Sprintf(" OFFSET %d", offset)
	}

	return query, args
}

// buildInsertQuery constructs an INSERT query for a table.
func (db *DB) BuildInsertQuery(tableName string, data map[string]interface{}) (string, []interface{}) {
	table, exists := db.Schema[tableName]
	if !exists {
		return "", nil
	}

	var columns []string
	var placeholders []string
	var args []interface{}

	for _, col := range table.Columns {
		if value, exists := data[col.Name]; exists {
			columns = append(columns, col.Name)
			placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)+1))
			args = append(args, value)
		}
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) RETURNING *",
		tableName, strings.Join(columns, ", "), strings.Join(placeholders, ", "))

	return query, args
}

// buildUpdateQuery constructs an UPDATE query for a table.
func (db *DB) BuildUpdateQuery(tableName string, data map[string]interface{}, whereClause string) (string, []interface{}) {
	table, exists := db.Schema[tableName]
	if !exists {
		return "", nil
	}

	var setParts []string
	var args []interface{}

	for _, col := range table.Columns {
		if value, exists := data[col.Name]; exists {
			setParts = append(setParts, fmt.Sprintf("%s = $%d", col.Name, len(args)+1))
			args = append(args, value)
		}
	}

	query := fmt.Sprintf("UPDATE %s SET %s", tableName, strings.Join(setParts, ", "))
	if whereClause != "" {
		query += " WHERE " + whereClause
	}
	query += " RETURNING *"

	return query, args
}

// buildDeleteQuery constructs a DELETE query for a table.
func (db *DB) BuildDeleteQuery(tableName string, whereClause string) (string, []interface{}) {
	query := fmt.Sprintf("DELETE FROM %s", tableName)
	args := []interface{}{}

	if whereClause != "" {
		query += " WHERE " + whereClause
	}

	return query, args
}
