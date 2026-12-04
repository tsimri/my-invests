package price

import (
	"errors"
	"path/filepath"
	"testing"

	"my-invests/internal/storage"
)

func TestSetAndLatest(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	result, err := db.Exec(`INSERT INTO assets (kind, name, symbol, currency) VALUES ('etf', 'Global', 'VWCE.DE', 'EUR')`)
	if err != nil {
		t.Fatal(err)
	}
	assetID, _ := result.LastInsertId()
	s := NewService(db)

	for _, step := range []struct{ date, value string }{
		{"2026-11-28", "130,50"},
		{"2026-12-03", "131"},
		{"2026-12-03", "132.25"}, // replaces the price for the same day
		{"2026-12-01", "129"},
	} {
		if err := s.Set(assetID, step.date, step.value); err != nil {
			t.Fatalf("set %s: %v", step.date, err)
		}
	}

	latest, err := s.Latest()
	if err != nil {
		t.Fatal(err)
	}
	// No change from the source, so it is computed from the previous price (129).
	want := Price{AssetID: assetID, Date: "2026-12-03", Price: "132.25", Currency: "EUR", Source: "manual", DailyChangePercent: "2.52"}
	if len(latest) != 1 || latest[0] != want {
		t.Errorf("got %+v, want %+v", latest, want)
	}

	tests := []struct {
		name    string
		assetID int64
		date    string
		value   string
		wantErr error
	}{
		{"bad date", assetID, "03.12.2026", "1", ErrInvalidDate},
		{"not a number", assetID, "2026-12-03", "abc", ErrInvalidPrice},
		{"zero", assetID, "2026-12-03", "0", ErrInvalidPrice},
		{"unknown asset", 999, "2026-12-03", "1", ErrUnknownAsset},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := s.Set(tt.assetID, tt.date, tt.value); !errors.Is(err, tt.wantErr) {
				t.Errorf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestSaveKeepsChangeReportedBySource(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	result, err := db.Exec(`INSERT INTO assets (kind, name, symbol, currency) VALUES ('stock', 'Example', 'EXM', 'PLN')`)
	if err != nil {
		t.Fatal(err)
	}
	assetID, _ := result.LastInsertId()

	if err := Save(db, assetID, "2026-12-02", "100", "", "gpw"); err != nil {
		t.Fatal(err)
	}
	// The source's change wins over the one computed from the previous price,
	// e.g. after a dividend the exchange reports it against the adjusted price.
	if err := Save(db, assetID, "2026-12-03", "103", "-1.5", "gpw"); err != nil {
		t.Fatal(err)
	}
	latest, err := NewService(db).Latest()
	if err != nil {
		t.Fatal(err)
	}
	if latest[0].DailyChangePercent != "-1.5" {
		t.Errorf("got change %q, want -1.5", latest[0].DailyChangePercent)
	}
	if err := Save(db, assetID, "2026-12-03", "103", "abc", "gpw"); !errors.Is(err, ErrInvalidPrice) {
		t.Errorf("invalid change: got %v", err)
	}
}
