// Package mysql implements the Driver contract for MySQL / MariaDB.
//
// It uses the pure-Go go-sql-driver/mysql, so the relay binary cross-compiles
// for every target with CGO_ENABLED=0 and carries no interpreter runtime.
package mysql

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/18710603308/thincloud-console/internal/config"
	"github.com/18710603308/thincloud-console/internal/driver"
)

var systemSchemas = map[string]bool{
	"information_schema": true,
	"performance_schema": true,
	"mysql":              true,
	"sys":                true,
}

var readonlyPrefixes = []string{
	"select", "show", "desc", "describe", "explain", "with",
}

// maxRows caps how many rows a single query pulls into memory on a thin desktop.
const maxRows = 5000

// Driver wraps one *sql.DB pooled for a single connection.
type Driver struct {
	db *sql.DB
}

// New connects using the profile and returns a ready Driver.
func New(p config.Profile) (driver.Driver, error) {
	host := p.Host
	if host == "" {
		host = "127.0.0.1"
	}
	port := p.Port
	if port == 0 {
		port = 3306
	}
	charset := p.Charset
	if charset == "" {
		charset = "utf8mb4"
	}
	connectTimeout := p.ConnectTimeout
	if connectTimeout == 0 {
		connectTimeout = 8
	}
	readTimeout := p.ReadTimeout
	if readTimeout == 0 {
		readTimeout = 30
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=true&timeout=%ds&readTimeout=%ds",
		mysqlEscape(p.User), mysqlEscape(p.Password), host, port, p.Database,
		charset, connectTimeout, readTimeout)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Driver{db: db}, nil
}

func mysqlEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s)
}

// Kind returns "mysql".
func (d *Driver) Kind() string { return "mysql" }

// Close releases the pool.
func (d *Driver) Close() error {
	if d.db == nil {
		return nil
	}
	err := d.db.Close()
	d.db = nil
	return err
}

// Ping checks liveness.
func (d *Driver) Ping() error {
	if d.db == nil {
		return errors.New("connection closed")
	}
	return d.db.Ping()
}

// Databases lists non-system schemas.
func (d *Driver) Databases() ([]string, error) {
	rows, err := d.db.Query("SHOW DATABASES")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		if !systemSchemas[name] {
			out = append(out, name)
		}
	}
	return out, rows.Err()
}

// Tables lists tables and views in a schema.
func (d *Driver) Tables(schema string) ([]driver.Table, error) {
	rows, err := d.db.Query(
		"SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES "+
			"WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME", schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []driver.Table
	for rows.Next() {
		var t driver.Table
		if err := rows.Scan(&t.Name, &t.Type); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Columns describes the columns of a table.
func (d *Driver) Columns(schema, table string) ([]driver.Column, error) {
	rows, err := d.db.Query(
		"SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE, COALESCE(COLUMN_DEFAULT, ''), "+
			"COALESCE(COLUMN_COMMENT, ''), COLUMN_KEY "+
			"FROM information_schema.COLUMNS "+
			"WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION",
		schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []driver.Column
	for rows.Next() {
		var c driver.Column
		if err := rows.Scan(&c.Name, &c.Type, &c.Nullable, &c.DefaultValue, &c.Comment, &c.Key); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Query executes a statement and paginates the normalized result set.
func (d *Driver) Query(sqlText string, page, pageSize int, readonly bool) (*driver.QueryResult, error) {
	stripped := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(sqlText), ";"))
	if stripped == "" {
		return nil, errors.New("empty SQL statement")
	}
	if readonly && !startsWithReadOnly(stripped) {
		return nil, errors.New("read-only mode: only SELECT / SHOW / DESCRIBE / EXPLAIN are allowed")
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 100
	}
	if pageSize > 500 {
		pageSize = 500
	}

	start := time.Now()
	rows, err := d.db.Query(stripped)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var raw []map[string]any
	truncated := false
	for rows.Next() {
		if len(raw) >= maxRows {
			truncated = true
			break
		}
		cells := make([]any, len(cols))
		scanners := make([]any, len(cols))
		for i := range cells {
			scanners[i] = &cells[i]
		}
		if err := rows.Scan(scanners...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(cols))
		for i, name := range cols {
			row[name] = normalize(cells[i])
		}
		raw = append(raw, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	total := len(raw)
	pageStart := (page - 1) * pageSize
	var pageRows []map[string]any
	if pageStart < total {
		end := pageStart + pageSize
		if end > total {
			end = total
		}
		pageRows = raw[pageStart:end]
	}
	if pageRows == nil {
		pageRows = []map[string]any{}
	}

	durationMs := float64(time.Since(start).Microseconds()) / 1000.0
	return &driver.QueryResult{
		Columns:    cols,
		Rows:       pageRows,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		DurationMs: float64(int(durationMs*100)) / 100,
		Truncated:  truncated,
	}, nil
}

func startsWithReadOnly(sql string) bool {
	lower := strings.ToLower(sql)
	for _, prefix := range readonlyPrefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

// normalize converts driver-specific Go values into JSON-friendly ones.
func normalize(v any) any {
	switch x := v.(type) {
	case nil:
		return nil
	case []byte:
		return string(x)
	case time.Time:
		return x.Format(time.RFC3339Nano)
	default:
		return v
	}
}
