package account

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"my-invests/internal/storage"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func createPortfolio(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()
	result, err := db.Exec(`INSERT INTO portfolios (name) VALUES (?)`, name)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := result.LastInsertId()
	return id
}

func TestCreateAndListPerPortfolio(t *testing.T) {
	db := newTestDB(t)
	s := NewService(db)
	longTerm := createPortfolio(t, db, "Long term")
	other := createPortfolio(t, db, "Other")

	if _, err := s.Create(longTerm, " Broker IKZE ", KindIKZE); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(longTerm, "broker IKE", KindIKE); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(other, "Broker IKE", KindIKE); err != nil {
		t.Fatalf("same name in another portfolio should be allowed: %v", err)
	}

	got, err := s.List(longTerm)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "broker IKE" || got[1].Name != "Broker IKZE" || got[1].Kind != KindIKZE {
		t.Errorf("unexpected accounts: %+v", got)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	db := newTestDB(t)
	s := NewService(db)
	portfolioID := createPortfolio(t, db, "Long term")
	if _, err := s.Create(portfolioID, "Broker", KindRegular); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		input   string
		kind    Kind
		wantErr error
	}{
		{"empty name", "  ", KindRegular, ErrNameRequired},
		{"duplicate name", "Broker", KindRegular, ErrNameTaken},
		{"unknown kind", "Bank", Kind("pension"), ErrInvalidKind},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.Create(portfolioID, tt.input, tt.kind); !errors.Is(err, tt.wantErr) {
				t.Errorf("got error %v, want %v", err, tt.wantErr)
			}
		})
	}
}
