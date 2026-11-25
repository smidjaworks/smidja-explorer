# 0028: A command line and an MCP server over the same core

Status: Proposed (2026-11-23). The owner asked for both as a last phase; the details below are a first proposal and are settled when that phase starts.

## Context

Everything the app knows (files, tags, captions, sources, similarity) is reachable only through its window. The owner wants two more ways in, once the rest is built:

- a command line, with commands such as `ls` that list files with their tags;
- an MCP server, so an AI assistant can query the library as a tool.

The Go core already does not import Wails ([0019](0019-ui-to-app-communication.md)); the window is one front end on top of it. A command line and an MCP server are two more.

## Decision

### One extra program

A second executable, `rl.exe`, built from the same Go module as the app. It is a console program; `reflib.exe` is a window program and cannot write to a terminal cleanly. The MCP server is a mode of the same program: `rl mcp`.

### Commands, first set

| Command | Does |
|---|---|
| `rl ls [folder]` | Lists a folder: name, kind, size, date, tags. `-r` for everything below, `--tags`, `--long`, `--sort` |
| `rl find <query>` | Search with the same filter syntax as the search bar: tags, text, kind, dates |
| `rl info <file>` | Everything about one file: facts, tags with their origin, caption, sources, note |
| `rl tags [name]` | Lists tags with counts; with a name, the files that carry it |
| `rl similar <file>` | The closest images |
| `rl tag add`, `rl tag rm` | Adds or removes a tag on files |
| `rl status` | Background work: what is running, what is paused and why |

- Every command takes `--json` and then prints one stable, documented shape: the same DTOs the UI gets.
- Plain output is one file per line with full paths, so it pipes into other tools.
- A file is named by path on the command line; IDs are internal.

### MCP tools, first set

`rl mcp` speaks MCP over stdin and stdout. The MCP client starts it; nothing listens on the network.

| Tool | Does |
|---|---|
| `list_folder` | As `rl ls` |
| `search` | As `rl find` |
| `get_file` | As `rl info`; can include the thumbnail as an image |
| `list_tags` | As `rl tags` |
| `find_similar` | As `rl similar` |
| `add_tags`, `remove_tags` | Only when writing is allowed |

### Reading and writing

- **Reads go straight to `library.db`**, opened read-only. SQLite's WAL mode allows this while the app is running, and it also works when the app is closed.
- **Writes go through the running app**, over a local named pipe, so there is still exactly one writer and the window updates at once. With the app closed, a write fails with a message saying so. Letting `rl` write on its own is left open.
- **Search by meaning and "similar"** need the vectors, and text needs the embedding model. With the app running, `rl` asks the app. With it closed, `rl similar` loads `vectors.db` itself; search by typed description is unavailable.

### Privacy

An MCP client is usually an assistant that sends what it reads to a remote service, so the MCP server counts as a remote producer under [0016](0016-privacy-local-and-remote-producers.md).

- Off until switched on in settings.
- The "never send" folders and tags apply: those files do not appear in any MCP answer.
- Read-only unless `--allow-write` is given.
- Image bytes are returned only when asked for, and only thumbnails, never originals.
- The command line is the owner at their own keyboard and has none of these limits.

## What earlier phases must not block

- The core keeps no dependency on Wails or on a window.
- Queries and their DTOs live in the core, not in the Wails services, so three front ends share them.
- The filter syntax of the search bar is parsed in Go, not in the UI.
- One place decides who the writer is (the single-instance lock of 1a); the named pipe for writes is added beside it later.

## Alternatives considered

- **Flags on `reflib.exe` instead of a second program.** One file to ship, but a window program has no console on Windows; output and exit codes behave badly in scripts.
- **The CLI always talks to the running app.** One code path, but nothing works with the app closed, which is when a script is most likely to run.
- **An MCP server inside the app on a local port.** Lets a client connect to the live app, but opens a listening socket and needs its own access control. Stdio needs neither.
- **The CLI writes to the database by itself.** Works with the app closed, but two writers must then share one lock and the window does not learn of changes. Left open, not rejected.

## Consequences

- A second executable to build, version and ship; it must match the app's database version and refuse a newer one.
- The JSON shape becomes a public promise: changes to it are versioned.
- A read-only connection can see the database mid-change; each command reads inside one read transaction.
- The MCP tools need their own tests against the privacy rules.

## Open

- May `rl` write when the app is closed?
- Is `rl ls` on a folder outside the library a plain listing, or refused?
- Should MCP answers be recorded in the sent list?

## Amended 2026-11-25: the app in the tray

[0040](0040-the-app-keeps-running-in-the-tray.md) answers "may `rl` write when the app is closed": it never writes on its own. When the app is not running, `rl` starts it in the tray and writes through it. No Windows service and no scheduled task run `rl`.
