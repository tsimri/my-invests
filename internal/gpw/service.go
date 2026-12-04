package gpw

import (
	"database/sql"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"my-invests/internal/asset"
	"my-invests/internal/price"
)

const priceSource = "gpw"

// markets whose assets are expected in a GPW session file.
var gpwMarkets = map[string]bool{"GPW": true, "NewConnect": true}

type UpdatedPrice struct {
	Symbol string `json:"symbol"`
	Name   string `json:"name"`
	Date   string `json:"date"`
	Price  string `json:"price"`
}

type ImportResult struct {
	Instruments int            `json:"instruments"`
	Updated     []UpdatedPrice `json:"updated"`
	// Missing lists GPW assets not found in the file; their quote symbol may
	// need to be set to the name GPW uses.
	Missing []string `json:"missing"`
	// CurrencyMismatch lists assets found in the file with a different currency.
	CurrencyMismatch []string `json:"currencyMismatch"`
	// OnlyIndices is true for an index file ("Indeksy"), which has no share prices.
	OnlyIndices bool `json:"onlyIndices"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// ImportSessionFile returns an empty result when the user cancels the dialog.
func (s *Service) ImportSessionFile() (ImportResult, error) {
	path, err := application.Get().Dialog.OpenFile().AddFilter("Excel", "*.xls").PromptForSingleSelection()
	if err != nil || path == "" {
		return ImportResult{Updated: []UpdatedPrice{}, Missing: []string{}, CurrencyMismatch: []string{}}, err
	}
	quotes, err := ParseSessionFile(path)
	if err != nil {
		return ImportResult{}, err
	}
	return importQuotes(s.db, quotes)
}

// importQuotes matches assets by quote symbol, falling back to the asset name
// and symbol, ignoring case. GPW files name companies like "PKNORLEN", which is
// what the myfund importer stores as the asset name.
func importQuotes(db *sql.DB, quotes []Quote) (ImportResult, error) {
	result := ImportResult{
		Instruments: len(quotes), Updated: []UpdatedPrice{}, Missing: []string{}, CurrencyMismatch: []string{},
		OnlyIndices: onlyIndices(quotes),
	}
	byName := make(map[string]Quote, len(quotes))
	for _, q := range quotes {
		byName[strings.ToUpper(q.Name)] = q
	}

	assets, err := asset.NewService(db).List()
	if err != nil {
		return ImportResult{}, err
	}
	for _, a := range assets {
		quote, found := findQuote(byName, a)
		if !found {
			if gpwMarkets[a.Market] {
				result.Missing = append(result.Missing, a.Symbol)
			}
			continue
		}
		if quote.Close == "" {
			continue
		}
		if quote.Currency != "" && quote.Currency != a.Currency {
			result.CurrencyMismatch = append(result.CurrencyMismatch, a.Symbol)
			continue
		}
		if err := price.Save(db, a.ID, quote.Date, quote.Close, quote.Change, priceSource); err != nil {
			return ImportResult{}, err
		}
		result.Updated = append(result.Updated, UpdatedPrice{Symbol: a.Symbol, Name: a.Name, Date: quote.Date, Price: quote.Close})
	}
	return result, nil
}

// GPW indices have ISINs starting with PL9999; shares never do.
func onlyIndices(quotes []Quote) bool {
	for _, q := range quotes {
		if !strings.HasPrefix(q.ISIN, "PL9999") {
			return false
		}
	}
	return len(quotes) > 0
}

func findQuote(byName map[string]Quote, a asset.Asset) (Quote, bool) {
	keys := []string{a.QuoteSymbol}
	if a.QuoteSymbol == "" {
		keys = []string{a.Name, a.Symbol}
	}
	for _, key := range keys {
		if q, ok := byName[strings.ToUpper(strings.TrimSpace(key))]; ok && key != "" {
			return q, true
		}
	}
	return Quote{}, false
}
