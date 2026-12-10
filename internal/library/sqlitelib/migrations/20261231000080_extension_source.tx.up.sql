-- The market source an extension was installed from (ADR 0076): its
-- updates are offered from that source only, and only that source's
-- revoked lists switch it off. '' for one added from a file, a folder or an
-- address.
ALTER TABLE extensions ADD COLUMN market_source TEXT NOT NULL DEFAULT '';
