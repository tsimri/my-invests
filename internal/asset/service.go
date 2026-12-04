package asset

import (
	"database/sql"
	"fmt"
)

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
