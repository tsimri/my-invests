// Package price stores asset prices. Prices are entered manually for now;
// quote providers will write to the same table later.
package price

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

var (
	ErrInvalidDate  = errors.New("price_date_invalid")
	ErrInvalidPrice = errors.New("price_invalid")
	ErrUnknownAsset = errors.New("price_asset_unknown")
)

const dateLayout = "2006-01-02"

type Price struct {
	AssetID  int64  `json:"assetId"`
	Date     string `json:"date"`
	Price    string `json:"price"`
	Currency string `json:"currency"`
	Source   string `json:"source"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// Set records the price of an asset on a day, replacing an earlier price for
// that day. The currency is taken from the asset.
func (s *Service) Set(assetID int64, date, value string) error {
	if _, err := time.Parse(dateLayout, date); err != nil {
		return ErrInvalidDate
	}
	parsed, err := decimal.NewFromString(strings.ReplaceAll(strings.TrimSpace(value), ",", "."))
	if err != nil || !parsed.IsPositive() {
		return ErrInvalidPrice
	}

	var currency string
	err = s.db.QueryRow(`SELECT currency FROM assets WHERE id = ?`, assetID).Scan(&currency)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUnknownAsset
	}
	if err != nil {
		return fmt.Errorf("read asset %d: %w", assetID, err)
	}

	_, err = s.db.Exec(`
		INSERT INTO prices (asset_id, date, price, currency, source) VALUES (?, ?, ?, ?, 'manual')
		ON CONFLICT (asset_id, date) DO UPDATE SET price = excluded.price, currency = excluded.currency, source = excluded.source`,
		assetID, date, parsed.String(), currency)
	if err != nil {
		return fmt.Errorf("save price: %w", err)
	}
	return nil
}

// Latest returns the most recent price of every asset that has one.
func (s *Service) Latest() ([]Price, error) {
	rows, err := s.db.Query(`
		SELECT p.asset_id, p.date, p.price, p.currency, p.source
		FROM prices p
		WHERE p.date = (SELECT MAX(date) FROM prices WHERE asset_id = p.asset_id)
		ORDER BY p.asset_id`)
	if err != nil {
		return nil, fmt.Errorf("list latest prices: %w", err)
	}
	defer rows.Close()

	prices := []Price{}
	for rows.Next() {
		var p Price
		if err := rows.Scan(&p.AssetID, &p.Date, &p.Price, &p.Currency, &p.Source); err != nil {
			return nil, fmt.Errorf("scan price: %w", err)
		}
		prices = append(prices, p)
	}
	return prices, rows.Err()
}
