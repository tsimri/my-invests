// Package holding derives positions and cash balances from the operation history.
package holding

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"

	"github.com/shopspring/decimal"

	"my-invests/internal/account"
	"my-invests/internal/asset"
	"my-invests/internal/operation"
	"my-invests/internal/price"
)

type Warning string

const (
	// More units sold than bought, usually a missing or mistyped operation.
	WarningOversold Warning = "oversold"
	// Trades of one position were settled in different currencies, so the
	// cost basis cannot be summed without exchange rates.
	WarningMixedCurrencies Warning = "mixed_currencies"
	// The latest price is in another currency than the cost; converting it
	// needs exchange rates, so the position is valued at cost.
	WarningPriceCurrency Warning = "price_currency_mismatch"
)

// Position uses the average cost method: fees are part of the cost, and a sale
// removes cost in proportion to the units sold.
type Position struct {
	AssetID  int64      `json:"assetId"`
	Symbol   string     `json:"symbol"`
	Name     string     `json:"name"`
	Kind     asset.Kind `json:"kind"`
	Market   string     `json:"market"`
	Quantity string     `json:"quantity"`
	// OpenedAt is the first purchase since the position was last empty; empty when closed.
	OpenedAt     string `json:"openedAt"`
	Cost         string `json:"cost"`
	AveragePrice string `json:"averagePrice"`
	Currency     string `json:"currency"`
	RealizedGain string `json:"realizedGain"`
	Dividends    string `json:"dividends"`
	// Valuation fields are empty when the position has no usable price.
	Price          string `json:"price"`
	PriceDate      string `json:"priceDate"`
	Value          string `json:"value"`
	UnrealizedGain string `json:"unrealizedGain"`
	ReturnPercent  string `json:"returnPercent"`
	// DailyChangePercent is the change of the latest price against the previous session.
	DailyChangePercent string    `json:"dailyChangePercent"`
	Warnings           []Warning `json:"warnings"`
}

type Money struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type AccountHoldings struct {
	AccountID int64        `json:"accountId"`
	Name      string       `json:"name"`
	Kind      account.Kind `json:"kind"`
	Cash      []Money      `json:"cash"`
	Positions []Position   `json:"positions"`
}

// Totals are per currency because amounts in different currencies cannot be
// added up before exchange rates are available.
type Totals struct {
	Currency     string `json:"currency"`
	NetDeposits  string `json:"netDeposits"`
	Cash         string `json:"cash"`
	Cost         string `json:"cost"`
	RealizedGain string `json:"realizedGain"`
	Dividends    string `json:"dividends"`
	// Value of open positions; those without a usable price count at cost.
	Value          string `json:"value"`
	UnrealizedGain string `json:"unrealizedGain"`
	// TotalGain is positions value plus cash minus net deposits.
	TotalGain         string `json:"totalGain"`
	UnpricedPositions int    `json:"unpricedPositions"`
}

