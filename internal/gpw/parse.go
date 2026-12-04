// Package gpw imports end-of-day prices from the GPW session archive
// ("Archiwum notowań" on gpw.pl), which the user downloads as an .xls file.
// gpw.pl refuses requests from programs, so the app cannot fetch it itself.
package gpw

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

var ErrUnrecognizedFile = errors.New("gpw_unrecognized_file")

// Quote is one instrument's session result. Close is empty when the
// instrument had no trades that day.
type Quote struct {
	Date     string
	Name     string
	ISIN     string
	Currency string
	Close    string
	// Change is the daily change in percent; empty when the file has none.
	Change string
}

var requiredColumns = []string{"Data", "Nazwa", "ISIN", "Waluta", "Kurs zamknięcia"}

func ParseSessionFile(path string) ([]Quote, error) {
	rows, err := readFirstSheet(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnrecognizedFile, err)
	}
	if len(rows) == 0 {
		return nil, ErrUnrecognizedFile
	}

	columns := map[string]int{}
	for c, name := range rows[0] {
		columns[strings.TrimSpace(name)] = c
	}
	for _, name := range requiredColumns {
		if _, ok := columns[name]; !ok {
			return nil, ErrUnrecognizedFile
		}
	}

	var quotes []Quote
	for i, row := range rows[1:] {
		cell := func(name string) string { return strings.TrimSpace(row[columns[name]]) }
		quote := Quote{
			Date:     cell("Data"),
			Name:     cell("Nazwa"),
			ISIN:     cell("ISIN"),
			Currency: cell("Waluta"),
			Close:    cell("Kurs zamknięcia"),
		}
		if c, ok := columns["Zmiana"]; ok && quote.Close != "" {
			quote.Change = strings.TrimSpace(row[c])
		}
		if quote.Name == "" {
			continue
		}
		if _, err := time.Parse("2006-01-02", quote.Date); err != nil {
			return nil, fmt.Errorf("%w: row %d: date %q", ErrUnrecognizedFile, i+2, quote.Date)
		}
		for label, value := range map[string]string{"closing price": quote.Close, "change": quote.Change} {
			if value == "" {
				continue
			}
			if _, err := decimal.NewFromString(value); err != nil {
				return nil, fmt.Errorf("%w: row %d: %s %q", ErrUnrecognizedFile, i+2, label, value)
			}
		}
		quotes = append(quotes, quote)
	}
	return quotes, nil
}
