# Agent guide

A Windows file explorer and reference-image library (about 150,000 images). Go core, Wails v3 shell, Preact UI, Zig worker. `CLAUDE.md` is a link to this file.

## Where things are

| Path | Holds |
|---|---|
| `docs/plan.md`, `docs/phases.md` | What is open, phase by phase; done phases point to their ADRs |
| `docs/failure-paths.md` | What the code does when a file, the worker, the app or the disk fails, with the tests |
| `docs/adr/` | Decision records; `README.md` is the index |
| `docs/build.md` | Toolchains, dependencies, the build steps, what is on disk at run time |
| `docs/models.md` | Every model the app can download, by purpose: what it is, its files with addresses and SHA-256, licences, how to get them by hand; written by `cmd/modeldocs`, never by hand |
| `internal/contracts/` | Shared structs and interfaces; standard library only |
| `internal/conv/` | The small generic helpers the standard library lacks, shared by the stores and the app: `Map`, IDs as plain numbers and back (`Plain`, `Typed`), `Set`, `PageOf`; standard library only |
| `internal/suite/` | `suite.Run`: runs a shared test suite (`libtest`, `thumbtest`, `vectest`, `filestest`) over one implementation, in order of name |
| `internal/api/` | The UI call surface: DTOs, events, service interfaces |
| `internal/library/` | `sqlitelib/`: `library.db`, the `Library` interface over SQLite with Bun, schema in `migrations/`; `memlib/`: in memory, for tests; `libtest/`: the tests both run, with the table of every write and the areas it marks (`changes.go`); `changes/`: the sequence of the writes and the marks both tell (ADR 0051) |
| `internal/sqlitedb/` | How each of the three database files is opened and migrated; `dbtest/`: the tests every schema must pass; `OpenEmbedded` (`embedded.go`): a database a file of the owner's carries (`.clip`'s), opened from its bytes in memory, read only and defensive (ADR 0056) |
| `internal/thumbs/` | `ThumbStore` in memory; `sqlitethumbs/`: `thumbs.db` and its `migrations/`; `thumbtest/`: the tests both run |
| `internal/vectors/` | `VectorStore`, the half-precision form in memory and find similar's exact scan over it (`similar.go`, ADR 0047 §5); `sqlitevec/`: `vectors.db` and its `migrations/`, also opened as `textvectors.db` for the descriptions' vectors (ADR 0027); `vectest/`: the tests both run |
| `internal/standin/` | Stand-in images for formats the worker does not decode (ADR 0056): the registry of adapters by extension (`For`, `Extensions`, `Extract`, which catches a panic), the bounded reader, the JPEG splice (orientation as EXIF, the Adobe RGB profile in `profiles/`, CC0), the TIFF walker, and the adapters: camera raw (`Raw`: TIFF-based makes, CR3, RAF), PSD and PSB (`PSD`: the merged image decoded row by row and box-sampled, `merged.go`, `colour.go`; else the thumbnail resource), Clip Studio Paint (`Clip`: the `CanvasPreview` of its SQLite chunk through `sqlitedb.OpenEmbedded`, the only import from this module); the encoder of a stand-in drawn in Go (`encode.go`); every offset checked, fuzzed. The files in the data folder's `standins\` and the sweep per adapter version are `internal/app/standins.go`, `standinsweep.go` |
| `internal/palette/` | Each image's colour palette from its decoded thumbnail (median cut and k-means in OKLab, deterministic, `Version`), hex codes, the cells a colour is filed in, and the tests of a colour and of a palette like another (ADR 0057); pure. The job and its service are `internal/app/palettes.go`, `paletteapi.go` |
| `internal/phash/` | The perceptual hash from the worker's 32 by 32 grey image; its definition never changes |
| `internal/metadata/` | Sorts the embedded metadata the probe stored (EXIF, XMP, IPTC, PNG text) into the parts of the viewer's panel, with codes for the well-known fields |
| `internal/dupes/` | Duplicate groups: exact by size and MD5, near by the perceptual hash within `NearDistance` bits, found by multi-index hashing on four 16-bit bands; kept between calls by `Finder`, an answer grouping again only its part; the copy suggested to keep (ADR 0043) |
| `internal/lookalike/` | Look-alike groups by the embedding (ADR 0047 §7): seeded k-means cells, 10 nearest neighbours in the 3 nearest cells, mutual pairs at τ, groups named by their medoid, split when too large or loose, the owner's "Not alike" heeded; the incremental `State`; the `Grouping` Tighter and the answers redo only their part of; pure. The job and its service are `internal/app/lookalike*.go` |
| `internal/tagalike/` | The tag manager's possible duplicates: names alike once folded, an alias that is another tag's name, one edit apart (deletion neighbourhoods), the same name in two kinds (ADR 0045 §9) |
| `internal/sites/` | The curated site list (`sites.json`, built in): hosts and file-name patterns with test names; `Match` turns a recorded origin and a name into a site, post and artist (ADR 0043) |
| `internal/sources/` | Where a file came from, read from local records (ADR 0043): the recorded origin, the name through `sites`, sidecar files (`.txt`, `.json`, `.yaml`), and the batches by a 10-minute gap |
| `internal/search/` | The search syntax: words, phrases, `arm*`, `tag:` and the kind keys (`TagKind`, the one table of them, also read by the tag field), `site:`, `batch:`, `kind:` and minus; turns a typed line into one FTS5 match value and query filters, and finds the excerpt that matched (ADR 0045) |
| `internal/tagkey/` | The key of a name: NFKC and lower case (`Fold`, shared with search), and an alias's key with `_` as a space and a leading `#` off (`Alias`); the namespaces a raw tag may carry and their kinds (`NamespaceKind`, `SplitNamespace`), shared by search, merge and sources |
| `internal/mcp/` | The MCP server (ADR 0028): one session per pipe connection over the official Go SDK, the twelve tools of the ADR's tables and nothing else, the access and each tool's switch checked at every call, the call log's lines and the sent list's; reaches the library only through `mcp.Library`, which `internal/app/assistant*.go` implements (the scope and the never-send rules: `assistantscope.go`); never `Files` or `Platform`, held by depguard. The call log file is `internal/app/logfile.go`, the services `assistants.go` and `privacy.go`, the pipe's serving the shell's `assistants.go` |
| `internal/instance/` | Names one copy of the app after its data folder: the single-instance lock, the pipe's name, the hello on the pipe, the program names; standard library only, shared by the app and `rl` |
| `internal/meaning/` | Search by meaning (ADR 0059 §4): sources that each rank the files for a sentence (`Source`; the image-space source of phase 4d, the descriptions' of phase 5), joined by reciprocal rank fusion |
| `internal/merge/` | The merge of a file's evidence into suggestions and review items: trust per producer, noisy-OR capped per rank, unsure items, conflicts, new names; pure and deterministic (ADR 0045) |
| `internal/classify/` | The classifier: a rule per tag (phrase, centroid, linear) fitted in Go on stored vectors, the media's softmax, Platt calibration, the evidence it writes; pure. `classtest/`: the generated vectors and the precision and recall the starting values were chosen by (ADR 0044, 0047 §8) |
| `internal/tagcompare/` | The comparison of two taggers on the owner's answers (ADR 0047 §3, board 47): the sample, what each would have suggested through the merge, the score per kind; pure |
| `internal/tokenize/` | Text into SigLIP 2's token IDs with the model's own SentencePiece file, held to golden IDs (ADR 0047 §2) |
| `internal/exchange/` | The export's file: JSON Lines with a versioned header, its reader and writer (ADR 0046 §4); the export writes it through `Files.CreateNew` (ADR 0050) |
| `internal/audit/` | The file log (ADR 0050): `audit.Wrap` records every change to the owner's files in `logs/files.jsonl` before and after it, refusing the change when it cannot; reads as the setting says; rotation at 10 MB, ten kept. The shell wraps `Files` once (`gateway.go`) |
| `internal/index/` | The scanner: lists a folder, walks a library folder, gathers what a watch reports (`watch.go`) |
| `internal/transfer/` | Copy and move (board 23): one at a time, the clash question, progress, failures |
| `internal/worker/` | Starts `rlworker.exe` and speaks the protocol to it; the supervisor replays the runtime and the models after a restart and counts exits per model; `process.go`: starts `llama-server` beside it (ADR 0059); `workertest/`: the scripted fake worker the tests start |
| `internal/models/` | The worker runners `WorkerTagger` and `WorkerEmbedder`, made from a catalogue entry (ADR 0047 §15); the server runners `ServerCaptioner` and `ServerEmbedder` on a `ModelServer`, `LlamaServer` (run by the app) or `OwnServer` (the owner's), the entry's `server` part, and `HoldServer`, the governor's hold (ADR 0059 §2); the models folder's own part files (`part.go`: downloads, the pack, the write probe), outside the gateway (ADR 0050 §6); `modeltest/`: the fakes, the fake model server and fake `llama-server`, and the conformance tests every tagger, embedder, captioner and model server runs |
| `internal/platform/` | OS-specific operations behind `contracts.Platform` (the machine) and `contracts.Files` (the owner's files, ADR 0050): `*_windows.go`, `other.go`, `files.go`; `fake.go` (`Fake`, both, on the real disk), `fakefiles.go` (`FakeFiles`, in memory, every call recorded with its actor); `filestest/`: the tests every `Files` runs |
| `internal/ownfiles/` | Copies the app's own files: the databases of the data folder, and in the tools the build's and scratch folders' files; never a file of the owner's |
| `internal/notices/` | `licences.json`, the shipped components and their licences, embedded and shown under Licences; a test fails when a dependency is missing |
| `main.go`, `shell.go`, `window.go`, `tray.go`, `startup.go`, `databases.go`, `places.go`, `gateway.go`, `background.go`, `internal/app/` | The Wails shell: window, tray, services, routes, the worker's lifetime, log, shutdown; the start-up window; `REFLIB_PLACES`; `REFLIB_BACKGROUND`, the windows out of sight for a check; the owner's files under the file log. In `internal/app`: the services and the background jobs on one `jobLoop` (`background.go`), `guarded`, `published` and `oneRun` for single runs (`published.go`), the app's scratch files (`scratch.go`) |
| `cmd/dbtool/` | Migrations for development: status, migrate, rollback, new; `-store` picks library, thumbs or vectors |
| `cmd/fetchdeps/`, `deps.lock.json` | Fetches libvips and the CPU build of ONNX Runtime (for the worker's tests) into `worker/deps/`, checked by size and SHA-256 |
| `cmd/tinyonnx/` | Writes `worker/testdata`: tiny ONNX models, their labels and reference outputs, small images; a test keeps them in step |
| `cmd/notices/` | Writes `internal/notices/licences.json` on every build |
| `cmd/modeldocs/` | Writes `docs/models.md` from `internal/models/catalogue.json` on every build (`wails3 task models:docs`): each model by purpose, its files, licences and how to get them by hand; a test fails when they differ |
| `cmd/rl/` | `rl.exe`, the console program (ADR 0028): `rl mcp` relays standard input and output to the app's pipe, starting the app in the tray when it is not running; exit 3 while MCP is off. Its other commands are a later step |
| `cmd/portable/` | `wails3 task portable`: `bin/portable/reflib` and its zip |
| `cmd/synthlib/`, `cmd/measure/` | The synthetic library (same tree for the same seed) and the measured targets, headless through the real worker ([results](docs/measured-targets.md)) |
| `cmd/perfseed/`, `internal/library/sqlitelib/perf_test.go` | A `library.db` of the synthetic library with sites, posts, 6,000 batches, 3,000 tags and review items, and the timings and plans of the hot queries on a copy of it (`REFLIB_PERF_DB`; [results](docs/measured-targets.md#library-queries-on-a-large-library)) |
| `cmd/modelrig/` | The phase 4 integration on scratch folders: installs the pack and models from files already on disk, sets the roles, reads back what the backlog wrote ([commands](docs/build.md#the-models-on-scratch-folders)); no timings |
| `frontend/` | The Preact UI (Vite). `src/api/` holds the only modules that call Go |
| `frontend/src/*.ts` | Screen state in small tested modules (`state.ts`, `tabs.ts`, `selection.ts`, `keymap.ts`, `viewer.ts`, ...) |
| `frontend/src/views/` | The screens: connect `state.ts` to the components, write only layout |
| `frontend/src/ui/` | The design system ported to Preact; `README.md` lists the components |
| `frontend/src/i18n/` | The message catalogue (`en.ts`, `t()`, `format.ts`); `README.md` has the rules |
| `worker/` | The Zig worker (JSON lines over stdin and stdout); `src/vips_shim.c` is the only code that sees libvips' headers |
| `Taskfile.yml`, `build/` | Build tasks run by `wails3` |
| `design/` | Sources of the design canvas, design system and diagram page |

## Commands

```
wails3 build          worker, bindings, UI and app into bin/
wails3 dev            the same, with hot reload of the UI
wails3 task test      go vet, go test, the worker's tests, the UI's unit tests (Vitest)
wails3 task test:full the same with the long scale tests of the thumbnail and vector stores
wails3 task lint      golangci-lint (.golangci.yml), the UI type check and ESLint (frontend/eslint.config.js)
wails3 task fmt       gofumpt, goimports, prettier
wails3 task worker:deps                 fetch libvips into worker/deps (the build runs it when missing)
wails3 task models:docs                 docs/models.md from the catalogue (the build runs it)
wails3 task synthlib CLI_ARGS="-out <folder> -n 150000"   the synthetic library
wails3 task perf                        the phase 0 targets on the synthetic 150k in $REFLIB_PERF; only when the owner asks (ADR 0039)
wails3 task db:status                   migrations of library.db, applied and pending
wails3 task db:new CLI_ARGS=<name>      an empty up and down script
wails3 task db:rollback                 undo the last migration group (copies library.db first)
wails3 task db:status CLI_ARGS="-store thumbs"   the same for thumbs.db or vectors.db (wails3 task drops arguments after --)
```

`go build ./...`, `go vet ./...` and `go test ./...` work on their own; the worker alone is `zig build` and `zig build test` in `worker/`. To run the app on test folders only, set `REFLIB_DATA` to a scratch data folder and `REFLIB_PLACES` to the test folders (`Name=Path;Name=Path`, the first is the start folder), and for a check `REFLIB_BACKGROUND=1`, so the window never takes the owner's focus: [docs/build.md](docs/build.md#running-the-app-on-test-folders-only).

## Rules

### Workflow

- **Each change runs in its own git worktree, on its own branch**, never in the main checkout: `git worktree add .claude/worktrees/<name> -b <type>/<name>`. Remove it after the merge.
- **When a change is done and the checks pass, commit and merge it into `main`** with a merge commit, without asking; then remove the worktree and run the tests on `main`. With a failing check or an unfinished change, do not merge: report what is wrong.
- Push only when the owner asks.
- **Performance measurement runs only when the owner asks** ([ADR 0039](docs/adr/0039-measuring-performance-on-request.md)): never `wails3 task perf`, `measure` or `cmd/measure` on your own, as a check, or on the owner's folders.
- Before reporting a change as done, run `wails3 task fmt`, `wails3 task lint`, `wails3 build` and `wails3 task test`. Lint reports no issues; fix the code, do not silence the linter. For a change to the UI or the shell, also start `bin/reflib.exe` and look at it.

### Code

- **Keep functions short.** One thing per function. Linter limits: 60 lines, 40 statements, complexity 15; near them, split into named steps. The same for UI components and Zig.
- **Be generic where it makes sense.** Code that would be repeated per type is written once with type parameters (`internal/app/convert.go`). No type parameter, interface or option for a case that does not exist yet.
- Go first: anything that can be Go is Go. The worker does only decoding and model inference. No Python or Rust in the product.
- `internal/contracts` imports nothing from this module; every other package may import it.
- OS-specific code lives only in `internal/platform`, behind `contracts.Platform` and `contracts.Files` (the same on every system). No other package checks the OS or uses a build tag for it.
- Files and folders are plain structs. Interfaces only where an implementation is swapped or faked: stores, worker, platform.
- A new store method gets its SQLite version, its in-memory version and a shared test in the same change: `memlib`/`libtest`, `thumbs`/`thumbtest`, `vectors`/`vectest`. A new write method of the library also goes in the table of `libtest/changes.go` with the areas it marks (ADR 0051), and a write that can change a count marks them.
- A schema changes only through a new up and down script pair in its store's `migrations` folder (`internal/library/sqlitelib`, `internal/thumbs/sqlitethumbs`, `internal/vectors/sqlitevec`). A merged migration is never edited.
- Every database file is opened and migrated through `internal/sqlitedb`; a store package never opens one itself. A database a file of the owner's embeds (`.clip`'s `SQLi` chunk) is not one of the app's files: it is opened only from its bytes in memory, read only, through `sqlitedb.OpenEmbedded`, never written or migrated (ADR 0056).
- Bun models and types stay inside `sqlitelib`, `sqlitethumbs`, `sqlitevec` and `sqlitedb`. SQL is never built by joining strings with input.
- `internal/api` exposes no store type; DTOs use plain types and times in Unix milliseconds.
- Every exported method of a registered Wails service is callable from the UI; keep anything else on a separate type.
- Text files use LF line endings (`.gitattributes`).
- **A file of the owner's leaves only by a trip to the recycle bin** ([ADR 0033](docs/adr/0033-deleting-is-an-option-with-guards.md)): through `Files.Trash`, after Go has checked the switch in the settings. No code deletes a file for good or empties the recycle bin; the linter forbids `os.Remove` and `os.RemoveAll` outside the places named in `.golangci.yml`.
- Windows first, CUDA only.
- The code is MIT (`LICENSE`). A new dependency needs a licence MIT code can ship (no GPL in the app or the worker; LGPL only as a separate library) and a row in `THIRD-PARTY-NOTICES.md` and `docs/build.md` in the same change.

### UI code

- **Preact components are strictly typed.** Every component has a named, exported props type (`ButtonProps`), an `interface`, with each prop typed exactly: unions of literals for variants, typed callbacks (`onSelect: (id: number) => void`), `ComponentChildren` for children, `readonly` arrays for lists. A component over a list is generic over its item type (`VirtualGrid<T>`). Props are destructured in the signature with their defaults (`{ variant = "count", children }: BadgeProps`); a prop whose name is not an identifier is renamed there (`"aria-label": ariaLabel`). Every component has an explicit return type, `JSX.Element` from `preact` (`| null` when it can draw nothing), and a one-line doc comment saying what it is. Only a component that hands all its props on to a part of itself takes `props`, destructuring what it reads in its first statement (`Field`, `GridTile`).
- No `any`, no `as` casts to get past the checker, no `// @ts-ignore` (`// @ts-expect-error` only in a test of types), no non-null `!` except on a ref read inside an effect. A value of unknown shape is `unknown` and narrowed before use. Signals, hooks and handlers carry explicit types where not inferred exactly.
- `strict` stays on in `frontend/tsconfig.json`; the type check and ESLint (`frontend/eslint.config.js`: the typing rules, the rules of hooks, and the size limits above for every function and component outside the tests) are part of `wails3 task lint`.
- A `ui/` component with behaviour (keyboard, selection, windowing) gets a test beside it (`Name.test.tsx`, Vitest) in the same change.
- **No interface text in components or views.** Every string the app writes is in `frontend/src/i18n`, read with `t(key, values)`; `ui/` components take labels through props. Whole sentences with named values, never joined pieces; counts through plural forms; dates, numbers and sizes through the one formatting module. Go and the worker send codes and data, not sentences ([ADR 0030](docs/adr/0030-interface-languages.md)).

```tsx
import type { ComponentChildren, JSX } from "preact";
/** A count, a count needing attention, or a key hint. */
export function Badge({ variant = "count", children }: BadgeProps): JSX.Element {
  return <span class={`ap-badge ap-badge--${variant}`}>{children}</span>;
}
```

### Design

- **Every design is made in Claude Design first.** A new or changed screen or component is drawn as a board on the design canvas, from design-system components, and agreed with the owner before UI code is written. A component the system lacks is added to the design system first.
- UI code follows the design: tokens and components from the design system, no values typed into a stylesheet. When the built UI has to differ, the design is changed in the same change.
- After a design changes, bring its sources in `design/` in step ([design/README.md](design/README.md)).
- **A link to an artifact names where to look**: with every link to the design canvas, the design system or the diagrams, say the page and the boards (or the component or diagram) the change is on, e.g. "Search, boards 71 to 73".
- **Every element and page is consistent, and the design system is always up to date.**
  - One pattern has one component. The same thing looks and behaves the same everywhere: opening a picture, a state, a heading, a menu, a toast. A view never draws a one-off copy of something the system has.
  - A new pattern goes into the design system before any board uses it.
  - Inconsistencies a change touches are fixed in that same change.
  - Before the merge, the design system, the canvas and their sources in `design/` match the built UI. A change that leaves them behind is unfinished.

| Design | Artifact | Sources |
|---|---|---|
| Design canvas: every screen, boards 1 to 109 and Start here (the index, first on Browse) on thirteen pages by flow: Browse, Viewer, Search, Tags and review, Library and sources, Duplicates and look-alikes, Queue and work, Models, Settings, App, Components, Earlier versions (boards a later one replaced), Exploration | https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M | `design/canvas/project/` |
| Design system "Atelier Paper": tokens, 52 components and 55 icons | https://claude.ai/artifact/V9ZakVYfjXG8XquyVydfuW | `design/system/project/` |
| Architecture diagrams, ten on one page | https://claude.ai/artifact/A4x5sKeWetLZ5BZqWsYPB7 | `design/diagram-page.html`, `docs/diagrams/` |

### Documents

- A new decision gets a new ADR and a row in `docs/adr/README.md`. A decision that changes gets its ADR edited in place, stating only the current decision (git keeps the history); no dated amendments.
- Keep `docs/plan.md`, `docs/phases.md` and the diagrams in step with the code in the same change.
- The files in `docs/design/protocol/golden/` are compared byte for byte; keep their line endings LF.
- Interface text is sentence case. Names the user owns are shown as they are.

## Known limits of this machine

- The 32-bit Go comes first on `PATH`; a 64-bit one is in `C:\Program Files\Go\bin`. The build tasks set `GOARCH=amd64`.
- Zig is 0.17.1, the pinned release; the worker does not build with an older one. It takes locks and file reads from the system in `worker/src/os.zig`, not from `std.Io`.
- `golangci-lint` v2.15.0: `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0` with the 64-bit Go.
- `wails3` v3.1.0: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`.
