# 0072: Extensions: the owner's local tools, called by hooks, shown in blocks the app draws

Status: Proposed (2026-12-08). The owner asked for extensions ("plugins") that automate the library, add producers (the first: find an image's source, online if need be) and add panels and commands; written by the owner first, safe enough for others' later. After weighing plugin runtimes the owner chose the small model: "What if we provided hook pattern? It would just do http calls, it can call local tools, we dont need to solve sandboxing or anything", with the UI drawn by the app from the design system and "a canvas type" for custom visuals. The full design is [docs/design/extensions.md](../design/extensions.md); this record holds the decision.

## Context

The app has one door for outside programs, the named pipe of `rl` and MCP ([0028](0028-command-line-and-mcp-server.md)): they ask, the app answers. Nothing outside can take part in the app's own work: a pass of the sources, a command on a selection, a part of the viewer. Every seam inside is compiled in: the source claims of `internal/sources`, the sequence finders, the stand-in adapters, the model runners.

Go cannot load code at run time on Windows (the `plugin` package is not built for it). A plugin system needs a runtime of its own: WebAssembly (wazero, Extism), an embedded JavaScript engine (goja, QuickJS), or a process per plugin. Each was weighed (the [design](../design/extensions.md#22-alternatives-considered-and-prior-art)): the sandboxed ones cost about 12,000 lines and a public API kept for good; the unsandboxed ones give a plugin every right the owner has, with nothing the app can see. Both are more than one concrete need (the source lookup) and the owner's own tools call for.

## Decision

### An extension is a tool of the owner's, on this machine, that the app calls

- **An extension** is a local HTTP service the owner runs, in any language, registered in Settings › Extensions by its address. The app **calls out** to it; the app opens no port and listens on nothing new.
- **Loopback only**: the address must be `127.0.0.1`, `::1` or `localhost`, checked as the owner's model server's is (`serve.OwnServer`, `ErrRemoteServer`). What the app sends never leaves the machine through the app.
- **The tool is trusted as `rl` is**: it is the owner's program. No sandbox, no permissions to grant. What it does with the internet is the tool's, as when the owner runs gallery-dl themselves ([0032](0032-no-reverse-lookup.md)). The tool may call back through `rl --json` for more than a call gives it.
- **A handshake**: `GET /extension` returns the tool's ID, version, protocol version, the hook points it serves, the places it fills, its commands and their labels in English and Czech. Read when registered and at each start.

### Hook points: the app calls the tool at fixed moments

| Hook point      | When                                                                                   | The tool answers                     | What the app does with it                                                       |
|-----------------|----------------------------------------------------------------------------------------|--------------------------------------|---------------------------------------------------------------------------------|
| `source.find`   | On demand (Find source on picked files); a background line per extension, off by default | Claims: site, post, artist, confidence | Kept in `extension_results`; read into the sources as producer `extension`      |
| `files.command` | The owner picks Extensions › *command* on a selection, a folder or the app            | A toast, tags, a search to open, a view | Tags as one step of undo named after the extension                             |
| `files.added`, `files.changed`, `tags.changed` | After the change, batched, at most every 2 seconds              | Nothing                              | —                                                                               |
| `view`, `action` | A place of the extension is shown; a button, form or hotspot is used                 | A view, or one of the action's replies | Drawn from the design system ([Blocks](#blocks-the-app-draws-the-tool-gives-data)) |

Later, by the same pattern: `tags.suggest` (raw tags as evidence for the merge) and `file.preview` (a stand-in image for a format the worker does not read).

The payloads are the public JSON shape ([0062](0062-the-public-json-shape.md)): a file, its tags, its sources, a selection. Paths are relative to the library folder as for MCP; the full path and the thumbnail are sent only when the owner ticks them for that extension.

### Blocks: the app draws, the tool gives data

An extension's UI is a **view**: a list of blocks the app draws with its own components. The tool sends no HTML, no styles, no colours.

- **Blocks**: heading, text (a small Markdown subset), fields, files (the app's own tiles; a click opens the viewer), tags (the app's chips), list, form (text, number, select, checkbox, switch, slider, tag picker, folder picker), actions (buttons), notice, progress, empty.
- **Pictures, in three levels**: `image` (PNG, JPEG, WebP or SVG, shown as an `<img>`, so an SVG runs nothing and loads nothing) with **hotspots** that are actions or files; `chart` (a spec drawn by the app's chart component in the system's colours); `canvas` (the tool's HTML and script in an `<iframe sandbox="allow-scripts">` with no network, reaching the app only through four messages). The canvas is the one stated exception to "every visual from the design system": the frame is the app's, the content the tool's.
- **Places**: a part of the viewer's info panel, a tool tab, a dialog after a command, the extension's own settings page; later a tag's panel and a face group's.
- **Actions** go back to the tool, which answers with a new view, a patch, close, a toast, tags to put on, claims, a search or file to open, or data for its canvas.

### What the app keeps for the owner

- **Results are kept**: `extension_results` holds each answer by file, extension, hook and the extension's version. A re-read of the sources keeps them (they are not among the producers `SaveSourceRead` replaces); a file is never asked twice for the same version; Ask again is the owner's.
- **Undo**: every write a reply asks for is one step of undo named after the extension, and marks its counts ([0046](0046-phase-3b-views-undo-export-and-update-path.md), [0051](0051-keep-the-last-count-recount-in-the-background.md)).
- **Never a file**: no hook point and no reply moves, renames, copies, writes or trashes a file of the owner's ([0033](0033-deleting-is-an-option-with-guards.md), [0050](0050-one-gateway-for-file-operations.md)).
- **Seen**: one Queue line per extension; every call in `logs/extensions.jsonl` (rotated at 10 MB, ten kept); what each file was given in Privacy › Sent ("given to extension …").
- **The switch-off rule**: three failed calls within a minute turn the extension off with a notice, as the worker's supervisor counts exits.

### What changes in other records when this is accepted

- [0032](0032-no-reverse-lookup.md): the app still ships no lookup code and sends nothing to identify an image; an extension of the owner's may look an image up, as a tool the owner runs.
- [0012](0012-evidence-and-merge-pipeline.md): the producer `extension`, rank 3, its confidence capped below a sidecar's.
- [0016](0016-privacy-local-and-remote-producers.md): an extension is a local producer whose tool the owner answers for; the Sent record names it.
- [0028](0028-command-line-and-mcp-server.md): extensions are a third way in, beside `rl` and MCP, and call back through `rl`.

## Alternatives considered

- **A plugin runtime in WebAssembly (wazero) or QuickJS on WebAssembly**, the Figma model: sandboxed, the network through the app; about 12,000 lines, a public API for good, a second language or toolchain. Kept in the design as the way on if others' plugins are ever wanted.
- **goja or Yaegi in the app**: no memory limit, or no sandbox at all.
- **A process per plugin, or an SDK over the pipe**: every right the owner has, and the app cannot call into it during its own work.
- **The app opening a local port for tools to call**: any process and any browser page on the machine could reach it ([0028](0028-command-line-and-mcp-server.md#alternatives-considered)).
- **The source lookup built into the app**: about half the size, but only for that one need.

## Consequences

- About 5,500 to 7,000 lines in six phases ([the design](../design/extensions.md#20-phases-and-sizes)); the first (the hooks, `source.find`, the Settings page) about 2,500 to 3,500.
- New design components before any code: the block frame, the image with hotspots, the chart, the canvas frame; boards for Settings › Extensions, the commands, the viewer part, the tool tab and the notices.
- The wire format and the blocks are a public promise with a version, held by golden files as the shape is.
- An extension the owner did not write is a program the owner installed: the app says so, and protects only what it controls (what it sends, what it writes, what it shows).

## Open for the owner

Listed in [the design](../design/extensions.md#21-decisions-left-to-the-owner): whether the never-send rules apply to extensions, whether the app keeps an extension's secrets, the background `source.find` line in the first version, pictures from an address in an image block, and the app starting a tool itself.
