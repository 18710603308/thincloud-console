// Package driver defines the datasource adapter contract.
//
// Every supported database (MySQL today; PostgreSQL / SQLite / Oracle / DM /
// KingbaseES ... later) implements the narrow Driver interface below. The HTTP
// layer and the web UI depend only on this interface, so adding a new
// datasource does not touch server or frontend code.
//
// To add a new datasource:
//
//  1. Implement Driver in its own package under internal/driver/<kind>/.
//  2. Register the constructor in internal/driver/registry.go.
//  3. Add a profile example under examples/profiles.example.json.
//  4. Document connection quirks in docs/extending-datasource.md.
package driver

import "github.com/18710603308/thincloud-console/internal/config"

// Table is a row in the schema browser.
type Table struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// Column describes one field of a table.
type Column struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Nullable     string `json:"nullable"`
	DefaultValue string `json:"default_value,omitempty"`
	Comment      string `json:"comment,omitempty"`
	Key          string `json:"key,omitempty"`
}

// QueryResult is the normalized result set returned to the web layer.
type QueryResult struct {
	Columns    []string         `json:"columns"`
	Rows       []map[string]any `json:"rows"`
	Total      int              `json:"total"`
	Page       int              `json:"page"`
	PageSize   int              `json:"page_size"`
	DurationMs float64          `json:"duration_ms"`
	Truncated  bool             `json:"truncated"`
	Notices    []string         `json:"notices,omitempty"`
}

// Driver is a stateful adapter: one instance owns one underlying connection
// for its lifetime.
type Driver interface {
	// Kind returns the stable lowercase kind key, e.g. "mysql".
	Kind() string
	// Close releases the underlying connection (idempotent).
	Close() error
	// Ping reports whether the connection is alive.
	Ping() error
	// Databases lists accessible databases / schemas.
	Databases() ([]string, error)
	// Tables lists tables and views in a schema.
	Tables(schema string) ([]Table, error)
	// Columns describes columns of a table.
	Columns(schema, table string) ([]Column, error)
	// Query executes a statement and returns a normalized result. When
	// readonly is true the adapter must reject writes and schema changes.
	Query(sql string, page, pageSize int, readonly bool) (*QueryResult, error)
}

// Constructor builds a fresh Driver and connects it using the given profile.
type Constructor func(p config.Profile) (Driver, error)
