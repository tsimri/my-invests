package asset

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"my-invests/internal/storage"
)

var (
	ErrNameRequired    = errors.New("asset_name_required")
	ErrSymbolRequired  = errors.New("asset_symbol_required")
	ErrInvalidKind     = errors.New("asset_kind_invalid")
	ErrInvalidCurrency = errors.New("asset_currency_invalid")
	ErrSymbolTaken     = errors.New("asset_symbol_taken")
	ErrNotFound        = errors.New("asset_not_found")
)

var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

type Kind string

const (
	KindStock        Kind = "stock"
	KindETF          Kind = "etf"
	KindTreasuryBond Kind = "treasury_bond"
	KindMetal        Kind = "metal"
	KindRealEstate   Kind = "real_estate"
	KindCrypto       Kind = "crypto"
	KindOther        Kind = "other"
)

func (k Kind) Valid() bool {
	switch k {
	case KindStock, KindETF, KindTreasuryBond, KindMetal, KindRealEstate, KindCrypto, KindOther:
		return true
	}
	return false
}

type Asset struct {
	ID       int64  `json:"id"`
	Kind     Kind   `json:"kind"`
	Name     string `json:"name"`
	Symbol   string `json:"symbol"`
	Currency string `json:"currency"`
	// Market is the exchange, e.g. "GPW"; empty for assets not traded on one.
	Market string `json:"market"`
	// QuoteSymbol is the name a quote source uses, e.g. "PKNORLEN" in GPW files;
	// empty means the asset name is used.
	QuoteSymbol string `json:"quoteSymbol"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) List() ([]Asset, error) {
	rows, err := s.db.Query(`SELECT id, kind, name, symbol, currency, market, quote_symbol FROM assets ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("list assets: %w", err)
	}
	defer rows.Close()

	assets := []Asset{}
	for rows.Next() {
		var a Asset
		if err := rows.Scan(&a.ID, &a.Kind, &a.Name, &a.Symbol, &a.Currency, &a.Market, &a.QuoteSymbol); err != nil {
			return nil, fmt.Errorf("scan asset: %w", err)
		}
		assets = append(assets, a)
	}
	return assets, rows.Err()
}

func (s *Service) Create(kind Kind, name, symbol, currency, market string) (Asset, error) {
	a := Asset{
		Kind:     kind,
		Name:     strings.TrimSpace(name),
		Symbol:   strings.TrimSpace(symbol),
		Currency: strings.ToUpper(strings.TrimSpace(currency)),
		Market:   strings.TrimSpace(market),
	}
	switch {
	case !kind.Valid():
		return Asset{}, ErrInvalidKind
	case a.Name == "":
		return Asset{}, ErrNameRequired
	case a.Symbol == "":
		return Asset{}, ErrSymbolRequired
	case !currencyPattern.MatchString(a.Currency):
		return Asset{}, ErrInvalidCurrency
	}

	result, err := s.db.Exec(`INSERT INTO assets (kind, name, symbol, currency, market) VALUES (?, ?, ?, ?, ?)`,
		a.Kind, a.Name, a.Symbol, a.Currency, a.Market)
	if storage.IsUniqueViolation(err) {
		return Asset{}, ErrSymbolTaken
	}
	if err != nil {
		return Asset{}, fmt.Errorf("create asset: %w", err)
	}
	if a.ID, err = result.LastInsertId(); err != nil {
		return Asset{}, fmt.Errorf("read new asset id: %w", err)
	}
	return a, nil
}

// Update changes how an asset is classified and quoted. Name, symbol and
// currency stay fixed because recorded prices and operations refer to them.
func (s *Service) Update(id int64, kind Kind, market, quoteSymbol string) error {
	if !kind.Valid() {
		return ErrInvalidKind
	}
	result, err := s.db.Exec(`UPDATE assets SET kind = ?, market = ?, quote_symbol = ? WHERE id = ?`,
		kind, strings.TrimSpace(market), strings.TrimSpace(quoteSymbol), id)
	if storage.IsUniqueViolation(err) {
		return ErrSymbolTaken
	}
	if err != nil {
		return fmt.Errorf("update asset %d: %w", id, err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
