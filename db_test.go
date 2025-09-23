package pago_test

import (
	"testing"

	"github.com/jscarton/pago"
	"github.com/stretchr/testify/assert"
)

func TestConfig(t *testing.T) {
	config := pago.Config{
		Host:     "localhost",
		Port:     5432,
		User:     "testuser",
		Password: "testpass",
		DBName:   "testdb",
		SSLMode:  "disable",
	}

	assert.Equal(t, "localhost", config.Host)
	assert.Equal(t, 5432, config.Port)
	assert.Equal(t, "testuser", config.User)
	assert.Equal(t, "testpass", config.Password)
	assert.Equal(t, "testdb", config.DBName)
	assert.Equal(t, "disable", config.SSLMode)
}

func TestTable(t *testing.T) {
	table := &pago.Table{
		Name: "users",
		Type: "table",
		Columns: []pago.Column{
			{
				Name:         "id",
				Type:         "integer",
				Nullable:     false,
				DefaultValue: "nextval('users_id_seq'::regclass)",
				IsPrimaryKey: true,
			},
			{
				Name:         "name",
				Type:         "character varying",
				Nullable:     false,
				DefaultValue: "",
				IsPrimaryKey: false,
			},
			{
				Name:         "email",
				Type:         "character varying",
				Nullable:     true,
				DefaultValue: "",
				IsPrimaryKey: false,
			},
		},
		PKey: []string{"id"},
	}

	assert.Equal(t, "users", table.Name)
	assert.Equal(t, "table", table.Type)
	assert.Len(t, table.Columns, 3)
	assert.Len(t, table.PKey, 1)
	assert.Equal(t, "id", table.PKey[0])

	// Test column properties
	idCol := table.Columns[0]
	assert.Equal(t, "id", idCol.Name)
	assert.Equal(t, "integer", idCol.Type)
	assert.False(t, idCol.Nullable)
	assert.True(t, idCol.IsPrimaryKey)

	nameCol := table.Columns[1]
	assert.Equal(t, "name", nameCol.Name)
	assert.Equal(t, "character varying", nameCol.Type)
	assert.False(t, nameCol.Nullable)
	assert.False(t, nameCol.IsPrimaryKey)

	emailCol := table.Columns[2]
	assert.Equal(t, "email", emailCol.Name)
	assert.Equal(t, "character varying", emailCol.Type)
	assert.True(t, emailCol.Nullable)
	assert.False(t, emailCol.IsPrimaryKey)
}

func TestBuildSelectQuery(t *testing.T) {
	// Create a mock table
	table := &pago.Table{
		Name: "users",
		Columns: []pago.Column{
			{Name: "id", Type: "integer"},
			{Name: "name", Type: "character varying"},
			{Name: "email", Type: "character varying"},
		},
	}

	db := pago.NewDBForTesting(map[string]*pago.Table{
		"users": table,
	})

	tests := []struct {
		name        string
		tableName   string
		whereClause string
		limit       int
		offset      int
		expected    string
	}{
		{
			name:        "basic select",
			tableName:   "users",
			whereClause: "",
			limit:       0,
			offset:      0,
			expected:    "SELECT id, name, email FROM users",
		},
		{
			name:        "select with where",
			tableName:   "users",
			whereClause: "id = $1",
			limit:       0,
			offset:      0,
			expected:    "SELECT id, name, email FROM users WHERE id = $1",
		},
		{
			name:        "select with limit",
			tableName:   "users",
			whereClause: "",
			limit:       10,
			offset:      0,
			expected:    "SELECT id, name, email FROM users LIMIT 10",
		},
		{
			name:        "select with limit and offset",
			tableName:   "users",
			whereClause: "",
			limit:       10,
			offset:      20,
			expected:    "SELECT id, name, email FROM users LIMIT 10 OFFSET 20",
		},
		{
			name:        "select with where, limit and offset",
			tableName:   "users",
			whereClause: "name LIKE $1",
			limit:       5,
			offset:      10,
			expected:    "SELECT id, name, email FROM users WHERE name LIKE $1 LIMIT 5 OFFSET 10",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query, _ := db.BuildSelectQuery(tt.tableName, tt.whereClause, tt.limit, tt.offset)
			assert.Equal(t, tt.expected, query)
		})
	}
}

