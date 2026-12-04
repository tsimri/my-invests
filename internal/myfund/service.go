package myfund

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"my-invests/internal/account"
	"my-invests/internal/asset"
)

const source = "myfund"

var (
	ErrAccountNotMapped    = errors.New("myfund_account_not_mapped")
	ErrOperationUnassigned = errors.New("myfund_operation_unassigned")
	ErrUnknownAccount      = errors.New("myfund_unknown_account")
	ErrInvalidAssetKind    = errors.New("myfund_asset_kind_invalid")
)

// AccountChoice maps a myfund account to an existing account, or to a new
// one when ExistingAccountID is 0.
type AccountChoice struct {
	MyfundName        string       `json:"myfundName"`
	ExistingAccountID int64        `json:"existingAccountId"`
	Name              string       `json:"name"`
	Kind              account.Kind `json:"kind"`
}

type ImportRequest struct {
	Path        string                `json:"path"`
	PortfolioID int64                 `json:"portfolioId"`
	Accounts    []AccountChoice       `json:"accounts"`
	AssetKinds  map[string]asset.Kind `json:"assetKinds"`
	// AssetMarkets overrides the guessed market of new assets, keyed by myfund name.
	AssetMarkets map[string]string `json:"assetMarkets"`
	// Assignments overrides the suggested account of an operation, keyed by OperationPlan.Key.
	Assignments map[string]string `json:"assignments"`
}

type ImportResult struct {
	Imported        int `json:"imported"`
	AlreadyImported int `json:"alreadyImported"`
	AccountsCreated int `json:"accountsCreated"`
	AssetsCreated   int `json:"assetsCreated"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// ChooseFile returns an empty path when the user cancels the dialog.
func (s *Service) ChooseFile() (string, error) {
	return application.Get().Dialog.OpenFile().
		AddFilter("CSV", "*.csv").
		PromptForSingleSelection()
}

func (s *Service) Preview(path string, portfolioID int64) (Preview, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Preview{}, fmt.Errorf("read %s: %w", path, err)
	}
	rows, err := Parse(data)
	if err != nil {
		return Preview{}, err
	}
	preview := buildPreview(rows)
	if err := s.markExisting(&preview, portfolioID); err != nil {
		return Preview{}, err
	}
	return preview, nil
}

func (s *Service) markExisting(preview *Preview, portfolioID int64) error {
	for i := range preview.Accounts {
		a := &preview.Accounts[i]
		err := s.db.QueryRow(`SELECT id FROM accounts WHERE portfolio_id = ? AND name = ? COLLATE NOCASE`, portfolioID, a.MyfundName).
			Scan(&a.ExistingAccountID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("find account %q: %w", a.MyfundName, err)
		}
	}
	for i := range preview.Assets {
		a := &preview.Assets[i]
		err := s.db.QueryRow(`SELECT id, kind, market FROM assets WHERE symbol = ? ORDER BY id LIMIT 1`, a.Symbol).
			Scan(&a.ExistingAssetID, &a.Kind, &a.Market)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("find asset %q: %w", a.Symbol, err)
		}
	}
	for i := range preview.Operations {
		op := &preview.Operations[i]
		err := s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM operations WHERE source = ? AND source_ref = ?)`, source, op.Key).
			Scan(&op.AlreadyImported)
		if err != nil {
			return fmt.Errorf("check operation line %d: %w", op.Line, err)
		}
	}
	return nil
}

