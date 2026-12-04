package myfund

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"my-invests/internal/account"
	"my-invests/internal/asset"
	"my-invests/internal/operation"
	"my-invests/internal/storage"
)

const fixture = "testdata/history.csv"

func loadPreview(t *testing.T) Preview {
	t.Helper()
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return buildPreview(rows)
}

func findOperation(t *testing.T, p Preview, line int) OperationPlan {
	t.Helper()
	for _, op := range p.Operations {
		if op.Line == line {
			return op
		}
	}
	t.Fatalf("no operation for line %d", line)
	return OperationPlan{}
}

func TestParseDecodesWindows1250AndReversesOrder(t *testing.T) {
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 17 {
		t.Fatalf("got %d rows, want 17", len(rows))
	}
	first := rows[0]
	if first.ExecutedAt != "2024-01-02T00:00" || first.Operation != "Wpłata" || first.Value != "10000.00" || first.Comment != "IKE 2024" {
		t.Errorf("unexpected first row: %+v", first)
	}
	for _, row := range rows {
		if row.Line == 8 && row.Asset != "Złota moneta Maple Leaf (Liść Klonu), 1/2 oz" {
			t.Errorf("Polish characters not decoded: %q", row.Asset)
		}
	}
}

func TestParseAcceptsUTF8(t *testing.T) {
	data := []byte("\uFEFFData;Operacja;Konto;Walor;Waluta;Liczba jednostek;Cena;Prowizja;Podatek;Wartość;Stan konta po operacji;Liczba jednostek po operacji;Konto inwestycyjne;Automatycznie dodana;Komentarz;\n" +
		"2024-05-06 09:30;Wpłata;Gotówka;Gotówka;PLN;-;-;-;-;1 234,56;1 234,56; ; ;Nie;zażółć;\n")
	rows, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].ExecutedAt != "2024-05-06T09:30" || rows[0].Value != "1234.56" || rows[0].Comment != "zażółć" {
		t.Errorf("unexpected row: %+v", rows[0])
	}
}

func TestParseRejectsOtherFiles(t *testing.T) {
	if _, err := Parse([]byte("date,amount\n2024-01-01,10\n")); !errors.Is(err, ErrUnrecognizedFile) {
		t.Errorf("got %v, want %v", err, ErrUnrecognizedFile)
	}
}

func TestBuildPreviewConvertsOperations(t *testing.T) {
	p := loadPreview(t)

	buy := findOperation(t, p, 17) // EDO0134
	if buy.Type != operation.TypeBuy || buy.Quantity != "50" || buy.CashAmount != "-5000.00" || buy.MyfundAccount != "IKE Obligacje" {
		t.Errorf("unexpected buy: %+v", buy)
	}

	sell := findOperation(t, p, 7)
	if sell.Type != operation.TypeSell || sell.Quantity != "50" || sell.CashAmount != "1245.00" {
		t.Errorf("sell quantity should be positive and cash signed: %+v", sell)
	}

	dividend := findOperation(t, p, 10)
	if dividend.Type != operation.TypeDividend || dividend.Asset != "IFIRMA (IFI)" || dividend.CashAmount != "30.00" {
		t.Errorf("unexpected dividend: %+v", dividend)
	}

	foreign := findOperation(t, p, 14) // IUSQ bought in EUR
	if foreign.PriceCurrency != "EUR" || foreign.CashCurrency != "PLN" || foreign.CashAmount != "-3484.00" {
		t.Errorf("foreign trade should settle the balance change in PLN: %+v", foreign)
	}

	reconciliation := findOperation(t, p, 5)
	if reconciliation.Type != operation.TypeDeposit {
		t.Errorf("balance reconciliation should be a deposit: %+v", reconciliation)
	}
}

func TestBuildPreviewSkipsBookkeepingRows(t *testing.T) {
	p := loadPreview(t)

	reasons := map[SkipReason]int{}
	for _, s := range p.Skipped {
		reasons[s.Reason]++
	}
	if reasons[SkipDividendInTransit] != 2 || reasons[SkipUnsupported] != 1 || len(p.Skipped) != 3 {
		t.Errorf("unexpected skipped rows: %+v", p.Skipped)
	}
	if len(p.Operations) != 14 {
		t.Errorf("got %d operations, want 14", len(p.Operations))
	}
}

func TestBuildPreviewSuggestsAccountsForCashOperations(t *testing.T) {
	p := loadPreview(t)

	tests := []struct {
		name        string
		line        int
		wantAccount string
		wantSource  AccountSource
	}{
		{"auto deposit follows its purchase", 13, "Broker IKE", AccountFromFundedTrade},
		{"comment names one account", 16, "Broker IKZE", AccountFromComment},
		{"ambiguous comment uses the next purchase", 18, "IKE Obligacje", AccountFromNearestTrade},
		{"withdrawal uses the previous trade", 6, "Broker IKE", AccountFromNearestTrade},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op := findOperation(t, p, tt.line)
			if op.MyfundAccount != tt.wantAccount || op.AccountSource != tt.wantSource {
				t.Errorf("got %q (%s), want %q (%s)", op.MyfundAccount, op.AccountSource, tt.wantAccount, tt.wantSource)
			}
		})
	}
}

