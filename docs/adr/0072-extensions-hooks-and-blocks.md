# 0072: Extensions: the owner's local tools, called by hooks, shown in blocks the app draws

Status: Accepted (the owner, 2026-12-10). The marketplace's sources are [0076](0076-the-marketplaces-sources.md); the first extension is the dead-link checker, in its own repository of the family's extensions (`smidja-explorer-extensions`), running in Docker. The owner asked for extensions ("plugins") that automate the library, add producers (the first: find an image's source, online if need be) and add panels and commands; written by the owner first, safe enough for others' later. After weighing plugin runtimes the owner chose the small model: "What if we provided hook pattern? It would just do http calls, it can call local tools, we dont need to solve sandboxing or anything", with the UI drawn by the app from the design system and "a canvas type" for custom visuals. The full design is [docs/design/extensions.md](../design/extensions.md); this record holds the decision.

Diagram: [how the app calls a tool](../diagrams/extensions.svg).

## Context

The app has one door for outside programs, the named pipe of `smidja` and MCP ([0028](0028-command-line-and-mcp-server.md)): they ask, the app answers. Nothing outside can take part in the app's own work: a pass of the sources, a command on a selection, a part of the viewer. Every seam inside is compiled in: the source claims of `internal/sources`, the sequence finders, the stand-in adapters, the model runners.

Go cannot load code at run time on Windows (the `plugin` package is not built for it). A plugin system needs a runtime of its own: WebAssembly (wazero, Extism), an embedded JavaScript engine (goja, QuickJS), or a process per plugin. Each was weighed (the [design](../design/extensions.md#22-alternatives-considered-and-prior-art)): the sandboxed ones cost about 12,000 lines and a public API kept for good; the unsandboxed ones give a plugin every right the owner has, with nothing the app can see. Both are more than one concrete need (the source lookup) and the owner's own tools call for.

## Decision

### An extension is a tool of the owner's, on this machine, that the app calls

- **An extension** is a local HTTP service the owner runs, in any language, registered in the Extensions tab by its address. The app **calls out** to it; the app opens no port and listens on nothing new.
- **Loopback only**: the address must be `127.0.0.1`, `::1` or `localhost`, checked as the owner's model server's is (`internal/loopback`). What the app sends never leaves the machine through the app.
- **The tool is trusted as `smidja` is**: it is the owner's program, with no sandbox. The app controls what it gives the tool and what it takes back ([permissions](#permissions-what-the-app-gives-and-what-it-takes-from-the-tool)). What the tool does with the internet is the tool's, as when the owner runs gallery-dl themselves ([0032](0032-no-reverse-lookup.md)). The tool may call back through `smidja --json` for more than a call gives it.
- **A handshake**: `GET /extension` returns the tool's manifest: its ID, version, protocol version, the hook points it serves, the places it fills, its commands and their labels in English and Czech. Read when registered and at each start.

### An extension is trusted, as a plugin of an IDE is

An extension's tool runs as the owner, with the owner's rights, like a plugin of IntelliJ IDEA or an extension of VS Code: no sandbox. Its safety comes from where it came from, the owner's consent and a quick way to switch it off, not from a wall:

- **The first add** shows a notice: an extension is a program that runs as you; add only ones you trust. The command it would start, the hosts it says it contacts and its permissions are shown with it.
- **Changes**: the SHA-256 of the manifest and of the program `run` starts are kept (for `node` and `python` every file of the folder and what the links in it lead to, for `command` its program and the files its arguments name that lie in the folder); a change turns the extension off until the owner agrees again. Those of the version an update replaces are remembered beside it, so Go back to a version whose files changed meanwhile, or of which nothing is remembered, leaves the extension off until the owner agrees again.
- **Limits**: a started tool runs in a Windows job object (behind `contracts.Platform`): a cap on its memory and processes, every process it started ended with it.
- **One switch for all**: Settings › Extensions › Extensions on; `smidja extensions off` too. Off, no tool is started or called and no place is shown.
- **Start without extensions**: when the app ended during a call of an extension, the next start offers to start with extensions switched off, naming the one that was being called. Errors and crashes are logged by extension.

A sandbox (AppContainer, over standard input and output, a single `.exe`, the network only when granted) is kept as a later trust level for extensions from others ([Alternatives](#alternatives-considered)); the protocol leaves room for it.

### An extension is defined by one manifest file

- **`extension.json`**, checked by the explorer profile's schema (smidja-extensions' `schema/explorer-1.json`, copied into [internal/extensions/schema](../../internal/extensions/schema/SOURCE)): the name and about in English and Czech (or keys into `locales/en.json` and `locales/cs.json`, as VS Code's `package.nls.json`), its **icon**, an icon of the design system by name or a picture of its own in the package (SVG or PNG, square, at most 64 KiB, signed with its other files, checked by the app and drawn as an image, falling back to the named icon), the **permissions** it asks for, the hosts it says it contacts (shown, never enforced), the hook points, commands, places and canvas components, and how to start the tool (`run`) or where it already listens (`address`). The manifest the tool serves must match it: the same ID, no permission the file does not ask for.
- **Three forms**: a **folder** of the owner's (developing one: left where it is; a changed manifest or program turns it off until the owner agrees again); an **archive** `.smidja-extension`, a zip of such a folder (sharing: unpacked into the data folder's `extensions\<id>\<version>\`, its SHA-256 kept); an **address** only (a tool the owner runs elsewhere).
- **The tool runs on a runtime the manifest names**: `exe` (a program per system, recommended for sharing), `node`, `python`, `command`, `docker`; with `requires` for its version. Go is not a runtime: a Go tool ships as an `exe`. Optional kits (TypeScript first, Python and Go after) give types made from the schema, a small server and builders of blocks; none is needed.
- **Checked, never installed**: the app checks the runtime and its version and the programs in `needs` before anything starts, and says what is missing with a download page from its own table; the tool reports its own missing packages when it starts (`unavailable` with `needs`). The app never runs `npm install` or `pip install`. The one thing it fetches is a docker tool's image, pinned by its digest and agreed to with the command: Docker pulls it before the tool's first start when the engine lacks it.
- **One schema** for the manifest, the `locales` files and every message: named by `$schema` so editors complete and check a manifest, published on the site per protocol version, embedded in the app to validate each manifest and reply, and held by the tests; Go then checks what a schema cannot (references between fields, files present, keys translated), and `smidja extension check` reports the same to an author.
- **Started by the app** when `run` says how: windowless through the worker's way of starting a program, a free port and the caller's key handed in (`{port}`, `SMIDJA_PORT`, `SMIDJA_KEY`), ended with the app and after an idle time, its output in `logs\extensions\<id>.log`. **Nothing starts before the owner has seen the command and agreed**; a changed program or manifest on disk turns the extension off until the owner agrees again.

### Permissions: what the app gives, and what it takes from the tool

The manifest asks, the owner grants all, some or none when adding it, and Go checks the grant at every call, so a permission taken back takes effect at once. A permission not granted leaves its part out of the request, or refuses the write with `denied`.

- **Given**: `file.facts` (always: the public file shape, its path relative to its library folder), `file.md5`, `file.sources`, `file.metadata`, `file.location` (apart, as it is sensitive), `file.description`, `file.note`, `file.thumbnail` (512 px), `file.preview` (2048 px), `file.path` (the full path, the tool reads the file itself), `library.read` (search, tags, similar, for a canvas), later `file.bytes` (the original, in a multipart request, with a warning).
- **Taken**: `sources.claim`, `tags.add` and `tags.remove` (tags the library has, one step of undo), later `tags.suggest` (evidence for the merge) and `files.create` (a new file beside the original through `Files.CreateNew` and the file log, never over one).
- **Shown and told**: `ui.viewer`, `ui.tab`, `ui.command`, `ui.settings`, `events.files`, `events.tags`.
- **Scope**: every library folder or those the owner picks; the never-send rules of Settings › Privacy applied unless the owner turns them off for that extension (that switch is not built yet, so they always apply), to its events as to what it is given; a file the window hides as NSFW is held back too, whatever those rules say, as for the assistants ([ADR 0079](0079-files-and-folders-marked-nsfw.md)). Folders named of which none is a library folder any more are no folder, not every one.
- **What permissions are**: the owner's consent and a record of what the app gave; a limit on mistakes. They are not a wall against a hostile tool, which runs as the owner and could read the disk or use `smidja` itself ([trusted](#an-extension-is-trusted-as-a-plugin-of-an-ide-is)).

### Hook points: the app calls the tool at fixed moments

| Hook point      | When                                                                                   | The tool answers                     | What the app does with it                                                       |
|-----------------|----------------------------------------------------------------------------------------|--------------------------------------|---------------------------------------------------------------------------------|
| `source.find`   | On demand (Find source on picked files); a background line per extension, off by default | Claims: site, post, artist, confidence | Kept in `extension_results`; read into the sources as producer `extension`      |
| `files.command` | The owner picks Extensions › *command* on a selection, a folder or the app            | A toast, tags, a search to open, a view | Tags as one step of undo named after the extension                             |
| Events: `files.added`, `files.changed`, `files.moved`, `files.removed`, `tags.changed`, `vocabulary.changed` | After the change has committed, batched at most every 2 seconds, numbered so a tool sees a gap | Nothing | —; a tool reads what it needs through `smidja` |
| `view`, `action` | A place of the extension is shown; a button, form or hotspot is used                 | A view, or one of the action's replies | Drawn from the design system ([Blocks](#blocks-the-app-draws-the-tool-gives-data)) |
| `canvas.call`   | A canvas component asks its tool through the bridge                                   | Any JSON for the component            | Handed to the component                                                         |

Also by this pattern: `file.preview`, asked in the background for the picture of a file whose format the app does not read. The app keeps the picture, so nothing waits for the tool and all of it stays when the extension is switched off; removing the extension takes its formats and pictures away. Its formats go into the app's one registry, which never gives an extension a format the app reads ([0056](0056-stand-in-images-for-more-formats.md)). Later: `tags.suggest` (raw tags as evidence for the merge), and the places `tag.view` and `faces.view`. Each hook point is designed in [the hook points](../design/extensions/hooks.md). No hook point lets a tool hold back or change a file operation or the owner's write: a tool reacts after, by an event, and may answer with a write of its own.

The payloads are the public JSON shape ([0062](0062-the-public-json-shape.md)): a file, its tags, its sources, a selection. Paths are relative to the library folder as for MCP; everything more is sent only as the extension's permissions allow. A command may name a hook point (`"hook": "source.find"`), which the app then runs on the picked files with its own Queue line.

### Blocks: the app draws, the tool gives data

An extension's UI is a **view**: a list of blocks the app draws with its own components. The tool sends no HTML, no styles, no colours.

- **Blocks**, each one design-system component ([the components](../design/extensions/components.md)): text (`heading`, `text` with a small Markdown subset, `snippet`); facts and states (`fields`, `facts`, `status`, `notice`, `progress`, `empty`); the library's things (`files`, the app's own tiles; `tags`, its chips; `swatches`); lists (`list`, `table` with sorting and ticks); input (`form` with eleven field kinds checked in Go, `actions`); grouping one level deep (`section`, `card`). A new block is added by the app, design system first, never by an extension; an unknown type is drawn as "needs a newer smidja explorer".
- **Pictures, in three levels**: `image` (PNG, JPEG, WebP or SVG, shown as an `<img>`, so an SVG runs nothing and loads nothing) with **hotspots** that are actions or files; `chart` (a spec drawn by the app's chart component in the system's colours); `canvas`, a **component** of the extension's own (an HTML entry and its files, declared in the manifest, served from its folder) in an `<iframe sandbox="allow-scripts">` with no network. The canvas is the one stated exception to "every visual from the design system": the frame is the app's, the content the tool's.
- **The bridge**: a canvas component reaches the app only by messages, each checked against the extension's permissions and logged: `call` (the app's API: thumbnails as Blobs, search, tags, writes as steps of undo), `tool` (its own tool's `canvas.call`, which may call any service), `action`, `open`, `resize`, `toast`, and events to it (`data`, `theme`, `selection`). A canvas never calls the internet itself: its requests would leave no record, and a sandboxed frame's opaque origin is refused by most services anyway.
- **The frame kept closed**, in three layers, so a component reaches no address of its own, not even with one request: the frame's own policy (`default-src 'none'`, its folder alone for scripts, styles, pictures and fonts, `connect-src 'none'`, `sandbox allow-scripts`); the app's page's policy, `frame-src <origin>/ext/` and `object-src 'none'` on the page and its assets (every answer but the byte routes'), so a frame that sends itself elsewhere (location, a link, a refresh, a form) is refused by the web view before the request, as a frame's own navigation is held to its parent's `frame-src`; and the web view itself kept off the network (`--proxy-server` to a loopback port with nothing behind it, WebRTC's UDP only through a proxy), which the window never needs: the page and its routes come from the asset server, the dev server is on loopback, and everything that leaves the computer goes from Go. The shell does not cancel WebView2's frame navigations: Wails keeps the web view to itself. The live check `frame` (`wails3 task livecheck:frame`) is made to prove it in the built app, and cannot pass yet, as a component's own files do not load there ([the plan](../plan.md#not-doing-or-later)): a component of separate files that reaches its tool through the bridge, then tries every way out towards a trap its tool opens, which must see nothing.
- **The extension's mark**: its own picture or the system icon it names, through the system's ExtensionIcon, only where the extension as a whole is named (the list, the reviews, its page, a frame's head, the catalogue); its commands, menus and the icons inside its views stay the system's.
- **Places**: a part of the viewer's info panel, a tool tab, a dialog after a command, the extension's own settings page; later a tag's panel and a face group's.
- **Actions** go back to the tool, which answers with a new view, a patch, close, a toast, tags to put on, claims, a search or file to open, or data for its canvas.

### What the app keeps for the owner

- **Results are kept**: `extension_results` holds each answer by file, extension, hook and the extension's version. A re-read of the sources keeps them (they are not among the producers `SaveSourceRead` replaces); the background line never asks about a file again, whatever the extension's version; Ask again is the owner's.
- **Undo**: every write a reply asks for is one step of undo named after the extension, and marks its counts ([0046](0046-phase-3b-views-undo-export-and-update-path.md), [0051](0051-keep-the-last-count-recount-in-the-background.md)).
- **Never a file**: no hook point and no reply moves, renames, copies, writes or trashes a file of the owner's ([0033](0033-deleting-is-an-option-with-guards.md), [0050](0050-one-gateway-for-file-operations.md)).
- **Seen**: one Queue line per extension; every call, and every call of a canvas through the bridge, in `logs/extensions.jsonl` (rotated at 10 MB, ten kept); what each file was given, by permission, in Privacy › Sent ("given to extension …").
- **The switch-off rule**: three failed calls within a minute turn the extension off with a notice, as the worker's supervisor counts exits. However an extension goes off (the owner's switch, failures, a changed file or command), the same happens: its row is off first, then its commands end, its tool stops and its views go.
- **No version starts from an old row**: while a version is swapped or an extension removed, its tool does not start; a call waits, then goes by the row as it is then. A start checks the manifest file, the runtime, the programs the manifest needs and the command, each time.

### What it changes in other records

- [0032](0032-no-reverse-lookup.md): the app still ships no lookup code and sends nothing to identify an image; an extension of the owner's may look an image up, as a tool the owner runs.
- [0012](0012-evidence-and-merge-pipeline.md): the producer `extension`, rank 3, its confidence capped below a sidecar's.
- [0016](0016-privacy-local-and-remote-producers.md): an extension is a local producer whose tool the owner answers for; the Sent record names it.
- [0028](0028-command-line-and-mcp-server.md): extensions are a third way in, beside `smidja` and MCP, and call back through `smidja`.

## Alternatives considered

- **A plugin runtime in WebAssembly (wazero) or QuickJS on WebAssembly**, the Figma model: sandboxed, the network through the app; about 12,000 lines, a public API for good, a second language or toolchain. Kept in the design as the way on if others' plugins are ever wanted.
- **A sandboxed tool in an AppContainer**: files, network and registry closed unless granted; about 1,000 to 1,500 lines in `internal/platform/windows`. Loopback into a container is blocked without an administrator's exemption, so it would speak the same JSON over standard input and output; interpreters need their folders opened to it, so a single `.exe` suits it; `file.path` means nothing there and the permissions become a wall. Set aside for now: the owner's own tools need no wall, and IDEs, Obsidian and Lightroom do without one. Kept as a later trust level if extensions from others are shared.
- **goja or Yaegi in the app**: no memory limit, or no sandbox at all.
- **A process per plugin, or an SDK over the pipe**: every right the owner has, and the app cannot call into it during its own work.
- **The app opening a local port for tools to call**: any process and any browser page on the machine could reach it ([0028](0028-command-line-and-mcp-server.md#alternatives-considered)).
- **The source lookup built into the app**: about half the size, but only for that one need.

## Consequences

- A sample extension, Source lookup, shows every part (smidja-extensions, `samples/explorer/source-lookup/`); its replies are checked against the schema.
- The block frame, the image with hotspots, the chart, the canvas frame and the permission list are components of the design system, like every block.
- The wire format and the blocks are a public promise with a version, held by golden files as the shape is.
- An extension the owner did not write is a program the owner installed: the app says so, and protects only what it controls (what it sends, what it writes, what it shows).

## Decided

The questions of [the design](../design/extensions.md#21-decisions-left-to-the-owner) take their recommendations (the owner, 2026-12-10): the never-send rules of Settings › Privacy apply to extensions, with a switch per extension; `file.bytes`, once built, sends up to 256 MiB, one file a call; the app keeps no secrets of an extension; the background `source.find` line comes after the on-demand one; an image block never loads a picture from an address; the app starts a tool after the owner has seen its command, and never installs a package or a runtime; Docker is a runtime, as the first extension, the dead-link checker, runs in a container, started with its port on 127.0.0.1 only, no privileges and no mounts; `files.create` waits for its boards; there is never a "before" hook; events are not kept across a quit; a canvas never reaches the network; `smidja` carries the call ID.
