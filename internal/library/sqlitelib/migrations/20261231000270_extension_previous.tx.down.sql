-- Undoes what is remembered of the version kept for Go back.
ALTER TABLE extensions DROP COLUMN previous_program_sha256;

--bun:split

ALTER TABLE extensions DROP COLUMN previous_manifest_sha256;

--bun:split

ALTER TABLE extensions DROP COLUMN previous_path;
