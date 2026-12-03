-- Monetary values and quantities are stored as decimal strings (shopspring/decimal)
-- because SQLite REAL is a binary float and would introduce rounding errors.

CREATE TABLE portfolios (
    id         INTEGER PRIMARY KEY,
    name       TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE accounts (
    id           INTEGER PRIMARY KEY,
    portfolio_id INTEGER NOT NULL REFERENCES portfolios (id) ON DELETE CASCADE,
    name         TEXT NOT NULL,
    kind         TEXT NOT NULL,
    UNIQUE (portfolio_id, name)
);

CREATE TABLE assets (
    id           INTEGER PRIMARY KEY,
    kind         TEXT NOT NULL,
    name         TEXT NOT NULL,
    symbol       TEXT NOT NULL,
    currency     TEXT NOT NULL,
    quote_source TEXT NOT NULL DEFAULT 'manual',
    quote_symbol TEXT NOT NULL DEFAULT '',
    UNIQUE (kind, symbol)
);

CREATE TABLE operations (
    id             INTEGER PRIMARY KEY,
    account_id     INTEGER NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    asset_id       INTEGER REFERENCES assets (id),
    type           TEXT NOT NULL,
    executed_at    TEXT NOT NULL,
    quantity       TEXT NOT NULL DEFAULT '0',
    price          TEXT NOT NULL DEFAULT '0',
    price_currency TEXT NOT NULL DEFAULT '',
    cash_amount    TEXT NOT NULL,
    cash_currency  TEXT NOT NULL,
    fee            TEXT NOT NULL DEFAULT '0',
    tax            TEXT NOT NULL DEFAULT '0',
    comment        TEXT NOT NULL DEFAULT '',
    source         TEXT NOT NULL DEFAULT 'manual',
    source_ref     TEXT NOT NULL DEFAULT ''
);

CREATE INDEX operations_account_executed_at ON operations (account_id, executed_at);
CREATE INDEX operations_asset ON operations (asset_id);

CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
