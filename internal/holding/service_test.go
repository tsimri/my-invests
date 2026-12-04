package holding

import (
	"testing"

	"github.com/shopspring/decimal"

	"my-invests/internal/account"
	"my-invests/internal/asset"
	"my-invests/internal/operation"
	"my-invests/internal/price"
)

const (
	brokerID = 1
	bondsID  = 2
	stockID  = 10
)

var (
	accounts = []account.Account{
		{ID: brokerID, Name: "Broker", Kind: account.KindIKE},
		{ID: bondsID, Name: "Bonds", Kind: account.KindIKE},
	}
	assets = map[int64]asset.Asset{stockID: {ID: stockID, Name: "Example", Symbol: "EXM", Kind: asset.KindStock}}
)

func rec(executedAt string, accountID, assetID int64, t operation.Type, quantity, cash string) record {
	return record{executedAt: executedAt, accountID: accountID, assetID: assetID, opType: t, quantity: decimal.RequireFromString(quantity),
		cash: decimal.RequireFromString(cash), currency: "PLN"}
}

func TestSummarizeAverageCost(t *testing.T) {
	summary := summarize(accounts, assets, nil, []record{
		rec("2024-01-01T00:00", brokerID, 0, operation.TypeDeposit, "0", "5000"),
		rec("2024-01-02T10:00", brokerID, stockID, operation.TypeBuy, "10", "-1005"), // 100 per unit + 5 fee
		rec("2024-02-01T10:00", brokerID, stockID, operation.TypeBuy, "10", "-1205"), // 120 per unit + 5 fee
		rec("2024-03-01T10:00", brokerID, stockID, operation.TypeSell, "5", "695"),   // 140 per unit - 5 fee
		rec("2024-04-01T00:00", brokerID, stockID, operation.TypeDividend, "15", "30"),
		rec("2024-05-01T00:00", brokerID, 0, operation.TypeWithdrawal, "0", "-500"),
		rec("2024-05-01T00:00", bondsID, 0, operation.TypeDeposit, "0", "1000"),
	})

	broker := summary.Accounts[0]
	if len(broker.Cash) != 1 || broker.Cash[0].Amount != "3015.00" {
		t.Errorf("broker cash: %+v", broker.Cash)
	}
	p := broker.Positions[0]
	// Cost 2210 for 20 units; selling 5 removes 552.50, leaving 1657.50 for 15.
	want := Position{
		AssetID: stockID, Symbol: "EXM", Name: "Example", Kind: asset.KindStock, Quantity: "15", OpenedAt: "2024-01-02T10:00", Cost: "1657.50",
		AveragePrice: "110.5000", Currency: "PLN", RealizedGain: "142.50", Dividends: "30.00",
	}
	if p.Quantity != want.Quantity || p.OpenedAt != want.OpenedAt || p.Cost != want.Cost || p.AveragePrice != want.AveragePrice ||
		p.RealizedGain != want.RealizedGain || p.Dividends != want.Dividends || len(p.Warnings) != 0 {
		t.Errorf("got %+v\nwant %+v", p, want)
	}

	if summary.Accounts[1].Cash[0].Amount != "1000.00" || len(summary.Accounts[1].Positions) != 0 {
		t.Errorf("bonds account: %+v", summary.Accounts[1])
	}

	totals := summary.Totals[0]
	if totals.NetDeposits != "5500.00" || totals.Cash != "4015.00" || totals.Cost != "1657.50" ||
		totals.RealizedGain != "142.50" || totals.Dividends != "30.00" {
		t.Errorf("unexpected totals: %+v", totals)
	}
}

func TestSummarizeWarnsAboutOversoldAndMixedCurrencies(t *testing.T) {
	foreign := rec("2024-03-01T00:00", brokerID, stockID, operation.TypeBuy, "1", "-50")
	foreign.currency = "EUR"
	summary := summarize(accounts, assets, nil, []record{
		rec("2024-01-01T00:00", brokerID, stockID, operation.TypeBuy, "2", "-200"),
		rec("2024-02-01T00:00", brokerID, stockID, operation.TypeSell, "3", "330"),
		foreign,
	})

	p := summary.Accounts[0].Positions[0]
	if len(p.Warnings) != 2 || p.Warnings[0] != WarningOversold || p.Warnings[1] != WarningMixedCurrencies {
		t.Errorf("unexpected warnings: %v", p.Warnings)
	}
	if p.RealizedGain != "130.00" {
		t.Errorf("realized gain of an oversold position: got %s, want 130.00", p.RealizedGain)
	}
}

