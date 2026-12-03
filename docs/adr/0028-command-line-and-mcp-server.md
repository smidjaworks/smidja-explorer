# 0028: A command line and an MCP server over the same core

Status: Proposed for phase 7. The owner set MCP's scope: "only allow for tagging, reading tags, reading descriptions, palettes etc ... not actual file movement or manipulation, only the stuff that is specific to our app". The questions at the end wait for the owner's answers. Settled earlier: the command line stays inside the library; what MCP answers is recorded in the sent list.

## Context

The owner wants a command line (`ls` listing files with their tags) and an MCP server so an AI assistant can work with the library. The Go core does not import Wails ([0019](0019-ui-to-app-communication.md)): every service in `internal/app` is a plain Go type over `app.Core`, and its methods take and return the DTOs of `internal/api`. Wails only binds them. So these are two more front ends over services that exist.

What MCP must reach is the app's own data: tags and their kinds, suggestions, review answers, descriptions, palettes, sources, metadata, vectors, thumbnails. Several of those live only in the running app: the vectors in their half-precision form in memory ([0047](0047-phase-4-fast-models.md) §5), the text encoder for search by meaning in the worker ([0059](0059-model-contracts-and-search-by-meaning.md) §4), the description model in `llama-server` under the governor ([0008](0008-two-tier-image-description.md)), and the count service that recounts after each write marks its areas ([0051](0051-keep-the-last-count-recount-in-the-background.md)).

## Decision

### One extra program

`rl.exe`, a console program from the same Go module (`reflib.exe` is a window program and cannot write to a terminal cleanly). The MCP server is a mode of it: `rl mcp`.

### Commands, first set

| Command | Does |
|---|---|
| `rl ls [folder]` | Lists a library folder: name, kind, size, date, tags. `-r`, `--tags`, `--long`, `--sort`. A folder outside the library is refused, for now |
| `rl find <query>` | Search with the search bar's filter syntax |
| `rl info <file>` | Facts, tags with origin, description, palette, sources, note |
| `rl tags [name]` | Tags with counts; with a name, the files carrying it |
| `rl similar <file>` | The closest images |
| `rl tag add`, `rl tag rm` | Adds or removes a tag on files |
| `rl status` | Background work: what runs, what is paused and why |

Every command takes `--json` and prints the same DTOs the UI gets, a stable, documented shape. Plain output is one full path per line. Files are named by path; IDs are internal.

### MCP: the app's own data, never the owner's files

**MCP reads and tags; it never touches a file.** Its tools reach only what the app itself knows about the files of the library folders: tags, suggestions, descriptions, palettes, sources, metadata, similarity, thumbnails. No tool moves, copies, renames, deletes, trashes, restores, imports, exports, opens or writes a file of the owner's, and none changes the app's settings or its models.

This is held by construction, not by care:

- The MCP package, `internal/mcp`, is given a narrow set of the `internal/api` service interfaces (the reads below, `TagAPI.AddMany` and `TakeOff`, `ReviewAPI.Confirm` and `Reject`, the describe request). It is never given `contracts.Files`, `contracts.Platform`, `FileOpsAPI`, `LibraryAPI` as a whole, `SettingsAPI`, `ModelAPI`, `FolderImportAPI`, `ExportAPI` or `UndoAPI`.
- The linter (`depguard` in `.golangci.yml`) forbids `internal/mcp` to import `internal/platform`, `internal/transfer`, `internal/audit`, `internal/exchange`, `internal/index` and `internal/models`.
- A test lists the tools and fails when one is added without a row in the table below.

#### Read tools

Each takes the library's search line where it filters, and pages of at most 100 files.

