# Agent guide

smidja explorer: a Windows file explorer and reference-image library (about 150,000 images). Go core, Wails v3 shell, Preact UI, Zig worker. `CLAUDE.md` is a link to this file.

## Where things are

Each Go package's doc comment says what it holds, file by file: `go doc ./internal/<pkg>`; to find one, search the whole map, which is long: `go list -f "{{.ImportPath}}: {{.Doc}}" ./... | grep -i <word>`. Two folders have a guide of their own, read when you work there: [internal/app/AGENTS.md](internal/app/AGENTS.md) and [frontend/AGENTS.md](frontend/AGENTS.md).

- `internal/contracts`: the shared structs and interfaces. `internal/conv`: generic helpers. `internal/testkit`: the helpers the tests of every package share, test support only (`golden/` the golden files and their one `-update`); a package named `...test` beside another is test support too, for that one (its shared suite, or its fakes). `internal/applog`: the log, `log/slog` with an area per package (ADR 0075); the standard `log` only in tests and `cmd/`. `internal/metrics`: what the app measured, on this computer only (counters, timings, the runtime's figures, `logs/metrics.jsonl`; ADR 0075).
- `internal/api`: the UI's call surface (DTOs, events, service interfaces). `internal/app`: the services, the jobs and the features (ADR 0069). `internal/shell`: the Wails shell, which assembles it all; `cmd/smidja-explorer` calls `shell.Main`.
- Stores: `internal/library` (`library.db`), `internal/thumbs`, `internal/vectors`, all opened through `internal/sqlitedb` (`dbcopy/` names and lists a database's copies); each has a memory twin and a shared test suite (`internal/suite`).
- `internal/platform`: the one door to the OS (`windows/` holds all of Windows; `linux/` what is built of Linux, over `fallback.go`'s answers). `internal/audit`: the file log over the owner's files.
- `internal/extensions`: the extensions' types, schema, manifest checks and permissions (ADR 0072), with `pack/`, `fixture/`, `runtime/`, `call/` (the client), `conform/`, `blocks/` (the views), `canvas/` (an extension's own component), `market/` (the marketplace's sources and their signed documents, ADR 0076; `reach/` fetches them). The registry and the installs from the marketplace are the features `extensions` and `extensionmarket` in `internal/app/feature`.
- `internal/worker`: the Zig worker's client. `internal/video`: ffmpeg and ffprobe found and run, every argument they are given (ADR 0082). `internal/models`: the runners, the catalogue, `serve/` (model servers), `fetch/` (downloads). `internal/loopback`: the check that a server is on this computer and its HTTP client, for the model servers and the extensions.
- Pure domain packages: `formats` (the one registry of file formats: kinds, what gets a picture and by which adapter; an extension never takes one of the app's, ADR 0056), `index`, `transfer`, `standin`, `palette`, `phash`, `layout`, `metadata`, `dupes`, `lookalike`, `faces` (`facegroups/`, `facebench/`), `sequences`, `merge`, `classify`, `search`, `meaning`, `filegroups`, `subtitles`, `textenc`, `tags/` (`tagkey`, `tagalike`, `tagtext`, `tagcompare`), `tokenize`, `sites`, `sources`, `exchange` (the JSON formats; `facts/` the one model of a file's facts, `xmp/` the XMP sidecar), `update`, `userguide` (reads `docs/guide`).
- Outside the window: `internal/mcp` (the MCP server), `cmd/smidja` (the owner's CLI), `internal/capabilities` (what each may do), `internal/shape` (their public JSON), `internal/instance` (lock and pipe).
- The site and the live checks: `internal/productsite` (the product's site and the guide on the web, built by `cmd/site` from `site/` and `docs/guide`), `internal/livecheck` (a check of the built app inside a sandbox, ADR 0073; `winsandbox/` is Windows Sandbox; run by `cmd/livecheck`).
- Data folder: `internal/datafiles` (every name the app owns), `internal/previews` (the pictures extensions made of files), `internal/smallfile`, `internal/ownfiles`, `internal/uninstall`, `internal/notices`.
- `frontend/`: the Preact UI; `src/api/` alone calls Go. `worker/`: the Zig worker; `src/vips_shim.c` alone sees libvips.
- Tools in `cmd/` (`go doc ./cmd/<name>`): for the build `fetchdeps`, `notices`, `modeldocs`, `portable`, `smidja-setup`, `release` (ADR 0058), `site`, `sitedemo`; for the tests `dockertest` (ADR 0086), `tinyonnx`; for the live checks `livecheck`, `fakesites`, `extlive`; synced from the sister repositories `extsync`, `marketsync` (`cmd/internal/sibling`); by hand `dbtool`, `synthlib`, `extfake`, `measure`, `perfseed`, `modelrig`. Build: `Taskfile.yml`, `build/`.
- Docs: `docs/plan.md` (what is open, and the phases built), `docs/adr/` (decisions, `README.md` is the index), `docs/build.md` (toolchains, build, what is on disk), `docs/wails.md` and `docs/worker.md` (the shell and the worker in detail), `docs/design/` (the worker protocol, the extensions), `docs/linux-port.md`, `docs/measured-targets.md`, `docs/failure-paths.md`, `docs/features.md` (written by `cmd/site`), `docs/diagrams/`, `docs/faces.md` (the face pipeline in plain words, ADR 0065, 0074), `docs/models.md` (written by `cmd/modeldocs`), `docs/guide/` (the user guide, English and Czech). Design sources: `design/`.

## Commands

```
wails3 build          worker, bindings, UI and app into bin/
wails3 dev            the same, with hot reload of the UI
wails3 task fmt       gofumpt, goimports, prettier
wails3 task lint      golangci-lint (.golangci.yml), the UI's format, type check and ESLint
wails3 task test      go vet, the Go tests in a Linux container (needs Docker) and Windows' own here, the worker's, the UI's
wails3 task test:host every test on this computer: before a release, or without Docker
wails3 task test:linux CLI_ARGS="-short ./internal/audit"   the Go tests of one package; without Docker, go test -short ./internal/audit
npm --prefix frontend test -- src/tabs.test.ts   the UI's tests of one file
wails3 task livecheck CLI_ARGS="-check smoke -record"   a live check inside Windows Sandbox
wails3 task db:new CLI_ARGS=<name>   a migration; CLI_ARGS="-store thumbs <name>" for thumbs.db, vectors likewise
wails3 task --list    all the others, a line each
```

`go build ./...`, `go vet ./...` and `go test ./...` work on their own; the worker alone is `zig build` and `zig build test` in `worker/`. To run the app on test folders only, set `REFLIB_DATA` to a scratch data folder and `REFLIB_PLACES` to the test folders (`Name=Path;Name=Path`, the first is the start folder), and for a check `REFLIB_BACKGROUND=1`, which keeps the window off the screen. It does not hide a system dialog, and pressing a control still takes the owner's focus: a check that presses, types or opens a dialog runs in the sandbox. More: [docs/build.md](docs/build.md#running-the-app-on-test-folders-only).

## Rules

### Workflow

- **Each change runs in its own git worktree, on its own branch**, never in the main checkout: `git worktree add .claude/worktrees/<name> -b <type>/<name>`. Remove it after the merge. Its `frontend/node_modules` is its own, never a link to the main checkout's: removing the worktree would empty that.
- **The owner runs `wails3 dev` in the main checkout.** A conflict is never resolved there: merge `main` into the branch in its worktree first.
- Before changing an area, read its ADRs and its recent commits. A decision found there is not undone without the owner's word.
- Commit messages: `fix(video): what changed`, a blank line, then what and why as a short list.
- Only when the owner asks: a push, `wails3 task release`, `wails3 task site:publish`.
- **Performance measurement runs only when the owner asks** ([ADR 0039](docs/adr/0039-measuring-performance-on-request.md)): never `wails3 task perf`, `measure` or `cmd/measure` on your own, as a check, or on the owner's folders.
- **Before the merge**, once: `wails3 task fmt`, `wails3 task lint`, `wails3 build` and the tests of what the change touches. Lint reports no issues; fix the code, do not silence the linter. For a change to the UI or the shell, also start `bin/smidja-explorer.exe` on test folders and look at it.
- **When the change is done and these pass, commit and merge it into `main`** with a merge commit, without asking, and remove the worktree. With a failing check or an unfinished change, do not merge: report what is wrong.
- **After the merge**, the full `wails3 task test` once on `main`; for several branches, once after the last. A failure there is put right before anything else, as the owner works from `main`. A change to documents that no test reads needs neither build nor tests.

### Code

- **Keep functions short.** One thing per function. Linter limits: 60 lines, 40 statements, complexity 15; near them, split into named steps. The same for UI components and Zig.
- **Be generic where it makes sense.** Code that would be repeated per type is written once with type parameters (`internal/conv`). No type parameter, interface or option for a case that does not exist yet.
- **A background job takes the stores it uses, not the whole library**: the `contracts` store interface it calls, or the named part of a wide store (`c.FileLookup`, `c.TagNames`, `c.TagAnswers`), or a small unexported interface embedding exactly those. More in [internal/app/AGENTS.md](internal/app/AGENTS.md).
- Go first: anything that can be Go is Go. The worker does only decoding and model inference. No Python or Rust in the product.
- `internal/contracts` imports the standard library only; every other package may import it.
- OS-specific code lives only under `internal/platform`, behind `contracts.Platform`, `contracts.Files` and `contracts.Desktop`; all of Windows is in `internal/platform/windows`, all of Linux in `internal/platform/linux`. No other package checks the OS, uses a build tag for it, or spells a program's file name with its ending (`program.File("smidja-worker")`). How another system is added: `internal/platform`'s package doc.
- Files and folders are plain structs. Interfaces only where an implementation is swapped or faked: stores, worker, platform.
- A new store method gets its SQLite version, its in-memory version and a shared test in the same change: `memlib`/`libtest`, `thumbs`/`thumbtest`, `vectors`/`vectest`. A new write method of the library also goes in the table of `libtest/changes.go` with the areas it marks (ADR 0051), and a write that can change a count marks them.
- A schema changes only through a new up and down script pair in its store's `migrations` folder. A merged migration is never edited.
- Every database file is opened and migrated through `internal/sqlitedb`; a store package never opens one itself. A database a file of the owner's embeds (`.clip`) is opened only from its bytes in memory, read only, through `sqlitedb.OpenEmbedded` (ADR 0056).
- Bun models and types stay inside `sqlitelib`, `sqlitethumbs`, `sqlitevec` and `sqlitedb`. SQL is never built by joining strings with input.
- `internal/api` exposes no store type; DTOs use plain types and times in Unix milliseconds.
- Every exported method of a registered Wails service is callable from the UI; keep anything else on a separate type.
- **The Go tests run in Linux** ([ADR 0086](docs/adr/0086-the-go-tests-run-in-linux.md)). A test that holds only on Windows (a `C:\` path, names that ignore case, an `.exe`, a zone stream, a file held open) calls `testkit.Windows(t)` itself, not in a helper, and runs on this computer; one that skips where the system lacks something needs the same. A test never leans on the order a folder is listed in.
- Every package has a doc comment saying what it holds; when its files change, keep it in step.
- Text files use LF line endings (`.gitattributes`).
- **The disk and other programs** are reached through `contracts.Files` and `contracts.Platform` ([ADR 0050](docs/adr/0050-one-gateway-for-file-operations.md)); the few places that may do it themselves are named in `.golangci.yml`.
- **A file of the owner's leaves only by a trip to the recycle bin** ([ADR 0033](docs/adr/0033-deleting-is-an-option-with-guards.md)): through `Files.Trash`, after Go has checked the switch in the settings. No code deletes a file for good or empties the recycle bin; the linter forbids `os.Remove` and `os.RemoveAll` outside the places named in `.golangci.yml`.
- Windows first, CUDA only.
- The code is MIT (`LICENSE`). A new dependency needs a licence MIT code can ship (no GPL in the app or the worker; LGPL only as a separate library) and a row in `THIRD-PARTY-NOTICES.md` and `docs/build.md` in the same change.
- UI code is strictly typed, and its text lives only in `frontend/src/i18n`; Go and the worker send codes and data, not sentences ([ADR 0030](docs/adr/0030-interface-languages.md)). The rules: [frontend/AGENTS.md](frontend/AGENTS.md).

### Design

- **Every design is made in Claude Design first.** A new or changed screen or component is drawn as a board on the design canvas, from design-system components, and agreed with the owner before UI code is written. A pattern the system lacks goes into the design system before any board uses it.
- **Consistent everywhere.** One pattern has one component, and the same thing looks and behaves the same everywhere; a view never draws a one-off copy of what the system has. UI code uses the system's tokens and components, no values typed into a stylesheet. Inconsistencies a change touches are fixed in that change.
- **The design stays current.** When the built UI has to differ, the design changes in the same change. Before the merge, the design system, the canvas and their sources in `design/` ([design/README.md](design/README.md)) match the built UI; a change that leaves them behind is unfinished.
- **A link to an artifact names where to look**: the page and the boards (or the component or diagram), e.g. "Search, boards 71 to 73".

The artifacts (sources in brackets):

- Design canvas, every screen, on pages by flow ([design/README.md](design/README.md) lists the pages, the first board, Start here, every board): https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M (`design/canvas/project/`)
- Design system "Atelier Paper", tokens, components and icons: https://claude.ai/artifact/V9ZakVYfjXG8XquyVydfuW (`design/system/project/`)
- Architecture diagrams, on one page, the source of the files in `docs/diagrams` (`python -X utf8 design/scripts/diagrams.py` writes them, `--check` compares): https://claude.ai/artifact/A4x5sKeWetLZ5BZqWsYPB7 (`design/diagram-page.html`, `docs/diagrams/`)

### Documents

- A new decision gets a new ADR and a row in `docs/adr/README.md`. A decision that changes gets its ADR edited in place, stating only the current decision (git keeps the history); no dated amendments.
- Keep `docs/plan.md`, the diagrams and the package docs in step with the code in the same change. A new area gets a line in this file's map; a new file does not.
- The files in `docs/design/protocol/golden/` are compared byte for byte; keep their line endings LF.
- What a release brings is recorded in one place, the guide's What is new (`docs/guide/en/whats-new.md` and `cs/`), a section a version; a change the user will notice adds its line there ([ADR 0058](docs/adr/0058-release-installer-updates-and-languages.md)).
- Interface text is sentence case. Names the user owns are shown as they are.

## Known limits of this machine

- The 32-bit Go comes first on `PATH`; a 64-bit one is in `C:\Program Files\Go\bin`. Every task sets `GOARCH=amd64`; a `go` command by hand needs it too.
- Zig is 0.17.1, the pinned release; the worker does not build with an older one. It takes locks and file reads from the system in `worker/src/os.zig`, not from `std.Io`.
- `golangci-lint` v2.15.0: `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0` with the 64-bit Go.
- `wails3` v3.1.0: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`.