type Summary struct {
	Accounts []AccountHoldings `json:"accounts"`
	Totals   []Totals          `json:"totals"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

type record struct {
	executedAt string
	accountID  int64
	assetID    int64
	opType     operation.Type
	quantity   decimal.Decimal
	cash       decimal.Decimal
	currency   string
}

func (s *Service) Summary(portfolioID int64) (Summary, error) {
	accounts, err := account.NewService(s.db).List(portfolioID)
	if err != nil {
		return Summary{}, err
	}
	assets, err := s.assetsByID()
	if err != nil {
		return Summary{}, err
	}
	records, err := s.records(portfolioID)
	if err != nil {
		return Summary{}, err
	}
	latest, err := price.NewService(s.db).Latest()
	if err != nil {
		return Summary{}, err
	}
	prices := make(map[int64]price.Price, len(latest))
	for _, p := range latest {
		prices[p.AssetID] = p
	}
	return summarize(accounts, assets, prices, records), nil
}

func (s *Service) assetsByID() (map[int64]asset.Asset, error) {
	list, err := asset.NewService(s.db).List()
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]asset.Asset, len(list))
	for _, a := range list {
		byID[a.ID] = a
	}
	return byID, nil
}

func (s *Service) records(portfolioID int64) ([]record, error) {
	rows, err := s.db.Query(`
		SELECT o.executed_at, o.account_id, COALESCE(o.asset_id, 0), o.type, o.quantity, o.cash_amount, o.cash_currency
		FROM operations o
		JOIN accounts a ON a.id = o.account_id
		WHERE a.portfolio_id = ?
		ORDER BY o.executed_at, o.id`, portfolioID)
	if err != nil {
		return nil, fmt.Errorf("read operations: %w", err)
	}
	defer rows.Close()

	var records []record
	for rows.Next() {
		var r record
		var quantity, cash string
		if err := rows.Scan(&r.executedAt, &r.accountID, &r.assetID, &r.opType, &quantity, &cash, &r.currency); err != nil {
			return nil, fmt.Errorf("scan operation: %w", err)
		}
		if r.quantity, err = decimal.NewFromString(quantity); err != nil {
			return nil, fmt.Errorf("operation quantity %q: %w", quantity, err)
		}
		if r.cash, err = decimal.NewFromString(cash); err != nil {
			return nil, fmt.Errorf("operation cash amount %q: %w", cash, err)
		}
		records = append(records, r)
	}
	return records, rows.Err()
}

type positionState struct {
	quantity, cost, realized, dividends decimal.Decimal
	currency, openedAt                  string
	warnings                            map[Warning]bool
}

type totalsState struct {
	netDeposits, cash, cost, realized, dividends, value, unrealized decimal.Decimal
	unpriced                                                        int
}

type positionKey struct{ accountID, assetID int64 }

func summarize(accounts []account.Account, assets map[int64]asset.Asset, prices map[int64]price.Price, records []record) Summary {
	cash := map[int64]map[string]decimal.Decimal{}
	positions := map[positionKey]*positionState{}
	totals := map[string]*totalsState{}
	totalsFor := func(currency string) *totalsState {
		if totals[currency] == nil {
			totals[currency] = &totalsState{}
		}
		return totals[currency]
	}

	for _, r := range records {
		if cash[r.accountID] == nil {
			cash[r.accountID] = map[string]decimal.Decimal{}
		}
		cash[r.accountID][r.currency] = cash[r.accountID][r.currency].Add(r.cash)
		t := totalsFor(r.currency)

		if r.opType == operation.TypeDeposit || r.opType == operation.TypeWithdrawal {
			t.netDeposits = t.netDeposits.Add(r.cash)
			continue
		}

		key := positionKey{r.accountID, r.assetID}
		p := positions[key]
		if p == nil {
			p = &positionState{currency: r.currency, warnings: map[Warning]bool{}}
			positions[key] = p
		}
		if p.currency != r.currency {
			p.warnings[WarningMixedCurrencies] = true
		}

		switch r.opType {
		case operation.TypeBuy:
			if !p.quantity.IsPositive() {
				p.openedAt = r.executedAt
			}
			p.quantity = p.quantity.Add(r.quantity)
			p.cost = p.cost.Sub(r.cash)
		case operation.TypeSell:
			removed := decimal.Zero
			if p.quantity.IsPositive() {
				sold := decimal.Min(r.quantity, p.quantity)
				removed = p.cost.Mul(sold).Div(p.quantity)
			}
			if r.quantity.GreaterThan(p.quantity) {
				p.warnings[WarningOversold] = true
			}
			p.quantity = p.quantity.Sub(r.quantity)
			p.cost = p.cost.Sub(removed)
			p.realized = p.realized.Add(r.cash.Sub(removed))
			t.realized = t.realized.Add(r.cash.Sub(removed))
		case operation.TypeDividend:
			p.dividends = p.dividends.Add(r.cash)
			t.dividends = t.dividends.Add(r.cash)
		}
	}

	summary := Summary{Accounts: []AccountHoldings{}, Totals: []Totals{}}
	for _, a := range accounts {
		holdings := AccountHoldings{AccountID: a.ID, Name: a.Name, Kind: a.Kind, Cash: []Money{}, Positions: []Position{}}
		for currency, amount := range cash[a.ID] {
			holdings.Cash = append(holdings.Cash, Money{Amount: amount.StringFixed(2), Currency: currency})
			totalsFor(currency).cash = totalsFor(currency).cash.Add(amount)
		}
		sort.Slice(holdings.Cash, func(i, j int) bool { return holdings.Cash[i].Currency < holdings.Cash[j].Currency })

		for key, p := range positions {
			if key.accountID != a.ID {
				continue
			}
			position, valuation := newPosition(assets[key.assetID], p, prices[key.assetID])
			if p.quantity.IsPositive() {
				t := totalsFor(p.currency)
				t.cost = t.cost.Add(p.cost)
				if valuation.priced {
					t.value = t.value.Add(valuation.value)
					t.unrealized = t.unrealized.Add(valuation.value.Sub(p.cost))
				} else {
					t.value = t.value.Add(p.cost)
					t.unpriced++
				}
			}
			holdings.Positions = append(holdings.Positions, position)
		}
		sort.Slice(holdings.Positions, func(i, j int) bool {
			return strings.ToLower(holdings.Positions[i].Name) < strings.ToLower(holdings.Positions[j].Name)
		})
		summary.Accounts = append(summary.Accounts, holdings)
	}

	for currency, t := range totals {
		summary.Totals = append(summary.Totals, Totals{
			Currency:          currency,
			NetDeposits:       t.netDeposits.StringFixed(2),
			Cash:              t.cash.StringFixed(2),
			Cost:              t.cost.StringFixed(2),
			RealizedGain:      t.realized.StringFixed(2),
			Dividends:         t.dividends.StringFixed(2),
			Value:             t.value.StringFixed(2),
			UnrealizedGain:    t.unrealized.StringFixed(2),
			TotalGain:         t.value.Add(t.cash).Sub(t.netDeposits).StringFixed(2),
			UnpricedPositions: t.unpriced,
		})
	}
	sort.Slice(summary.Totals, func(i, j int) bool { return summary.Totals[i].Currency < summary.Totals[j].Currency })
	return summary
}

type valuation struct {
	priced bool
	value  decimal.Decimal
}

func newPosition(a asset.Asset, p *positionState, latest price.Price) (Position, valuation) {
	position := Position{
		AssetID:      a.ID,
		Symbol:       a.Symbol,
		Name:         a.Name,
		Kind:         a.Kind,
		Market:       a.Market,
		Quantity:     p.quantity.String(),
		OpenedAt:     "",
		Cost:         p.cost.StringFixed(2),
		AveragePrice: "0",
		Currency:     p.currency,
		RealizedGain: p.realized.StringFixed(2),
		Dividends:    p.dividends.StringFixed(2),
		Warnings:     []Warning{},
	}
	var v valuation
	if p.quantity.IsPositive() {
		position.OpenedAt = p.openedAt
		position.AveragePrice = p.cost.Div(p.quantity).StringFixed(4)

		if latest.Date != "" {
			position.Price, position.PriceDate = latest.Price, latest.Date
			if latest.Currency != p.currency {
				p.warnings[WarningPriceCurrency] = true
			} else {
				v = valuation{priced: true, value: p.quantity.Mul(decimal.RequireFromString(latest.Price))}
				gain := v.value.Sub(p.cost)
				position.Value = v.value.StringFixed(2)
				position.DailyChangePercent = latest.DailyChangePercent
				position.UnrealizedGain = gain.StringFixed(2)
				if p.cost.IsPositive() {
					position.ReturnPercent = gain.Div(p.cost).Mul(decimal.NewFromInt(100)).StringFixed(2)
				}
			}
		}
	}
	for _, w := range []Warning{WarningOversold, WarningMixedCurrencies, WarningPriceCurrency} {
		if p.warnings[w] {
			position.Warnings = append(position.Warnings, w)
		}
	}
	return position, v
}
