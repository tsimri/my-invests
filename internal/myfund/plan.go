package myfund

import (
	"crypto/sha256"
	"encoding/hex"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"my-invests/internal/account"
	"my-invests/internal/asset"
	"my-invests/internal/operation"
)

// myfund keeps the cash of a portfolio in its base currency.
const baseCurrency = "PLN"

// AccountSource tells how the importer chose the account of an operation.
type AccountSource string

const (
	AccountFromRow           AccountSource = "row"
	AccountFromFundedTrade   AccountSource = "funded_purchase"
	AccountFromComment       AccountSource = "comment"
	AccountFromNearestTrade  AccountSource = "nearest_operation"
	AccountSourceUnavailable AccountSource = "none"
)

type SkipReason string

const (
	// myfund books a declared dividend on a separate "in transit" pot and moves it
	// to cash on payment day; the payment itself is the "Dywidenda" row.
	SkipDividendInTransit SkipReason = "dividend_in_transit"
	SkipUnsupported       SkipReason = "unsupported_operation"
	SkipForeignCash       SkipReason = "foreign_currency_cash"
	SkipMissingBalance    SkipReason = "missing_balance"
	SkipAssetMissing      SkipReason = "asset_missing"
)

const (
	autoDepositPrefix    = "Automatyczna wpłata dla kupna "
	reconciliationSuffix = " (Uzgodnienie salda konta)"
)

type AccountPlan struct {
	MyfundName        string       `json:"myfundName"`
	Kind              account.Kind `json:"kind"`
	ExistingAccountID int64        `json:"existingAccountId"`
}

type AssetPlan struct {
	MyfundName      string     `json:"myfundName"`
	Symbol          string     `json:"symbol"`
	Name            string     `json:"name"`
	Kind            asset.Kind `json:"kind"`
	Currency        string     `json:"currency"`
	Market          string     `json:"market"`
	ExistingAssetID int64      `json:"existingAssetId"`
}

type OperationPlan struct {
	Key             string         `json:"key"`
	Line            int            `json:"line"`
	ExecutedAt      string         `json:"executedAt"`
	Type            operation.Type `json:"type"`
	MyfundAccount   string         `json:"myfundAccount"`
	AccountSource   AccountSource  `json:"accountSource"`
	Asset           string         `json:"asset"`
	Quantity        string         `json:"quantity"`
	Price           string         `json:"price"`
	PriceCurrency   string         `json:"priceCurrency"`
	CashAmount      string         `json:"cashAmount"`
	CashCurrency    string         `json:"cashCurrency"`
	Fee             string         `json:"fee"`
	Tax             string         `json:"tax"`
	Comment         string         `json:"comment"`
	AlreadyImported bool           `json:"alreadyImported"`
}

type SkippedRow struct {
	Line      int        `json:"line"`
	Operation string     `json:"operation"`
	Asset     string     `json:"asset"`
	Value     string     `json:"value"`
	Reason    SkipReason `json:"reason"`
}

type Preview struct {
	Accounts   []AccountPlan   `json:"accounts"`
	Assets     []AssetPlan     `json:"assets"`
	Operations []OperationPlan `json:"operations"`
	Skipped    []SkippedRow    `json:"skipped"`
}

func buildPreview(rows []Row) Preview {
	preview := Preview{Accounts: []AccountPlan{}, Assets: []AssetPlan{}, Operations: []OperationPlan{}, Skipped: []SkippedRow{}}
	balances := map[string]string{}
	keys := map[string]int{}
	seenAccounts := map[string]bool{}
	seenAssets := map[string]bool{}

	for _, row := range rows {
		balanceBefore, hasBalance := balances[row.CashAccount]
		balances[row.CashAccount] = row.BalanceAfter

		op, reason := convert(row, balanceBefore, hasBalance)
		if reason != "" {
			preview.Skipped = append(preview.Skipped, SkippedRow{
				Line: row.Line, Operation: row.Operation, Asset: row.Asset, Value: row.Value, Reason: reason,
			})
			continue
		}
		op.Key = rowKey(row, keys)

		if op.MyfundAccount != "" && !seenAccounts[op.MyfundAccount] {
			seenAccounts[op.MyfundAccount] = true
			preview.Accounts = append(preview.Accounts, AccountPlan{MyfundName: op.MyfundAccount, Kind: guessAccountKind(op.MyfundAccount)})
		}
		if op.Asset != "" && !seenAssets[op.Asset] {
			seenAssets[op.Asset] = true
			preview.Assets = append(preview.Assets, classifyAsset(op.Asset, row.Currency))
		}
		preview.Operations = append(preview.Operations, op)
	}

	assignAccounts(preview.Operations, preview.Accounts)
	return preview
}

