package operation

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

var (
	ErrInvalidType     = errors.New("operation_type_invalid")
	ErrAccountRequired = errors.New("operation_account_required")
	ErrInvalidDate     = errors.New("operation_date_invalid")
	ErrAssetRequired   = errors.New("operation_asset_required")
	ErrAssetNotAllowed = errors.New("operation_asset_not_allowed")
	ErrInvalidNumber   = errors.New("operation_number_invalid")
	ErrInvalidQuantity = errors.New("operation_quantity_invalid")
	ErrInvalidAmount   = errors.New("operation_amount_invalid")
	ErrInvalidCurrency = errors.New("operation_currency_invalid")
	ErrNotFound        = errors.New("operation_not_found")
	ErrUnknownAccount  = errors.New("operation_account_unknown")
	ErrUnknownAsset    = errors.New("operation_asset_unknown")
)

var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

const (
	// Local time without a zone, the same format as the HTML datetime-local input.
	executedAtLayout = "2006-01-02T15:04"
	manualSource     = "manual"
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

func (t Type) Valid() bool {
	switch t {
	case TypeDeposit, TypeWithdrawal, TypeBuy, TypeSell, TypeDividend:
		return true
	}
	return false
}

func (t Type) HasAsset() bool {
	return t == TypeBuy || t == TypeSell || t == TypeDividend
}

// CashLeavesAccount tells whether the cash amount of this type is negative.
func (t Type) CashLeavesAccount() bool {
	return t == TypeWithdrawal || t == TypeBuy
}

// Operation is a read model for listing; decimals are strings to avoid float rounding.
type Operation struct {
	ID            int64  `json:"id"`
	ExecutedAt    string `json:"executedAt"`
	Type          Type   `json:"type"`
	AccountID     int64  `json:"accountId"`
	AccountName   string `json:"accountName"`
	AssetID       int64  `json:"assetId"`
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
	Source        string `json:"source"`
}

// Input is what the user enters. Amount is the cash moved, always positive;
// the stored sign follows the operation type.
type Input struct {
	AccountID     int64  `json:"accountId"`
	AssetID       int64  `json:"assetId"`
	Type          Type   `json:"type"`
	ExecutedAt    string `json:"executedAt"`
	Quantity      string `json:"quantity"`
	Price         string `json:"price"`
	PriceCurrency string `json:"priceCurrency"`
	Amount        string `json:"amount"`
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
		SELECT o.id, o.executed_at, o.type, o.account_id, a.name, COALESCE(o.asset_id, 0), COALESCE(s.name, ''), COALESCE(s.symbol, ''),
		       o.quantity, o.price, o.price_currency, o.cash_amount, o.cash_currency, o.fee, o.tax, o.comment, o.source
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
		if err := rows.Scan(&o.ID, &o.ExecutedAt, &o.Type, &o.AccountID, &o.AccountName, &o.AssetID, &o.AssetName, &o.AssetSymbol,
			&o.Quantity, &o.Price, &o.PriceCurrency, &o.CashAmount, &o.CashCurrency, &o.Fee, &o.Tax, &o.Comment, &o.Source); err != nil {
			return nil, fmt.Errorf("scan operation: %w", err)
		}
		operations = append(operations, o)
	}
	return operations, rows.Err()
}