func TestBuildInsertQuery(t *testing.T) {
	table := &pago.Table{
		Name: "users",
		Columns: []pago.Column{
			{Name: "id", Type: "integer"},
			{Name: "name", Type: "character varying"},
			{Name: "email", Type: "character varying"},
		},
	}

	db := pago.NewDBForTesting(map[string]*pago.Table{
		"users": table,
	})

	data := map[string]interface{}{
		"name":  "John Doe",
		"email": "john@example.com",
	}

	query, args := db.BuildInsertQuery("users", data)

	expectedQuery := "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING *"
	assert.Equal(t, expectedQuery, query)
	assert.Len(t, args, 2)
	assert.Equal(t, "John Doe", args[0])
	assert.Equal(t, "john@example.com", args[1])
}

func TestBuildUpdateQuery(t *testing.T) {
	table := &pago.Table{
		Name: "users",
		Columns: []pago.Column{
			{Name: "id", Type: "integer"},
			{Name: "name", Type: "character varying"},
			{Name: "email", Type: "character varying"},
		},
	}

	db := pago.NewDBForTesting(map[string]*pago.Table{
		"users": table,
	})

	data := map[string]interface{}{
		"name": "Jane Doe",
	}

	query, args := db.BuildUpdateQuery("users", data, "id = $1")

	expectedQuery := "UPDATE users SET name = $1 WHERE id = $1 RETURNING *"
	assert.Equal(t, expectedQuery, query)
	assert.Len(t, args, 1)
	assert.Equal(t, "Jane Doe", args[0])
}

func TestBuildDeleteQuery(t *testing.T) {
	db := &pago.DB{}

	query, args := db.BuildDeleteQuery("users", "id = $1")

	expectedQuery := "DELETE FROM users WHERE id = $1"
	assert.Equal(t, expectedQuery, query)
	assert.Len(t, args, 0)
}

func TestGetTables(t *testing.T) {
	table1 := &pago.Table{Name: "users", Type: "table"}
	table2 := &pago.Table{Name: "orders", Type: "table"}
	view1 := &pago.Table{Name: "user_orders", Type: "view"}

	db := &pago.DB{
		Schema: map[string]*pago.Table{
			"users":       table1,
			"orders":      table2,
			"user_orders": view1,
		},
	}

	tables := db.GetTables()
	assert.Len(t, tables, 3)
	assert.Equal(t, table1, tables["users"])
	assert.Equal(t, table2, tables["orders"])
	assert.Equal(t, view1, tables["user_orders"])
}

func TestGetTableFromDB(t *testing.T) {
	table := &pago.Table{Name: "users", Type: "table"}

	db := pago.NewDBForTesting(map[string]*pago.Table{
		"users": table,
	})

	// Test existing table
	retrievedTable, exists := db.GetTable("users")
	assert.True(t, exists)
	assert.Equal(t, table, retrievedTable)

	// Test non-existing table
	_, exists = db.GetTable("nonexistent")
	assert.False(t, exists)
}

func TestBuildQueriesWithNonExistentTable(t *testing.T) {
	db := &pago.DB{
		Schema: map[string]*pago.Table{},
	}

	// Test buildSelectQuery with non-existent table
	query, args := db.BuildSelectQuery("nonexistent", "", 0, 0)
	assert.Empty(t, query)
	assert.Nil(t, args)

	// Test buildInsertQuery with non-existent table
	query, args = db.BuildInsertQuery("nonexistent", map[string]interface{}{})
	assert.Empty(t, query)
	assert.Nil(t, args)

	// Test buildUpdateQuery with non-existent table
	query, args = db.BuildUpdateQuery("nonexistent", map[string]interface{}{}, "")
	assert.Empty(t, query)
	assert.Nil(t, args)
}
