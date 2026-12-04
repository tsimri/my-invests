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
	// DailyChangePercent comes from the source when it reports one, otherwise
	// from the previous recorded price; empty when neither is available.
	DailyChangePercent string `json:"dailyChangePercent"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// Set records a manually entered price of an asset on a day.
func (s *Service) Set(assetID int64, date, value string) error {
	return Save(s.db, assetID, date, value, "", SourceManual)
}

const SourceManual = "manual"

// Save records the price of an asset on a day, replacing an earlier price for
// that day. The currency is taken from the asset. It is a function rather than
// a service method so importers can use it without exposing it to the UI.
func Save(db *sql.DB, assetID int64, date, value, changePercent, source string) error {
	if _, err := time.Parse(dateLayout, date); err != nil {
		return ErrInvalidDate
	}
	parsed, err := decimal.NewFromString(strings.ReplaceAll(strings.TrimSpace(value), ",", "."))
	if err != nil || !parsed.IsPositive() {
		return ErrInvalidPrice
	}
	if changePercent != "" {
		change, err := decimal.NewFromString(changePercent)
		if err != nil {
			return ErrInvalidPrice
		}
		changePercent = change.String()
	}

	var currency string
	err = db.QueryRow(`SELECT currency FROM assets WHERE id = ?`, assetID).Scan(&currency)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUnknownAsset
	}
	if err != nil {
		return fmt.Errorf("read asset %d: %w", assetID, err)
	}

	_, err = db.Exec(`
		INSERT INTO prices (asset_id, date, price, currency, source, change_percent) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (asset_id, date) DO UPDATE
		SET price = excluded.price, currency = excluded.currency, source = excluded.source, change_percent = excluded.change_percent`,
		assetID, date, parsed.String(), currency, source, changePercent)
	if err != nil {
		return fmt.Errorf("save price: %w", err)
	}
	return nil
}

// Latest returns the most recent price of every asset that has one.
func (s *Service) Latest() ([]Price, error) {
	rows, err := s.db.Query(`
		SELECT p.asset_id, p.date, p.price, p.currency, p.source, p.change_percent,
		       COALESCE((SELECT prev.price FROM prices prev
		                 WHERE prev.asset_id = p.asset_id AND prev.date < p.date AND prev.currency = p.currency
		                 ORDER BY prev.date DESC LIMIT 1), '')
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
		var previous string
		if err := rows.Scan(&p.AssetID, &p.Date, &p.Price, &p.Currency, &p.Source, &p.DailyChangePercent, &previous); err != nil {
			return nil, fmt.Errorf("scan price: %w", err)
		}
		if p.DailyChangePercent == "" && previous != "" {
			p.DailyChangePercent = changeBetween(previous, p.Price)
		}
		prices = append(prices, p)
	}
	return prices, rows.Err()
}

func changeBetween(previous, latest string) string {
	prev, err1 := decimal.NewFromString(previous)
	last, err2 := decimal.NewFromString(latest)
	if err1 != nil || err2 != nil || !prev.IsPositive() {
		return ""
	}
	return last.Div(prev).Sub(decimal.NewFromInt(1)).Mul(decimal.NewFromInt(100)).StringFixed(2)
}
