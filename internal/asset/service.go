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
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) List() ([]Asset, error) {
	rows, err := s.db.Query(`SELECT id, kind, name, symbol, currency FROM assets ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("list assets: %w", err)
	}
	defer rows.Close()

	assets := []Asset{}
	for rows.Next() {
		var a Asset
		if err := rows.Scan(&a.ID, &a.Kind, &a.Name, &a.Symbol, &a.Currency); err != nil {
			return nil, fmt.Errorf("scan asset: %w", err)
		}
		assets = append(assets, a)
	}
	return assets, rows.Err()
}

func (s *Service) Create(kind Kind, name, symbol, currency string) (Asset, error) {
	a := Asset{
		Kind:     kind,
		Name:     strings.TrimSpace(name),
		Symbol:   strings.TrimSpace(symbol),
		Currency: strings.ToUpper(strings.TrimSpace(currency)),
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

	result, err := s.db.Exec(`INSERT INTO assets (kind, name, symbol, currency) VALUES (?, ?, ?, ?)`, a.Kind, a.Name, a.Symbol, a.Currency)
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
