package operation

import (
	"database/sql"
	"fmt"
)

// Type decides the direction of an operation. Quantity is always positive;
// CashAmount is signed: positive when cash enters the account.
type Type string

const (
	TypeDeposit    Type = "deposit"
	TypeWithdrawal Type = "withdrawal"
	TypeBuy        Type = "buy"
	TypeSell       Type = "sell"
	TypeDividend   Type = "dividend"
)

// Operation is a read model for listing; decimals are strings to avoid float rounding.
type Operation struct {
	ID            int64  `json:"id"`
	ExecutedAt    string `json:"executedAt"`
	Type          Type   `json:"type"`
	AccountName   string `json:"accountName"`
	AssetName     string `json:"assetName"`
	AssetSymbol   string `json:"assetSymbol"`
	Quantity      string `json:"quantity"`
	Price         string `json:"price"`
	PriceCurrency string `json:"priceCurrency"`
	CashAmount    string `json:"cashAmount"`
	CashCurrency  string `json:"cashCurrency"`
	Fee           string `json:"fee"`
	Tax           string `json:"tax"`
	Comment       string `json:"comment"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) List(portfolioID int64) ([]Operation, error) {
	rows, err := s.db.Query(`
		SELECT o.id, o.executed_at, o.type, a.name, COALESCE(s.name, ''), COALESCE(s.symbol, ''),
		       o.quantity, o.price, o.price_currency, o.cash_amount, o.cash_currency, o.fee, o.tax, o.comment
		FROM operations o
		JOIN accounts a ON a.id = o.account_id
		LEFT JOIN assets s ON s.id = o.asset_id
		WHERE a.portfolio_id = ?
		ORDER BY o.executed_at DESC, o.id DESC`, portfolioID)
	if err != nil {
		return nil, fmt.Errorf("list operations: %w", err)
	}
	defer rows.Close()

	operations := []Operation{}
	for rows.Next() {
		var o Operation
		if err := rows.Scan(&o.ID, &o.ExecutedAt, &o.Type, &o.AccountName, &o.AssetName, &o.AssetSymbol,
			&o.Quantity, &o.Price, &o.PriceCurrency, &o.CashAmount, &o.CashCurrency, &o.Fee, &o.Tax, &o.Comment); err != nil {
			return nil, fmt.Errorf("scan operation: %w", err)
		}
		operations = append(operations, o)
	}
	return operations, rows.Err()
}
