package gpw

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"my-invests/internal/storage"
)

const fixture = "testdata/session.xls"

func TestParseSessionFile(t *testing.T) {
	quotes, err := ParseSessionFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 5 {
		t.Fatalf("got %d quotes, want 5", len(quotes))
	}
	want := Quote{Date: "2026-12-03", Name: "KODIKAWA", ISIN: "PLXXXX000001", Currency: "PLN", Close: "131.5", Change: "1.23"}
	if quotes[0] != want {
		t.Errorf("got %+v, want %+v", quotes[0], want)
	}
	if quotes[4].Name != "BEZOBROTU" || quotes[4].Close != "" || quotes[4].Change != "" {
		t.Errorf("instrument without trades: %+v", quotes[4])
	}
}

func TestParseRejectsOtherFiles(t *testing.T) {
	notExcel := filepath.Join(t.TempDir(), "notes.xls")
	if err := os.WriteFile(notExcel, []byte("Data;Nazwa\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseSessionFile(notExcel); !errors.Is(err, ErrUnrecognizedFile) {
		t.Errorf("got %v, want %v", err, ErrUnrecognizedFile)
	}
}

func TestImportQuotes(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	insert := func(name, symbol, currency, market, quoteSymbol string) {
		t.Helper()
		_, err := db.Exec(`INSERT INTO assets (kind, name, symbol, currency, market, quote_symbol) VALUES ('stock', ?, ?, ?, ?, ?)`,
			name, symbol, currency, market, quoteSymbol)
		if err != nil {
			t.Fatal(err)
		}
	}
	insert("KODIKAWA", "KIK", "PLN", "GPW", "")                // matched by name
	insert("Polska Energia", "PEN", "PLN", "GPW", "PLENERGIA") // matched by quote symbol
	insert("Euro Firma", "EUROFIRMA", "PLN", "GPW", "")        // matched by symbol, but quoted in EUR
	insert("BEZOBROTU", "BZO", "PLN", "GPW", "")               // no trades: keeps its old price
	insert("Nieznana Spółka", "NZS", "PLN", "NewConnect", "")  // not in the file
	insert("Example Chips", "EXCH", "USD", "NASDAQ", "")       // other market: not expected

	quotes, err := ParseSessionFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	result, err := importQuotes(db, quotes)
	if err != nil {
		t.Fatal(err)
	}

	var updated []string
	for _, u := range result.Updated {
		updated = append(updated, u.Symbol+"="+u.Price)
	}
	if want := []string{"KIK=131.5", "PEN=48.2"}; !reflect.DeepEqual(updated, want) {
		t.Errorf("updated %v, want %v", updated, want)
	}
	if want := []string{"NZS"}; !reflect.DeepEqual(result.Missing, want) {
		t.Errorf("missing %v, want %v", result.Missing, want)
	}
	if want := []string{"EUROFIRMA"}; !reflect.DeepEqual(result.CurrencyMismatch, want) {
		t.Errorf("currency mismatch %v, want %v", result.CurrencyMismatch, want)
	}
	assertPrice(t, db, "KIK", "2026-12-03", "131.5", "gpw")
}

func assertPrice(t *testing.T, db *sql.DB, symbol, date, want, source string) {
	t.Helper()
	var got, gotSource string
	err := db.QueryRow(`SELECT p.price, p.source FROM prices p JOIN assets a ON a.id = p.asset_id WHERE a.symbol = ? AND p.date = ?`, symbol, date).
		Scan(&got, &gotSource)
	if err != nil || got != want || gotSource != source {
		t.Errorf("%s price on %s: got %q from %q (%v), want %q from %q", symbol, date, got, gotSource, err, want, source)
	}
}

func TestParseSessionFileWithLongStringTable(t *testing.T) {
	quotes, err := ParseSessionFile("testdata/many.xls")
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 800 {
		t.Fatalf("got %d quotes, want 800", len(quotes))
	}
	for _, i := range []int{1, 3, 400, 798, 800} {
		q := quotes[i-1]
		wantName := fmt.Sprintf("COMPANYNAME%04d", i)
		if i%3 == 0 {
			wantName = fmt.Sprintf("SPÓŁKAŻÓŁTA%04d", i)
		}
		wantClose := strconv.FormatFloat(float64(i)+0.15, 'f', -1, 64)
		if q.Name != wantName || q.Close != wantClose {
			t.Errorf("row %d: got %s %s, want %s %s", i, q.Name, q.Close, wantName, wantClose)
		}
	}
}

func TestDecodeRK(t *testing.T) {
	tests := []struct {
		rk   uint32
		want float64
	}{
		{13150<<2 | 0x02 | 0x01, 131.5}, // integer divided by 100
		{2215<<2 | 0x02 | 0x01, 22.15},
		{42<<2 | 0x02, 42},
		{negativeRK(-7), -7},
	}
	for _, tt := range tests {
		if got := decodeRK(tt.rk); got != tt.want {
			t.Errorf("decodeRK(%#x) = %v, want %v", tt.rk, got, tt.want)
		}
	}
}

func negativeRK(n int32) uint32 {
	return uint32(n<<2) | 0x02
}

func TestOnlyIndices(t *testing.T) {
	indices := []Quote{{Name: "WIG20", ISIN: "PL9999999375"}, {Name: "MWIG40", ISIN: "PL9999999912"}}
	if !onlyIndices(indices) {
		t.Error("index file not recognized")
	}
	if onlyIndices(append(indices, Quote{Name: "KODIKAWA", ISIN: "PLXXXX000001"})) {
		t.Error("file with shares taken for an index file")
	}
}