func TestBuildPreviewClassifiesAssetsAndAccounts(t *testing.T) {
	p := loadPreview(t)

	wantAssets := map[string]struct {
		symbol string
		kind   asset.Kind
		market string
	}{
		"EDO0134": {"EDO0134", asset.KindTreasuryBond, ""},
		"Vanguard FTSE All-World UCITS ETF Accumulation (VWCE.DE)": {"VWCE.DE", asset.KindETF, "Xetra"},
		"IFIRMA (IFI)": {"IFI", asset.KindStock, "GPW"},
		"Złota moneta Maple Leaf (Liść Klonu), 1/2 oz": {"Złota moneta Maple Leaf (Liść Klonu), 1/2 oz", asset.KindMetal, ""},
	}
	for _, a := range p.Assets {
		want, ok := wantAssets[a.MyfundName]
		if ok && (a.Symbol != want.symbol || a.Kind != want.kind || a.Market != want.market) {
			t.Errorf("%s: got %s/%s/%q, want %s/%s/%q", a.MyfundName, a.Symbol, a.Kind, a.Market, want.symbol, want.kind, want.market)
		}
	}

	wantKinds := map[string]account.Kind{
		"IKE Obligacje": account.KindIKE, "Broker IKZE": account.KindIKZE, "Broker IKE": account.KindIKE, "Bez konta": account.KindOther,
	}
	if len(p.Accounts) != len(wantKinds) {
		t.Fatalf("got %d accounts, want %d", len(p.Accounts), len(wantKinds))
	}
	for _, a := range p.Accounts {
		if a.Kind != wantKinds[a.MyfundName] {
			t.Errorf("%s: got kind %s, want %s", a.MyfundName, a.Kind, wantKinds[a.MyfundName])
		}
	}
}

func TestBuildPreviewKeepsIdenticalRowsApart(t *testing.T) {
	p := loadPreview(t)
	first, second := findOperation(t, p, 3), findOperation(t, p, 4)
	if first.Key == second.Key {
		t.Errorf("identical rows got the same key %q", first.Key)
	}
}

func newTestService(t *testing.T) (*Service, *sql.DB, int64) {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	result, err := db.Exec(`INSERT INTO portfolios (name) VALUES ('Long term')`)
	if err != nil {
		t.Fatal(err)
	}
	portfolioID, _ := result.LastInsertId()
	return NewService(db), db, portfolioID
}

func requestFor(p Preview, portfolioID int64) ImportRequest {
	req := ImportRequest{Path: fixture, PortfolioID: portfolioID}
	for _, a := range p.Accounts {
		req.Accounts = append(req.Accounts, AccountChoice{
			MyfundName: a.MyfundName, ExistingAccountID: a.ExistingAccountID, Name: a.MyfundName, Kind: a.Kind,
		})
	}
	return req
}

func TestImportIsIdempotent(t *testing.T) {
	s, db, portfolioID := newTestService(t)
	p, err := s.Preview(fixture, portfolioID)
	if err != nil {
		t.Fatal(err)
	}
	req := requestFor(p, portfolioID)
	req.Assignments = map[string]string{findOperation(t, p, 6).Key: "Bez konta"}
	req.AssetMarkets = map[string]string{"IFIRMA (IFI)": " NewConnect "}

	result, err := s.Import(req)
	if err != nil {
		t.Fatal(err)
	}
	if result != (ImportResult{Imported: 14, AccountsCreated: 4, AssetsCreated: 5}) {
		t.Errorf("first import: %+v", result)
	}

	var withdrawalAccount string
	err = db.QueryRow(`SELECT a.name FROM operations o JOIN accounts a ON a.id = o.account_id WHERE o.type = 'withdrawal'`).
		Scan(&withdrawalAccount)
	if err != nil || withdrawalAccount != "Bez konta" {
		t.Errorf("assignment override ignored: %q, %v", withdrawalAccount, err)
	}
	var market string
	db.QueryRow(`SELECT market FROM assets WHERE symbol = 'IFI'`).Scan(&market)
	if market != "NewConnect" {
		t.Errorf("market override ignored: %q", market)
	}

	p, err = s.Preview(fixture, portfolioID)
	if err != nil {
		t.Fatal(err)
	}
	result, err = s.Import(requestFor(p, portfolioID))
	if err != nil {
		t.Fatal(err)
	}
	if result != (ImportResult{AlreadyImported: 14}) {
		t.Errorf("second import: %+v", result)
	}
}

func TestImportRejectsUnmappedAccounts(t *testing.T) {
	s, db, portfolioID := newTestService(t)
	p, err := s.Preview(fixture, portfolioID)
	if err != nil {
		t.Fatal(err)
	}
	req := requestFor(p, portfolioID)
	req.Accounts = req.Accounts[1:]

	if _, err := s.Import(req); !errors.Is(err, ErrAccountNotMapped) {
		t.Errorf("got %v, want %v", err, ErrAccountNotMapped)
	}
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM operations`).Scan(&count)
	if count != 0 {
		t.Errorf("failed import left %d operations", count)
	}
}

func TestImportRejectsAccountFromAnotherPortfolio(t *testing.T) {
	s, db, portfolioID := newTestService(t)
	result, err := db.Exec(`INSERT INTO portfolios (name) VALUES ('Other')`)
	if err != nil {
		t.Fatal(err)
	}
	otherPortfolio, _ := result.LastInsertId()
	foreign, err := account.Insert(db, otherPortfolio, "Foreign", account.KindRegular)
	if err != nil {
		t.Fatal(err)
	}

	p, err := s.Preview(fixture, portfolioID)
	if err != nil {
		t.Fatal(err)
	}
	req := requestFor(p, portfolioID)
	req.Accounts[0].ExistingAccountID = foreign.ID

	if _, err := s.Import(req); !errors.Is(err, ErrUnknownAccount) {
		t.Errorf("got %v, want %v", err, ErrUnknownAccount)
	}
}
