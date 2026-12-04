-- One price per asset and day, in the asset's currency at the time it was recorded.
-- source tells manual entries apart from prices fetched by future quote providers.
CREATE TABLE prices (
    id       INTEGER PRIMARY KEY,
    asset_id INTEGER NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    date     TEXT NOT NULL,
    price    TEXT NOT NULL,
    currency TEXT NOT NULL,
    source   TEXT NOT NULL DEFAULT 'manual',
    UNIQUE (asset_id, date)
);
