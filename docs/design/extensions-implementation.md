# Extensions: the implementation plan

How extensions get built, step by step, from the owner accepting the design to the kits, the later hook points and the marketplace. The design is in [extensions.md](extensions.md) and, shared by the smidja family, in the `smidja-extensions` repository (the core, the explorer profile, the schemas, the examples, the sample, the distribution). The marketplace these extensions are later listed in is the `smidja-marketplace` repository, one service for every smidja product and kind of item (its contract: `docs/openapi.yaml` there). This plan says **what to build, in what order, and how each step is shown to be done**. It does not change the design.

**State (2026-12-10)**: building; 0.1 done (ADR 0072 accepted). The design system's components and the boards (Extensions, boards 189 to 201) are agreed; work starts on 2026-12-10 with [§0](#0-starting-on-2026-12-10).

Each step is one branch in its own worktree and one merge into `main`, with `wails3 task fmt`, `lint`, `build` and `test` passing, as every change here. A step that changes the interface runs the app on generated folders and is looked at against its boards. Sizes are lines including tests.

## Contents

0. [Starting on 2026-12-10](#0-starting-on-2026-12-10)
1. [The shape of it](#1-the-shape-of-it)
2. [Stage 0: decisions and design](#2-stage-0-decisions-and-design)
3. [Stage 1: foundations](#3-stage-1-foundations)
4. [Stage 2: the feature and the source lookup](#4-stage-2-the-feature-and-the-source-lookup)
5. [Stage 3: commands and events](#5-stage-3-commands-and-events)
6. [Stage 4: blocks and places](#6-stage-4-blocks-and-places)
7. [Stage 5: pictures](#7-stage-5-pictures)
8. [Stage 6: the canvas](#8-stage-6-the-canvas)
9. [Stage 7: kits, in smidja-extensions](#9-stage-7-kits-in-smidja-extensions)
10. [Stage 8: more runtimes](#10-stage-8-more-runtimes)
11. [Stage 9: profile 2](#11-stage-9-profile-2)
    - [Stage 10: the marketplace](#11a-stage-10-the-marketplace)
12. [Order, parallel work and the critical path](#12-order-parallel-work-and-the-critical-path)
13. [What runs through every step](#13-what-runs-through-every-step)
14. [Risks](#14-risks)
15. [Questions for the owner before stage 1](#15-questions-for-the-owner)

## 0. Starting on 2026-12-10

The first week, to stage 1 done. Every step is a worktree under `.claude/worktrees/<name>` on the branch named; parallel steps run in separate worktrees and merge one at a time, each after `fmt`, `lint`, `build` and `test`.

| Day | Step | Branch (worktree) | Done when |
|---|---|---|---|
| 1 | **0.1** The decisions recorded: ADR 0072 Accepted, the edits to 0032, 0012, 0016, 0028; the table of [extensions.md §21](extensions.md#21-decisions-left-to-the-owner) answered with its recommendations; the phase "Ext" scheduled in `docs/phases.md` and `docs/plan.md` | `docs/extensions-accept` (`ext-accept`) | Merged; nothing else starts before it |
| 1 | **0.2** The shared names taken from smidja-extensions; the schema and examples copied with `SOURCE`; `wails3 task ext:sync` and its test | `feat/ext-sync` (`ext-sync`) | The sync test passes against `../smidja-extensions` |
| 1 | **1.3** The loopback check shared with `internal/models/serve` | `refactor/loopback` (`loopback`) | The serve tests pass unchanged |
| 1 | **1.7** The stores: migration, contracts, `sqlitelib`, `memlib`, `libtest` | `feat/ext-stores` (`ext-stores`) | The shared suite passes on both |
| 2 | **1.1** Schema and types (after 0.2) | `feat/ext-schema` (`ext-schema`) | Every example passes, every negative case fails with its path |
| 2–3 | **1.2** Manifest, permissions, the package container | `feat/ext-manifest` (`ext-manifest`) | The shared package vectors give the marketplace's verdicts |
| 2–3 | **1.4** The client | `feat/ext-client` (`ext-client`) | Every limit tested against `httptest` |
| 3 | **1.5** The fake and the conformance check | `feat/ext-fake` (`ext-fake`) | The check passes the fake and fails each broken one |
| 3–4 | **1.6** Runtimes and the platform's process start | `feat/ext-runtimes` (`ext-runtimes`) | A test program runs and ends in a job object |
| 5 | Stage 1 review: `go doc` of the new packages, the package docs, `docs/plan.md` | on `main` | Stage 1 complete; stage 2 starts |

0.1, 0.2, 1.3 and 1.7 are independent of each other and run in parallel on day 1 (1.7 needs only the contracts, 1.3 only `internal/models/serve`). 1.1 needs 0.2's copies; 1.2, 1.4, 1.5 and 1.6 need 1.1's types.

**What the owner is asked, and when**: nothing for stage 1. The decisions of 0.1 take the recommended answers (the owner's rule: go with the recommendation, ask only real trade-offs); each is listed with the step it first matters to, so a change of mind is cheap until then. The one open question with a cost, the UI types generator (§15), matters first at 4.2.

### The first extension: the dead-link checker

The owner's choice (2026-12-09): the first extension built is the **dead-link checker** (smidja-extensions, `docs/use-cases/explorer.md`, Dead link checker; its manifest and view in `examples/explorer/use-cases/dead-links.*`). The owner selects a folder and runs Check links. The app sends the files with their sources (`file.sources`), at most the command's `max` a call, and the tool asks each post address with a HEAD request, a few at a time, streaming its progress to the Queue. It answers with a dialog listing the dead links with their pictures, and Tag them tags those pictures as one undo step. It asks for `file.facts`, `file.sources`, `tags.add` and `ui.command`. It is a Go tool that **runs in Docker** (the owner, 2026-12-10), in its own repository beside this one, `../smidja-explorer-extensions` (`extensions/dead-links/`), where the family's extensions live, one folder each under `extensions/`, with the Go code they share in `kit/`; it does not call `rl`, as a container cannot reach the app's pipe.

It needs `files.command` and a dialog view, not `source.find`, so it changes the order after stage 1:

| Milestone | The owner gets | Steps, in order |
|---|---|---|
| **M1** | Check links tags the dead links' pictures and says how many, in a toast; the progress is on the Queue line | 2.1, 2.2 with the `docker` runtime (8.1, moved here; the runtime table has it from 1.6), 2.4, 2.5 (the list, Add from a folder, the page), 3.1 (without `ask`), 3.2, then 2.7's live check run with the dead-link checker (Docker Desktop running on the machine, not in Windows Sandbox: the live check of M1 runs on generated folders on this machine) |
| **M1b** | The dialog of the dead links, with Tag them | 4.1, 4.2, 4.3 (`list`, `actions`), 4.5 (`files`), 4.6 (the dialog place and `action` only) |
| **M1c** | Find source online, through the source lookup sample | 2.3, the viewer's part of 2.5, 2.6 (packages) |

After these, stages 3 and 4 go on as written (events, the background line, the viewer part, tabs, forms). The tool's first version replies with `tags` and `toast` alone, so it works at M1 without the blocks; at M1b it answers with the dialog's view instead. Stage 1 is unchanged by this choice.

## 1. The shape of it

| Stage | Holds | Steps | Size | The owner gets |
|---|---|---|---|---|
| 0 | Decisions, the shared names and schema, the design system's new components, the boards | 4 | 200 | The design agreed (0.3, 0.4 done) |
| 1 | Pure Go: schema, manifest, client, fake, runtimes, stores | 7 | 2,600 to 3,300 | Nothing visible; everything after stands on it |
| 2 | The feature, starting tools, `source.find`, `rl`, Settings › Extensions, packages and versions | 7 | 2,900 to 3,700 | **M1** with 3.1 and 3.2: the dead-link checker tags dead links ([§0](#the-first-extension-the-dead-link-checker)); **M1c**: Find source online |
| 3 | `files.command`, writes, events, the background line, the menus | 6 | 1,400 to 1,900 | **M2**: a rule engine tags new files |
| 4 | Blocks checked in Go, the renderer, places, actions | 7 | 2,600 to 3,400 | **M3**: panels in the viewer, tabs, dialogs |
| 5 | `image` with hotspots, `chart` | 3 | 900 to 1,400 | **M4**: maps and charts |
| 6 | The canvas, the bridge, `canvas.call` | 3 | 1,200 to 1,800 | **M5**: the sample's Compare, a gesture timer |
| 7 | Kits for authors (in smidja-extensions) | 4 | 900 to 1,400 | Extensions written in a few lines |
| 8 | `docker`, `uv` | 2 | 300 to 600 | Tools in containers |
| 9 | Profile 2: `tags.suggest`, `file.preview`, `tag.view`, `faces.view`, `files.create` | 5 | 1,800 to 2,600 | The later use cases |
| 10 | The marketplace: its documents read and verified, Browse, an item's page, Install, Updates, revocation, a minimum level | 5 | 2,000 to 2,800 | Extensions found and kept current in the app |

Stages 1 to 6 are about 11,600 to 15,500 lines; with stages 7 and 8, about 12,200 to 16,700. The design's estimate (8,700 to 11,100) counted phases 1 to 8 without the stores' shared tests, the conformance check's own tests and the interface tests; this plan counts them.

Each milestone is usable alone: the owner may stop after any of them.

## 2. Stage 0: decisions and design

No code. Nothing in stage 1 starts before 0.1 and 0.2.

### 0.1 The decisions

- ADR 0072 from Proposed to Accepted (the owner's go-ahead of 2026-12-09 to start building); ADR 0032, 0012, 0016 and 0028 edited for what it changes (an extension as a producer of claims, loopback tools beside the model servers, `rl extension check`).
- The table of [extensions.md §21](extensions.md#21-decisions-left-to-the-owner) answered with its recommendations, each with the step it first matters to:

| Decision (recommended answer) | First matters at |
|---|---|
| The never-send rules apply, with a switch per extension | 2.3 |
| `file.bytes` up to 256 MiB, one file a call | 2.3 |
| The app keeps no secrets of an extension | 2.5 |
| The background `source.find` line in stage 3, not 2 | 3.4 |
| No picture from an address in an image block | 5.1 |
| The app starts a tool after the owner saw the command | 2.2 |
| The app never installs a package or a runtime | 1.6 |
| Docker in stage 8 | 8.1 |
| `files.create` after its boards (stage 9) | 9.5 |
| No "before" hook, ever | — |
| Events not kept across a quit; a `reset` after a gap | 3.3 |
| A canvas never reaches the network | 6.2 |
| `rl` carries the call ID | 3.3 |

- The questions of [§15](#15-questions-for-the-owner): the first is settled (the library is already a test dependency); the others take their recommendations and matter first at 1.1 and 4.2.

**Done when** merged: the ADR row in `docs/adr/README.md` says Accepted, `docs/phases.md` schedules the phase.

### 0.2 One design, two places

- `docs/design/extensions.md` and `docs/design/extensions/` take the shared names of smidja-extensions (`docs/differences.md` there): `app` and `profile` in the manifest, the envelope's `app` object, `ref` and `refs`, `item.changed`.
- The schema, the examples and the use-case views are **copied** from smidja-extensions into `internal/extensions/schema/` (embedded) and `internal/extensions/testdata/`, with the commit they came from in `internal/extensions/schema/SOURCE`; a task `wails3 task ext:sync` copies them again from `../smidja-extensions`, and a test fails when the copies differ from the files `SOURCE` names, if that folder is present.
- `docs/design/extensions/` keeps the app's own parts (the code map, the stores, the phases) and points to smidja-extensions for the protocol.
- **Shared package vectors**: smidja-extensions gains `testdata/packages/`, packages made with smidja-marketplace's `mkt` (good, signed, unsigned, and one per refusal: a changed file, an extra file, a path climbing out, a case twin, a CRLF list, a bad signature, a manifest per app that disagree), each with the verdict expected (`verdicts.json`). The marketplace's tests and this app's (1.2) run the same files, so the two never disagree on a package. Copied here with the schema.

As built: the copies are read from smidja-extensions' commit (`git show`), never its working tree, so `SOURCE` names exactly what was copied; the test compares them with that commit's files and skips when the folder is missing or at another commit. smidja-extensions had no `testdata/packages/` at the commit copied, so the vectors were copied with 1.2, into `internal/extensions/testdata/packages/`. The old sample (`docs/design/extensions/sample/`) went too; the sample is smidja-extensions' `samples/explorer/source-lookup/`.

**Done when** the copies are in, the sync task works, the old schema and examples here are gone or point there. About 200 lines of task and test, and the vectors in smidja-extensions.

### 0.3 The design system's new components

**Done and agreed (2026-12-09)**: BlockFrame, ImageMap, Chart, CanvasFrame, PermissionList (with its long-list mode: a summary, folded groups, find) and TrustMark, `from` on Toast and Dialog, the chart tokens `chart-1` to `chart-6`, six icons. On the design system "Atelier Paper", page Components, synced to `design/system/project/`:

| Component | States to draw |
|---|---|
| Block frame | Head (the ExtensionIcon, title, view title, menu); loading; failed with Try again; not reachable; needs something; off; busy |
| Extension icon | The system's icon on a tile or the extension's own picture, 16 to 48 px; a failed picture falling back (added 2026-12-10) |
| Image with hotspots | Rest, hover, focus ring, a ref hotspot's preview, the zoom; keyboard order |
| Chart | Bar, line, scatter, heatmap; the categorical palette checked in both themes; hover and focus of a point; Show as table |
| Canvas frame | The edge, the corner name on hover, the focus inside, the resize limit |
| Permission list | A permission with its line, ticked or not, a warning look for writes; past 12 rows a summary, groups folded with a tick for all, find |
| Attribution | "From <extension>" in a toast and in a dialog's foot |

Each is on the system's page with its states, light and dark.

### 0.4 The boards

**Done and agreed (2026-12-09)**: on the design canvas, page **Extensions**, boards 189 to 201, from the components of 0.3 only. Each interface step names the boards it builds:

| Board | Shows | Built at |
|---|---|---|
| 189 | Extensions in Settings: the list, Add, the switch for all | 2.5 |
| 190 | Adding an extension from a file: the review | 2.6 |
| 191 | An extension's page: overview, permissions, activity, results, version | 2.5, 2.6 |
| 192 | Updating, going back and removing | 2.6 |
| 193 | When an extension fails, changes or asks for more | 2.1, 2.2, 2.5 |
| 194 | Developer mode: a folder, reload, the log and Check | 2.4, 2.5 |
| 201 | Many permissions: a summary, groups folded, find | 2.5, 2.6 |
| 195 | An extension's commands: menus, asking first, the Queue | 3.1, 4.4 |
| 196 | An extension's part in the viewer: the source lookup | 2.5, 4.7 |
| 197 | A tool tab of an extension: a map, a chart, a table | 4.6, 5.3 |
| 198 | A view in a dialog: forms, field errors, patches | 4.4, 4.6 |
| 199 | An extension's own component: the canvas | 6.2 |
| 200 | Later: a catalogue of verified extensions | 10.3 (new boards first) |

## 3. Stage 1: foundations

Pure Go and the stores; no interface, no feature. Steps 1.1 to 1.7 may run in parallel after 1.1, which the others import.

### 1.1 `internal/extensions`: the schema and the types

- The schema embedded (`schema/explorer-1.json` from 0.2) and a validator over it with `github.com/santhosh-tekuri/jsonschema/v6`, already in `go.mod` for the worker protocol's tests; its rows in `THIRD-PARTY-NOTICES.md` and `docs/build.md` change from "Go tests only" to the app.
- The types of the envelope, the manifest, the errors and their codes, the given file and the claims, as plain structs; a request built and a reply read through one generic `Decode[T](def string, b []byte) (T, []Problem)`: validated, then unmarshalled.
- The versions: `Protocol = 1`, `Profile = 1`, and the choice of the highest shared version.
- Depguard: `internal/extensions` is pure (no `net`, no `os`).

**Tests**: every example of `testdata/` passes as its def; every negative case of smidja-extensions' `check.py` fails with the same path. **About 500 lines.**

As built, where it differs:

- **A pattern with lookaheads**: Go's `regexp` has none, and the schema's icon file pattern starts with two negative lookaheads (`^(?!/)(?!…)…`). The validator's regexp engine (`pattern.go`) compiles every pattern with `regexp` and reads one it cannot as that form: the rest matches and no lookahead matches at the start. No new dependency.
- **Beside `Decode`**: `DecodeReply[T](def, b)` checks the envelope against `reply`, then its `ok` against `def`, the paths under `ok`; `Encode(def, v)` checks what the app sends before it leaves. A problem is a leaf of the validation error, so a value failing a `oneOf` names each branch's reason (`icon: got object, want string`, `icon.file: … does not match pattern`).
- **Formats are not asserted** (`uuid`, `date-time`), as `check.py` does not; a request the app builds has them right by construction.
- **The negative cases**: all but one; "a profile block in a core-only view" needs the core's schema, which the app does not hold. "An envelope from a core app with no profile" is checked against the profile's schema, which refuses it at `app` too.
- **The types**: the envelope (`Request[T]`, `Reply[T]`), the manifest, the errors, the given file, the claims and `source.find`'s data; the other hook points' data come with their steps (the blocks with 4.1).

### 1.2 The manifest and its checks

- Parse a manifest from a folder, an archive or bytes served; `locales/<lang>.json`; every `%key%` resolved per language, English required.
- The checks a schema cannot make (smidja-extensions, `docs/core/manifest.md` §6): a command's `hook` is served, `ui.<kind>` and `ui.command` asked, the entries and `locales/en.json` exist, a served manifest asks for nothing more than the file.
- The permissions: the profile's table as data (what each gives, its default, always given), the grant and its check `Allowed(grant, permission) bool`.
- The icon: a name of the system's icons, or `{"file"}`: the file present, SVG or PNG, square, at most 64 KiB, a PNG at least 128 px, an SVG without scripts, outside references or `foreignObject`; a failure keeps the extension and shows the fallback, with a line in the review. Served at `/ext/<id>/icon` (5.1's route pattern, earlier).
- Hashes: the manifest's and the program's SHA-256; for `node` and `python`, every file of the folder.
- The package: `.smidja-extension` checked as the family's container, by the same rules as smidja-marketplace's `internal/container` (paths relative with `/`, no `.` `..` or empty part, no `\` `:` or NUL, no case twins, no links; limits of 256 MiB, 5,000 entries, 1 GiB unpacked; `META/files.sha256` sorted, LF, complete, every hash matching; `META/signature` over it). The code is ported from there (both MIT, standard library only) into `internal/extensions/pack`, then unpacked with every path checked to stay inside the folder.
- The key and the fingerprint as the family has them: Ed25519, `ed25519:` and the first 16 bytes of the SHA-256 in lower-case base32 without padding, shown in groups of four.

**Tests**: fuzzing of the manifest, the locales and the package reader; the shared package vectors of 0.2 give the expected verdicts; each check's failure. **About 650 lines.**

As built, where it differs:

- **Two packages, both pure** (depguard `extensions-pure` holds both): the manifest's checks, the locales, the icon's picture and the permissions in `internal/extensions`; the package in `internal/extensions/pack`. Neither reads a disk: the checks take the extension's files as `Files` (`ReadFile`, which `os.DirFS` and a package's `FileMap` both give), nil for a manifest without files. Parsing a folder, unpacking an archive with every path checked, and the folder's hashes (the manifest's, the program's, every file's for `node` and `python`) come with the step that reads the disk (2.1, 2.6).
- **The manifest**: `CheckManifest(b, files) Checked`: the schema, then the checks after it as `Finding`s, each a stable code for the interface's words (`hook-not-served`, `event-not-wanted`, `not-asked`, `later`, `host`, `file-missing`, `locales-missing`, `locales-invalid`, `key-missing`, `icon-missing`, `icon-picture`, `versions`, `id-twice`, `tag-twice`, `schema`), its path and the value concerned, some only warnings (a key missing in Czech, `wantsPreview` without `file.preview`, a permission only a later app gives, the icon's picture failing). `CheckServed(file, served)` adds the served manifest's: the same id and app, nothing more asked, no `run`, its texts resolved. The rules: a command with `hook` needs that hook point, one without needs `files.command`; a place needs `view` and `ui.<in>`; `sourceFind` needs `source.find`, which needs `sources.claim`; `files.command` and commands need `ui.command`; an event is named in both `events` and `hooks` and needs `events.files` or `events.tags`; `declaresSourceHosts` needs `file.sources`; the declared `tags` have each name once, letter case ignored; a declared host is a host name. `run` per runtime is the schema's; the entries (each per-platform one too) and the components' are looked for in the files.
- **The permissions**: the profile's table as data (`Permissions`, each with its default and the given file's fields it lets the app send), `Grant` (the store's JSON list), `NewGrant` from what is asked, `Allowed(grant, permission)`, `AsksMore` (a changed or served manifest's extra), and `Give(file, grant)`, the given file with only what is granted. A test holds the table to the schema's names and to `GivenFile`'s fields.
- **The package**: `pack.Read(data, limits) Verdict`: `Check` (the container, ported from smidja-marketplace with the hashes visited in path order, so a package wrong twice is always refused for the same), then the manifests by app (`extension.json` or `extension.<app>.json`), the app's checked in full with a semantic version, the others agreeing on id, version and publisher. The reason codes are the vectors' (`zip`, `limits`, `path`, `case-twin`, `link`, `list-format`, `unlisted-file`, `missing-file`, `hash-mismatch`, `signature`, `manifest`, `manifests-differ`, `icon`); a test runs every vector against `verdicts.json` and the fingerprints of its keys. `Fingerprint` and `Grouped` as the family has them.
- **The icon**: a missing `icon.file` refuses the package (`icon`); a picture failing its checks (the marketplace's, ported) is accepted with `IconFallback` and a warning finding, where the vectors (`iconFallback: true`) record the marketplace's refusal.
- **Windows twins and SVG** (review fixes): a path with a part ending in a dot or a space is refused as `path` (Windows drops them, so `run.exe.` would unpack onto `run.exe`), and unpacking refuses one too. An SVG (an icon, a view's `image`) is read with `encoding/xml` against an allowlist (`svg.go`, `CheckSVG`): shapes, gradients, clip paths, masks, `use`, `text` and their paint attributes; no `style` element or attribute, no script, foreign content, animation, entity or doctype; `href` only `#id`; no `url(` but `url(#id)`. This is stricter than smidja-marketplace's ported blocklist, which should follow; the shared vectors pass both.
- **The copies again**: synced at smidja-extensions' `25a19c0` (declared tags, a folder in batches, `declaresSourceHosts`): `Manifest` gains `Tags` and `DeclaresSourceHosts`, and their negative cases of `check.py` are in the tests; the `files.command` request's `batch` comes with its type in 3.1.
- **Found in smidja-extensions**: the profile's example manifest (`examples/explorer/manifest.json`) has a `settings` place without `ui.settings` asked; its test lists that finding as known, to fix there.

### 1.3 The loopback check, shared

- The check of `internal/models/serve` (`loopbackClient`, the address check behind `OwnServer`) moved into one small package both use: an address is loopback after resolving, no proxy, no redirect.
- `internal/models/serve` uses it unchanged in behaviour.

**Tests**: the existing serve tests pass; names resolving elsewhere, `0.0.0.0`, IPv6 forms. **About 150 lines.**

### 1.4 `internal/extensions/call`: the client

- `POST /hooks/<hook>` and `GET /extension`; the envelope; headers (`User-Agent`, `X-Smidja-Key`, `X-Smidja-Call`, `X-Smidja-App`); the loopback check per call.
- Limits on the body each way, timeouts per hook point, the `ndjson` progress lines read at most every 250 ms, 204 for events.
- Retries for background calls after 2 s, 10 s and 60 s with the same call ID; `retryAfter` honoured, at most an hour.
- A failed call classified: refused, timed out, too large, not JSON, invalid, an `error` with its code.
- Depguard: `net/http` only here, in `internal/models/serve` and `internal/models/fetch`.

**Tests**: against `httptest` servers: each limit, a redirect refused, a slow server, a body that never ends, progress lines, retries with one call ID. **About 600 lines.**

As built, where it differs:

- **The API**: `call.New(Options)` checks the address (`http://`, a port, the host `127.0.0.1`, `::1` or `localhost`, an optional path prefix, nothing else); `(*Client).Handshake` gives the manifest checked, its bytes and the versions shared; `call.Do[Req, Rep](ctx, c, Call[Req])` makes a hook call and returns the reply's `ok`; `call.Raw` sends a body as it is, for the conformance check only. A failure is a `*call.Failure` with its `Kind`: `refused`, `dropped` (the connection closed before a reply), `timed_out`, `cancelled` (the caller gave up), `too_large`, `not_json`, `invalid` (the schema, a status, a redirect, a stream with no reply), `error` (the tool's, with its code, message, `retryAfter`, `needs`), `request` (the app's own request refused by the schema, never sent), and from the handshake `other_app`, `needs_newer_app`, `too_old`.
- **A connection per call for a name**: for `localhost` keep-alives are off, so the name is resolved and checked at every call, as the protocol says. A literal loopback address (`127.0.0.1`, `::1`) cannot resolve elsewhere, so its connections are kept; each new one is still checked when dialled, and no redirect is followed. `call.New` keeps its own copy of `Options.Timeouts`.
- **The reply's limit per hook point**: 8 MiB for `view`, `action`, `files.command` and `canvas.call`, whose replies may carry an image block or a canvas; 256 KiB for the handshake, `source.find` and the events. A stream of progress lines is held to the limit as a whole.
- **Progress**: a line is passed on at most every 250 ms; the lines between are read and dropped.
- **Retries** (only `Call.Background`): after a refused, dropped or timed-out call, a status of 500 or more, or the errors `unavailable`, `rate_limited` and `internal`; `retryAfter` replaces the wait it falls on (at most an hour); attempts 1 to 4 with one call ID and one `at`. `invalid`, `not_found` and `unsupported` are never retried.
- **A retry finds the tool again**: `Call.Resolve` gives the client of each retry (the feature's `Do` asks `ready` again, so a tool started again on another port is reached there, and one switched off or gone ends the retries with the last failure).
- **Headers**: `X-Smidja-App` on the handshake only, `X-Smidja-Call` on hook calls only; the key on both. The client logs nothing and no error holds the key.
- **Depguard**: no rule held `net/http` to a list of packages, and the app's own server (`routes.go`, the shell) uses it; the new rule `extensions-requests` keeps it out of everything under `internal/extensions` and `internal/app/feature/extensions` but `call` and `exttest`.
- **A served manifest with `run`** is not refused here: that is one of 1.2's checks.
- **The handshake's tries**: its 3 s are split into three tries of 1 s, each on a connection of its own (`req.Close`), bounded by the caller's context and the whole time; a try that runs out of its share or whose connection drops is made again (the GET changes nothing), a refusal, a status or a bad manifest is not. A filter on the owner's machine was seen to hold a loopback connection after it was made, and nothing else ends a request written but never answered. `(*Client).CloseIdle` closes the connections a client used once keeps (a conformance check's, an address not added). The tests (the conformance rig, the feature's rig) give the handshake and the hook points they do not slow on purpose 30 s, in place of source.find's minute and files.command's ten, so a stall fails sooner. This machine's filter was seen to hold a new test binary's first loopback flows for 10 to 40 s, new connections too, with their I/O not cancelled meanwhile: a run then fails every call at once with `timed_out` and passes when run again; 5 s turned every such hold into failures, and no try on a new connection gets past it.
- **Open, for the owner**: a stall detector for the POST hooks. A POST cannot simply be sent again on a timeout (the tool may have acted), so the reviewer's design is `Expect: 100-continue` on each hook call: a try whose `100 Continue` came is watched for the reply's first byte for a short time of its own, and when none comes the request is sent again on a new connection with the same call ID (the tool's retry rule makes that safe). Not built: it needs every tool to answer the `100` (Node's and Go's servers do), and the owner decides whether the filter's stall is worth it.

### 1.5 `internal/extensions/exttest`: the fake and the conformance check

- A fake extension on `httptest`, scripted per hook point (an answer, a delay, an error, a crash), recording every request; the profile's examples as its default answers.
- The conformance check as a library (`Check(ctx, address) []Result`): the checks of `core/hooks.md` §9 in smidja-extensions, against generated data only; used by `rl extension check` (2.4) and by the tests.
- The fake also built as a small program (`cmd/extfake`) for live checks.

**Tests**: the check passes the fake, and fails a fake scripted to break each rule. **About 500 lines.**

As built, where it differs:

- **Two packages**: the fake is test support (`internal/extensions/exttest`, depguard `test-support`, `cmd/extfake` exempted by name), but the check is used by `rl`, which is not a test; it is `internal/extensions/conform`: `conform.Check(ctx, address, Options) []Result`, each result a check's `Name` (`handshake`, `hook`, `events`, `bad_request`, `unknown_hook`, `key`, `retry`, `views`), the hook point, `pass`, `fail` or `skip`, the failure's kind and code, and a detail.
- **The fake**: `exttest.New()` serves `exttest.Manifest()` (every hook point and event of profile 1, a command, a place, a component, `source.find` in the background, `checksKey`), refuses a key other than `DefaultKey` with 401, answers `unsupported` to a hook point it does not serve, `invalid` to a request the schema refuses, 204 to events. `Script(hook, Script{…})` sets a status, a body, progress lines, a delay, a crash, a body that never ends, an answer that differs on every call, or takes bad requests; `SetManifest`, `SetKey`, `SetUnknown` break the handshake's and the rules' side; `Requests()` records every request; `Serve(t)` serves it on loopback.
- **Default answers**: generated in Go, valid against the schema (a test checks), not read from `testdata/`, which a program cannot embed from a parent folder.
- **The checks' passes**: a hook point passes with `ok`, or with an error other than `internal` and `unsupported` (generated data may fairly get `not_found`); a wrong key is refused by 401, 403 or any error; a retry with the same call ID (attempt 2) gives equal JSON or the same failure; events pass a batch, a `reset` and a gap in `seq` each answered 204 or `ok`.
- **Views** are checked against the schema only; "no block left out, no label missing" needs the blocks' package and joins the check with 4.1.

### 1.6 Runtimes

- `internal/extensions/runtime` (pure): the table of runtimes (`exe`, `node`, `python`, `command`, and `docker`, moved here from stage 8 on 2026-12-10 as the dead-link checker runs in Docker): their program, version command and its pattern, the download page, how each starts; `requires` compared on dotted numbers; `{port}` in `args`; for `docker`, the engine answering (`engine_down` apart from missing), the image pinned or only tagged, the port bound to 127.0.0.1, the key passed by name, never by value, and the container stopped by name.
- `contracts.Platform` gains what the table needs: find a program on `PATH` or a set path, read its version (a short run with a timeout), start a process bound to a job object with a memory cap and a process count, without a window. On Windows in `internal/platform/windows`; the fake platform answers from a table.

**Tests**: the table against fake answers (missing, too old, `py -3` versus `python3`, the Store alias, Docker's engine up and down); on Windows, a test program started in a job object and ended with it. **About 450 lines.**

### 1.7 The stores

- A migration pair in `library.db`: `extensions` (id, form, where, address, manifest JSON, its hash, the program's hash, the grant, the scope, on, added, seen, the key) and `extension_results` (file, extension, hook, extension version, payload JSON, at; one per file, extension and hook).
- `contracts.ExtensionStore` and `contracts.ExtensionResultStore`; `sqlitelib`, `memlib`, `libtest`; `libtest/changes.go` rows with the areas they mark.
- The data folder: `logs/extensions/<id>.log` and `logs/extensions.jsonl` named in `internal/datafiles`, removed by `internal/uninstall`; `extensions/<id>/` for unpacked archives.

**Tests**: the shared suite on both stores; the migration down and up. **About 500 lines.**

## 4. Stage 2: the feature and the source lookup

The milestone **M1c** (after M1 and M1b, [§0](#the-first-extension-the-dead-link-checker)): the owner adds the source lookup sample, agrees to its command, and Find source online fills Sources from it.

### 2.1 The feature

- `internal/app/feature/extensions`: `Extensions` over `base.Base`, taking only the stores it uses. The registry: add from a folder, an archive or an address; the handshake on add, on start, every 10 minutes while in use; the comparison of smidja-extensions' `docs/core/protocol.md` §4; on and off; one switch for all; the switch-off after three failures a minute; the call log (one JSON line a call, rotated as `mcp.jsonl` is).
- `ExtensionService` in `internal/api`: list, add, test, switch, grant, scope, remove (keep or drop results), log lines; DTOs in plain types and Unix milliseconds; `live("extensions")` events.
- The assembly in `internal/app/extensionsuse.go`, wired in `internal/shell`.

**Tests**: with `exttest`: add, handshake refused for another `id`, a new version kept, a hook gone dropped, more permissions asked not granted, three failures switching off. **About 800 lines.**

As built, where it differs:

- **The feature**: `extensions.Extensions` (`internal/app/feature/extensions`) over the base, on a small interface of the stores it uses (`ExtensionStore`, `ExtensionResultStore`, `SettingsStore`, `FileLookup` for the scope's library folders). What a run knows of each extension beside its row (reachable or not, the served manifest, the last failure, the failures of the last minute, what it asks beyond the agreed, the warnings) is held in memory; the row's `manifest` is the manifest the owner agreed to, its texts resolved to `{en, cs}`, `manifest_sha256` the file's hash.
- **Adding**: a folder is read through `contracts.Files` (the owner's files; `extension.explorer.json`, then `extension.json`); a package through `pack.Read`, then unpacked into `extensions/<id>/` (`extensionfiles.go`, the one file that writes there, named in `.golangci.yml`; every path checked to stay inside; Remove takes the files the data folder's list names, then the empty folders); an address by its handshake, then `Check` and `CheckServed` of the served manifest against itself (no `run`, no `%key%`). Every extension is added **off**, granted only what is always given (`NewGrant(asked, nil)`): the owner grants and switches on (2.5). The program's hash: `exe`'s entry for this system, every file for `node` and `python`, none otherwise.
- **Agreeing is the review's Agree**: `Agree(id, ticked)` grants among what the manifest asks now and agrees to that manifest: a changed file read again (its hash, its warnings), or what an address served. Switching on a folder or archive whose file changed is refused (`extension_changed`) until then. `Grant(id, ticked)`, the page's, grants only among the permissions of the manifest agreed to and agrees to nothing new; the page's list is read only while a review waits.
- **The comparison**: another `id` or `app` → reach `other_extension`; a new version → the row's `version`; for an address, the served manifest replaces the stored one (a hook point, place or command gone stays gone) unless it asks for more, which is shown as `asksMore` and waits for Agree; for a folder or archive, the served manifest is what the app uses, and one asking beyond the file is refused. `needs_newer_app`, `too_old` and `unavailable` (with `needs`) are reaches of their own.
- **The switch-off**: `Do[Req, Rep](ctx, x, id, call, files)` makes every hook call (2.3 on): it checks the switch for all and the extension's, logs the line, and counts a failure (timed out, dropped, too large, not JSON, invalid, the errors `invalid` and `internal`; not refused, cancelled or the app's own request). Three within a minute set it off (`off: "failures"`) and send `extensions.changed` with the notice `switched_off`.
- **What a handshake writes**: only the version and, for an address, the served manifest and name (`SetExtensionServed`), and only when the manifest differs as JSON; Agree writes what it agreed to onto the row read again just before (`putAgreed`), Grant only the grant, and agrees to the served manifest's bytes as served. A switch or scope changed meanwhile stays.
- **The handshakes**: a job `extensions` in the plan (after `updates`, stopped in `StopFirst`, which also closes the call log), a `Periodic` 5 s after the start and every 10 minutes, over the extensions that are on; and on add, Reach (Try again) and Switch on (a kick). A tool with `run` and no address is `not_started`: `Extensions.Launch` is 2.2's.
- **The call log**: `datafolder.CallLog[T]`, the MCP's log made generic (`CallFile` is `CallLog[mcp.Call]`); `logs/extensions.jsonl` keeps 500 calls in memory, Settings shows the latest 20 of one. A line: `at`, `extension`, `hook` (`extension` for the handshake), `call`, `files`, `result`, `ms`, `sent`, `got` (the bytes of the last attempt's request and reply as they went over the wire, `call.DoSized`); never the key.
- **The service**: `ExtensionService`: `List`, `AddFolder`, `AddFile`, `AddAddress`, `Reach`, `Test` (`conform.Check`), `Switch`, `SwitchAll`, `Grant`, `Scope` (library folder IDs, none is all), `Remove`, `Calls`; the switch for all is the setting `extensionsOn` (on when never written). Settings › Storage counts the new files under Other, as it does `mcp.jsonl`; a kind of their own comes with 2.5's words.

### 2.2 Starting a tool

- A tool with `run` started when first needed: the runtime checked (1.6), a free loopback port, `SMIDJA_PORT` and `SMIDJA_KEY`, its output to its log, ready when the handshake answers within 15 s; stopped when idle, switched off or the app quits; three exits a minute switch it off.
- The owner's consent to the exact command, kept with the program's hash; a change turns the extension off until agreed again.
- The start after a crash: a marker written while a call runs; at the next start, if it is there, the app offers to switch extensions off and names the one.

**Tests**: with `cmd/extfake` as the program: started, ready, idle stop, a crash counted, a changed hash. **About 500 lines.**

As built, where it differs:

- **The tools**: `extensions.Tools` (`tools.go`), set up by `Extensions.UseTools`, which sets `Launch`; the assembly hands it `datafolder.OpenToolLog` for `logs/extensions/<id>.log` (one file, emptied when a write would pass 2 MiB; a line of the app's own at each start, exit and stop). A start: the runtime checked and the consent compared (below), a port from `loopback.FreePort` (shared with the model servers), `runtime.Start`, `Platform.StartInJob` with `SMIDJA_PORT` and `SMIDJA_KEY` in `Env`, 1 GiB and 16 processes, in the extension's folder; ready when the handshake answers within 15 s (a refused, dropped or timed-out connection is a tool not listening yet, so Docker's port opening before its container listens is waited for); the served manifest is then compared as at every handshake. Two calls at once start it once. Stopped after `idleAfterMinutes` (default 10) since its last call, never during one; when switched off (one, or the switch for all), switched off after failures, turned off by a change, removed, and when the job stops (the app quits). Docker's `Launch.Stops` run through `ProgramOutput` (15 s each) before the job ends. An exit by itself counts as a failure does (`h.count`): three in a minute switch it off with `switched_off`; the next call starts it again otherwise. The ten-minute handshakes reach only tools running: they never start one.
- **The consent**: the command is `runtime.Shown` (the program's path and every argument, `{port}` and docker's `{random}` in place of what each start chooses, quoted where needed), kept in the row's `Command` by **Agree** (when the runtime is ready) beside `ProgramSHA256`. Switching on and every start check the runtime and compare both with now: a runtime not ready is `extension_runtime` (values `runtime`, `status`, `requires`, `download`) and stays off; a change sets it off with `Off: "changed"` and refuses with `extension_changed` until Agree agrees again. For docker the image's digest is in the manifest (the schema pins it), so the manifest's hash covers it.
- **The crash marker**: `extensions-calling.json` (a small file, `datafiles.ExtensionCalling`), written when the extensions with hook calls under way change (handshakes are not counted; the conformance check is) by one writer in the background, so a call never waits for the disk: each change is a generation, and the writer writes the newest not written yet, changes meanwhile in one write, through `smallfile.WriteUnsynced` (no flush to the disk: a marker a power cut leaves broken reads as none). A write that fails (a rename refused a while) is logged at Warn and tried again, up to five times 100 ms apart, so a marker left naming a call that ended, a false crash, is rare. The quit (the job's stop) ends the writer and writes the marker empty. `ReadCrashMarker` at the start (in `UseExtensions`) holds the notice `crashed` naming the first one in `ExtensionList.Notice`, and writes the marker empty; switching that extension off, the switch for all off, or `DismissNotice` answers it.
- **For 2.5** (additive in `internal/api/extensions.go`): `Extension.Run` (`ExtensionRun`: `runtime`, `status` of the last check, `program`, `version`, `engine`, `requires`, `download`, `image`, `pinned`, `command` now, `agreed`, `running`, `idleMinutes`; `runtime` is "" for a tool the owner runs); `ExtensionService.CheckRun(id)` checks the runtime now and gives it, for the review before Agree; `ExtensionList.Notice` and `ExtensionService.DismissNotice()`; the reaches `needs_runtime` and `not_ready`; the refusals `extension_runtime` and `extension_start` (`why`: `start`, `exited`, `not_ready`); the notice `crashed`. The words of each are 2.5's.
- **The image pulled first**: a docker tool's image is looked for with `docker image inspect` (30 s) before its first start; when the engine lacks it, `docker pull` runs through `contracts.Platform.ProgramOutput` with its own limit (`pullWithin`, 30 minutes) on a line of the Queue of its own (`api.JobPull`, its model the extension's id, shown under Started elsewhere while it runs), so the handshake's 15 s never have to cover a download. A pull that fails refuses the start with `extension_start`, `why: pull`.
- **Tests**: the fake platform's job serves exttest's fake on `SMIDJA_PORT` with `SMIDJA_KEY`, as `cmd/extfake` does when started so (it now reads both): started by the first call, ready, the same tool for the next, idle stop; three exits switching off; a changed program off until Agree; docker's arguments (the key by name only) and its stop by name; a runtime missing refused; the crash marker read at the next start. No real program or Docker runs.
- **Stops** (review fixes): `Stop` returns at once and the tool ends in the background (Docker's stops, then the job); `StopAll` at the quit stops every tool and waits for all together, at most 20 s; Remove of an archive waits for its tool before its files go. A stop during a start marks it: the start ends what it started (Docker's container too) and the calls waiting for it are refused as off. A tool that exits during a call is one failure, the exit's: the dropped call is not counted again. A handshake answered after the tool's process ended (another program took the port) is not the tool (`extension_start`, `exited`); one serving another id is refused by the comparison before the tool is kept. The key is still sent to whatever holds the port first: a per-start nonce the tool echoes would need the protocol.

### 2.3 `source.find` on demand

- The given file built from the grant (`file.facts`, `file.md5`, `file.sources`, `file.thumbnail`, `file.preview`, `file.path`, `file.bytes`), the privacy rules applied unless switched off for that extension, `"held": true` when they hold a file back.
- Each part given recorded in `sent_log` ("given to <extension>").
- Claims checked and kept in `extension_results`; `sources.Input.Extra` reads them; a producer `c.ProducerExtension`, not in `c.SourceProducers`, so a read of the sources keeps it; its trust row in `internal/merge`, capped; the sources' version folds in each extension's `id@version`.
- The command Find source online (one file and a selection, up to the manifest's `max`), a line in the Queue, Cancel.

**Tests**: `derive_test` (extension claims settle a site, a re-read keeps them, the cap); the feature with the fake (the grant decides what is sent; `sent_log` rows; `denied`). **About 600 lines.**

As built, where it differs:

- **On 3.1's runs**: the branch builds on `feat/ext-commands` (merged in). Find source online is a manifest's command with `hook: source.find` (and `source.find` among its hooks): listed by `ExtensionService.Commands` with `hook: "source.find"`, shown in "Extensions ›" of the files selected, run by `RunCommand` on the same Queue line (`api.JobExtension`, Done of Total the files) with the same Cancel, ending with `extensions.ran` whose `written.claims` counts the files a source was found for (the toast "<extension> found a source for n files"). It needs `sources.claim` granted besides `ui.command` (`extension_denied`, `permission: sources.claim`); without it nothing would be kept or shown, so it is refused rather than run. One file a call, one after another: the manifest's `concurrency` is not used yet. A `files.command` run is now given no preview.
- **The given file** (`internal/app/extensiongive.go`, 3.1's `Give`, with `extensiongiveparts.go`): the metadata without the place (`{part, fields: [{label, value}]}`), the place (`file.location`), the stored thumbnail (WebP, at most 512 px) and a preview (the viewer's JPEG made smaller to 2,048 px), each made only when granted. The never-send rules always apply: the per-extension switch that turns them off waits for the extension's page (2.5) to show it. A file held back is not called at all (board 196, 11), and counted apart; one outside the scope is passed over. `file.bytes` is not given yet.
- **Sent**: each file a call gave is a `sent_log` row, producer `extension`, host the extension's ID, `what` the parts given (`facts`, `md5`, `sources`, `metadata`, `location`, `description`, `note`, `thumbnail`, `preview`, `fullPath`; `refs` for a file held back), written whenever the request went out (`sent`): an answer, the tool's error, a time out or a dropped connection, not a request the app refused to build, a connection refused or a refusal before the call; for `files.command` the same. The viewer's Sent lists them as "Given to <name>: …" (`SentLine.extension`); its title stays "Sent to assistants" until the viewer's part (board 196) is built.
- **The claims**: `not_found` is `[]`. At most 20 kept, a confidence of 0 to 1, addresses only `http` and `https`, each naming a site, a post, an artist or a name; the reply as checked is the result's payload (`extension_results`, hook `source.find`, the version of the manifest the app goes by). The claim's site is the list's, else the post's (`sites.OnSite`), else none; its artist and named roles (`artist`, `character`, `series`, `person`, `general`) are stated names.
- **In the sources**: `sources.Extra` (`model "<id>@<version>"`, `Cap`, the claims) in `Input.Extra`, read by the pass once a chunk through `Reader.Extra` (the feature's `Extra`; the assembly wires it in `UseSources`). Derive weighs them, capped (`Extra.Capped`: `Cap` or 0.75, never past 0.9), to settle the site and its post, and writes no evidence of them: the extension's evidence is one row a file (`sources.ExtraEvidence`: the claims folded, the strongest's site and post, every claim's names at its confidence), written by the feature when the result is kept, dropped (every version's) when the extension is removed with what it found; `SaveSourceRead` never touches it. The merge reads it at rank 3, `p` 0.75 (`c.ExtensionCapDefault`), a name never past 0.9 (`c.ExtensionCapMost`).
- **The version**: the reads' version is `sources.VersionWith` of the extensions whose manifest serves `source.find` (`Reader.Versions`, the feature's `SourceVersions`), so adding, updating or removing one has the whole library read again at the next whole look (the start); the batches' grouping keeps `sources.Version()`.
- **Not here**: the viewer's part (board 196: the matches, Use this source, Ask again, Forget what was found, "found by" on a claim in Sources) is the place's, stage 4; the viewer has no Find source online of its own until then (the browser's context menu has it).

### 2.4 `rl`

- `rl extensions list|on|off`, `rl extension check <folder or address>` (the library of 1.5, its report as text and `--json`).
- Rows in `internal/capabilities/capabilities.json`: `rl` may use them, `mcp` may not.

**Tests**: the commands against the fake; the capabilities test. **About 250 lines.**

As built, where it differs:

- **The commands**: `rl extensions list`, `rl extensions on [id]`, `rl extensions off [id]` (no ID is the switch for all) ask the app (`instance.CmdExtensions…`, `Request.Extension`), which answers `shape.Extensions` (`internal/app/commandextensions.go`, over the feature's `Switch`, `SwitchAll` and the service's `List`); plain output is one extension a line: ID, on or off and why, reach and failure, version, English name, folder or address.
- **`rl extension check <folder>|<address> [--address <address>] [--key <key>] [--json]`** never asks the app: a folder's `extension.explorer.json` or `extension.json` read from disk and put through `extensions.CheckManifest` (rows `manifest`, `fail` or `warn` with the finding's code and path); an address (`http://` added when missing) through `conform.Check`, then its served manifest through `Check` and `CheckServed` against itself, as the app does on add (rows `served`); a folder with `--address` both, the served manifest held to the file. The key is `--key`, else `SMIDJA_KEY`. `--json` prints `shape.Checks` in a `shape.Reply`; a failure exits 1. The checks send the app's version as a constant in `cmd/rl` (rl has no version of its own).
- **Capabilities**: `extensions.list`, `extensions.on`, `extensions.off` and `extension.check`, `rl` only; ADR 0028's table. The public shapes `Extensions`, `Extension`, `Checks`, `Check` in `internal/shape` with their goldens (new shapes keep version 1).
- **The call ID** (from 3.3, built here): `rl` reads `SMIDJA_CALL` and sends it as `Request.Call` with every request. The feature notes each hook call under way by its ID while `Do` runs (`underway.go`, `Extensions.CallOf`); the app refuses a command whose call is not under way (`invalid`), and `extensions on` from within one; otherwise the command runs with `base.AsExtension`, so its undo step's arguments are `by: extension`, `extension: <id>`, `call: <call id>`. **Left for later**: 3.3's loop guard reads those arguments (the step's or the change's actor); the undo history's words for a step by an extension (the UI shows it as the owner's until then, `stepText.ts` knows only `mcp`); a call 2.2 or 3.x makes outside `Do` must note itself under way the same way.

### 2.5 Settings › Extensions and the viewer's sources

- From boards 189, 191, 193, 194, 196 and 201: the list; Add with the notice, the command, the hosts and the permissions (folded past 12, board 201); the extension's page; Test; the log; runtimes found; developer mode.
- Find source online in the viewer and the context menu; "found by <extension>" on a claim in Sources; Sent showing "given to".
- `frontend/src/api/extensions.ts` alone calls the service; `frontend/src/extensions.ts` holds the state; text in `frontend/src/i18n` in English and Czech.
- The guide's chapter 12, Extensions, is written ahead of the interface from the boards (`docs/guide/{en,cs}/extensions.md`, `extensions-in-use.md`, and for authors `writing-extensions.md`, `extension-blocks.md`, `extension-ideas.md`): bring its words on screen in step with the interface as built.

**Tests**: Vitest for each view and the state module. The app run on generated folders with `cmd/extfake`, looked at against the boards. **About 900 lines.**

As built (M1's part: the list, Add, the page; the viewer's part and the guide's chapter wait for M1c):

- **Where**: Settings › Extensions, after Assistants (MCP); its row counts what needs attention as an alert. `api/extensions.ts` alone calls `ExtensionService`; `extensions.ts` holds the list, the page shown, the filter, the calls, the last Test and the dialogs, and registers `live("extensions")` (it reads the list at the start, so the notice of a crash is said even with Settings closed); `extensionstate.ts` is the pure part: the state of a row in the order they win (all off, switched off after failures, changed, needs, needs a runtime, to review, asks for more, then the reach while on), the filters, the trust, the profile's permissions with their group and default (a copy of `internal/extensions/permissions.go`'s table, which Go does not send). The views: `Extensions.tsx` (the list), `ExtensionPage.tsx`, `ExtensionDialogs.tsx` (Add, the review, Remove), `ExtensionStateBanner.tsx`, `ExtensionScope.tsx`, `ExtensionActivity.tsx` (Activity and Check), `ExtensionParts.tsx` (name, trust, state, What it starts), `extensionText.ts` (every code's words). The design system's `PermissionList` and `TrustMark` are ported to `ui/`.
- **The list** (board 189): Extensions on, the Banner while off, Installed with Add (From a file…, From a folder…, By address…) and the filters All, On, Needs attention (n); one Table (the icon and name, version, trust, state), sorted by name; a row opens the page, its menu has Open, Switch on or off and Remove…. No extension: the empty state with Add from a file.
- **Add** (boards 190, 194): each way is a Dialog with a Field (the folder's starts with the folder open in the browser), never the system's dialog; a refusal is worded under the field (a manifest's finding or a package's reason by its code). Go adds the extension off; the review (board 190) follows: the head with its trust, the notice (Not signed as a warn Banner), What it asks for as a `PermissionList` ticked as the profile offers (the declared tags on `tags.add`'s line), What it starts (`CheckRun`'s command and runtime, with Switch on after installing disabled while the runtime is not ready), the services it names (with "the sites named in the files' sources" when declared), Switch on after installing. Install is `Grant` (and `Switch` when asked) and a toast with Open; Cancel removes what was just added. A changed command or manifest, or a tool asking for more, opens the same review from the page's Banner (Agree).
- **The page** (board 191): back, the head (icon at 32 px, the name with form and version, On, Remove…), the trust and the state, the state's Banner with its one action (board 193), Overview (about, where, contacts, homepage, added, last answered), Permissions and scope (the list editable, each change a `Grant` of the granted with one more or one less; Which files with the library folders, the last one ticked kept; What it starts), Activity (the latest 20 calls), Check (`Test` with the results in a Table). Remove asks, with Also remove what it found.
- **Notices**: `switched_off` is a danger toast wherever the owner is, Switch on again and Open; the crash at the last run (`ExtensionList.Notice`, `crashed`) a danger toast with Switch extensions off and Keep them on (`DismissNotice`).
- Where it differs from the boards: the Add ways type a path or an address in the app's own dialog (the app has no folder or file chooser of its own yet, and the boards' chooser is the system's); From a folder… shows without developer mode, which Go does not keep yet, and Check (board 194) shows on every page; the list has no Publisher column and the page no README, changelog, Results, Version, never-send switch or log buttons (the service sends none of them yet); the crash notice is a toast, not the start's dialog; `extensions.changed` is not registered with a type in `internal/shell`, so its notice is read as unknown and narrowed; the declared tags and `declaresSourceHosts` are read the same way until the DTO names them.

### 2.6 Packages and versions

From smidja-extensions' `docs/distribution.md`:

- `rl extension pack <folder> [--key]` writes `META/files.sha256` and the signature; `rl extension keygen` makes an Ed25519 key pair and shows its fingerprint.
- Reading a package: every file listed with its hash and nothing more, the signature verified, the key remembered on first install and required of every update (`crypto/ed25519`, no dependency).
- Versions side by side in `extensions/<id>/<version>/`; the previous one kept for Go back; Remove deletes the app's own folders only.
- The ways in: the file chooser, a drop on the window, and a double-click (the installer registers `.smidja-extension`, the file reaches the running app through `internal/instance`'s pipe).
- The review before installing (board 190) and the update review (board 192), the permissions as board 201 when long; Export as a file.

**Tests**: the shared package vectors (0.2); a signature by another key refused on update; a downgrade; Go back and Remove; the double-click through the pipe. **About 600 lines.**

As built (the file chooser's way; the drop, the double-click and Export wait):

- **The packer**: `pack.Build(files, key)` (pure; `META/` of the folder left out, the list and the signature written, zipped in path order) and the key files (`PrivateText`, the seed in base64; `PublicText`; `ParsePrivate`). `rl extension pack <folder> [--key <key file>] [--out <file>]` packs the folder (`.git` anywhere and `META` left out; `node_modules` goes with the tool, as the app installs nothing), checks the result with `pack.Read`, and writes `<id>-<version>.smidja-extension`; `rl extension keygen <key file>` writes the pair (`<file>` and `<file>.pub`) and prints the fingerprint grouped. Neither asks the app or writes over a file. Capabilities `extension.pack` and `extension.keygen`, `rl` only; ADR 0028's table.
- **Versions side by side**: a package unpacks into `extensions\<id>\<version>\` (`extensionfiles.go`, still the one writer there); the same version installed again goes beside the one in use as `<version>~1`. The row's `Path` is the version in use; the previous one is the other version folder on disk (no column), shown as `Extension.Previous`. An update removes every folder but the new one and the one it replaces, so 2.1's layout (files straight in `extensions\<id>\`) goes at the first update, with no Go back to it; Remove takes the whole `extensions\<id>\`. `pack.Older` compares versions (numbers as numbers, a pre-release before its release).
- **The update** (`versions.go`): `ReviewFile(path)` checks the package; no extension of its ID is case `new` (the UI then calls `AddFile`, the review of board 190); one from a folder or an address is refused (`extension_not_package`); a key other than the one remembered, or none when there was one, is refused (`extension_signer`, values `before` and `signer`); otherwise the update is held as waiting (`Extension.Waiting`): its verdict without its files, with the file's path, size and SHA-256; `Update` reads the file again and refuses one changed since (`extension_changed`, the update forgotten), and the review (`ExtensionReview`) says only what changed: the case (`update`, `same`, `older`, `replace`), the key against the one remembered, new permissions, hosts, the sites of the sources, commands, whether `run` changed, the icon's fallback. `Update(id, ticked)` stops the tool, unpacks beside the version in use, keeps what was granted among what the new one asks and grants the new permissions ticked, remembers the key on first signing, writes only the version's columns (`SetExtensionVersion`), so the switch, scope and the agreed command stay as they are then (a command that differs now turns it off until Grant, as a changed folder does). `Forget(id)` drops the update waiting; `PendingUpdate(id)` reads its review again. `GoBack(id)` swaps the versions, the grant left as it is. Adds, `Update` and `GoBack` take one lock (`installing`), so two at once never remove each other's folder; a second `Update` finds no update waiting. Additive in `internal/api/extensions.go`: `ExtensionVersionAPI` on the same service, `Extension.Previous` and `Waiting`, the cases and the refusals `extension_signer`, `extension_no_update`, `extension_no_back`, `extension_not_package`.
- **The UI**: From a file… asks `ReviewFile` first and opens the update review (board 192, 1) for an installed ID, a refusal worded under the field (the keys grouped by four); `extensionupdates.ts` holds the review, Cancel (the update stays waiting), Update, Forget and Go back with their toasts (`extensionVersion`); `views/ExtensionVersions.tsx` draws the review, Go back's question and the page's Version part (installed, previous, folder, the update waiting with Review, Forget, Go back to); the list's state `updateWaiting`. Words `ext.update.*`, `ext.goBack.*`, `ext.version.*` in English and Czech.
- **Left for later**: the update waiting is held for the run only (the board keeps the checked package across starts); the drop on the window and the double-click (the installer's registration and the pipe); Export as a file; the changelog's entries; a swap waits for no call under way (the tool is stopped, as Remove does); Go back does not ask for a permission the older one lacks (it stays ungranted until the owner grants it on the page); the review's What it starts shows only whether `run` changed, not the command.

### 2.7 The live check

- `wails3 task livecheck` gains a check `extensions`: generated folders, the sample added from its folder, the consent given by UI Automation, Find source on a file, the claim in the viewer, the line in Sent. No system dialog (the folder is given by `REFLIB_PLACES` and the check's own path field).

**Done when** the check passes in Windows Sandbox. **About 150 lines.** **M1 reached.**

**Fixtures, prepared** (for M1's run with the dead-link checker, on this computer with Docker Desktop): `cmd/fakesites`.

- `go run ./cmd/fakesites serve [-addr 127.0.0.1:8790] [-slow 30s]`: the fake websites. `/ok/` 200, `/404/`, `/410/`, `/500/`, `/slow/` (no answer before `-slow`, past the checker's 10 s), `/redirect-404/` and `/redirect-ok/` (a 302 to `/404/` or `/ok/`), `/head-refused/` (HEAD 405, GET 200); any rest after the kind.
- `go run ./cmd/fakesites write -out <scratch folder> [-n 40] [-seed 1] [-base http://host.docker.internal:8790]`: `-n` one-colour PNGs, each with 0, 1 or 2 post addresses on the fake sites, the first in a gallery-dl sidecar `<picture>.json`, the second in `<stem>.yaml`, both `{post_url}`; the app reads them as the sidecars' post addresses (`internal/sources`) and gives them as `file.sources`' `sidecars[].postURL`. The same seed and count give the same folder; the first addresses take every kind once.
- `expected.json` in the folder: `{seed, base, tag: "dead link", totals: {files, links, dead, deadFiles, couldNotCheck}, files: [{name, addresses: [{url, sidecar, kind, verdict}], deadLink}]}`, the verdict `alive`, `dead` or `could-not-check` as the checker classifies it; the totals are what its toast states for the folder.
- A container reaches this computer as `host.docker.internal`, not `127.0.0.1`, hence `-base`'s default; Docker Desktop passes it on to the loopback, where `serve` listens. With an engine that does not, `serve -addr 0.0.0.0:8790` (Windows' firewall may ask once: start it before the check, never during) and `-base` the address the container sees. The checker asks at most two addresses of one host at once, so the folder's slow addresses take about 10 s each, two at a time.
- The tool's own end-to-end test with the same answers: smidja-explorer-extensions, `extensions/dead-links/internal/server/e2e_test.go`.

## 5. Stage 3: commands and events

**M2**: an example rule engine tags new files as they come; commands of extensions in the menus.

### 3.1 `files.command` and the menus

- Commands from manifests in a scope `extension` of `commands.ts`, added while running, labelled with the manifest's words; "Extensions ›" in the context menu; the palette; key help.
- The call with the picked files (scope `files`, `folder`, `app`, the manifest's `max`); a Queue line with the streamed progress; Cancel closes the connection.
- `ask` waits for the form block (4.4): until then a command with `ask` is shown disabled with "Needs a newer smidja explorer". Board 195.

**Tests**: the scope's entries appear and go with the extension; progress lines; cancel. **About 450 lines.**

As built, where it differs:

- **The types** (`internal/extensions/command.go`): `FilesCommandRequest` with `Batch {run, index, count}`, `FilesCommandReply` (`Toast`, `TagWrite`, `Open`, `View` as raw JSON, `RefClaims`), the scopes and `MaxOf` (the command's `max`, else 500, never past 500). A folder's request always carries `files` (`[]` for a folder of none), an app's none.
- **The feed**: `ExtensionService.Commands` (`api.ExtensionCommandAPI`, in `internal/api/extensioncommands.go`): the commands of the extensions on, granted `ui.command`, served through `files.command` (a command with `hook: source.find` is 2.3's), while the switch for all is on, by the extensions' names; each with its label and its extension's name by language, `max`, `asks` and `running`. The UI reads it at the start, when a context menu opens, and after each run (`frontend/src/extensioncommands.ts`, through `src/api/extensioncommands.ts`, as `src/api/extensions.ts` was not on `main` yet). They are not a scope of `commands.ts`'s typed tables, which are fixed at build time: the menus read them from `extensioncommands.ts`.
- **The menus**: "Extensions ›" after the app's lines, before the recycle bin, in the menu of the files selected (scope `files`) and of one library folder selected, and in the tree's menu of a library folder (scope `folder`); a line's hint is its extension's name, or the reason it is greyed ("Takes at most 100 files", "Already running", and "Needs a newer smidja explorer" for `ask`). Not yet: the command palette (the app has none; board 195's Ctrl Shift P waits for its own component), the key help's group (left out while no key is bound, and binding a key is the extension's page, 2.5), Manage extensions… (Settings › Extensions is 2.5's).
- **A run**: `RunCommand` checks the extension and the command (`extension_command_unknown`, `extension_needs_newer`, `extension_denied` for `ui.command`, `extension_too_many` past `max`, `extension_command_running` while the same command runs), plans the calls (a selection in one; a folder's files under it within the scope in path order, in batches of `max`; the app's one call) and runs them in the background, one after another. The given files come from the assembly (`internal/app/extensiongive.go`: `Give` and `FolderFiles`): the files in the extension's scope, a file the never-send rules hold back as `{ref, kind, held}`, the parts by `extensions.Give`: the facts, `md5`, `origin`, `sources` (the public shape) and `sidecars` (read now, `sources.Pass.Sidecars`), the model's description, the note, the path; metadata, location and the thumbnail come with 2.3.
- **The Queue**: one line of the kind `extension` per command (`api.JobExtension`, its model `<extension>/<command>`), Done of Total the calls, the tool's streamed progress as `Now` (`api.NowExtension`: its text, else its count), with Cancel; it is shown under Started elsewhere while it runs, not in a group of its own as board 195 (4) draws it (an open point for 3.5, which checks the Queue line against the board). Cancel ends the call under way (its late reply is dropped) and sends no further batch; the extensions' job stopping cancels every run.
- **The end**: the event `extensions.ran` (`api.ExtensionRan`): `done`, `failed` (the call's failure kind and the tool's code, or a refusal's reason) or `cancelled`, the calls made of their count, and from the last call its toast, what to open and whether it has a view (kept for its dialog since 4.6). The UI's toast says it (the tool's words "(from <extension>)", else the app's), and opens the search or the file asked for.


### 3.2 The profile's replies and writes

- A reply's `tags` (add and remove), `claims`, `open` (a search, a file) and `run` applied after the checks: each write against the grant, refused with `denied` naming the permission; all writes of one reply as one undo step named "<extension>: <command>" through `base.StepOf`; the counts' areas marked.
- A toast "From <extension>".

**Tests**: one reply, one undo step; a write not granted refused and logged; undo restores. **About 350 lines.**

As built, where it differs:

- **One step per run, not per reply**: as the profile's §5.2 has it, every batch's tags go into the one step of the run (`extension.command`, its args the extension's and the command's English names and the extension's id; the UI says "<extension>: <command>, N files"), made at the first write; a run that wrote nothing makes none. A cancelled or failed run keeps what its earlier batches wrote, in that step.
- **The checks** (`replies.go`): `tags.add` for add, `tags.remove` for remove, `sources.claim` for claims, else the write is refused as `denied` with the permission, logged as a warning and as a row of the call log with the result `denied`; a ref the call did not give is refused (`not_given`, counted); a name is matched as the library matches one (`tagkey.Alias` over the names and the other names); a name the library lacks is made with its kind only under add and only when the manifest's `tags` declares it (`PutTag` in the run's step, so undo takes it away again while no file has it); any other is refused (`unknown_tag`), and a name two tags answer to too (`ambiguous_tag`). The closest names the profile's error could suggest are not given yet. Tags are put on confirmed (`SetState`) or taken off (`TakeOff`); the store's writes mark the counts' areas (ADR 0051); the UI hears `tags.changed` for the files and `undo.changed` once at the end.
- **Claims** are kept as source.find's are (`keepResult`): checked, stored as the extension's result (hook `files.command`) in source.find's reply shape, stamped with the served manifest's version, written as the extension's evidence of the file (with its source.find claims), read by the sources (`Extra`), and the files' sources read again when the run ends.
- **The Sent list**: each call's files given get a row through 2.3's `recordGiven`, the one writer of an extension's Sent rows: producer `extension`, host the extension's id, what the parts given (`facts`, `md5`, ...; `refs` for a file held back).
- **The end**: `extensions.ran` carries what was written (`added`, `removed`, `files`, the tags `made`, `claims`, the `step`) and what was refused; the toast says it, offers Undo while there is a step, and adds the first refusal ("… was left out"). The tool's toast is shown as "<text> (from <extension>)". A reply's `run` (a command started by a reply) is not taken: `FilesCommandReply` has no such member, as the profile's §5.2 has none; `view` is kept for 4.6.


### 3.3 Events

- Per extension: a hub on `event.IDHub`'s pattern, the six events by the grant (`events.files`, `events.tags`), batched every 2 s after commit, in order across events with `seq`, at most 2,000 changes, a `reset` past it or after a dropped batch; held by the pause; nothing kept across a quit.
- `by` from the change's actor; the loop guard: a change made by this extension's reply, or by `rl` during one of its calls (`SMIDJA_CALL` handed to the tool and read back by `rl`), left out of its own events.
- Scope: a file outside the extension's folders never named; leaving the scope sent as a removal.

**Tests**: batches and `seq`; a gap after failures becomes `reset`; the loop guard through a reply and through `rl`. **About 500 lines.**

As built, where it differs:

- **Where the changes come from**: the library does not describe its changes (ADR 0051 marks only areas), so the shell hands `NewCore` the library wrapped (`app.WatchForExtensions` → `extensions.Watched`, `eventlib.go`, `eventtags.go`): every call passes through, and the writes the events tell of are told after they return without error, with the context they were made in. Nobody listening costs nothing but a map look-up (`Extensions.Listening`). A core on a library not wrapped (the tests', `cmd/measure`) sends no events.
  - `files.added`: a file listed new (`UpsertScan`, the folder's `ScanState` read before and after) is kept in memory until `ClaimNew` finds it new with no file it may be (one that may be is let go, as is one removed); one `AttachFile`/`ResolveIdentityChoice` attaches is a move instead; `ResolveIdentityChoice(found, 0)` and a missing or deleted file back at its path are added. Sent when the MD5 is known, not waiting for the thumbnail. A file listed before the app started and claimed after is not told.
  - `files.changed`: a listing that finds a file's size or modified time changed. `files.moved`: `MoveFile` (paths before and after), `AttachFile`, `ResolveIdentityChoice`; `MoveDir` as a reset. `files.removed`: `MarkDeleted` (`trashed`), `MarkGone`, `MarkMissing`; folders (`MarkGone`'s, `MarkDirsMissing`) as a reset.
  - `tags.changed`: `SetState`, `TakeOff`, `SettleTags`, each file's confirmed tags read before and after at once (`TagsOf`), and only the changed tags' names (`TagsByID`) and the changed files' paths (more than 2,000 files: a reset). `MergeTags`, `DeleteTag`, `MergeDuplicate`, `UndoStep`, `RedoStep`, `ImportFiles` as resets. `vocabulary.changed`: `PutTag` (made, renamed; the one tag read before by its ID or `TagNamed`, a tag made again is no change), `MergeTags` (merged), `DeleteTag` and `DeleteEmptyTags` (removed; the one reads the whole vocabulary, its tags known only once gone); undo, redo and import as resets.
- **The listeners** (`events.go`): the extensions on, while the switch for all is, each with the events its manifest (the served one when there is one) names and its grant allows (`events.files`, `events.tags`), and its scope's folder paths; built again at the next change after any `extensions.changed` (on, off, grant, scope, a handshake). Scope: a path outside the folders is never named; a move out is `files.removed`, into `files.added`; `vocabulary.changed` has no scope.
- **`by`**: `extension` (with `extension`) when the context carries `base.AsExtension`, `mcp` with an MCP client, `rl` for a command of `rl` (`extensions.FromRL`, set in `CommandLine.Run`), `scan` for `job.scan`, `job.watch` and `job.hash`, `job` for other jobs, else `owner`. A batch is of one event and one `by`.
- **The loop guard**: a change whose context carries `base.AsExtension(id, call)` is not sent to `id`; `rl` run by the tool during one of its calls carries it (2.4), and 3.2's reply writes run under it: `answer` writes with `base.AsExtension(ctx, id, callID)`, the ID of the call that replied.
- **The hub** (`eventhub.go`): per extension, changes appended to the last batch while event and `by` match; the first change starts a 2 s timer; one batch at a time, in order, each with the next `seq` (from 1 in each run), through `Do` with `Background` (the client's 2 s, 10 s, 60 s retries with one call ID; a failure counted for the switch-off as any call's). A batch that fails after its retries is dropped and leaves its `seq` unused; it and those after it come back as one reset per event. Flushes that fail in a row wait longer, the 2 s doubled for each up to a minute; one that works waits 2 s again. More than 2,000 waiting fold into one reset per event; a reset change replaces the batches of its event. A call refused before it is sent (any refusal of the UI's from `ready`: the extension unknown or off, the switch for all off, its runtime missing, its tool not started or its image not pulled, no address) drops what waits, as does the app quitting or the hub closing while it sends (no timer is armed on a closed hub); after the quit no listener is built again and no tool is started (`Tools.Launch` refuses), and the quit waits at most 5 s for the hubs being closed. Held while the governor holds the light work (`UseEventHold`), then sent in order.
- **Not kept across a quit**: the hubs are closed with the job (`closeEvents`); `seq` starting again at 1 tells the tool the app started again. No marker says whether changes were dropped at the quit, so the first batch of a run is not a reset.
- **Not built here**: the Sent record of events (`refs`) waits for 2.3's `sent_log` rows; `files.added` does not wait for the thumbnail.
- **The undo history** (2.4's left-over): a step with `by: extension` reads "<extension ID>: <the step's words>" (`undo.step.extension`, en and cs; `stepText.ts`).
- **Tests**: batches in order with `seq` and the names (a tag made and confirmed through `Watched`); a dropped batch makes the next a reset with `seq` 2; a call refused for a missing runtime drops what waits (the runtime is not looked for again at each flush); the backoff; a closed hub not armed again; the loop guard (the extension's own change left out, `rl`'s sent with `by: rl`; a command's reply's tags and the tag it made not sent back, the owner's next write sent); the scope; more than 2,000 folding into a reset.

### 3.4 The background `source.find` line

- A job `extensions` in `job/jobplan.go`, its lines made at run time, one per extension with the background switch on; held by the pause and the light hold; `rate_limited` and `retryAfter` respected; files without a result first.

**Tests**: the job suite; the pause; a rate limit. **About 250 lines.**

As built, where it differs:

- **On the extensions' job**: no job of its own: the job `extensions` (the handshakes) also starts a manager of the lines (`background.go`), woken by every `extensions.changed` (a line whose plan, its version, scope, grant and rate, is the same goes on undisturbed; it does not look for files again), and waking the lines when a pass of the sources read changed something (`WakeFinders`, wired in `originsuse.go`), which starts a line for each extension that is on, while the switch for all is, whose served (else agreed) manifest serves `source.find` with `sourceFind.background`, granted `sources.claim`, and switched on by the owner; a change of its version, scope, grant or `perMinute` starts its line again. The job's stop ends the lines before the commands' runs and the tools (`StopAll`), so no tool is started after it.
- **The switch**: off by default; the setting `extensionsBackground` (the IDs on, through `internal/app/setting`), `ExtensionService.SetBackground(id, on)` (`api.ExtensionBackgroundAPI`), refused with `extension_no_background` for one that does not offer it and `extension_denied` (`sources.claim`) without the grant; Remove switches it off, so one added again starts off. `Extension.Background` (`offered`, `on`, `perMinute`). The page (board 191) shows the switch under Which files only when offered, greyed with "Needs Suggest sources, above." without the grant (`views/ExtensionBackground.tsx`, en and cs).
- **A line** (`backgroundline.go`): the files from the assembly (`extensionFindFiles`: the images of the scope's library folders whose sources were read and settled no site, `Site: SiteUnknown`, newest first, less those the never-send rules hold back, through the assistants' `limited` query, so a held file costs no call's turn), less those with any `source.find` result of this extension: a file answered by an older version is not asked again by the line, only by Ask again for all (design §11; `hooks.md`). smidja-extensions' `docs/profiles/explorer.md` §5.1 still says "not asked before by this version", against its own §9; it is theirs to change. One file a call as Find source online makes it (`findOne`, `reason: background`, `Background` so the client's 2 s, 10 s, 60 s retries apply, a file held back by the never-send rules not sent and passed over for the run), paced at `perMinute` (6 when the manifest names none), checked again before the pace's wait (Find source online may have answered it). Sent rows, the kept result and the evidence as 2.3's; the sources read again every 20 answers and at a pass's end. Resumable: nothing is held across a quit but the results, so the next start asks only what is left.
- **Waits**: `rate_limited` waits its `retryAfter` (else a minute), `unavailable` its `retryAfter` (else 10 minutes), a tool not reachable or a call refused before it was sent (its tool not started) a minute, then 10 minutes after five tries; the line is `waiting` (`schedule`) with `NextMs` meanwhile, then asks about the same file again. Any other failure passes the file over for the run and counts towards the switch-off as every call's does (`Do`); switched off, the manager stops the line.
- **Held** by the pause and the governor's light hold (`UseFindHold`, the runner's hold of `api.JobExtensionFind`), checked before each pass and each call; the board shows the working line held or paused as any other.
- **The Queue**: `api.JobExtensionFind` (`extension_find`), its model the extension's ID, Done of Total the files due when the pass began; under Started elsewhere while it works, named "<extension>: finding sources in the background" (board 195, 4 draws it). Not yet: Pause on the line itself (the kind is not among the pausable kinds), the daily budget and `concurrency` above 1.
- **Tests**: off by default, then each file asked once with `reason: background`, the held file not sent, Sent and the sources read again, a second look asking nothing; the pause holding every call; `rate_limited` waiting with `NextMs` then answering; the waits; the switch refused without `sources.claim` and off after Remove; the page's switch (Vitest).

### 3.5 The rule engine example and the boards' Queue line

- `examples/rule-engine` in smidja-extensions (Node, no dependencies): rules in a JSON file, events in, tags out.
- The Queue line and the menus checked against board 2.

**Done when** the live check runs the rule engine on generated files. **About 250 lines.** **M2 reached.**

As built, where it differs:

- **Where**: smidja-extensions' `samples/explorer/rule-engine/` (beside the source lookup sample, as that repository keeps runnable tools in `samples/` and JSON in `examples/`), not `examples/rule-engine`. Node 18 or later, no packages; its use case's manifest (`examples/explorer/use-cases/rule-engine.manifest.json`) now names Node too.
- **What it does**: rules in `rules.json` (`under` a library folder, `tagged` with every name, `add` the tags; chained), read again on every call; a wrong file makes the handshake answer `unavailable` with what is wrong. `files.added` is matched by the change's path alone (a new file has no tags); `tags.changed` asks `rl find 'tag:"a" tag:"b"' --json` once for each rule the added tags touch and takes the batch's refs among the files found. It writes with `rl tag add <tag> -`, the refs on standard input, one `rl` a tag, with `SMIDJA_CALL` set: the steps are the extension's and the loop guard keeps them out of its events. A `reset` or a gap in `seq` asks `rl find` again for every rule with tags over the whole library; a folder's rule is not caught up (rl lists a folder by its full path only). A retry of a call done does nothing again. When `rl` fails the event is still answered 204 and the failure logged, so an app that is not reachable does not switch the extension off. A batch whose work failed, the first one too, is caught up by the next (`state.failed`). A catch-up writes 200 files at a time in order of ref after the batch's own changes and starts no new chunk 6 s into the call (`workTime`, of the event's 10 s: a write after the call has ended is refused, and a call past its time counts toward the switch-off); the ref reached is kept and the next batch goes on from it.
- **`rl` takes a ref** (`cmd/rl/commands.go`, `fileArg`): wherever a command takes a file, a word of digits alone is the file's ref, as `rl --json` and the events name it; `./42` names a file called 42 here, and while such a file is in the current folder, `42` alone is refused as ambiguous (exit 2). The guide's rl page says so (en, cs).
- **Tests**: its own, `node --test` in the folder: the rules, the engine against a library in memory, and the tool end to end over loopback with a fake `rl` (`tests/fake-rl.mjs`); smidja-extensions' `check.py --sample` runs them and calls the tool live against the schema. `rl extension check <folder> --address` passes every check (the views skipped: it serves none).
- **Not done yet**: the live check on generated files and the Queue line and menus held to board 2 need the app running; they wait for the next live check round, so M2 is not marked reached.

## 6. Stage 4: blocks and places

**M3**: an extension's panel in the viewer, its tabs and dialogs, drawn from the design system.

### 4.1 `internal/extensions/blocks`

- A view parsed and checked: types, limits, ids unique, refs against the library and the scope (through funcs handed in), tag names against the vocabulary, the Markdown subset parsed to a small tree, icons by name; what fails left out with its path and logged; unknown types turned into the "needs a newer app" notice.
- Every use-case view of smidja-extensions in `testdata` as a golden test: the checked view written and compared.

**Tests**: fuzzing of a view; each limit. **About 700 lines.**

As built, where it differs:

- **One call**: `blocks.Check(b, Env) (View, []extensions.Problem, error)`. `Env` holds the place kind, `Library` and `Scope` (which refs the library shows, which lie in the extension's folders) and `Tags` (which names the vocabulary has), each a batch func asked once a view: a first pass gathers every ref and name, the second checks with the answers. A nil func answers no. Also the manifest's `Components` and `InlineHTML` (a tool added by address), for `canvas`.
- **Refused or mended**: the error (`ErrRefused`) is the frame's Failed: not JSON, a bad view id, no blocks, `state` past 8 KiB, past 256 KiB without its images. Everything else is mended or left out and named in the problems: texts cut with "…", numbers clamped, a bad enum to its default, an unknown icon or a bad optional id dropped, an unknown field ignored; an element whose required part fails (an id, a label, a kind) left out; a duplicate block id leaves the later block out. An action whose `confirm` has no text is left out, so nothing is sent unasked.
- **The checked view** keeps the schema's shape, so the UI's types generated from the schema fit; the app adds `View.knownTags` (the names the library has, for the chips), `Text.tree` (the Markdown subset as nodes: paragraph, bullets, numbers, item, text, strong, em, code, link), `Files.hidden` (the "N files are not shown" line), and on its own notices `code` (`newer`, `place`, `image`, the words in the UI's i18n), `about` (the block type) and `more` (the notices past three). A `confirm` given as text is written as `{text}`.
- **One primary a view** counts the blocks' actions, the forms' submits and the cards' feet; in a row of a `list` or `table` only the row's first action may be primary.
- **Icons**: the names of `frontend/src/ui/Icon.tsx`, the set the UI draws (59 icons; a test keeps the list in step).
- **The use cases**: the golden files (`internal/extensions/blocks/testdata/golden/`, `go test -update`) check each view in its manifest's first place (a dialog without places). The archive matcher's settings view holds `facts`, which a settings page does not draw (it becomes the `place` notice); smidja-extensions' example or the settings list should change.
- Depguard `extensions-pure` covers `internal/extensions/blocks`.

### 4.2 The frame and the text blocks

- `frontend/src/ui/blocks/`: types generated from the schema at build time (a dev dependency, [§15](#15-questions-for-the-owner)); the frame and its states (0.3); `heading`, `text`, `snippet`, `fields`, `facts`, `status`, `notice`, `progress`, `empty`.

**Tests**: each block's Vitest (labels, keys, both themes' classes). **About 600 lines.**

As built: `npm run gen:blocks` (`frontend/scripts/blocktypes.mjs`, `json-schema-to-typescript` 16, MIT) writes `ui/blocks/schema.gen.ts` from `internal/extensions/schema/explorer-1.json`, not kept in git; `pretypecheck`, `prebuild`, `prebuild:dev` and `predev` run it. The generator cannot read the schema's `if`/`then` choice of a block, so `types.ts` writes the union by hand over the generated block types, with the fields Go's check adds: a text's `tree` (`MarkNode`: `paragraph`, `list` with `ordered`, `item`, `text`, `strong`, `em`, `code`, `link` with `href`; 4.1 writes the same shape), a files block's `hidden`, a notice's `code` (`newer`, `place`, `image`), `about` and `more`, the view's `knownTags`. The design system's `BlockFrame` and `ExtensionIcon` are ported to `ui/` (with the seven icons of 0.3 and `Button`'s `busy`); `ui/blocks/ViewFrame` gives the frame the app's words for each state (`FrameStatus`), `ViewBlocks` draws a view and keeps its folds and ticks, `BlockView` maps a block's type to its component and draws any other as the "needs a newer smidja explorer" notice (so far also `image`, `chart` and `canvas`, which come in stage 5; `form` came in 4.4). A place hands its blocks a `BlockHost` (`ui/blocks/host.ts`): the place kind, `press` (an action with its values and the key that marks its control busy), `busy`, copy, open a link or a file, the files' names and thumbnails, the library's tags, search by colour and the choosers. Where it differs from the boards: a `notice`'s, a `status`'s and an `empty`'s button is their component's own (no busy look, as `Banner`, `Status` and `EmptyState` have none); the design system gained `Prose` (the `text` block) and a `Progress` without a value that moves (a `progress` of unknown length); the frame's "needs" state copies every `how` as one `Snippet`, one command a line, as the design system's `BlockFrame` takes one.

### 4.3 Structure

- `list`, `table` (sort, a chosen row, row actions, the `ref` and `tags` columns), `section`, `card`, `actions`.

**About 600 lines.**

As built: `ListBlock`, `TableBlock` (its order in `tablesort.ts`, pure), `GroupBlocks` (`section`, `card`, `actions`), with the parts `FileRef` (a file's thumbnail at `thumb-xs` and its name) and `TagChips` (a library tag as its chip, which opens its files; another name, or one with a confidence, as a suggested chip; with `action` each sends `{"tag"}`), and `usePresser` (any action item's press, its confirm asked in a `Dialog` first, never twice while its control waits). A `table` sorts in the app (numbers by size, dates, refs by the files' names, words by `compareText`), keeps its sort and chosen row across a patch (blocks are keyed by `id`), sends `choose` on a double click or Enter, presses the action whose `keys` is Enter or Delete on the focused row, opens `menu` and a row's other actions on a right click, the menu key or Shift+F10, draws a row's `iconOnly` actions in a last column, and is windowed past 200 rows. A `section`'s fold is kept by `id` in `ViewBlocks`; a group inside a group is drawn as its blocks; cards next to each other wrap into columns (`column-md`) in a tab. The ticks of a `files` or `table` block with `select: many` go with every press as `values.files` and `values.items` (a tick a patch took away is dropped; Go refuses a form field named `files` or `items`). A row's actions keep their clicks from the row, and their confirm is asked outside the rows; a chip's and a swatch's press is not sent again while it waits; a file tile with ticks is a group holding its tick, not a button around it. Where it differs from the boards and components.md: a `list` is a grid of `ListRow`s (role `grid`; `ListRow` is a row, so not `role=list`), the row focused last its one Tab stop (at first the first), named by the heading or the section's title over it; a `table` with `select: many` picks rows as the app's tables do (a click, Ctrl and a click, Shift and the keys), without tick boxes; a `section` is a level 2 `Disclosure` in every place, as boards 196 and 197 draw it (components.md says level 3 in a panel); `actions` wrap onto more lines, with no More menu yet; a tag's chip has no kind word or icon until the host gives the tags' kinds.

### 4.4 Forms

- `form` and the core's field kinds; the checks before sending; `errors` under fields; values kept across a `patch`.
- Then `ask` for commands (3.1) switched on.

**About 500 lines.**

As built: `FormBlock` (the block, its foot and keys), `FormFields` (a field by its kind), `formvalues.ts` (pure: a field's starting value by kind, the checks, the values sent) and `forms.ts` (`useForms`, held by `ViewBlocks` and handed on as `BlockEnv.forms`). Every kind is drawn: `text`, `number` and `textarea` in `Field` (a number with `numeric`, a textarea with its `rows`, a text with its `maxLength`, a disabled field `disabled`); `select` in a `MenuButton` with a value (the Picker's look, the options as `menuitemradio`); `segmented` in a `SegmentedControl` under its label; `checkbox`, `switch` (with `sends`, the submit at once with the new value); `slider` stretched (`fill`) with its value and unit beside it in mono (`ext.form.withUnit`); `tag`, `folder` and `file` through `LibraryFields` (4.5). The values are kept by `<form>.<field>` across a patch, the owner's only while they fit the field's kind; `ViewBlocks` takes `viewCount` (a new whole view drops them, as a `view` reply keeps only folds) and `errors` (the reply's, by `<form>.<field>`). Before a press the app checks required, a number and its `min`, `max` and `step` (a comma read as the point), `maxLength` in characters (code points, as `Field` counts them as typed), an option's membership and a tag field's `max`; a disabled field is not checked; `pattern` and the library's tags and folders are Go's. A failed check sends nothing and shows its words (`ext.form.*`) under the field in `Field`'s own error line, a control that is not typed in standing in a `Field` (`control`), the group named by the label and described by the line; the focus moves to the first field in error (`takeFocus`); an error line clears when its field changes. The submit sends its form's fields by name, the primary button of `actions` every form without a submit by `<form>.<field>` (the other buttons send none, so a field in error holds only the primary; a field in error inside a folded section opens it) (`ActionButton`'s `values` may be gathered at the press, null sending nothing); `cancel` sends nothing of the form. Enter in a single-line field and Ctrl+Enter in a textarea press the submit, through the same confirm and busy rules. The design system gained what the form needs: `Field`'s `disabled`, `numeric`, `rows`, `maxLength` and `control`, `Slider`'s `disabled` and `fill`, `Picker`'s `disabled` (no chooser in the place), and `actionState` on `Banner`, `Status` and `EmptyState` (an action's disabled, why and busy). A chooser that fails says so under its field (`ext.form.chooserFailed`). `ask` for commands is not switched on here: 3.1 draws the command's form in a `Dialog` with these parts (`FormFieldView`, `checkForm`).

### 4.5 The profile's blocks and fields

- `files`, `tags`, `swatches` through `GridTile`, `Chip`, `Swatch`, `PaletteStrip`; the `tag`, `folder` and `file` fields through the app's own choosers (never the system's dialog).

**About 350 lines.**

As built: `ProfileBlocks` (`files`, `tags`, `swatches`) and `LibraryFields` (`TagValueField`, `FolderValueField`, `FileValueField`, each taking its value and its change, for 4.4's form to keep). A `files` block draws the files the host names (`BlockHost.file`) as `GridTile`s, `thumb-sm` without names (always in the viewer's panel) or `thumb-md` with them, each a focusable button: a double click or Enter opens the viewer, with `select: many` a tick (and Space) picks it; the refs left out (`hidden`, and any the host does not name) are one line, "3 files are not shown". `tags` are `TagChips` (4.3). `swatches` are `Swatch`es with their code and share, and with `strip` a `PaletteStrip` over them; a press sends `{"colour"}` or searches the library by it. The choosers come from the host, which 4.6 fills: `tagInput` draws the app's tag field with the names as chips (names the library has; a new one only with `create`; at most `max`, 50), `chooseFolder` the app's folder chooser held to the extension's folders, `chooseFile` the app's file chooser of the library; a field whose chooser is missing, or disabled, shows its value and does not open. Where it differs from boards 197 and 198: a folder's or a file's `Picker` is named by the group around it (its label above it, as the board draws it), not by its own label; a tile's menu (Open, Show in folder, Copy path) waits for 4.6, which has the app's file menu.

### 4.6 Places and the round trip

- The viewer part (`views/ExtensionPart.tsx`, collapsed until opened, called again when the file changes), the tab kind `extension` in `tabs.ts`, `views/ExtensionDialog.tsx`, the settings place below the app's own rows.
- `view` and `action` through the service; `state`, `refresh` only while shown and the window in view; the busy control; `view`, `patch`, `close`, `errors`, `toast`.

**Tests**: the round trip with a fake service; a patch keeps form values and folds. **About 650 lines.**

As built, the dialog place and the round trip (M1b); the viewer's part, the tab kind and the settings place are 4.7's, on the same host:

- **Go keeps the dialog** (`feature/extensions/dialogs.go`): a run's last reply's `view` is checked (`blocks.Check`, place `dialog`, the refs against the library and the extension's scope through `RefsIn`, the names against the vocabulary) and kept, one dialog a command (a later run's view replaces it), at most 16 in all with the places shown (the oldest goes), each at most `blocks.MaxWireBytes` as checked JSON (the most a view the protocol allows may be, its images in base64); a view refused or too big is logged and the toast says "<extension> answered with a view this app could not draw" with Open. `extensions.ran` carries `dialog`, its ID (the run's); the UI asks `ExtensionService.Dialog(id)` for the view (`api.ExtensionDialog`). The dialog keeps the run's files (any of them may be written by a reply, profile §5.4) and, for a `files` command, the picked ones sent as the action's `refs` (none for a folder or the app). It goes when the UI closes it (`CloseDialog`), a reply closes it, its extension is removed, switched off or given other folders, or the app quits (none is kept or asked for after); an action still waiting is then dropped (its reply logged and not taken). A dialog's presses go one at a time (each patches the view the one before left; a press waiting for the one before gives up when its caller does or the dialog closes), under the caller's context and the dialog's; the writes, once begun, finish, each to a file the run gave that lies in the extension's folders as its row says after the call (`RefsIn` asked again: a scope set or a switch off during the call leaves none). A view is checked against the library with its answers kept by ref, so a patch's blocks each have their refs asked (only those not asked before), and the tags read once a check or a press. The folders a press, its values, its writes and a view are checked against are the row's at that press, never a copy taken when the dialog opened.
- **A press** (`act.go`, `ExtensionService.Act`, `api.ExtensionAct`): a file's ID (`files`, a file field) is a whole number from 1, anything else `outside`; a `pattern` Go's RE2 cannot read (written for the UI's JavaScript: lookaround, backreferences) is left to the UI and logged; a patch without an id is refused. Refused while the extension is not callable or not granted `ui.command` (the UI's errors), and `extension_no_action` when its manifest lacks `action`, `extension_dialog_gone` for a dialog not kept. Go's own checks first (`checks.go`): a required field of the form sent, a text's `pattern` (whole), a tag field's names the library has (without `create`), a folder field's folder (`FolderIn`: the library folder's name, then the path below it) and a file field's file in the scope; only what is checked is sent: an enabled field's value and the press's own keys (`item`, `tag`, `colour`, `files` ticked, which must lie in the folders, else `checks.files: outside`); a disabled field's value and a `<form>.<field>` the view lacks are dropped; a submit sends its form's fields alone. A failed check answers `checks` by `<form>.<field>` (`required`, `pattern`, `unknown_tag`, `outside`; the words `ext.form.*`) and sends nothing. Then `action` with `place: "dialog"`, the view's id and `state` as Go keeps them, the values and the refs, through `Do` (15 s). A call's failure comes back as `failure`, `code`, `message`; the reply's `tags` and `claims` (one `{ref, claims}`) are written first, under `base.AsExtension`, as 3.2 writes a run's (`writePairs`, `keepClaims`), in one step named after the extension and the pressed item's label (the action's id when none has one); then `view` (checked and kept), `patch` (`blocks.Patch`: each id must be in the view, inside a section or a card too; a block without an id takes the one it replaces; each checked as part of the view it goes into, the view's count of blocks, its ids and its images going on from the blocks kept and a block inside a group checked at that depth, the view patched within `MaxViewBytes`; the view kept with them in place) or `close`; `errors`, `toast` and `open` handed on. A view or a patch the app does not take is `misfit` (`view`, `patch`) and the view stays. `data` is read and not taken (logged); `run` is 4.7's.
- **The UI** (`extensionplace.ts`, generic for every place): `place({send, replied})` holds the view shown, its `viewCount`, the error lines (Go's checks in the app's words, the tool's as written) and the problem (`failed` with Try again sending the same press, `refused`, `misfit`, `off`), the presses waiting (one at a time per control, `BlockHost.busy`) and the files the view names, read with `rows` after each view or patch (`BlockHost.file`: names and thumbnails); `patched`, `shownAfter`, `openReplied`, `toastReplied` (the reply's toast as a run's, "<text> (from <extension>)" with Undo while it wrote) are shared with 4.7. `extensiondialog.ts` opens the dialog when a run ends with one (the run's own toast left out when it said and wrote nothing), sends its presses, takes its close.
- **The dialog** (`views/ExtensionDialog.tsx`, board 198): `Dialog` at `dialog-wide`, its title the view's (else the command's label), "From <extension>" at the start of the foot (`Dialog`'s `from`, ported with `confirmBusy` from the design system); the last `actions` block with `align: end` forms the foot (`ViewBlocks`' `frame` and `footOf`): its primary as the confirm (busy while it waits, the forms without a submit sent with it), its first other item that is not `danger` or disabled as the other button, which sends its action (the dead-link checker's Close); the rest of it a row at the end of the body. Without such an item the other button is the app's Close, which, as Escape, closes at once and sends nothing (D2). No `BlockFrame` head (D1). A press's failure, a reply that did not fit and the extension switched off show as a `Banner` at the end of the body, over the foot; switched off, the confirm is disabled and the other button is Close. A view of the same id keeps the folds and drops the forms' values; another id starts the dialog over. The tag field is the app's `TagField` choosing among the library's tags, a new name offered only with `create` (`views/ExtensionTagInput.tsx`), its hint or error under it. A file's, a tag's or a colour's press that leads elsewhere in the window (the viewer, the tag's files, the colour search) closes the dialog first; links open through the app's open path (`openURL`), copies through its clipboard.
- **Where it differs from board 198**: the folder and file fields have no chooser yet: the app has no chooser of its own of library folders or files, so `chooseFolder` and `chooseFile` are left out and the fields show their value and do not open (4.5's rule). Board 205 and the design system's `Chooser` draw it (with Add's path field gaining Choose…, the system's dialog), waiting for the owner's agreement before it is built. An error line under a folder, segmented or slider field is `Field`'s own (4.4), not a separate `InlineError`. The settings place (board 198's small one) is 4.7's.
- **The dead-link checker** (`smidja-explorer-extensions/extensions/dead-links`) answers the profile's shape as it is: a `list` of the dead links with their files' refs, the notice of the links not known, `actions` with `align: end` (Tag them as primary, Close), and its action replies `close` with `tags` and a `toast`; nothing was changed there.
- **Tests**: Go, the round trip against the fake (a value against its pattern sends nothing; a patch inside a section with the state and the picked refs sent; an unknown id not taken; tags, toast and close in one step named "Save rule"; the dialog gone after), the dialogs bounded; Vitest, `extensionplace.test.ts` (patches, views, errors, failures, one press at a time, Try again, switched off) and `ExtensionDialog.test.tsx` (opened from the run's end, the foot's buttons, a patch keeping the name typed and the fold, close by the reply and by Escape, a failure with Try again), `Dialog`'s `from` and `confirmBusy`.

### 4.7 The sample's panel

- The sample's viewer place live, compared with board 3; every use case's view drawn in a Vitest render test.

**Done when** the live check opens the panel and presses Use this source. **About 150 lines.** **M3 reached.**

As built (4.6's host reused: `extensionplace.ts`'s `place`, `act.go`, `blocks.Patch`, the dialogs store), where it differs:

- **Go** (`feature/extensions/places.go`): `ExtensionService.ShowPlace` (`api.ExtensionShowPlace`: extension, place, file, aim, `why` shown, refresh, again or file, width, theme) checks the place is served and granted (`ui.viewer`, `ui.tab`, `ui.settings`; `extension_no_place` otherwise), calls `view` (`extensions.ViewRequest`, the place's last `state` sent back), checks the reply for the place's kind and keeps it in the dialogs' store (now 16), one ask at a time a place and aim (a newer one gives up the older). The viewer's file goes through the never-send rules and the scope: held back or outside the scope answers `held` or `outside`, no call, and the file is no longer the place's (neither named nor written). A press in the viewer gives the file again first: one held back or outside the folders now is refused (`extension_no_files`), nothing sent. A press goes through `Act` as a dialog's, with the place's grant; a reply's `run: "source.find"` in the viewer runs 2.3's Find source online on the shown file (`sources.claim`), then asks the view again (`refresh`) so the part shows the matches; a file no longer given then (held back, or outside the folders now) leaves the view as it was; `close` is a dialog's only.
- **The UI** (`extensionshown.ts`): a place shown (`shownPlace`) asks its view when shown, gives up an ask under way when the file changes, refreshes after the view's `refresh` seconds only while the window is in view, and lets Go forget the view when hidden. `views/ExtensionShownFrame.tsx` draws it in `BlockFrame` with the app's states (loading after 150 ms, failed, not reachable with Start again, off with Switch on, needs) and its menu (Refresh, Open log and Settings, which open its page).
- **The viewer's part** (`views/ViewerExtensions.tsx`, board 196): one `BlockFrame` a place granted for the file's kind, after the app's own parts and before Sent (renamed from "Sent to assistants", D5), folded until opened, its fold kept between runs with the panel's (`api.Panel.Extensions`, `<extension>/<place>` keys, deduplicated and bounded in Go; a removed extension's keys are dropped on the next save, and Reset in Settings › Viewer folds them all); asked when opened and when the file changes. A file held back by the never-send rules shows Open Privacy; one outside the scope, Choose its folders (no board; new words).
- **The tool tab** (`views/ExtensionTab.tsx`, board 197): the tab kind `extension` in `tabs.ts`, one tab a place and aim (`openExtensionTab`), kept between runs, its label the place's title and its icon the extension's (`TabItem.icon`, ported from the design system's `Tabs`); the frame at level 2 at most measure wide; closed when the extension is removed. Tools › Extensions › lists the tab places by title with the extension's name as the hint, then Manage extensions…
- **The settings place** (`views/ExtensionSettingsPlace.tsx`, board 191 item 6, D10): under "Its settings" below Permissions and scope, only when declared and granted.
- **The Found by chip** (2.3's deferred piece, board 196, 7 and 13): `api.FileSource.FoundBy` (additive) lists, from the extensions' evidence of the file, each extension's strongest claim as the merge weighs it (`FoundBy`: extension ID, the version that answered, `older` when another is installed now, site, post, artist, confidence capped, when), and `Found` names `extension` when its claim is the site (the UI writes the extension's name in Found from). `ExtensionService.AskAgain(id, file)` (`feature/extensions/found.go`, `api.ExtensionFoundAPI`) runs 2.3's `findOne` for that file (`sources.claim`, the never-send rules, the folders, Sent, the sources read again) and gives the claims kept; a file held back or outside the folders is `extension_no_files`, an extension whose manifest no longer serves `source.find` `extension_no_find`, a call that failed `extension_unreachable`. `ForgetFound(id, file)` drops that extension's results of the file at every hook (`DropExtensionResults`, a new store method marking no area) and its evidence, then reads the file's sources again; no step of undo, as Remove what it found has none. The UI (`foundby.ts`, `views/ViewerFoundBy.tsx`) draws under Source's list a `SourceChip` (Found by <name>, its version or "0.1.0, an older version", the capped score, when in its title) and the buttons Ask again (only while the extension is installed) and Forget what was found, which asks first (board 196, 13); a press under way is busy and greys the other; a refusal is the window's problem. No toast: the part changes when the sources are read again.
- **Not built**: moving the extensions' parts in Settings › Viewer; a failed refresh shows Failed rather than the last view with a notice; the toast when a removed extension's tab closes.
- **Tests**: Go, `places_test.go` (a viewer part's round trip: shown, the refresh with the state, Find source online from the part then the view again, Use this source's claim kept; a place refused, denied or missing; a press after close); Vitest, `extensionshown.test.ts` (asks, gives up, states, refresh, a part's fold surviving a reload of the setting), `ui/blocks/golden.test.tsx` (every use case's golden view drawn in its place's frame), `tabs.test.ts` (an extension's tab, kept). The live check is left to the owner's run.

## 7. Stage 5: pictures

### 5.1 `image`

- `/ext/<id>/image/<token>` in `internal/app/routes.go`, served as `serveMade` serves made pictures; the bytes sniffed (PNG, JPEG, WebP, SVG without scripts), capped; never an outside address.
- Hotspots (`rect`, `poly`) scaled with the picture, focus in order, a `ref` hotspot's preview; a click outside hotspots sends `point` when clickable.

**About 450 lines.**

### 5.2 The chart component

- In the design system first (0.3), then `frontend/src/ui/Chart.tsx`: bar, line, scatter, heatmap in SVG, no library unless one is agreed; Show as table.

**About 600 lines.**

### 5.3 `chart`

- The block over the component; a point's `ref` and `action`; ticks dropped in a panel.

**Done when** a batch timeline and a similarity map work from the use cases' views. **About 300 lines.** **M4 reached.**

## 8. Stage 6: the canvas

### 6.1 Serving components

- `/ext/<id>/component/<component>/…` from the extension's folder, `/ext/<id>/canvas/<token>/` for an inline one; the Content-Security-Policy of `core/canvas.md` §2; the design system's token stylesheet added first.

**Tests**: paths kept inside the folder; the headers on every answer. **About 350 lines.**

### 6.2 The frame and the bridge

- `frontend/src/ui/blocks/CanvasFrame.tsx`: `<iframe sandbox="allow-scripts">`, `event.source` checked, every message's shape checked, 8 in flight and about 20 a second; `resize`, `open`, `toast`, `action`, and the profile's operations each checked against the grant and logged as a call.

**About 650 lines.**

### 6.3 `canvas.call`

- `tool` messages sent to the extension's `canvas.call`, 60 s, 8 at once, cancelled on leaving the place.

**Done when** the sample's Compare works in the viewer, and a gesture timer in a tab. **About 300 lines.** **M5 reached.**

## 9. Stage 7: kits, in smidja-extensions

In the `smidja-extensions` repository, published only when the owner says so.

| # | Kit | Holds | Size |
|---|---|---|---|
| 7.1 | `@smidja/extension` (TypeScript) | Types made from each app's schema; a server with routing by hook point, the key checked, the envelope, progress; `say(key, values)` over `locales/`; a check of its own dependencies; block builders | 500 to 700 |
| 7.2 | `@smidja/canvas` | The bridge as `smidja.call`, `tool`, `action`, `open`, `resize`, `toast`, `on` | 150 to 250 |
| 7.3 | `create-smidja-extension` | A new extension's folder from a template per app | 100 to 200 |
| 7.4 | Python, then Go | The same as 7.1, smaller | 300 to 500 |

**Done when** the sample is rewritten with the kit, and `check.py --sample` passes both versions.

## 10. Stage 8: more runtimes

| # | Runtime | Holds | Size |
|---|---|---|---|
| 8.1 | `docker` | Moved to M1 (the dead-link checker runs in Docker): the table in 1.6, the start in 2.2. The image pinned by digest (a tag accepted and shown as not pinned); `docker version` with the engine answering; `-p 127.0.0.1:{port}:<port>`, the key, `--rm`, no privileges or mounts; the digest as the hash | 200 to 400 |
| 8.2 | `uv` | A Python tool with its own `pyproject.toml`, run by `uv run`; the app checks `uv` and still installs nothing itself | 100 to 200 |

## 11. Stage 9: profile 2

Each a design step in smidja-extensions first (the profile's version 2, its schema, examples), then a step here.

| # | Hook point or permission | For | Size |
|---|---|---|---|
| 9.1 | `tags.suggest` | An own tagger's suggestions in review, beside the app's models | 400 to 600 |
| 9.2 | `file.preview` | Previews of formats the app does not read | 300 to 500 |
| 9.3 | `tag.view` | A part in the tag's panel (a wiki, translations) | 300 to 400 |
| 9.4 | `faces.view` | A part in a face group's panel | 300 to 400 |
| 9.5 | `files.create` | A tool's result as a new file (an upscale, a study sheet), with the file log's actor and its own undo | 500 to 700 |

## 11a. Stage 10: the marketplace

The service exists in its first phase: `smidja-marketplace`, one marketplace for every smidja product and kind of item, its contract in `docs/openapi.yaml` there and its documents in `docs/formats.md`. For explorer, the product is `explorer` and the kind `extension`; themes or tag sets would be further kinds, each needing its own reader here first. Development runs against a local marketplace on generated packages; the owners reach the public one when it is hosted (the marketplace's phase 5).

| # | Step | Holds | Size |
|---|---|---|---|
| 10.1 | `internal/extensions/market` (pure) | The catalogue and the index read and verified as the marketplace's `formats.md` §4 says: the marketplace's key built in, the product, the expiry, the serial never lower than the last one kept, each index's SHA-256 against the catalogue; ported from its `index.VerifyCatalog` and `index.VerifyIndex`, with documents it signed as golden files | 400 to 500 |
| 10.2 | Reaching it | Through one client beside `internal/models/fetch`, only when the owner opens Browse or checks for updates (off until switched on, as the app's own updates); the request names nothing of the library or of what is installed; the last serials kept in settings; every request in Privacy › Sent | 300 to 400 |
| 10.3 | Browse, an item's page, Install, Updates | Boards first, from board 200 (the direction agreed); Install downloads, checks the SHA-256 and size against the index, then the same package check and review as a file (2.6) | 900 to 1,200 |
| 10.4 | Levels and revocation | The level of each version (Signed, Verified publisher, Reviewed) through TrustMark wherever an extension is named; the minimum level setting (off); a revoked version or key switches the installed one off with the reason, Remove or Go back offered | 300 to 400 |
| 10.5 | The live check | A local marketplace (`marketplace -config`) with generated packages: browse, install, an update, a revocation | 100 to 200 |

**Before 10.1**: the marketplace's decisions Q1 to Q6 (its `docs/plan.md`), and the marketplace's key made and built into the app. **Q3** changes 2.6: an update signed by another key of the same publisher, when the index lists that key as the publisher's, is accepted with "Signed by a new key of <publisher>".

## 12. Order, parallel work and the critical path

```
0.1 ─ 0.2 ─── 1.1 ─┬─ 1.2 ─┐
1.3 (day 1) ───────┤        │
                   ├─ 1.4 ─┼─ 2.1 ─ 2.2 ─ 2.3 ─┬─ 2.4
                   ├─ 1.5 ─┤                    ├─ 2.5 ─ 2.6 ─ 2.7 (M1)
                   ├─ 1.6 ─┘                    │
1.7 (day 1) ───────────────────────────────────┘
0.3, 0.4: done (boards 189 to 201 agreed)
2.7 ─┬─ 3.1 ─ 3.2 ─ 3.3 ─ 3.4 ─ 3.5 (M2)
     └─ 4.1 ─ 4.2 ─ 4.3 ─ 4.4 ─ 4.5 ─ 4.6 ─ 4.7 (M3) ─┬─ 5.1 ─ 5.2 ─ 5.3 (M4)
                                                        └─ 6.1 ─ 6.2 ─ 6.3 (M5)
7.x after 4.7 (the kit's block builders need the blocks settled); 8.x after 2.2; 9.x after M3; 10.x after M1 and the marketplace's decisions
```

- **The critical path** to M1, the dead-link checker: 0.1, 0.2, 1.1, 1.4, 2.1, 2.2, 2.4, 2.5, 3.1, 3.2, 2.7; to M1b, 4.1, 4.2, 4.3, 4.5, 4.6: about four weeks in all at one step a day or two. The graph below keeps the steps' dependencies; [§0](#the-first-extension-the-dead-link-checker) gives the order.
- **In parallel**: 1.3 and 1.7 from day 1; after 1.1, the steps 1.2, 1.4, 1.5 and 1.6 in separate worktrees (one agent each, as the owner allows); stages 3 and 4 beside each other after M1, as they touch different packages (3 the feature and `commands.ts`, 4 `blocks` and `ui/blocks`), meeting at 3.1's `ask` and 4.4.
- **A merge conflict** is resolved in the step's worktree, never in the main checkout.

## 13. What runs through every step

- **Design first**: no interface code before its board is agreed; a difference found while building changes the board in the same step.
- **Privacy**: every part given is recorded in `sent_log`; no image block or canvas reaches the network; the app opens no port.
- **The owner's files**: no step adds an operation on them; writes are tags and claims, as undo steps.
- **Text**: the app's words only in `frontend/src/i18n`; Go sends codes.
- **Platform**: process, job object and program finding only through `contracts.Platform`.
- **Tests on generated data only**; the live checks in Windows Sandbox; no measurement unless the owner asks.
- **Docs in step**: `docs/plan.md`, `docs/phases.md`, the package docs, the diagrams (a new one for the call path at 2.1), the guide at 2.5 and each milestone.
- **smidja-extensions in step**: a change to a name or a payload is made there first, then synced (0.2).

## 14. Risks

| Risk | Where | Answer |
|---|---|---|
| A Go JSON Schema library's draft 2020-12 support differs from Python's `jsonschema` | 1.1 | Run every example and negative case of smidja-extensions through both; a difference fails 1.1's test |
| The job object or the version read behaves differently with a runtime installed by a store (the Windows Store's Python alias) | 1.6, 2.2 | Detect the alias and say so; the test table includes it |
| Antivirus slows the start of an `exe` tool past 15 s | 2.2 | The first start's limit raised to 30 s, later ones 15 s |
| Event batches lag the library on large imports | 3.3 | Batching after commit, folded to `reset` past 2,000; nothing waits on a tool |
| The renderer's size grows past the components' limits | 4.x | One component a block, as the linter limits require; shared parts in `ui/blocks/parts` |
| WebView2's iframe sandbox differs from Chrome's | 6.2 | A live check that a canvas cannot fetch, cannot reach `window.parent`, and cannot read storage |
| The two repositories drift | 0.2 on | The sync test; the differences file |
| The app and the marketplace disagree on a package | 1.2, 2.6, 10.3 | The shared package vectors run in both; the container code ported, not rewritten |
| The marketplace's documents change shape | 10.1 | Their `format` field; the app refuses a format it does not know and says the app needs updating |

## 15. Questions for the owner

| Question | Recommended | Why |
|---|---|---|
| Which JSON Schema library in Go? | **Settled**: `github.com/santhosh-tekuri/jsonschema/v6` (Apache-2.0, draft 2020-12, no cgo), already in `go.mod` for the worker's tests; 1.1 moves its rows from tests to the app | One schema file for authors and the app |
| How does the schema reach the app? | Copied, with the source commit and a sync task (0.2) | The app builds without the other repository; the sync test catches drift |
| UI types from the schema? (matters at 4.2) | Generated at build time by `json-schema-to-typescript` (MIT, a dev dependency) | The renderer stays strictly typed against the one schema |

The table of [extensions.md §21](extensions.md#21-decisions-left-to-the-owner) is answered in 0.1. The marketplace's own questions (its `docs/plan.md`, Q1 to Q6) matter at stage 10.
