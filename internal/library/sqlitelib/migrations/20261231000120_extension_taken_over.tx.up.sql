-- Whether the market source of an extension took over its updates from
-- where it was installed (ADR 0076): such a source never changes the key
-- the extension is signed by. 0 for one installed from its source.
ALTER TABLE extensions ADD COLUMN market_taken_over INTEGER NOT NULL DEFAULT 0;
