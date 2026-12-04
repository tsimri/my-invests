# my-invests

A local-first desktop app for tracking investment portfolios: stocks, ETFs, Polish retail
treasury bonds, precious metals and cash across several accounts (regular, IKE, IKZE).
All data stays on your computer in a single SQLite file. No account, no cloud, no tracking.

It started as a replacement for the parts of [myfund.pl](https://myfund.pl) I actually use,
and it can import a myfund operation history.

**Status:** early development. The interface is available in Polish and English.

## Features

- **Holdings** in one table grouped by asset type and market (e.g. "Stocks GPW", "ETF Xetra"),
  with average purchase price, current price, value, gain, return, share of the portfolio,
  holding period, realized gain and dividends.
- **Operations**: deposits, withdrawals, buys, sells and dividends; add, edit and delete them,
  or open the history of a single holding.
- **Cash per account**, so you can see that the money on your IKE cannot buy bonds on another account.
- **Valuation** from prices you enter per asset and day, or import for all GPW stocks at once
  from the GPW session archive file.
- **Import from myfund.pl** with a preview: map accounts, set asset types and markets, confirm
  which account each deposit belongs to, and re-import newer exports without duplicates.
- **Backup** of all data to one JSON file, restore with an automatic copy of the current data,
  and CSV export of operations.

Holdings are computed from the operation history with the average cost method, fees included.
Amounts are stored as decimal strings, never as floats.

## Download

Builds for macOS (Apple Silicon and Intel), Windows and Linux are attached to each
[release](https://github.com/tsimri/my-invests/releases).

The builds are not signed, so the system warns you the first time:

- **macOS:** unzip, move `my-invests.app` to Applications, then right-click it and choose **Open**.
  If macOS says the app is damaged, run `xattr -dr com.apple.quarantine /Applications/my-invests.app`.
- **Windows:** in the SmartScreen dialog choose **More info → Run anyway**.
- **Linux:** needs GTK 4 and WebKitGTK 6.0 (`libgtk-4-1` and `libwebkitgtk-6.0-4` on Debian and Ubuntu 24.04+).

## Data and privacy

The database lives in the user config directory, e.g.
`~/Library/Application Support/my-invests/my-invests.db` on macOS.
Set `MY_INVESTS_DB=/path/to/file.db` to use a different database.

The app makes no network requests. Keep a backup (Data → Save backup) somewhere other than this computer.

## Quotes

Prices are entered manually or imported from the GPW session archive ("Archiwum notowań"
on gpw.pl): download the .xls file for a day and import it under Assets; closing prices update
every matching asset. Automatic sources were checked in December 2026: gpw.pl and Stooq refuse
requests from programs, and the bossa.pl end-of-day files are no longer published. Exchange rates and gold from the NBP API, Polish treasury bond
valuation from issue terms and CPI, and a stock quote source are planned as providers
that write to the same price table.

## Try it with demo data

```sh
go run ./cmd/demo demo.db
MY_INVESTS_DB=demo.db wails3 dev
```

The demo portfolio uses made-up companies and prices.

## Development

Requirements: Go 1.26+, Node.js 20+, and the Wails CLI:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

On Linux you also need `libgtk-4-dev` and `libwebkitgtk-6.0-dev`.

| Command | What it does |
|---|---|
| `wails3 dev` | Runs the app with hot reload |
| `wails3 build` | Builds a binary into `bin/` |
| `wails3 package` | Builds a distributable `.app` bundle on macOS |
| `go test ./...` | Runs backend tests |

TypeScript bindings for the Go services are generated into `frontend/bindings` by `wails3 dev`
and `wails3 build` (or `wails3 generate bindings -clean=true -ts -i`) and are not committed.

### Releases

Pushing a tag such as `v0.1.0` runs `.github/workflows/release.yml`, which builds all three
platforms and publishes a GitHub release with the archives.

## Project layout

```
main.go                  application entry point and service wiring
cmd/demo                 creates a database with a fictional demo portfolio
internal/storage         SQLite connection and embedded SQL migrations
internal/portfolio       portfolios
internal/account         accounts within a portfolio (regular, IKE, IKZE)
internal/asset           assets (stocks, ETFs, bonds, metals, ...) and their markets
internal/operation       operation history, the source of all holdings
internal/holding         positions, cash and valuation derived from operations (average cost)
internal/price           asset prices (manual for now; quote providers come later)
internal/backup          full JSON backup and restore, CSV export of operations
internal/gpw             import of closing prices from the GPW session archive (.xls)
internal/myfund          importer of the myfund.pl operation history CSV
internal/settings        user settings (language)
frontend/src             React UI, translations in frontend/src/locales
```

## Stack

- **Backend:** Go, [Wails v3](https://v3.wails.io), SQLite ([modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite), pure Go),
  [shopspring/decimal](https://github.com/shopspring/decimal)
- **Frontend:** React, TypeScript, Vite, i18next

## License

[MIT](LICENSE) © 2026 tsimri
