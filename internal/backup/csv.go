package backup

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
)

var csvHeader = []string{
	"executed_at", "type", "account", "account_kind", "asset_symbol", "asset_name", "asset_kind", "market",
	"quantity", "price", "price_currency", "cash_amount", "cash_currency", "fee", "tax", "comment",
}

// WriteOperationsCSV writes the operations of a portfolio oldest first, with
// dot decimals so spreadsheets and scripts read them the same way.
func WriteOperationsCSV(db *sql.DB, portfolioID int64, w io.Writer) (int, error) {
	rows, err := db.Query(`
		SELECT o.executed_at, o.type, a.name, a.kind, COALESCE(s.symbol, ''), COALESCE(s.name, ''), COALESCE(s.kind, ''),
		       COALESCE(s.market, ''), o.quantity, o.price, o.price_currency, o.cash_amount, o.cash_currency, o.fee, o.tax, o.comment
		FROM operations o
		JOIN accounts a ON a.id = o.account_id
		LEFT JOIN assets s ON s.id = o.asset_id
		WHERE a.portfolio_id = ?
		ORDER BY o.executed_at, o.id`, portfolioID)
	if err != nil {
		return 0, fmt.Errorf("read operations: %w", err)
	}
	defer rows.Close()

	writer := csv.NewWriter(w)
	if err := writer.Write(csvHeader); err != nil {
		return 0, err
	}
	count := 0
	for rows.Next() {
		record := make([]string, len(csvHeader))
		pointers := make([]any, len(record))
		for i := range record {
			pointers[i] = &record[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			return 0, fmt.Errorf("scan operation: %w", err)
		}
		if err := writer.Write(record); err != nil {
			return 0, err
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	writer.Flush()
	return count, writer.Error()
}
