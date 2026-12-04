-- Market (exchange) groups holdings like "Stocks GPW" or "Stocks Amsterdam".
ALTER TABLE assets ADD COLUMN market TEXT NOT NULL DEFAULT '';

-- Backfill assets created before markets existed, using the same ticker rules as
-- the myfund importer; the user corrects the rest in the Assets view.
UPDATE assets SET market = 'Amsterdam' WHERE kind IN ('stock', 'etf') AND symbol LIKE '%.AS';
UPDATE assets SET market = 'Xetra' WHERE kind IN ('stock', 'etf') AND symbol LIKE '%.DE';
UPDATE assets SET market = 'GPW' WHERE kind = 'stock' AND market = '' AND symbol NOT LIKE '%.%';
