-- The extensions the owner registered (docs/design/extensions.md §14) and
-- what they found. extensions: one row per extension, by its manifest's id;
-- form 'folder' (left where the owner keeps it, at path), 'archive'
-- (unpacked into the data folder's extensions\<id>\, at path) or 'address'
-- (a tool run elsewhere, at address, nothing on disk). manifest is the
-- manifest as JSON, manifest_sha256 its SHA-256 and program_sha256 the
-- program's, in hex, '' when there is none; command is the command the
-- owner agreed to start, '' before. granted is the permissions granted, a
-- JSON list, and scope what it may see, a JSON object. cap is the most
-- confidence its claims count with, 0 for the default; call_key the key
-- each call carries (X-Smidja-Key); signer the fingerprint of the key that
-- signed its package, '' when none did. added_at and seen_at (its last
-- handshake, 0 for never) are Unix nanoseconds.
CREATE TABLE extensions (
    id              TEXT    PRIMARY KEY,
    name            TEXT    NOT NULL DEFAULT '',
    version         TEXT    NOT NULL DEFAULT '',
    form            TEXT    NOT NULL CHECK (form IN ('folder', 'archive', 'address')),
    path            TEXT    NOT NULL DEFAULT '',
    address         TEXT    NOT NULL DEFAULT '',
    manifest        TEXT    NOT NULL CHECK (json_valid(manifest)),
    manifest_sha256 TEXT    NOT NULL DEFAULT '',
    program_sha256  TEXT    NOT NULL DEFAULT '',
    command         TEXT    NOT NULL DEFAULT '',
    granted         TEXT    NOT NULL DEFAULT '[]' CHECK (json_valid(granted)),
    scope           TEXT    NOT NULL DEFAULT '{}' CHECK (json_valid(scope)),
    enabled         INTEGER NOT NULL DEFAULT 0 CHECK (enabled IN (0, 1)),
    cap             REAL    NOT NULL DEFAULT 0 CHECK (cap >= 0 AND cap <= 1),
    call_key        TEXT    NOT NULL DEFAULT '',
    signer          TEXT    NOT NULL DEFAULT '',
    added_at        INTEGER NOT NULL,
    seen_at         INTEGER NOT NULL DEFAULT 0
) STRICT, WITHOUT ROWID;

--bun:split
-- An extension's answer for a file at one hook point (source.find's
-- claims), one per file, extension and hook: version is the extension's
-- version that answered, payload the answer as JSON, at when, in Unix
-- nanoseconds. A result goes with its file; it outlives its extension's
-- row, as Remove keeps what it found unless the owner asks otherwise.
CREATE TABLE extension_results (
    file_id      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    extension_id TEXT    NOT NULL,
    hook         TEXT    NOT NULL,
    version      TEXT    NOT NULL DEFAULT '',
    payload      TEXT    NOT NULL CHECK (json_valid(payload)),
    at           INTEGER NOT NULL,
    PRIMARY KEY (file_id, extension_id, hook)
) STRICT, WITHOUT ROWID;

--bun:split
CREATE INDEX extension_results_extension ON extension_results (extension_id, file_id);
