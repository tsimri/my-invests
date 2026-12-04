-- Lets importers skip rows that were already imported from the same source.
CREATE UNIQUE INDEX operations_source_ref ON operations (source, source_ref) WHERE source_ref <> '';
