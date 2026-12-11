-- The level a market source gave the version of an extension installed
-- from it (ADR 0076): signed, verified-publisher or reviewed, shown on
-- Installed and held to the least level to install. '' for one added from
-- a file, a folder or an address.
ALTER TABLE extensions ADD COLUMN market_level TEXT NOT NULL DEFAULT '';
