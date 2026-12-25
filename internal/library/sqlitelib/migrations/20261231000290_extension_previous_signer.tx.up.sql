-- The key that signed the version of an extension kept for Go back (ADR
-- 0076), so a revoked key is told of that version too. One kept from before
-- takes the key of the version in use: what is known of it. '' for none.
ALTER TABLE extensions ADD COLUMN previous_signer TEXT NOT NULL DEFAULT '';

--bun:split

UPDATE extensions SET previous_signer = signer WHERE previous_path <> '';
