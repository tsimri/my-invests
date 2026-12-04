-- Daily change in percent as reported by the quote source (e.g. "Zmiana" in GPW
-- files); empty when the source does not report it and it is computed from the
-- previous price instead.
ALTER TABLE prices ADD COLUMN change_percent TEXT NOT NULL DEFAULT '';
