package backup

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"my-invests/internal/storage"
)

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func seed(t *testing.T, db *sql.DB) {
	t.Helper()
	statements := []string{
		`INSERT INTO portfolios (id, name) VALUES (1, 'Long term')`,
		`INSERT INTO accounts (id, portfolio_id, name, kind) VALUES (1, 1, 'Broker IKE', 'ike')`,
		`INSERT INTO assets (id, kind, name, symbol, currency, market) VALUES (7, 'stock', 'Example', 'EXM', 'PLN', 'GPW')`,
		`INSERT INTO operations (account_id, asset_id, type, executed_at, quantity, price, price_currency, cash_amount, cash_currency, comment)
		 VALUES (1, NULL, 'deposit', '2024-01-01T00:00', '0', '0', '', '1000', 'PLN', 'zażółć'),
		        (1, 7, 'buy', '2024-01-02T10:00', '3', '100.5', 'PLN', '-306.5', 'PLN', '')`,
		`INSERT INTO prices (asset_id, date, price, currency) VALUES (7, '2026-12-03', '120.25', 'PLN')`,
		`INSERT INTO settings (key, value) VALUES ('language', 'pl')`,
	}
	for _, s := range statements {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
}

func snapshot(t *testing.T, db *sql.DB) map[string][]map[string]any {
	t.Helper()
	result := map[string][]map[string]any{}
	for _, table := range tables {
		rows, err := dumpTable(db, table)
		if err != nil {
			t.Fatal(err)
		}
		result[table] = rows
	}
	return result
}

func TestWriteAndRestoreRoundTrip(t *testing.T) {
	source := openDB(t)
	seed(t, source)
	var buf bytes.Buffer
	if _, err := Write(source, &buf); err != nil {
		t.Fatal(err)
	}

	target := openDB(t)
	if _, err := target.Exec(`INSERT INTO portfolios (name) VALUES ('To be replaced')`); err != nil {
		t.Fatal(err)
	}
	counts, err := Restore(target, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if counts["operations"] != 2 || counts["portfolios"] != 1 {
		t.Errorf("unexpected counts: %v", counts)
	}
	if got, want := snapshot(t, target), snapshot(t, source); !reflect.DeepEqual(got, want) {
		t.Errorf("restored data differs\ngot  %v\nwant %v", got, want)
	}
}

func TestRestoreBackupFromOlderSchema(t *testing.T) {
	source := openDB(t)
	seed(t, source)
	var buf bytes.Buffer
	if _, err := Write(source, &buf); err != nil {
		t.Fatal(err)
	}
	var backup map[string]any
	json.Unmarshal(buf.Bytes(), &backup)
	for _, row := range backup["tables"].(map[string]any)["assets"].([]any) {
		delete(row.(map[string]any), "market")
	}
	backup["schemaVersion"] = 3
	older, _ := json.Marshal(backup)

	target := openDB(t)
	if _, err := Restore(target, bytes.NewReader(older)); err != nil {
		t.Fatal(err)
	}
	var market string
	target.QueryRow(`SELECT market FROM assets WHERE id = 7`).Scan(&market)
	if market != "" {
		t.Errorf("missing column should get its default, got %q", market)
	}
}

func TestRestoreRejectsInvalidFiles(t *testing.T) {
	db := openDB(t)
	seed(t, db)

	tests := []struct {
		name    string
		content string
		wantErr error
	}{
		{"not json", "date,amount", ErrUnrecognizedFile},
		{"other json", `{"format": "something-else"}`, ErrUnrecognizedFile},
		{"newer schema", `{"format": "my-invests-backup", "schemaVersion": 999, "tables": {}}`, ErrNewerVersion},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Restore(db, strings.NewReader(tt.content)); !errors.Is(err, tt.wantErr) {
				t.Errorf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestFailedRestoreKeepsCurrentData(t *testing.T) {
	db := openDB(t)
	seed(t, db)
	before := snapshot(t, db)

	broken := `{"format": "my-invests-backup", "schemaVersion": 1, "tables": {
		"operations": [{"account_id": 42, "type": "deposit", "executed_at": "2024-01-01T00:00", "cash_amount": "1", "cash_currency": "PLN"}]}}`
	if _, err := Restore(db, strings.NewReader(broken)); err == nil {
		t.Fatal("expected a foreign key error")
	}
	if after := snapshot(t, db); !reflect.DeepEqual(after, before) {
		t.Error("failed restore changed the data")
	}
}

func TestWriteOperationsCSV(t *testing.T) {
	db := openDB(t)
	seed(t, db)
	var buf bytes.Buffer

	count, err := WriteOperationsCSV(db, 1, &buf)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		strings.Join(csvHeader, ","),
		"2024-01-01T00:00,deposit,Broker IKE,ike,,,,,0,0,,1000,PLN,0,0,zażółć",
		"2024-01-02T10:00,buy,Broker IKE,ike,EXM,Example,stock,GPW,3,100.5,PLN,-306.5,PLN,0,0,",
	}, "\n") + "\n"
	if count != 2 || buf.String() != want {
		t.Errorf("got %d rows:\n%s\nwant:\n%s", count, buf.String(), want)
	}
}