func convert(row Row, balanceBefore string, hasBalance bool) (OperationPlan, SkipReason) {
	op := OperationPlan{
		Line:          row.Line,
		ExecutedAt:    row.ExecutedAt,
		MyfundAccount: row.Account,
		AccountSource: AccountFromRow,
		CashAmount:    row.Value,
		CashCurrency:  baseCurrency,
		Quantity:      "0",
		Price:         "0",
		Fee:           "0",
		Tax:           "0",
		Comment:       row.Comment,
	}

	switch strings.TrimSuffix(row.Operation, reconciliationSuffix) {
	case "Kupno":
		op.Type = operation.TypeBuy
	case "Sprzedaż":
		op.Type = operation.TypeSell
	case "Dywidenda":
		op.Type = operation.TypeDividend
	case "Wpłata":
		op.Type = operation.TypeDeposit
	case "Wypłata":
		op.Type = operation.TypeWithdrawal
	case "Dywidenda w drodze", "Wypłata dywidendy w drodze":
		return OperationPlan{}, SkipDividendInTransit
	default:
		return OperationPlan{}, SkipUnsupported
	}

	if op.Type == operation.TypeDeposit || op.Type == operation.TypeWithdrawal {
		if row.Currency != baseCurrency {
			return OperationPlan{}, SkipForeignCash
		}
		return op, ""
	}

	if row.Asset == "" {
		return OperationPlan{}, SkipAssetMissing
	}
	op.Asset = row.Asset
	op.Quantity = strings.TrimPrefix(row.Quantity, "-")
	op.Price = row.Price
	op.PriceCurrency = row.Currency
	op.Fee = row.Fee
	op.Tax = row.Tax

	// For a foreign-currency trade, "Wartość" is in the trade currency, while
	// myfund settles it from base-currency cash. The exchange rate it used is not
	// exported, but the change of the cash balance gives the settled amount.
	if row.Currency != baseCurrency {
		if !hasBalance {
			return OperationPlan{}, SkipMissingBalance
		}
		op.CashAmount = subtract(row.BalanceAfter, balanceBefore)
	}
	return op, ""
}

// rowKey identifies a row across repeated imports of newer exports. Balances
// are left out because editing older history in myfund changes them.
func rowKey(row Row, seen map[string]int) string {
	fields := []string{
		row.ExecutedAt, row.Operation, row.CashAccount, row.Asset, row.Currency, row.Quantity,
		row.Price, row.Fee, row.Tax, row.Value, row.Account, row.Comment,
	}
	sum := sha256.Sum256([]byte(strings.Join(fields, "\x1f")))
	base := hex.EncodeToString(sum[:16])
	seen[base]++
	return base + "-" + strconv.Itoa(seen[base])
}

func subtract(a, b string) string {
	x, _ := new(big.Rat).SetString(a)
	y, _ := new(big.Rat).SetString(b)
	return new(big.Rat).Sub(x, y).FloatString(2)
}

func guessAccountKind(name string) account.Kind {
	words := tokens(name)
	switch {
	case words["ikze"]:
		return account.KindIKZE
	case words["ike"]:
		return account.KindIKE
	case name == "Bez konta":
		return account.KindOther
	}
	return account.KindRegular
}

var (
	treasuryBondPattern = regexp.MustCompile(`^(OTS|ROR|DOR|TOS|COI|EDO|ROS|ROD)\d{4}$`)
	tickerPattern       = regexp.MustCompile(`^(.+) \(([^()]+)\)$`)
)

func classifyAsset(myfundName, currency string) AssetPlan {
	plan := AssetPlan{MyfundName: myfundName, Symbol: myfundName, Name: myfundName, Currency: currency, Kind: asset.KindStock}
	if m := tickerPattern.FindStringSubmatch(myfundName); m != nil {
		plan.Name, plan.Symbol = m[1], m[2]
	}

	lower := strings.ToLower(myfundName)
	switch {
	case treasuryBondPattern.MatchString(myfundName):
		plan.Kind = asset.KindTreasuryBond
	case strings.Contains(myfundName, "ETF"):
		plan.Kind = asset.KindETF
	case strings.Contains(lower, "moneta") || strings.Contains(lower, "sztabka") || tokens(lower)["oz"]:
		plan.Kind = asset.KindMetal
	}
	if plan.Kind == asset.KindStock || plan.Kind == asset.KindETF {
		plan.Market = guessMarket(plan.Kind, plan.Symbol)
	}
	return plan
}

