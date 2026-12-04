// Package myfund imports the operation history exported from myfund.pl
// ("Historia operacji" → CSV).
package myfund

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

var (
	ErrUnrecognizedFile = errors.New("myfund_unrecognized_file")
	ErrInvalidRow       = errors.New("myfund_invalid_row")
)

// Row is one CSV line with values normalized: decimals use a dot and no
// thousands separators, empty markers ("-", blank) become "0" or "".
type Row struct {
	Line          int
	ExecutedAt    string // local time, "2006-01-02T15:04"
	Operation     string
	CashAccount   string // myfund "Konto": the cash pot the operation books against
	Asset         string // myfund "Walor"
	Currency      string
	Quantity      string
	Price         string
	Fee           string
	Tax           string
	Value         string
	BalanceAfter  string
	Account       string // myfund "Konto inwestycyjne"; empty for cash operations
	AutomaticItem bool   // myfund "Automatycznie dodana"
	Comment       string
}

var expectedHeader = []string{
	"Data", "Operacja", "Konto", "Walor", "Waluta", "Liczba jednostek", "Cena", "Prowizja", "Podatek",
	"Wartość", "Stan konta po operacji", "Liczba jednostek po operacji", "Konto inwestycyjne",
	"Automatycznie dodana", "Komentarz",
}

const (
	colDate = iota
	colOperation
	colCashAccount
	colAsset
	colCurrency
	colQuantity
	colPrice
	colFee
	colTax
	colValue
	colBalanceAfter
	colQuantityAfter
	colAccount
	colAutomatic
	colComment
)

// Parse returns rows in chronological order. myfund lists the newest operation
// first, and within one timestamp the funding deposit comes after the purchase,
// so reversing the file order is what keeps the real sequence.
func Parse(data []byte) ([]Row, error) {
	text, err := decode(data)
	if err != nil {
		return nil, err
	}
	reader := csv.NewReader(bytes.NewReader(text))
	reader.Comma = ';'
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if err != nil {
		return nil, ErrUnrecognizedFile
	}
	if len(header) < len(expectedHeader) || !slices.Equal(header[:len(expectedHeader)], expectedHeader) {
		return nil, ErrUnrecognizedFile
	}

	var rows []Row
	for line := 2; ; line++ {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: line %d: %v", ErrInvalidRow, line, err)
		}
		if len(record) < len(expectedHeader) {
			return nil, fmt.Errorf("%w: line %d: expected %d columns, got %d", ErrInvalidRow, line, len(expectedHeader), len(record))
		}
		row, err := parseRecord(line, record)
		if err != nil {
			return nil, fmt.Errorf("%w: line %d: %v", ErrInvalidRow, line, err)
		}
		rows = append(rows, row)
	}
	slices.Reverse(rows)
	return rows, nil
}

// myfund exports Windows-1250; a file re-saved by the user may already be UTF-8.
func decode(data []byte) ([]byte, error) {
	data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	if utf8.Valid(data) {
		return data, nil
	}
	decoded, err := charmap.Windows1250.NewDecoder().Bytes(data)
	if err != nil {
		return nil, fmt.Errorf("decode Windows-1250: %w", err)
	}
	return decoded, nil
}

func parseRecord(line int, record []string) (Row, error) {
	executedAt, err := parseTime(clean(record[colDate]))
	if err != nil {
		return Row{}, err
	}
	row := Row{
		Line:          line,
		ExecutedAt:    executedAt,
		Operation:     clean(record[colOperation]),
		CashAccount:   clean(record[colCashAccount]),
		Asset:         clean(record[colAsset]),
		Currency:      clean(record[colCurrency]),
		Account:       clean(record[colAccount]),
		AutomaticItem: clean(record[colAutomatic]) == "Tak",
		Comment:       clean(record[colComment]),
	}
	decimals := []struct {
		target *string
		column int
	}{
		{&row.Quantity, colQuantity},
		{&row.Price, colPrice},
		{&row.Fee, colFee},
		{&row.Tax, colTax},
		{&row.Value, colValue},
		{&row.BalanceAfter, colBalanceAfter},
	}
	for _, d := range decimals {
		value, err := parseDecimal(record[d.column])
		if err != nil {
			return Row{}, fmt.Errorf("column %q: %w", expectedHeader[d.column], err)
		}
		*d.target = value
	}
	return row, nil
}

// myfund uses a non-breaking space for empty cells.
func clean(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, " ", " "))
}

func parseTime(s string) (string, error) {
	for _, layout := range []string{"2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02T15:04"), nil
		}
	}
	return "", fmt.Errorf("unrecognized date %q", s)
}

var decimalPattern = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

func parseDecimal(s string) (string, error) {
	s = strings.NewReplacer(" ", "", " ", "", ",", ".").Replace(s)
	if s == "" || s == "-" {
		return "0", nil
	}
	if !decimalPattern.MatchString(s) {
		return "", fmt.Errorf("invalid number %q", s)
	}
	return s, nil
}
