# 0028: A command line and an MCP server over the same core

Status: Accepted. The owner set MCP's scope: "only allow for tagging, reading tags, reading descriptions, palettes etc ... not actual file movement or manipulation, only the stuff that is specific to our app", and how `smidja` and MCP differ ([smidja and MCP: one capabilities file](#smidja-and-mcp-one-capabilities-file)). Boards 105 and 106 ("Settings and system"), and 122 for `smidja restore`.

Diagram: [assistants and the command line](../diagrams/outside-programs.svg).

## Context

The owner wants a command line (`ls` listing files with their tags) and an MCP server so an AI assistant can work with the library. The Go core does not import Wails ([0019](0019-ui-to-app-communication.md)): every service in `internal/app` is a plain Go type over `app.Core`, and its methods take and return the DTOs of `internal/api`. Wails only binds them. So these are two more front ends over services that exist.

What MCP must reach is the app's own data: tags and their kinds, suggestions, review answers, descriptions, palettes, sources, metadata, vectors, thumbnails. Several of those live only in the running app: the vectors in their half-precision form in memory ([0047](0047-phase-4-fast-models.md) §5), the text encoder for search by meaning in the worker ([0059](0059-model-contracts-and-search-by-meaning.md) §4), the description model in `llama-server` under the governor ([0008](0008-two-tier-image-description.md)), and the count service that recounts after each write marks its areas ([0051](0051-keep-the-last-count-recount-in-the-background.md)).

## Decision

### One extra program

`smidja.exe`, a console program from the same Go module (`smidja-explorer.exe` is a window program and cannot write to a terminal cleanly). The MCP server is a mode of it: `smidja mcp`.

Extensions ([0072](0072-extensions-hooks-and-blocks.md)) are a third way in beside `smidja` and MCP: the app calls the owner's tool on loopback at fixed hook points, and the tool calls back through `smidja`, carrying the call ID (`SMIDJA_CALL`) so its writes are the extension's: `smidja` hands it on with each request, the app refuses an ID that names no hook call under way (and switching extensions on from within one), and a write with it is an undo step naming the extension and the call.

### smidja and MCP: one capabilities file

**`smidja` is the owner's command-line tool, like `curl` at a terminal; MCP is for assistants.** They are two surfaces over the same reads and writes, with different rules:

- **MCP** follows Settings › Assistants (MCP) and Privacy: the access level, each tool's switch, the never-send rules, the sent list and the call log ([Privacy](#privacy)). `smidja mcp`, the relay an assistant's client starts, is MCP: refused while MCP is off.
- **`smidja`'s own commands** are not governed by any of that: they work with MCP off, at any level, see what is never sent and leave nothing in the sent list. What the app does for safety whatever asks still holds: a write goes through the window's own library methods, names only files in the library and tags the library has, is one step of undo (the owner's, as from the window) and marks its counts; no command moves, renames, trashes, deletes or writes a file of the owner's; the pipe takes the current user only.

**What each surface may use is one file**, `internal/capabilities/capabilities.json`, embedded and checked when the package loads (a version, each operation once by a stable name, `read` or `write`, a line about it, and the surfaces that may use it with their own names there). MCP gets the agent's subset; `smidja` gets more, but only the operations that make sense at a terminal. Tests hold both to it: the MCP server's tools are exactly those given `mcp`, each reading or writing as declared, and a tool not given `mcp` is never put on the server; `smidja`'s commands are exactly those given `smidja`, `smidja help` lists each with its line from the file, and the app's command handler refuses any command not given `smidja`.

| Capability          | Access | MCP tool              | smidja command     |
|---------------------|--------|-----------------------|--------------------|
| library.info        | read   | `library_info`        |                    |
| status              | read   | `get_status`          | `status`           |
| files.list          | read   |                       | `ls`               |
| search              | read   | `search`              | `find`             |
| file.info           | read   | `get_file`            | `info`             |
| file.thumbnail      | read   | `get_thumbnail`       |                    |
| tags.list           | read   | `list_tags`           | `tags`             |
| tag.info            | read   | `get_tag`             |                    |
| similar             | read   | `find_similar`        | `similar`          |
| suggestions.list    | read   | `list_suggestions`    |                    |
| collections.list    | read   | `list_collections`    | `collections`      |
| tags.add            | write  | `add_tags`            | `tag add`          |
| tags.remove         | write  | `remove_tags`         | `tag rm`           |
| suggestions.answer  | write  | `answer_suggestions`  | `answer`           |
| description.request | write  | `request_description` | `describe`         |
| collections.add     | write  | `add_to_collection`   | `collection add`   |
| library.restore     | write  |                       | `restore`          |
| extensions.list     | read   |                       | `extensions list`  |
| extensions.on       | write  |                       | `extensions on`    |
| extensions.off      | write  |                       | `extensions off`   |
| extension.check     | read   |                       | `extension check`  |
| extension.pack      | read   |                       | `extension pack`   |
| extension.keygen    | read   |                       | `extension keygen` |

The file also names what an extension may call (its surface `extension`, among them `file.preview` and `sources.claim`, which neither of the two has; [0072](0072-extensions-hooks-and-blocks.md)). Left out of both: everything under [Not offered](#not-offered). Moving the owner's files to the recycle bin stays in the window, behind its switch ([0033](0033-deleting-is-an-option-with-guards.md)). A new operation for either surface is a row in the file first.

### Commands

| Command                                                                                                  | Does                                                                                                                                                                                                                                                                                                                                                                                      |
|----------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `smidja ls [folder]`                                                                                     | Lists a library folder as the browser shows it with no filter: its subfolders in the library, then its files in the folder's order. `-r` (the files below too), `--tags`, `--long` (kind, size, date), `--sort`. A folder outside the library is refused                                                                                                                                  |
| `smidja find <query>`                                                                                    | Search with the search bar's filter syntax; `--collection` keeps it to a collection, `-n` and `--offset` give a page                                                                                                                                                                                                                                                                      |
| `smidja info <file>`                                                                                     | Facts, tags with origin, description, palette, sources, note                                                                                                                                                                                                                                                                                                                              |
| `smidja tags [name]`                                                                                     | Tags with counts, `--kind` of one kind; with a name, the files carrying it                                                                                                                                                                                                                                                                                                                |
| `smidja similar <file>`                                                                                  | The closest images, `--by look`, `palette` or `layout`                                                                                                                                                                                                                                                                                                                                    |
| `smidja tag add`, `smidja tag rm`                                                                        | Adds or removes tags on files; several tags split by commas                                                                                                                                                                                                                                                                                                                               |
| `smidja status`                                                                                          | Background work: what runs, what is paused and why                                                                                                                                                                                                                                                                                                                                        |
| `smidja answer <tag> <file>...`                                                                          | Accepts a suggested tag on files, or with `--reject` rejects it                                                                                                                                                                                                                                                                                                                           |
| `smidja describe <file>...`                                                                              | Puts files first in the local description model's line                                                                                                                                                                                                                                                                                                                                    |
| `smidja collections [name]`, `smidja collection add <collection> <file>...`                              | The collections with their files; with a name, that collection's files. Puts files in a collection the owner made; a name it does not have is refused                                                                                                                                                                                                                                     |
| `smidja restore [copy]`                                                                                  | Lists the copies of the library; with a name or local time, sets that copy to be restored at the next start; `--cancel` clears it. Through the pipe when the app runs, else in the data folder; never starts the app ([0058](0058-release-installer-updates-and-languages.md), board 122)                                                                                                 |
| `smidja extensions list`, `smidja extensions on [id]`, `smidja extensions off [id]`                      | The extensions ([0072](0072-extensions-hooks-and-blocks.md)): each with its switch, whether its tool answers and its last failure; on and off switch one by its ID, or with none the switch for all                                                                                                                                                                                       |
| `smidja extension check <folder or address>`                                                             | For an extension's author, without the app: a folder's manifest checked as the app checks it on add; a tool at an address put through the conformance check (`internal/extensions/conform`) with generated data only; a folder with `--address` both, its served manifest held to the file. `--key`, else `SMIDJA_KEY`. Exit 1 when a check fails                                         |
| `smidja extension pack <folder> [--key <key file>] [--out <file>]`, `smidja extension keygen <key file>` | For an author, without the app (smidja-extensions' distribution.md §2, §3): the folder packed as `<id>-<version>.smidja-extension` (`.git` and `META` left out), `META/files.sha256` written and signed with the key, then checked as the app reads a package; keygen writes an Ed25519 key pair (the seed, and `.pub`, in base64) and prints the fingerprint. Neither writes over a file |

These are the capabilities the file gives `smidja` ([above](#smidja-and-mcp-one-capabilities-file)). Every command takes `--json` and prints the app's answer in the public shape of [0062](0062-the-public-json-shape.md), made from what the window shows. Plain output is one full path per line, first, with `--long` and `--tags` columns after it split by tabs, so it pipes into another command (`smidja find cat | smidja tag add pets -`). A write that reads its files from standard input passes over the folders `ls` lists. A shell hands on an argument without its quotes, so `find` puts them back around a phrase and around a name with a space (`search.Quoted`). Files and folders are named by path, relative ones from the current folder; IDs are internal. `smidja help` lists the commands.

Exit codes: 0 done; 1 failed (the app could not be reached, or failed); 2 wrong use, an unknown order or a tag name several kinds share; 3 assistants are off (`smidja mcp` only); 4 a file, folder or tag not in the library; 5 not available yet (no image similarity model for `similar`, a palette not read). They are the same with `--json`.

### MCP: the app's own data, never the owner's files

**MCP reads and tags; it never touches a file.** Its tools reach only what the app itself knows about the files of the library folders: tags, suggestions, descriptions, palettes, sources, metadata, similarity, thumbnails. No tool moves, copies, renames, deletes, trashes, restores, imports, exports, opens or writes a file of the owner's, and none changes the app's settings or its models.

This is held by construction, not by care:

- The MCP package, `internal/mcp`, holds the session, the tools and their checks, and reaches the library only through its own interface `mcp.Library`: one method per tool, the access, and the sent list. `app.Assistant` implements it over the core's reads and the same writes the window uses (`addTags`, `takeOff`, `settleSuggestion`, the describe line's `Now`). `internal/mcp` is never given `contracts.Files`, `contracts.Platform` or any other service.
- The linter (`depguard` in `.golangci.yml`, rule `assistants`) forbids `internal/mcp` to import `internal/platform`, `internal/transfer`, `internal/audit`, `internal/exchange`, `internal/index`, `internal/models`, `internal/app` and `os/exec`.
- A test lists the tools and fails when one is added without a row in the tables below, or a row names no tool.

#### Read tools

Each takes the library's search line where it filters, and pages of at most 100 files.

| Tool               | Answers                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Service under it                                                                          |
|--------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------|
| `library_info`     | The library folders by name with their counts; what is ready (vectors, descriptions, palettes, as shares of the files); the tag kinds; the MCP access level and the limits below; the app's version and the JSON shape's version                                                                                                                                                                                                                         | `LibraryAPI.Query`, `JobAPI.Describe`, counts                                             |
| `get_status`       | The library and its background work, as `smidja status` gives it: what runs, what is paused and why, each model's queue; so an assistant can tell why a description, a palette or similarity is not ready                                                                                                                                                                                                                                                | `JobAPI.Background`, `Status`                                                             |
| `search`           | Files matching a search line: words, phrases, `arm*`, `tag:` and the kind keys, `site:`, `batch:`, `kind:`, `color:`, `like:"…"` (by meaning), minus ([0045](0045-phase-3-merge-review-and-search.md), [0057](0057-colour-palette-and-search-by-colour.md), [0059](0059-model-contracts-and-search-by-meaning.md)); optional folder; sort; offset and limit. Each file: its reference, name, folder, kind, size, dates, width and height, confirmed tags | `LibraryAPI.Query`, `Rows`, `Matches`                                                     |
| `get_file`         | One file, with the parts asked for: `tags` (confirmed, with kind and whether by hand or accepted), `suggestions` (pending, with confidence and producer), `description`, `palette` (hex codes and shares), `metadata` (the viewer panel's parts), `sources` (site, post, artist, batch, sidecar), `note`, `sequence`, `group` (the other files shown as one with it, each with its role, as a video's subtitles)                                         | `LibraryAPI.Detail`, `FileMetadata`, `ReviewAPI.FileReview`, the palette and source reads |
| `get_thumbnail`    | The stored thumbnail as an image, 256 or 512 px on the long side; never the original, never a bigger one                                                                                                                                                                                                                                                                                                                                                 | the thumbnail store                                                                       |
| `list_tags`        | The vocabulary: name, kind, aliases, description, uses; filtered by kind, by a prefix, or by the files of a search line; paged                                                                                                                                                                                                                                                                                                                           | `TagAPI.Tags`, `Complete`, `InView`                                                       |
| `get_tag`          | One tag: kind, aliases, description, links, series and relations, uses, pending suggestions of it                                                                                                                                                                                                                                                                                                                                                        | `TagAPI.Related`, counts                                                                  |
| `find_similar`     | The files closest to a file, `by: "look"` (image vectors), `by: "palette"` or `by: "layout"` (where the lines and edges are)                                                                                                                                                                                                                                                                                                                             | `LookalikeAPI.FindSimilar`, the palette's "like this image's palette"                     |
| `list_suggestions` | Pending suggestions: for one tag, or for the files of a search line, with confidence; paged                                                                                                                                                                                                                                                                                                                                                              | `ReviewAPI.Groups`, `GroupFiles`                                                          |
| `list_collections` | The owner's collections, Favourites first, each with how many of its files the assistant may see; `search` takes a collection's name to search only its files                                                                                                                                                                                                                                                                                            | `CollectionAPI.Collections`, `Files`                                                      |

#### Write tools

Every write is one undo step in the app's history ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §3), named for MCP and the client, and marks its areas as any write does ([0051](0051-keep-the-last-count-recount-in-the-background.md)), so the window and the counts follow at once.

| Tool                  | Does                                                                                                                                                                                                             | Service under it              |
|-----------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------------------|
| `add_tags`            | Puts existing tags, by name or alias, on files. A name the library does not have is refused, with the closest names                                                                                              | `TagAPI.AddMany`              |
| `remove_tags`         | Takes confirmed tags off files; taking a tag off is not a delete                                                                                                                                                 | `TagAPI.TakeOff`              |
| `answer_suggestions`  | Accepts or rejects a suggested tag on files                                                                                                                                                                      | `ReviewAPI.Confirm`, `Reject` |
| `request_description` | Puts files first in the local describe line ([0008](0008-two-tier-image-description.md)); the description appears in `get_file` once made. Only while the describe line is switched on; nothing is sent anywhere | the describe backlog          |
| `add_to_collection`   | Puts files in a collection the owner made, by its name. A name the library does not have is refused, with the names there are; an assistant never makes, renames, reorders or empties a collection               | `CollectionAPI.Add`           |

#### Not offered

Moving, copying, renaming, deleting, trashing or restoring files; new folders, import from a folder, explode, export; opening a file or showing it in Explorer; writing a note, a description, a sidecar or any file; the tag manager's edits (new tags, renames, kinds, aliases, merges, deleting tags); making, renaming, reordering or emptying collections, and taking files out of them; saved views; duplicates and look-alike answers; undo and redo; settings, library folders, exclusions and rescans; models, roles, downloads and the GPU pack.

### How MCP reaches the library: through the running app

**`smidja mcp` is a relay; the MCP server runs inside the app.** The client starts `smidja mcp`; `smidja` connects to the app's local named pipe and copies bytes between its standard input and output and the pipe, nothing else. The app serves one MCP session per pipe connection with the official Go SDK over that stream, and runs each tool on the same services the window uses.

- **The pipe** is `\\.\pipe\` and the app's instance ID (made from the data folder, as the single-instance lock is), created by `internal/platform` with a DACL for the current user only and `PIPE_REJECT_REMOTE_CLIENTS`, with `golang.org/x/sys/windows`, already a dependency. A Unix socket in the data folder on Linux, behind the same `contracts.Platform` call. Nothing listens on the network.
- **The hello.** `smidja` reads the client's first line (its `initialize`), takes the client's name from it, and opens the connection with one line of its own, `{"mode":"mcp","client":…}`; the app answers `{"ok":true}` or a code. Then the bytes flow both ways untouched, the first line included.
- **When the app is not running**, `smidja mcp` starts `smidja-explorer.exe --tray` beside it ([0040](0040-the-app-keeps-running-in-the-tray.md)) and tries the pipe every 250 ms for up to 30 seconds. With MCP switched off, the app refuses the session (`mcp_off`), notes the attempt for Settings' banner and the call log: `smidja` writes why on its standard error and exits with code 3, and the client shows the server as failed. Exit codes as under [Commands](#commands).
- **Access is read on every call**, not once per session: switching to Off or a tool off takes effect at the next call of a connected client. `tools/list` gives only the tools allowed now, and a connected client is sent `tools/list_changed` when the level or a tool's switch changes; a tool called all the same is refused with its code and logged.
- **Nothing but the app opens `library.db`, `thumbs.db` or `vectors.db`.** The command line goes through the same pipe with its own small protocol, so there is one path, one writer, one version check: its hello is `{"mode":"cli"}`, then one request line (`instance.Request`: the command, the full paths, the flags) and one reply line (`{"shape":1,"data":…}` or `{"shape":1,"error":…}`), and the connection closes. `smidja` starts the app in the tray as for MCP. One exception, the uninstaller's helper `smidja-setup` ([0058](0058-release-installer-updates-and-languages.md)), opens `library.db` read only, after the app quit, for one setting, the models folder. The installer's helper also says `{"mode":"quit"}`: the app answers `{"ok":true,"pid":…}` and quits as the tray's Quit does.

Why not read `library.db` directly from `smidja`, read-only, as WAL allows:

|                          | Through the app                                                                      | `smidja` opens the databases                   |
|--------------------------|--------------------------------------------------------------------------------------|------------------------------------------------|
| Writes                   | One writer; the step, the marks and the events are in-process                        | A second writer, or writes relayed anyway      |
| Counts after a write     | Marked and recounted ([0051](0051-keep-the-last-count-recount-in-the-background.md)) | Not marked: the window's counts go stale       |
| Find similar             | The vectors already in memory                                                        | `smidja` loads 150,000 vectors per start       |
| Search by meaning        | The worker's text encoder                                                            | Unavailable                                    |
| Describe request         | The governor's describe line                                                         | Unavailable                                    |
| Privacy rules, sent list | One filter, one writer of `sent_log`                                                 | Copied into `smidja`; `sent_log` needs a write |
| Version                  | The app's own migrations                                                             | `smidja` must refuse a newer database          |

### Privacy

The MCP server counts as a remote producer ([0016](0016-privacy-local-and-remote-producers.md)): what it answers can leave the machine with the client.

- **Off until switched on**, in Settings › Assistants (MCP). The access levels are Off, Read only and Read and tag; each tool can also be switched off on its own. Go checks both on every call. Stored in the settings under `assistant.access` (the level and the tools off); set through `AssistantAPI`.
- **Library folders only.** A file outside them, in an excluded folder, missing, deleted, set aside or hidden is not there for MCP: it is never listed, counted or found, and `get_file` answers "not found" for it, as for a file that does not exist.
- **"Never send" rules**: folders and tags marked in Settings › Privacy. A file in such a folder or carrying such a tag is not there for MCP, as above; such a tag is never named, not even in `list_tags`, as a near name or as a character's series, and a search for it answers as for a tag the library lacks. A site or a sequence that only files not there for MCP have is answered the same way, as one no file has (`unknownSites`, `unknownSequences`), so a search never tells a site or a sequence of never-sent or hidden files apart from one the library lacks. Applied in Go in the query (`Query.NotUnder` and `NoTags`), so pages and counts are right, and checked again on every answer before it leaves. Stored under `privacy.neverSend`, folders by path (a folder not yet in the library keeps its rule), tags by ID; set through `PrivacyAPI`. A merge of a tag on the list (of two tags, of several, or with a change of the kind) puts the tag that stays on it before the merge, and the step's line says so; an undo of the merge brings the merged tag back with its rule and leaves the other on the list, so no undo keeps back fewer files than before; a redo puts the tag that stays on it again first. An other name of a tag on the list that is made a tag of its own ("This is a different tag") puts that tag on the list too, in the same step, whose line says so; an undo leaves the rule as it is. The rule of a folder follows it, or a folder above it, when the app renames it, moves it on one drive or to another, or undoes either; while the move runs it holds at both places, and a folder merged into one that was there has the rule on all of that one, since too much kept back is the safe side. A folder renamed or moved outside the app is not followed: Settings › Privacy shows its rule with "Not found" in place of the count. The count of files they keep back is worked out when Settings asks.
- **Thumbnails only**, never the original's bytes; at most 512 px.
- **Paths** are given relative to their library folder, under the folder's name (`Refs/cats/a.png`); the drive and the folders above are never sent. Of two library folders of one name the second is `Refs (2)` ([0062](0062-the-public-json-shape.md)). A file is named in a call by that path or by the reference a search gave.
- **The sent list**: every file an answer names is recorded in `sent_log` with producer `mcp`, the client's name from its `initialize` as host, and what was sent (`facts`, `tags`, `suggestions`, `description`, `palette`, `metadata`, `sources`, `note`, `sequence`, `group`, `thumbnail`); the other files of its group and the other steps of its sequence, which an answer names by path or file name, are recorded with `facts`. The viewer's info panel shows it per file.
- **The sent list is kept 90 days**: the cleanup job prunes older rows.
- **The call log**: one line per call in `logs/mcp.jsonl` in the data folder (time, client, tool, arguments, how many files, result as a code with its values, milliseconds), rotated at 10 MB with ten kept (`mcp.1.jsonl` to `mcp.9.jsonl`), as the file log is ([0050](0050-one-gateway-for-file-operations.md)). Settings shows the latest 20 calls. A refused session is a line too.
- **While MCP is on**, the tray's menu has a line naming the program connected, which opens Settings › Assistants, and the section list marks Assistants "On".
- MCP's writes change only `library.db`; no file of the owner's is touched, so the file log gets no line from MCP.

The command line has none of these limits: it is the owner at a terminal ([smidja and MCP](#smidja-and-mcp-one-capabilities-file)). Its commands run on the assistant's reads and writes (`app.CommandLine` over `app.Assistant` in the owner's scope), so a write names only files in the library and tags the library has (an unknown name is refused with the closest names) and is one step of undo, the owner's, as from the window; but no access level, tool switch or never-send rule applies, nothing goes into the sent list, hidden files are shown as the browser shows them, and paths are full (`fullPath`). No command touches a file of the owner's.

### The SDK

`github.com/modelcontextprotocol/go-sdk`, the official Go SDK, kept by the MCP project with Google (v1.9.0, pinned). Licence: MIT for the code before the project's change of licence, Apache 2.0 for new contributions; both can ship with MIT code. It and its dependencies have their rows in `THIRD-PARTY-NOTICES.md` and `docs/build.md`. Only tools are used: no resources, prompts, sampling or the SDK's HTTP transport.

### What the core keeps for it

- The core has no dependency on Wails or a window.
- Queries and DTOs live in the core, not in the Wails services.
- The search bar's filter syntax is parsed in Go.
- One place decides the writer (the single-instance lock); the named pipe goes beside it.

## Alternatives considered

- **MCP doing everything the app does on the library except delete**, moving and renaming included: the owner narrowed it to the app's own data.
- **`smidja` reading the databases itself**: see the table above.
- **An MCP server on a local port** (streamable HTTP): a listening socket with its own access control, reachable by any process and any browser page on the machine.
- **Flags on `smidja-explorer.exe`**: it has no console.

## Consequences

- A second executable; it holds no database code, so it cannot disagree with the app's version.
- MCP needs the app running; `smidja mcp` starts it in the tray.
- The JSON shape is a public promise; changes are versioned.
- The MCP tools are tested against the privacy rules: never-send folders and tags, hidden and excluded files, the access levels, a tool switched off.
- The "never send" rules and the sent list are the parts of [0016](0016-privacy-local-and-remote-producers.md) in use.
- The pipe keeps the app's short name `reflib` (`instance.Name`), so a client's settings stay valid across versions.

## Decided

The owner's answers, each as recommended:

1. **The tool list**: the reads and writes of the tables above, no more.
2. **Through the running app**: `smidja mcp` is a relay over the named pipe; nothing else opens the databases.
3. **When the app is not running**, `smidja mcp` starts it in the tray; MCP being on is the owner's consent.
4. **The command line goes through the app too**, one path; `smidja` starts the app in the tray as for MCP.
5. **New tag names from an assistant are refused**, with the closest names; the owner makes new tags.
6. **Descriptions** are read, and `request_description` has the local model describe a file sooner; an assistant never writes a description or a note.
7. **Collections are read, and files put in them; saved views, duplicate and look-alike groups** are left out, even to read. Only the owner makes a collection.
8. **Paths are relative to the library folder**, under its name.
9. **Hidden files and folders** are not there for MCP, as excluded ones.
10. **The note** is readable through `get_file`; the never-send rules apply.
11. **Keeping the records**: `sent_log` rows for 90 days, pruned by the cleanup job; `logs/mcp.jsonl` rotated at 10 MB, ten kept.
12. **The SDK**: the official Go SDK (MIT and Apache 2.0).
13. **`smidja ls` on a folder outside the library** is refused.
14. **`smidja` does not follow MCP's settings**: it is the owner's command-line tool, MCP is for assistants; one capabilities file says what each may use, `smidja` more than MCP but not everything; Settings › Assistants (MCP) says so in one line (board 105).