// myfund marks foreign listings with a Yahoo-style suffix. A plain ticker is
// usually GPW, but US stocks look the same, so the user confirms it.
var marketSuffixes = map[string]string{".AS": "Amsterdam", ".DE": "Xetra", ".PA": "Paris", ".L": "LSE", ".MI": "Milan"}

func guessMarket(kind asset.Kind, symbol string) string {
	if dot := strings.LastIndex(symbol, "."); dot > 0 {
		return marketSuffixes[strings.ToUpper(symbol[dot:])]
	}
	if kind == asset.KindStock {
		return "GPW"
	}
	return ""
}

func tokens(s string) map[string]bool {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	set := make(map[string]bool, len(words))
	for _, w := range words {
		set[w] = true
	}
	return set
}

// assignAccounts suggests an account for cash operations, which myfund keeps
// per portfolio rather than per account. Suggestions are confirmed by the user.
func assignAccounts(ops []OperationPlan, accounts []AccountPlan) {
	for i := range ops {
		op := &ops[i]
		if op.MyfundAccount != "" {
			continue
		}
		if name, ok := fundedTradeAccount(ops, *op); ok {
			op.MyfundAccount, op.AccountSource = name, AccountFromFundedTrade
			continue
		}
		candidates := accountsMatchingComment(op.Comment, accounts)
		if len(candidates) == 1 {
			op.MyfundAccount, op.AccountSource = candidates[0], AccountFromComment
			continue
		}
		if len(candidates) == 0 {
			for _, a := range accounts {
				candidates = append(candidates, a.MyfundName)
			}
		}
		if name, ok := nearestTradeAccount(ops, i, candidates); ok {
			op.MyfundAccount, op.AccountSource = name, AccountFromNearestTrade
			continue
		}
		op.AccountSource = AccountSourceUnavailable
	}
}

func fundedTradeAccount(ops []OperationPlan, deposit OperationPlan) (string, bool) {
	assetName, ok := strings.CutPrefix(deposit.Comment, autoDepositPrefix)
	if deposit.Type != operation.TypeDeposit || !ok {
		return "", false
	}
	for _, op := range ops {
		if op.Type == operation.TypeBuy && op.ExecutedAt == deposit.ExecutedAt && sameWords(op.Asset, assetName) && op.MyfundAccount != "" {
			return op.MyfundAccount, true
		}
	}
	return "", false
}

// myfund sometimes doubles spaces when it copies an asset name into a comment.
func sameWords(a, b string) bool {
	return slices.Equal(strings.Fields(a), strings.Fields(b))
}

// accountsMatchingComment returns the accounts sharing the most words with the
// comment, e.g. "ike obligacje" picks "IKE Obligacje" over "Bossa IKE".
func accountsMatchingComment(comment string, accounts []AccountPlan) []string {
	words := tokens(comment)
	best := 0
	var matches []string
	for _, a := range accounts {
		score := 0
		for w := range tokens(a.MyfundName) {
			if words[w] {
				score++
			}
		}
		switch {
		case score == 0 || score < best:
		case score > best:
			best, matches = score, []string{a.MyfundName}
		default:
			matches = append(matches, a.MyfundName)
		}
	}
	return matches
}

// nearestTradeAccount looks forward from a deposit (money is paid in to be
// spent) and backward from a withdrawal (money is taken out after a sale).
func nearestTradeAccount(ops []OperationPlan, index int, candidates []string) (string, bool) {
	allowed := map[string]bool{}
	for _, c := range candidates {
		allowed[c] = true
	}
	isMatch := func(op OperationPlan) bool {
		return op.AccountSource == AccountFromRow && allowed[op.MyfundAccount]
	}

	forward := ops[index].Type == operation.TypeDeposit
	for _, preferForward := range []bool{forward, !forward} {
		if preferForward {
			for _, op := range ops[index+1:] {
				if isMatch(op) {
					return op.MyfundAccount, true
				}
			}
		} else {
			for j := index - 1; j >= 0; j-- {
				if isMatch(ops[j]) {
					return ops[j].MyfundAccount, true
				}
			}
		}
	}
	return "", false
}