func TestSummarizeEmptyAccount(t *testing.T) {
	summary := summarize(accounts, assets, nil, nil)
	if len(summary.Accounts) != 2 || len(summary.Accounts[0].Cash) != 0 || len(summary.Totals) != 0 {
		t.Errorf("unexpected summary: %+v", summary)
	}
}

func TestSummarizeReopenedPositionStartsNewPeriod(t *testing.T) {
	summary := summarize(accounts, assets, nil, []record{
		rec("2023-01-01T00:00", brokerID, stockID, operation.TypeBuy, "5", "-500"),
		rec("2023-06-01T00:00", brokerID, stockID, operation.TypeSell, "5", "600"),
		rec("2024-01-01T00:00", brokerID, stockID, operation.TypeBuy, "2", "-220"),
		rec("2024-02-01T00:00", brokerID, stockID, operation.TypeBuy, "1", "-115"),
	})

	if got := summary.Accounts[0].Positions[0].OpenedAt; got != "2024-01-01T00:00" {
		t.Errorf("got opened at %q, want 2024-01-01T00:00", got)
	}
}

func TestSummarizeValuesPositionsWithLatestPrice(t *testing.T) {
	const unpricedID = 11
	withUnpriced := map[int64]asset.Asset{stockID: assets[stockID], unpricedID: {ID: unpricedID, Name: "Unpriced", Symbol: "UNP"}}
	prices := map[int64]price.Price{stockID: {AssetID: stockID, Date: "2026-12-03", Price: "130", Currency: "PLN", DailyChangePercent: "1.5"}}

	summary := summarize(accounts, withUnpriced, prices, []record{
		rec("2024-01-01T00:00", brokerID, 0, operation.TypeDeposit, "0", "3000"),
		rec("2024-01-02T00:00", brokerID, stockID, operation.TypeBuy, "10", "-1005"),
		rec("2024-01-03T00:00", brokerID, unpricedID, operation.TypeBuy, "1", "-500"),
	})

	var p Position
	for _, candidate := range summary.Accounts[0].Positions {
		if candidate.AssetID == stockID {
			p = candidate
		}
	}
	if p.Price != "130" || p.PriceDate != "2026-12-03" || p.Value != "1300.00" || p.UnrealizedGain != "295.00" || p.ReturnPercent != "29.35" ||
		p.DailyChangePercent != "1.5" {
		t.Errorf("unexpected valuation: %+v", p)
	}

	totals := summary.Totals[0]
	// 1300 at market plus 500 at cost; total gain = 1800 + 1495 cash - 3000 deposited.
	if totals.Value != "1800.00" || totals.UnrealizedGain != "295.00" || totals.UnpricedPositions != 1 || totals.TotalGain != "295.00" {
		t.Errorf("unexpected totals: %+v", totals)
	}
}

func TestSummarizeKeepsCostWhenPriceCurrencyDiffers(t *testing.T) {
	prices := map[int64]price.Price{stockID: {AssetID: stockID, Date: "2026-12-03", Price: "30", Currency: "EUR"}}
	summary := summarize(accounts, assets, prices, []record{
		rec("2024-01-02T00:00", brokerID, stockID, operation.TypeBuy, "10", "-1005"),
	})

	p := summary.Accounts[0].Positions[0]
	if p.Value != "" || len(p.Warnings) != 1 || p.Warnings[0] != WarningPriceCurrency {
		t.Errorf("unexpected position: %+v", p)
	}
	if summary.Totals[0].Value != "1005.00" || summary.Totals[0].UnpricedPositions != 1 {
		t.Errorf("unexpected totals: %+v", summary.Totals[0])
	}
}
