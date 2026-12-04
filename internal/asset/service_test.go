package asset

import (
	"errors"
	"path/filepath"
	"testing"

	"my-invests/internal/storage"
)

func TestCreate(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := NewService(db)

	created, err := s.Create(KindETF, " Global ETF ", "VWCE.DE", "eur", " Xetra ")
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 || created.Name != "Global ETF" || created.Currency != "EUR" || created.Market != "Xetra" {
		t.Errorf("unexpected asset: %+v", created)
	}

	tests := []struct {
		name                    string
		kind                    Kind
		assetName, symbol, curr string
		wantErr                 error
	}{
		{"unknown kind", "fund", "Fund", "FND", "PLN", ErrInvalidKind},
		{"missing name", KindStock, " ", "ABC", "PLN", ErrNameRequired},
		{"missing symbol", KindStock, "ABC", "", "PLN", ErrSymbolRequired},
		{"bad currency", KindStock, "ABC", "ABC", "złoty", ErrInvalidCurrency},
		{"duplicate", KindETF, "Other", "VWCE.DE", "EUR", ErrSymbolTaken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.Create(tt.kind, tt.assetName, tt.symbol, tt.curr, ""); !errors.Is(err, tt.wantErr) {
				t.Errorf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := NewService(db)
	created, err := s.Create(KindStock, "Broadcom", "AVGO", "PLN", "GPW")
	if err != nil {
		t.Fatal(err)
	}

	if err := s.Update(created.ID, KindStock, "NASDAQ", " BROADCOM "); err != nil {
		t.Fatal(err)
	}
	list, _ := s.List()
	if list[0].Market != "NASDAQ" || list[0].QuoteSymbol != "BROADCOM" || list[0].Symbol != "AVGO" {
		t.Errorf("unexpected asset after update: %+v", list[0])
	}

	if err := s.Update(created.ID, "fund", "", ""); !errors.Is(err, ErrInvalidKind) {
		t.Errorf("invalid kind: got %v", err)
	}
	if err := s.Update(999, KindStock, "", ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing asset: got %v", err)
	}
}
