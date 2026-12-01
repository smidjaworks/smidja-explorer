# 0028: A command line and an MCP server over the same core

Status: Proposed. Built in the last phase; the details are settled when it starts.

## Context

The owner wants a command line (`ls` listing files with their tags) and an MCP server so an AI assistant can query the library. The Go core does not import Wails ([0019](0019-ui-to-app-communication.md)), so these are two more front ends.

## Decision

### One extra program

`rl.exe`, a console program from the same Go module (`reflib.exe` is a window program and cannot write to a terminal cleanly). The MCP server is a mode of it: `rl mcp`.

### Commands, first set

| Command | Does |
|---|---|
| `rl ls [folder]` | Lists a folder: name, kind, size, date, tags. `-r`, `--tags`, `--long`, `--sort` |
| `rl find <query>` | Search with the search bar's filter syntax |
| `rl info <file>` | Facts, tags with origin, caption, sources, note |
| `rl tags [name]` | Tags with counts; with a name, the files carrying it |
| `rl similar <file>` | The closest images |
| `rl tag add`, `rl tag rm` | Adds or removes a tag on files |
| `rl status` | Background work: what runs, what is paused and why |

Every command takes `--json` and prints the same DTOs the UI gets, a stable, documented shape. Plain output is one full path per line. Files are named by path; IDs are internal.

### MCP tools, first set

`rl mcp` speaks MCP over stdin and stdout; the client starts it, nothing listens on the network.

| Tool | Does |
|---|---|
| `list_folder` | As `rl ls` |
| `search` | As `rl find` |
| `get_file` | As `rl info`; can include the thumbnail |
| `list_tags` | As `rl tags` |
| `find_similar` | As `rl similar` |
| `add_tags`, `remove_tags` | Only when writing is allowed |

### Reading and writing

- **Reads go straight to `library.db`**, opened read-only (WAL allows it with the app running or closed), each command inside one read transaction.
- **Writes go through the running app** over a local named pipe (a Unix socket on Linux, both behind `internal/platform`), so there is one writer and the window updates at once. `rl` never writes on its own: when the app is not running, `rl` starts it in the tray and writes through it ([0040](0040-the-app-keeps-running-in-the-tray.md)).
- **Similarity and search by meaning** need the vectors and the embedding model: with the app running `rl` asks it; with it closed `rl similar` loads `vectors.db` itself and search by typed description is unavailable.

### Privacy

The MCP server counts as a remote producer ([0016](0016-privacy-local-and-remote-producers.md)): off until switched on in settings; "never send" folders and tags never appear in an answer (built in phase 7, since phase 5's privacy rules are postponed); read-only unless `--allow-write`; image bytes only when asked and only thumbnails. The command line has none of these limits.

### What earlier phases must not block

- The core has no dependency on Wails or a window.
- Queries and DTOs live in the core, not in the Wails services.
- The search bar's filter syntax is parsed in Go.
- One place decides the writer (the single-instance lock of 1a); the named pipe goes beside it.

## Alternatives considered

Rejected: flags on `reflib.exe` (no console), an MCP server on a local port (a listening socket with its own access control), `rl` writing the database itself (two writers).

## Consequences

- A second executable that must match the app's database version and refuse a newer one.
- The JSON shape is a public promise; changes are versioned.
- The MCP tools are tested against the privacy rules.

## Open

- Is `rl ls` on a folder outside the library a plain listing, or refused?
- Should MCP answers be recorded in the sent list?