| Tool | Answers | Service under it |
|---|---|---|
| `library_info` | The library folders by name with their counts; what is ready (vectors, descriptions, palettes, as shares of the files); the tag kinds; the MCP access level and the limits below; the app's version and the JSON shape's version | `LibraryAPI.Query`, `JobAPI.Describe`, counts |
| `search` | Files matching a search line: words, phrases, `arm*`, `tag:` and the kind keys, `site:`, `batch:`, `kind:`, `color:`, `like:"…"` (by meaning), minus ([0045](0045-phase-3-merge-review-and-search.md), [0057](0057-colour-palette-and-search-by-colour.md), [0059](0059-model-contracts-and-search-by-meaning.md)); optional folder; sort; offset and limit. Each file: its reference, name, folder, kind, size, dates, width and height, confirmed tags | `LibraryAPI.Query`, `Rows`, `Matches` |
| `get_file` | One file, with the parts asked for: `tags` (confirmed, with kind and whether by hand or accepted), `suggestions` (pending, with confidence and producer), `description`, `palette` (hex codes and shares), `metadata` (the viewer panel's parts), `sources` (site, post, artist, batch, sidecar), `note` | `LibraryAPI.Detail`, `FileMetadata`, `ReviewAPI.FileReview`, the palette and source reads |
| `get_thumbnail` | The stored thumbnail as an image, 256 or 512 px on the long side; never the original, never a bigger one | the thumbnail store |
| `list_tags` | The vocabulary: name, kind, aliases, description, uses; filtered by kind, by a prefix, or by the files of a search line; paged | `TagAPI.Tags`, `Complete`, `InView` |
| `get_tag` | One tag: kind, aliases, description, series and relations, uses, pending suggestions of it | `TagAPI.Related`, counts |
| `find_similar` | The files closest to a file, `by: "look"` (image vectors) or `by: "palette"` | `LookalikeAPI.FindSimilar`, the palette's "like this image's palette" |
| `list_suggestions` | Pending suggestions: for one tag, or for the files of a search line, with confidence; paged | `ReviewAPI.Groups`, `GroupFiles` |

#### Write tools

Every write is one undo step in the app's history ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §3), named for MCP and the client, and marks its areas as any write does ([0051](0051-keep-the-last-count-recount-in-the-background.md)), so the window and the counts follow at once.

| Tool | Does | Service under it |
|---|---|---|
| `add_tags` | Puts existing tags, by name or alias, on files. A name the library does not have is refused, with the closest names | `TagAPI.AddMany` |
| `remove_tags` | Takes confirmed tags off files; taking a tag off is not a delete | `TagAPI.TakeOff` |
| `answer_suggestions` | Accepts or rejects a suggested tag on files | `ReviewAPI.Confirm`, `Reject` |
| `request_description` | Puts files first in the local describe line ([0008](0008-two-tier-image-description.md)); the description appears in `get_file` once made. Only while the describe line is switched on; nothing is sent anywhere | the describe backlog |

#### Not offered

Moving, copying, renaming, deleting, trashing or restoring files; new folders, import from a folder, explode, export; opening a file or showing it in Explorer; writing a note, a description, a sidecar or any file; the tag manager's edits (new tags, renames, kinds, aliases, merges, deleting tags); collections and saved views; duplicates and look-alike answers; undo and redo; settings, library folders, exclusions and rescans; models, roles, downloads and the GPU pack.

### How MCP reaches the library: through the running app

**`rl mcp` is a relay; the MCP server runs inside the app.** The client starts `rl mcp`; `rl` connects to the app's local named pipe and copies bytes between its standard input and output and the pipe, nothing else. The app serves one MCP session per pipe connection with the official Go SDK over that stream, and runs each tool on the same services the window uses.

- **The pipe** is `\\.\pipe\` and the app's instance ID (made from the data folder, as the single-instance lock is), created by `internal/platform` with a DACL for the current user only and `PIPE_REJECT_REMOTE_CLIENTS`, with `golang.org/x/sys/windows`, already a dependency. A Unix socket in the data folder on Linux, behind the same `contracts.Platform` call. Nothing listens on the network.
- **When the app is not running**, `rl mcp` starts it in the tray ([0040](0040-the-app-keeps-running-in-the-tray.md)) and waits up to 30 seconds for the pipe. With MCP switched off, the app refuses the session: `rl` writes why on its standard error and exits with code 3, and the client shows the server as failed.
- **Nothing but the app opens `library.db`, `thumbs.db` or `vectors.db`.** The command line goes through the same pipe with its own small protocol, so there is one path, one writer, one version check.

Why not read `library.db` directly from `rl`, read-only, as WAL allows:

| | Through the app | `rl` opens the databases |
|---|---|---|
| Writes | One writer; the step, the marks and the events are in-process | A second writer, or writes relayed anyway |
| Counts after a write | Marked and recounted ([0051](0051-keep-the-last-count-recount-in-the-background.md)) | Not marked: the window's counts go stale |
| Find similar | The vectors already in memory | `rl` loads 150,000 vectors per start |
| Search by meaning | The worker's text encoder | Unavailable |
| Describe request | The governor's describe line | Unavailable |
| Privacy rules, sent list | One filter, one writer of `sent_log` | Copied into `rl`; `sent_log` needs a write |
| Version | The app's own migrations | `rl` must refuse a newer database |

### Privacy

The MCP server counts as a remote producer ([0016](0016-privacy-local-and-remote-producers.md)): what it answers can leave the machine with the client.

- **Off until switched on**, in Settings › Assistants (MCP). The access levels are Off, Read only and Read and tag; each tool can also be switched off on its own. Go checks both on every call.
- **Library folders only.** A file outside them, in an excluded folder, missing, deleted, set aside or hidden is not there for MCP: it is never listed, counted or found, and `get_file` answers "not found" for it, as for a file that does not exist.
- **"Never send" rules**: folders and tags marked in Settings › Privacy. A file in such a folder or carrying such a tag is not there for MCP, as above; such a tag is never named, not even in `list_tags` or as a near name. Applied in Go in the query, so pages and counts are right, and checked again on every answer before it leaves.
- **Thumbnails only**, never the original's bytes; at most 512 px.
- **Paths** are given relative to their library folder, under the folder's name (`Refs/cats/a.png`); the drive and the folders above are never sent. A file is named in a call by that path or by the reference a search gave.
- **The sent list**: every file an answer names is recorded in `sent_log` with producer `mcp`, the client's name from its `initialize` as host, and what was sent (`facts`, `tags`, `suggestions`, `description`, `palette`, `metadata`, `sources`, `note`, `thumbnail`). The viewer's info panel shows it per file.
- **The call log**: one line per call in `logs/mcp.jsonl` in the data folder (time, client, tool, arguments, how many files, result, milliseconds), rotated at 10 MB with ten kept, as the file log is ([0050](0050-one-gateway-for-file-operations.md)). Settings shows the latest calls.
- MCP's writes change only `library.db`; no file of the owner's is touched, so the file log gets no line from MCP.

The command line has none of these limits: it is the owner at a terminal.

### The SDK

`github.com/modelcontextprotocol/go-sdk`, the official Go SDK, kept by the MCP project with Google: v1.0 in 2025, v1.9.0 on 2026-11-17, supporting the protocol versions from 2024-11-05 to 2026-07-28. Licence: MIT for the code before the project's change of licence, Apache 2.0 for new contributions; both can ship with MIT code. It needs a row in `THIRD-PARTY-NOTICES.md` and `docs/build.md` with both licences, and its dependencies checked by `cmd/notices` (among them `github.com/google/jsonschema-go`, MIT; `github.com/yosida95/uritemplate/v3`, BSD-3-Clause; `github.com/golang-jwt/jwt/v5`, MIT; `github.com/segmentio/encoding`, MIT; `golang.org/x/oauth2`, BSD-3-Clause). Only tools are used: no resources, prompts, sampling or the SDK's HTTP transport.

### What earlier phases must not block

- The core has no dependency on Wails or a window.
- Queries and DTOs live in the core, not in the Wails services.
- The search bar's filter syntax is parsed in Go.
- One place decides the writer (the single-instance lock of 1a); the named pipe goes beside it.

## Alternatives considered

- **MCP doing everything the app does on the library except delete**, moving and renaming included: the owner narrowed it to the app's own data.
- **`rl` reading the databases itself**: see the table above.
- **An MCP server on a local port** (streamable HTTP): a listening socket with its own access control, reachable by any process and any browser page on the machine.
- **Flags on `reflib.exe`**: it has no console.

## Consequences

- A second executable; it holds no database code, so it cannot disagree with the app's version.
- MCP needs the app running; `rl mcp` starts it in the tray.
- The JSON shape is a public promise; changes are versioned.
- The MCP tools are tested against the privacy rules: never-send folders and tags, hidden and excluded files, the access levels, a tool switched off.
- Phase 7 builds the "never send" rules and the sent list, the first parts of [0016](0016-privacy-local-and-remote-producers.md).
- The program, server and pipe names follow the app's name; the client's settings change once when the name comes.

## Questions for the owner

1. **The tool list**: eight reads (`library_info`, `search`, `get_file`, `get_thumbnail`, `list_tags`, `get_tag`, `find_similar`, `list_suggestions`) and four writes (`add_tags`, `remove_tags`, `answer_suggestions`, `request_description`). Recommended: yes.
2. **Through the running app**, `rl mcp` a relay over a named pipe, nothing else opening the databases. Recommended: yes.
3. **When the app is not running**, `rl mcp` starts it in the tray. The alternative is to refuse with "Start reflib first". Recommended: start it, since MCP being on is the owner's consent.
4. **The command line through the app too**, dropping its own read-only path. Recommended: yes, one path; `rl` starts the app in the tray as for MCP.
5. **New tag names from an assistant**: refused, with the closest names, rather than created. Recommended: refused in the first set; the owner makes new tags.
6. **Descriptions**: read, and `request_description` to have the local model describe a file sooner; an assistant never writes a description or a note. Recommended: yes.
7. **Collections, saved views, duplicate and look-alike groups**: left out of the first set, even to read. Recommended: left out; read tools later if wanted.
8. **Paths relative to the library folder**, under its name. Recommended: yes.
9. **Hidden files and folders** are not there for MCP, as excluded ones. Recommended: yes.
10. **The note** on a file is readable through `get_file` (never-send rules apply). Recommended: yes.
11. **Keeping the records**: `sent_log` rows for 90 days, pruned by the cleanup job; `logs/mcp.jsonl` rotated at 10 MB, ten kept. Recommended: yes.
12. **Phase order**: MCP goes ahead before the app's name and icon, the name kept in one constant. Recommended: yes.
13. **The SDK**: the official Go SDK (MIT and Apache 2.0). Recommended: yes.
14. Open from before: is `rl ls` on a folder outside the library a plain listing, or refused? Recommended: refused, as now.
