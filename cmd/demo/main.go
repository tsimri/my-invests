// Command demo creates a database with a fictional portfolio for screenshots
// and trying the app without real data:
//
//	go run ./cmd/demo demo.db
//	MY_INVESTS_DB=demo.db wails3 dev
package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"my-invests/internal/account"
	"my-invests/internal/asset"
	"my-invests/internal/operation"
	"my-invests/internal/portfolio"
	"my-invests/internal/price"
	"my-invests/internal/storage"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run ./cmd/demo <path to new database>")
	}
	path := os.Args[1]
	if _, err := os.Stat(path); err == nil {
		log.Fatalf("%s already exists; choose a new path so no data is overwritten", path)
	}

	db, err := storage.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := seed(db); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Demo portfolio created in %s\nRun: MY_INVESTS_DB=%s wails3 dev\n", path, path)
}

type demoAsset struct {
	key                            string
	kind                           asset.Kind
	name, symbol, currency, market string
	price                          string
}

// All companies, tickers and prices are made up.
var demoAssets = []demoAsset{
	{"energy", asset.KindStock, "Polska Energia Odnawialna", "PEO", "PLN", "GPW", "48.20"},
	{"software", asset.KindStock, "Kod i Kawa", "KIK", "PLN", "GPW", "131.50"},
	{"retail", asset.KindStock, "Sklepy Pod Lipą", "SPL", "PLN", "GPW", "22.15"},
	{"chips", asset.KindStock, "Example Chips Inc.", "EXCH", "PLN", "NASDAQ", "815.00"},
	{"world", asset.KindETF, "World Equity UCITS ETF Acc", "WRLD.DE", "PLN", "Xetra", "512.40"},
	{"bond", asset.KindTreasuryBond, "EDO0135", "EDO0135", "PLN", "", "104.80"},
	{"gold", asset.KindMetal, "Złota moneta 1 oz", "Złota moneta 1 oz", "PLN", "", "15240.00"},
}

type demoOperation struct {
	account, asset           string
	opType                   operation.Type
	at, quantity, price, fee string
	amount, comment          string
}

var demoOperations = []demoOperation{
	{"broker", "", operation.TypeDeposit, "2024-01-08T09:00", "", "", "", "20000", "Start"},
	{"ike", "", operation.TypeDeposit, "2024-01-10T09:00", "", "", "", "26000", "IKE 2024"},
	{"bonds", "", operation.TypeDeposit, "2024-01-10T09:30", "", "", "", "10000", "IKE obligacje"},
	{"broker", "energy", operation.TypeBuy, "2024-01-15T10:12", "120", "41.30", "9.92", "", ""},
	{"broker", "software", operation.TypeBuy, "2024-02-02T11:40", "40", "98.00", "9.41", "", ""},
	{"ike", "world", operation.TypeBuy, "2024-02-05T09:05", "30", "421.00", "25.26", "", ""},
	{"ike", "chips", operation.TypeBuy, "2024-03-12T16:20", "8", "590.00", "18.88", "", ""},
	{"bonds", "bond", operation.TypeBuy, "2024-01-12T12:00", "100", "100", "", "", ""},
	{"vault", "", operation.TypeDeposit, "2024-04-02T12:00", "", "", "", "9800", "Moneta"},
	{"vault", "gold", operation.TypeBuy, "2024-04-02T12:00", "1", "9800", "", "", ""},
	{"broker", "retail", operation.TypeBuy, "2024-06-03T09:30", "200", "19.40", "9.31", "", ""},
	{"broker", "energy", operation.TypeDividend, "2024-07-10T00:00", "120", "1.80", "", "", "Dywidenda"},
	{"broker", "software", operation.TypeSell, "2024-11-20T14:02", "15", "142.00", "10.22", "", "Realizacja zysku"},
	{"ike", "", operation.TypeDeposit, "2025-01-09T09:00", "", "", "", "9000", "IKE 2025"},
	{"ike", "world", operation.TypeBuy, "2025-01-13T09:10", "15", "468.50", "14.06", "", ""},
	{"broker", "energy", operation.TypeDividend, "2025-07-09T00:00", "120", "2.10", "", "", "Dywidenda"},
	{"broker", "retail", operation.TypeSell, "2025-09-15T10:45", "200", "17.60", "8.45", "", "Stop strat"},
	{"broker", "", operation.TypeWithdrawal, "2025-10-01T08:00", "", "", "", "2000", "Wakacje"},
	{"broker", "retail", operation.TypeBuy, "2026-03-04T09:20", "150", "18.10", "5.00", "", ""},
}

func seed(db *sql.DB) error {
	p, err := portfolio.NewService(db).Create("Demo")
	if err != nil {
		return err
	}

	accounts := map[string]int64{}
	for _, a := range []struct {
		key, name string
		kind      account.Kind
	}{
		{"broker", "Rachunek maklerski", account.KindRegular},
		{"ike", "IKE akcje", account.KindIKE},
		{"bonds", "IKE obligacje", account.KindIKE},
		{"vault", "Sejf", account.KindOther},
	} {
		created, err := account.Insert(db, p.ID, a.name, a.kind)
		if err != nil {
			return err
		}
		accounts[a.key] = created.ID
	}

	assets := asset.NewService(db)
	prices := price.NewService(db)
	assetIDs := map[string]int64{}
	for _, a := range demoAssets {
		created, err := assets.Create(a.kind, a.name, a.symbol, a.currency, a.market)
		if err != nil {
			return fmt.Errorf("asset %s: %w", a.symbol, err)
		}
		assetIDs[a.key] = created.ID
		if err := prices.Set(created.ID, "2026-12-03", a.price); err != nil {
			return fmt.Errorf("price %s: %w", a.symbol, err)
		}
	}

	operations := operation.NewService(db)
	for _, o := range demoOperations {
		input := operation.Input{
			AccountID: accounts[o.account], AssetID: assetIDs[o.asset], Type: o.opType, ExecutedAt: o.at,
			Quantity: o.quantity, Price: o.price, PriceCurrency: "PLN", Amount: o.amount, CashCurrency: "PLN",
			Fee: o.fee, Comment: o.comment,
		}
		if input.Amount == "" {
			input.Amount = tradeAmount(o)
		}
		if _, err := operations.Create(input); err != nil {
			return fmt.Errorf("operation %s %s: %w", o.opType, o.at, err)
		}
	}
	return nil
}

// tradeAmount is the cash moved by a trade: quantity × price, plus the fee for
// a purchase and minus it for a sale.
func tradeAmount(o demoOperation) string {
	gross := mustRat(o.quantity)
	gross.Mul(gross, mustRat(o.price))
	if o.fee != "" {
		if o.opType == operation.TypeBuy {
			gross.Add(gross, mustRat(o.fee))
		} else {
			gross.Sub(gross, mustRat(o.fee))
		}
	}
	return gross.FloatString(2)
}