func (s *Service) Create(input Input) (int64, error) {
	values, err := s.validate(input)
	if err != nil {
		return 0, err
	}
	result, err := s.db.Exec(`
		INSERT INTO operations (account_id, asset_id, type, executed_at, quantity, price, price_currency,
		                        cash_amount, cash_currency, fee, tax, comment, source)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		append(values, manualSource)...)
	if err != nil {
		return 0, fmt.Errorf("create operation: %w", err)
	}
	return result.LastInsertId()
}

// Update keeps source and source_ref, so a re-import still recognizes an
// edited imported operation and does not add it again.
func (s *Service) Update(id int64, input Input) error {
	values, err := s.validate(input)
	if err != nil {
		return err
	}
	result, err := s.db.Exec(`
		UPDATE operations
		SET account_id = ?, asset_id = ?, type = ?, executed_at = ?, quantity = ?, price = ?, price_currency = ?,
		    cash_amount = ?, cash_currency = ?, fee = ?, tax = ?, comment = ?
		WHERE id = ?`,
		append(values, id)...)
	if err != nil {
		return fmt.Errorf("update operation %d: %w", id, err)
	}
	return requireOneRow(result)
}

func (s *Service) Delete(id int64) error {
	result, err := s.db.Exec(`DELETE FROM operations WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete operation %d: %w", id, err)
	}
	return requireOneRow(result)
}

func requireOneRow(result sql.Result) error {
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// validate returns the column values in the order used by Create and Update.
func (s *Service) validate(in Input) ([]any, error) {
	if !in.Type.Valid() {
		return nil, ErrInvalidType
	}
	if in.AccountID == 0 {
		return nil, ErrAccountRequired
	}
	if err := s.requireExists(`SELECT EXISTS (SELECT 1 FROM accounts WHERE id = ?)`, in.AccountID, ErrUnknownAccount); err != nil {
		return nil, err
	}
	if _, err := time.Parse(executedAtLayout, in.ExecutedAt); err != nil {
		return nil, ErrInvalidDate
	}

	amount, err := parseDecimal(in.Amount)
	if err != nil {
		return nil, err
	}
	if !amount.IsPositive() {
		return nil, ErrInvalidAmount
	}
	if in.Type.CashLeavesAccount() {
		amount = amount.Neg()
	}
	cashCurrency := strings.ToUpper(strings.TrimSpace(in.CashCurrency))
	if !currencyPattern.MatchString(cashCurrency) {
		return nil, ErrInvalidCurrency
	}
	fee, err := parseDecimal(in.Fee)
	if err != nil {
		return nil, err
	}
	tax, err := parseDecimal(in.Tax)
	if err != nil {
		return nil, err
	}

	assetID := sql.NullInt64{}
	quantity, price, priceCurrency := decimal.Zero, decimal.Zero, ""
	if in.Type.HasAsset() {
		if in.AssetID == 0 {
			return nil, ErrAssetRequired
		}
		if err := s.requireExists(`SELECT EXISTS (SELECT 1 FROM assets WHERE id = ?)`, in.AssetID, ErrUnknownAsset); err != nil {
			return nil, err
		}
		assetID = sql.NullInt64{Int64: in.AssetID, Valid: true}
		if quantity, err = parseDecimal(in.Quantity); err != nil {
			return nil, err
		}
		if quantity.IsNegative() || (in.Type != TypeDividend && quantity.IsZero()) {
			return nil, ErrInvalidQuantity
		}
		if price, err = parseDecimal(in.Price); err != nil {
			return nil, err
		}
		priceCurrency = strings.ToUpper(strings.TrimSpace(in.PriceCurrency))
		if !currencyPattern.MatchString(priceCurrency) {
			return nil, ErrInvalidCurrency
		}
	} else if in.AssetID != 0 {
		return nil, ErrAssetNotAllowed
	}

	return []any{
		in.AccountID, assetID, in.Type, in.ExecutedAt, quantity.String(), price.String(), priceCurrency,
		amount.String(), cashCurrency, fee.String(), tax.String(), strings.TrimSpace(in.Comment),
	}, nil
}

func (s *Service) requireExists(query string, id int64, notFound error) error {
	var exists bool
	if err := s.db.QueryRow(query, id).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return notFound
	}
	return nil
}

// Empty optional fields (fee, tax, price) count as zero.
func parseDecimal(s string) (decimal.Decimal, error) {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	if s == "" {
		return decimal.Zero, nil
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero, ErrInvalidNumber
	}
	return d, nil
}
