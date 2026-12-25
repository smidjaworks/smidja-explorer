-- The version of an extension that the one in use took the place of, kept
-- for Go back (ADR 0072): its folder, and the manifest and the program the
-- owner had agreed to, by their SHA-256. Its files are compared with them
-- when it comes back. '' for none, and for a version kept from before.
ALTER TABLE extensions ADD COLUMN previous_path TEXT NOT NULL DEFAULT '';

--bun:split

ALTER TABLE extensions ADD COLUMN previous_manifest_sha256 TEXT NOT NULL DEFAULT '';

--bun:split

ALTER TABLE extensions ADD COLUMN previous_program_sha256 TEXT NOT NULL DEFAULT '';
