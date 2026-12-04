package operation

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"my-invests/internal/storage"
)

type fixture struct {
	service   *Service
	db        *sql.DB
	portfolio int64
	account   int64
	asset     int64
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	insert := func(query string, args ...any) int64 {
		result, err := db.Exec(query, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := result.LastInsertId()
		return id
	}
	portfolio := insert(`INSERT INTO portfolios (name) VALUES ('Long term')`)
	return fixture{
		service:   NewService(db),
		db:        db,
		portfolio: portfolio,
		account:   insert(`INSERT INTO accounts (portfolio_id, name, kind) VALUES (?, 'Broker', 'regular')`, portfolio),
		asset:     insert(`INSERT INTO assets (kind, name, symbol, currency) VALUES ('stock', 'Example', 'EXM', 'PLN')`),
	}
}

func (f fixture) buy() Input {
	return Input{
		AccountID: f.account, AssetID: f.asset, Type: TypeBuy, ExecutedAt: "2024-03-01T10:15",
		Quantity: "10", Price: "12,5", PriceCurrency: "pln", Amount: "130", CashCurrency: "PLN", Fee: "5",
	}
}

func TestCreateStoresSignedCashAmount(t *testing.T) {
	f := newFixture(t)

	if _, err := f.service.Create(f.buy()); err != nil {
		t.Fatal(err)
	}
	deposit := Input{AccountID: f.account, Type: TypeDeposit, ExecutedAt: "2024-03-01T09:00", Amount: "1000", CashCurrency: "PLN"}
	if _, err := f.service.Create(deposit); err != nil {
		t.Fatal(err)
	}

	got, err := f.service.List(f.portfolio)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d operations, want 2", len(got))
	}
	buy, dep := got[0], got[1]
	if buy.CashAmount != "-130" || buy.Price != "12.5" || buy.PriceCurrency != "PLN" || buy.Source != "manual" {
		t.Errorf("unexpected buy: %+v", buy)
	}
	if dep.CashAmount != "1000" || dep.AssetID != 0 {
		t.Errorf("unexpected deposit: %+v", dep)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	f := newFixture(t)

	tests := []struct {
		name    string
		change  func(*Input)
		wantErr error
	}{
		{"unknown type", func(in *Input) { in.Type = "transfer" }, ErrInvalidType},
		{"missing account", func(in *Input) { in.AccountID = 0 }, ErrAccountRequired},
		{"unknown account", func(in *Input) { in.AccountID = 999 }, ErrUnknownAccount},
		{"bad date", func(in *Input) { in.ExecutedAt = "01.03.2024" }, ErrInvalidDate},
		{"missing asset", func(in *Input) { in.AssetID = 0 }, ErrAssetRequired},
		{"unknown asset", func(in *Input) { in.AssetID = 999 }, ErrUnknownAsset},
		{"zero quantity", func(in *Input) { in.Quantity = "0" }, ErrInvalidQuantity},
		{"not a number", func(in *Input) { in.Fee = "five" }, ErrInvalidNumber},
		{"negative amount", func(in *Input) { in.Amount = "-130" }, ErrInvalidAmount},
		{"bad currency", func(in *Input) { in.CashCurrency = "zloty" }, ErrInvalidCurrency},
		{"asset on deposit", func(in *Input) { in.Type = TypeDeposit }, ErrAssetNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := f.buy()
			tt.change(&in)
			if _, err := f.service.Create(in); !errors.Is(err, tt.wantErr) {
				t.Errorf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestUpdateKeepsImportReference(t *testing.T) {
	f := newFixture(t)
	result, err := f.db.Exec(`
		INSERT INTO operations (account_id, asset_id, type, executed_at, quantity, cash_amount, cash_currency, source, source_ref)
		VALUES (?, ?, 'buy', '2024-03-01T00:00', '10', '-130', 'PLN', 'myfund', 'abc-1')`, f.account, f.asset)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := result.LastInsertId()

	in := f.buy()
	in.Quantity = "11"
	if err := f.service.Update(id, in); err != nil {
		t.Fatal(err)
	}

	var quantity, source, ref string
	f.db.QueryRow(`SELECT quantity, source, source_ref FROM operations WHERE id = ?`, id).Scan(&quantity, &source, &ref)
	if quantity != "11" || source != "myfund" || ref != "abc-1" {
		t.Errorf("got quantity %s, source %s/%s", quantity, source, ref)
	}
}

func TestUpdateAndDeleteMissingOperation(t *testing.T) {
	f := newFixture(t)
	if err := f.service.Update(42, f.buy()); !errors.Is(err, ErrNotFound) {
		t.Errorf("update: got %v, want %v", err, ErrNotFound)
	}
	if err := f.service.Delete(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("delete: got %v, want %v", err, ErrNotFound)
	}
}
