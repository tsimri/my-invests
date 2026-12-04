// Package backup writes and restores a full JSON copy of the data and exports
// operations to CSV.
package backup

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

var (
	ErrUnrecognizedFile = errors.New("backup_unrecognized_file")
	ErrNewerVersion     = errors.New("backup_newer_version")
)

const fileFormat = "my-invests-backup"

// Tables in foreign key order: restore inserts in this order and deletes in reverse.
var tables = []string{"portfolios", "accounts", "assets", "operations", "prices", "settings"}

// Rows keep the column names, so a backup taken before a migration still
// restores: columns it lacks get their default values.
type file struct {
	Format        string                      `json:"format"`
	SchemaVersion int                         `json:"schemaVersion"`
	ExportedAt    string                      `json:"exportedAt"`
	Tables        map[string][]map[string]any `json:"tables"`
}

type Counts map[string]int

func Write(db *sql.DB, w io.Writer) (Counts, error) {
	backup := file{Format: fileFormat, ExportedAt: time.Now().UTC().Format(time.RFC3339), Tables: map[string][]map[string]any{}}
	if err := db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&backup.SchemaVersion); err != nil {
		return nil, fmt.Errorf("read schema version: %w", err)
	}

	counts := Counts{}
	for _, table := range tables {
		rows, err := dumpTable(db, table)
		if err != nil {
			return nil, err
		}
		backup.Tables[table] = rows
		counts[table] = len(rows)
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(backup); err != nil {
		return nil, fmt.Errorf("write backup: %w", err)
	}
	return counts, nil
}

func dumpTable(db *sql.DB, table string) ([]map[string]any, error) {
	rows, err := db.Query(`SELECT * FROM ` + table + ` ORDER BY rowid`)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", table, err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := []map[string]any{}
	for rows.Next() {
		values := make([]any, len(columns))
		pointers := make([]any, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			return nil, fmt.Errorf("scan %s: %w", table, err)
		}
		row := make(map[string]any, len(columns))
		for i, column := range columns {
			if b, ok := values[i].([]byte); ok {
				values[i] = string(b)
			}
			row[column] = values[i]
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// Restore replaces all data with the backup in a single transaction, so a
// failure leaves the current data untouched.
func Restore(db *sql.DB, r io.Reader) (Counts, error) {
	decoder := json.NewDecoder(r)
	// Numbers stay as text: ids must not pass through float64.
	decoder.UseNumber()
	var backup file
	if err := decoder.Decode(&backup); err != nil || backup.Format != fileFormat {
		return nil, ErrUnrecognizedFile
	}

	var current int
	if err := db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&current); err != nil {
		return nil, fmt.Errorf("read schema version: %w", err)
	}
	if backup.SchemaVersion > current {
		return nil, ErrNewerVersion
	}

	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	for i := len(tables) - 1; i >= 0; i-- {
		if _, err := tx.Exec(`DELETE FROM ` + tables[i]); err != nil {
			return nil, fmt.Errorf("clear %s: %w", tables[i], err)
		}
	}

	counts := Counts{}
	for _, table := range tables {
		columns, err := tableColumns(tx, table)
		if err != nil {
			return nil, err
		}
		for _, row := range backup.Tables[table] {
			if err := insertRow(tx, table, columns, row); err != nil {
				return nil, err
			}
		}
		counts[table] = len(backup.Tables[table])
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit restore: %w", err)
	}
	return counts, nil
}

func tableColumns(tx *sql.Tx, table string) (map[string]bool, error) {
	rows, err := tx.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return nil, fmt.Errorf("read columns of %s: %w", table, err)
	}
	defer rows.Close()
	columns := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		columns[name] = true
	}
	return columns, rows.Err()
}

func insertRow(tx *sql.Tx, table string, columns map[string]bool, row map[string]any) error {
	var names, placeholders []string
	var values []any
	for name, value := range row {
		if !columns[name] {
			continue
		}
		if n, ok := value.(json.Number); ok {
			value = n.String()
		}
		names = append(names, `"`+name+`"`)
		placeholders = append(placeholders, "?")
		values = append(values, value)
	}
	if len(names) == 0 {
		return nil
	}
	query := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`, table, strings.Join(names, ", "), strings.Join(placeholders, ", "))
	if _, err := tx.Exec(query, values...); err != nil {
		return fmt.Errorf("restore %s: %w", table, err)
	}
	return nil
}
