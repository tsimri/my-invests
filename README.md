# my-invests

> Working name — final name to be decided.

A local-first desktop app for tracking investment portfolios: stocks, ETFs, Polish retail
treasury bonds, precious metals, real estate, cash in multiple currencies and crypto.
All data stays on your computer in a single SQLite file.

**Status:** early development.

## Stack

- **Backend:** Go, [Wails v3](https://v3.wails.io), SQLite ([modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite), pure Go, no cgo)
- **Frontend:** React, TypeScript, Vite, i18next (Polish and English)

## Development

Requirements: Go 1.26+, Node.js 20+, and the Wails CLI:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

| Command | What it does |
|---|---|
| `wails3 dev` | Runs the app with hot reload |
| `wails3 build` | Builds a binary into `bin/` |
| `wails3 package` | Builds a distributable `.app` bundle |
| `go test ./...` | Runs backend tests |

## Data location

The database lives in the user config directory, e.g.
`~/Library/Application Support/my-invests/my-invests.db` on macOS.
Set `MY_INVESTS_DB=/path/to/file.db` to use a different database (for example demo data).

## Project layout

```
main.go                  application entry point and service wiring
internal/storage         SQLite connection and embedded SQL migrations
internal/portfolio       portfolios service
internal/account         accounts within a portfolio (regular, IKE, IKZE)
internal/asset           assets (stocks, ETFs, bonds, metals, ...)
internal/operation       operation history, the source of all holdings
internal/holding         positions, cash and valuation derived from operations (average cost)
internal/price           asset prices (manual for now; quote providers come later)
internal/backup          full JSON backup and restore, CSV export of operations
internal/myfund          one-off importer of the myfund.pl operation history CSV
internal/settings        user settings (language)
frontend/src             React UI, translations in frontend/src/locales
```