// Import re-reads the file instead of trusting a preview sent back by the
// frontend, and writes everything in one transaction.
func (s *Service) Import(req ImportRequest) (ImportResult, error) {
	preview, err := s.Preview(req.Path, req.PortfolioID)
	if err != nil {
		return ImportResult{}, err
	}
	choices, err := validateChoices(req, preview)
	if err != nil {
		return ImportResult{}, err
	}
	for _, c := range choices {
		if c.ExistingAccountID == 0 {
			continue
		}
		var belongs bool
		err := s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM accounts WHERE id = ? AND portfolio_id = ?)`, c.ExistingAccountID, req.PortfolioID).
			Scan(&belongs)
		if err != nil {
			return ImportResult{}, fmt.Errorf("check account %d: %w", c.ExistingAccountID, err)
		}
		if !belongs {
			return ImportResult{}, ErrUnknownAccount
		}
	}

	tx, err := s.db.Begin()
	if err != nil {
		return ImportResult{}, err
	}
	defer tx.Rollback()

	var result ImportResult
	accountIDs := map[string]int64{}
	assetIDs := map[string]int64{}
	assets := map[string]AssetPlan{}
	for _, a := range preview.Assets {
		if kind, ok := req.AssetKinds[a.MyfundName]; ok && a.ExistingAssetID == 0 {
			a.Kind = kind
		}
		if market, ok := req.AssetMarkets[a.MyfundName]; ok && a.ExistingAssetID == 0 {
			a.Market = strings.TrimSpace(market)
		}
		assets[a.MyfundName] = a
	}

	for _, op := range preview.Operations {
		if op.AlreadyImported {
			result.AlreadyImported++
			continue
		}
		if assigned, ok := req.Assignments[op.Key]; ok && op.AccountSource != AccountFromRow {
			op.MyfundAccount = assigned
		}

		accountID, ok := accountIDs[op.MyfundAccount]
		if !ok {
			choice := choices[op.MyfundAccount]
			accountID = choice.ExistingAccountID
			if accountID == 0 {
				created, err := account.Insert(tx, req.PortfolioID, choice.Name, choice.Kind)
				if err != nil {
					return ImportResult{}, err
				}
				accountID = created.ID
				result.AccountsCreated++
			}
			accountIDs[op.MyfundAccount] = accountID
		}

		var assetID sql.NullInt64
		if op.Asset != "" {
			id, ok := assetIDs[op.Asset]
			if !ok {
				a := assets[op.Asset]
				id = a.ExistingAssetID
				if id == 0 {
					if id, err = insertAsset(tx, a); err != nil {
						return ImportResult{}, err
					}
					result.AssetsCreated++
				}
				assetIDs[op.Asset] = id
			}
			assetID = sql.NullInt64{Int64: id, Valid: true}
		}

		_, err := tx.Exec(`
			INSERT INTO operations (account_id, asset_id, type, executed_at, quantity, price, price_currency,
			                        cash_amount, cash_currency, fee, tax, comment, source, source_ref)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			accountID, assetID, op.Type, op.ExecutedAt, op.Quantity, op.Price, op.PriceCurrency,
			op.CashAmount, op.CashCurrency, op.Fee, op.Tax, op.Comment, source, op.Key)
		if err != nil {
			return ImportResult{}, fmt.Errorf("insert operation from line %d: %w", op.Line, err)
		}
		result.Imported++
	}

	if err := tx.Commit(); err != nil {
		return ImportResult{}, fmt.Errorf("commit import: %w", err)
	}
	return result, nil
}

func validateChoices(req ImportRequest, preview Preview) (map[string]AccountChoice, error) {
	choices := map[string]AccountChoice{}
	for _, c := range req.Accounts {
		choices[c.MyfundName] = c
	}
	for name, kind := range req.AssetKinds {
		if !kind.Valid() {
			return nil, fmt.Errorf("%w: %s", ErrInvalidAssetKind, name)
		}
	}

	for _, op := range preview.Operations {
		if op.AlreadyImported {
			continue
		}
		name := op.MyfundAccount
		if assigned, ok := req.Assignments[op.Key]; ok && op.AccountSource != AccountFromRow {
			name = assigned
		}
		if name == "" {
			return nil, ErrOperationUnassigned
		}
		if _, ok := choices[name]; !ok {
			return nil, fmt.Errorf("%w: %s", ErrAccountNotMapped, name)
		}
	}
	for _, c := range req.Accounts {
		if c.ExistingAccountID == 0 && strings.TrimSpace(c.Name) == "" {
			return nil, account.ErrNameRequired
		}
	}
	return choices, nil
}

func insertAsset(tx *sql.Tx, a AssetPlan) (int64, error) {
	result, err := tx.Exec(`INSERT INTO assets (kind, name, symbol, currency, market) VALUES (?, ?, ?, ?, ?)`,
		a.Kind, a.Name, a.Symbol, a.Currency, a.Market)
	if err != nil {
		return 0, fmt.Errorf("create asset %q: %w", a.Symbol, err)
	}
	return result.LastInsertId()
}
