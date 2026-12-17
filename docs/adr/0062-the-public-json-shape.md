# 0062: The public JSON shape

Status: Accepted (2026-12-04), phase 7; built with `smidja`'s commands.

## Context

[ADR 0028](0028-command-line-and-mcp-server.md) promises that `smidja`'s `--json` and the MCP tools give "a stable, documented shape", versioned. The MCP server was built first, with its answers in `internal/mcp`. The command line needs the same files, tags, searches, library and background work, and the plan's later metadata files beside the pictures and the export ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §4) want one versioned shape to share rather than a third. The window's own DTOs (`internal/api`) are not that shape: the Wails bindings are regenerated with the UI and change with it, in IDs and Unix milliseconds.

## Decision

### One package, standard library only

`internal/shape` holds the public JSON: the types, their codes and `shape.Version`. `internal/mcp` answers in these types (its answer types are aliases of them), `smidja` decodes them, and `internal/app` makes them in one place (`shapes.go` and the assistant's reads) from the same core reads and DTOs the window gets, so what a script or an assistant reads is what the window shows. The package imports nothing but the standard library, so `smidja` holds no other code of the app.

### What is shared

| Type          | Is                                                                                                                                                                           | Command line                    | MCP                                      |
|---------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------------------------|------------------------------------------|
| `File`        | `ref`, `path` (from the library folder down, under its name: `Refs/cats/a.png`), `name`, `folder`, `fullPath`, `kind`, `size`, `added`, `modified`, `width`, `height`, `tags` | `ls`, `find`, `tags <name>`     | `search`, `find_similar`, every file     |
| `Folder`      | `path`, `name`, `fullPath`                                                                                                                                                   | `ls`                            | n/a                                      |
| `Listing`     | `folder`, `below`, `folders`, `files`: a library folder as the browser shows it with no filter                                                                               | `ls`                            | n/a                                      |
| `Hits`        | `total`, `offset`, `files`, `unknownTags`, `unknownBatches`, `unknownKinds`, `unknownColours`, `unknownSizes`: a search's hits, and the terms, as typed, that made it find nothing (all but `unknownTags` added in version 1)                                                                                                                   | `find`                          | `search`                                 |
| `FileDetail`  | `file`, `tags` (with kind, `by`: `hand` or `accepted`, and a character's `series`; the metadata sidecar's tags too, [0061](0061-sequences-and-metadata-files.md) §5.3), `suggestions`, `description`, `palette`, `metadata`, `sources`, `note`, `sequence` (`name`, `step`, `of`, `role`, `others`: the picture's place among the steps of one drawing, added in version 1); its tags, note, sources and sequence a view of the file's facts ([0066](0066-one-model-of-a-files-facts.md)) | `info`                          | `get_file`                               |
| `Tag`, `Tags` | `name`, `kind`, `aliases`, `description`, `uses`; a page of them, with the same unknown terms when kept to a search line                                                                                                             | `tags`                          | `list_tags`                              |
| `TagDetail`   | `Tag` with `series`, `related`, `suggested`, `links`                                                                                                                         | `tags <name>` (with its files)  | `get_tag`                                |
| `Similar`     | `by`, `files` (each a `File` with `likeness`)                                                                                                                                | `similar`                       | `find_similar`                           |
| `Write`       | `files` (how many were named), `tags`, `changed` (how many of them the write changed)                                                                                                                                                   | `tag add`, `tag rm`             | `add_tags`, `remove_tags`, `answer_suggestions` |
| `Library`     | `app`, `version`, `shape`, `folders` with counts, `files`, `ready` (shares read by each model), `tagKinds`                                                                   | in `status`                     | `library_info`, with the access, tools and limits |
| `Status`      | `library`, `light`, `heavy`, their reasons, `until`, `pausedKinds`, `jobs` (each a Queue line: `kind`, `model`, `state`, `reason`, `done`, `total`, `pending`, `failed`, `paused`) | `status`                        | n/a                                      |
| `Error`       | `error` (a code: `not_found`, `unknown_tag`, `invalid`, `unavailable`, `internal`, and MCP's refusals), `message`, `name`, `closest`                                          | every command                   | every tool                               |

The command line's reply is `{"shape": 1, "data": …}` or `{"shape": 1, "error": …}`; `smidja --json` prints it as it came. MCP gives the version in `library_info`'s `shape`.

### The rules of the shape

- Times are RFC 3339 in UTC; shares are numbers from 0 to 1; names of tags and kinds as the library has them.
- `fullPath`, the path on disk, is given only on the command line, never to an assistant (0028's privacy). Every other field is the same for both.
- An empty optional part is left out; a list the type always has (`files`, `tags`, `folders`) is `[]`, never `null`.
- **Versioned**: `shape.Version` is 1. A field renamed, removed, or meaning otherwise is a new version; a new optional field keeps it. `smidja` refuses an answer in a version it does not read, telling the owner to use the `smidja` beside the app.
- **Held by golden files**: `internal/shape/testdata/v<version>/` holds one file per type, filled in, compared byte for byte; a test fails when the package's version has no folder of goldens or a folder of a later one.

### Not in the shape

The window's DTOs, which stay internal; the MCP-only answers (`list_suggestions`' pages, the thumbnail, `request_description`'s count) and the arguments of the tools and of the pipe's requests (`instance.Request`), which are protocols, not data.

## Consequences

- A change to a shared type changes both front ends at once, and the goldens catch it.
- The metadata files beside the pictures and a later export format can take the same types and the same versioning.
- The shape's `metadata` and `sources` give times as RFC 3339 and a post's address as `url`, where the window's DTOs have Unix milliseconds and `postUrl`.

## Also decided

1. **The window and the shape.** The UI keeps its own DTOs, and the shape is made from them in one place in Go. The UI reading the shape itself would tie the shape to every change of a screen.
2. **`fullPath` on the command line only.** An assistant never gets the drive and the folders above the library folder ([0028](0028-command-line-and-mcp-server.md)).
