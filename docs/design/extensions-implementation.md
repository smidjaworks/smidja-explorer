# Extensions: the implementation plan

How extensions get built, step by step, from the owner accepting the design to the kits and the later hook points. The design is in [extensions.md](extensions.md) and, shared by the smidja family, in the `smidja-extensions` repository (the core, the explorer profile, the schemas, the examples, the sample). This plan says **what to build, in what order, and how each step is shown to be done**. It does not change the design.

Each step is one branch and one merge into `main`, with `wails3 task fmt`, `lint`, `build` and `test` passing, as every change here. A step that changes the interface runs the app on generated folders and is looked at. Sizes are lines including tests.

## Contents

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
    - [Stage 10: the catalogue (later)](#11a-stage-10-the-catalogue-later)
12. [Order, parallel work and the critical path](#12-order-parallel-work-and-the-critical-path)
13. [What runs through every step](#13-what-runs-through-every-step)
14. [Risks](#14-risks)
15. [Questions for the owner before stage 1](#15-questions-for-the-owner-before-stage-1)

## 1. The shape of it

| Stage | Holds | Steps | Size | The owner gets |
|---|---|---|---|---|
| 0 | Decisions, the design system's new components, the boards | 4 | — | The design agreed |
| 1 | Pure Go: schema, manifest, client, fake, runtimes, stores | 7 | 2,600 to 3,300 | Nothing visible; everything after stands on it |
| 2 | The feature, starting tools, `source.find`, `rl`, Settings › Extensions, packages and versions | 7 | 2,900 to 3,700 | **M1**: Find source online through the owner's own tool |
| 3 | `files.command`, writes, events, the background line, the menus | 6 | 1,400 to 1,900 | **M2**: a rule engine tags new files |
| 4 | Blocks checked in Go, the renderer, places, actions | 7 | 2,600 to 3,400 | **M3**: panels in the viewer, tabs, dialogs |
| 5 | `image` with hotspots, `chart` | 3 | 900 to 1,400 | **M4**: maps and charts |
| 6 | The canvas, the bridge, `canvas.call` | 3 | 1,200 to 1,800 | **M5**: the sample's Compare, a gesture timer |
| 7 | Kits for authors (in smidja-extensions) | 4 | 900 to 1,400 | Extensions written in a few lines |
| 8 | `docker`, `uv` | 2 | 300 to 600 | Tools in containers |
| 9 | Profile 2: `tags.suggest`, `file.preview`, `tag.view`, `faces.view`, `files.create` | 5 | 1,800 to 2,600 | The later use cases |
| 10 | The catalogue: browse, verified levels, updates, revocation (later, a direction) | 4 | 2,000 to 3,000 | Extensions found and kept current in the app |

Stages 1 to 6 are about 11,600 to 15,500 lines; with stages 7 and 8, about 12,200 to 16,700. The design's estimate (8,700 to 11,100) counted phases 1 to 8 without the stores' shared tests, the conformance check's own tests and the interface tests; this plan counts them.

Each milestone is usable alone: the owner may stop after any of them.

## 2. Stage 0: decisions and design

No code. Nothing in stage 1 starts before 0.1 and 0.2.

### 0.1 The decisions

- ADR 0072 from Proposed to Accepted; ADR 0032, 0012, 0016 and 0028 edited for what it changes (an extension as a producer of claims, loopback tools beside the model servers, `rl extension check`).
- The table of [extensions.md §21](extensions.md#21-decisions-left-to-the-owner) answered (each has a recommendation).
- The three questions of [§15](#15-questions-for-the-owner-before-stage-1) answered.

**Done when** the owner agrees; the ADR row in `docs/adr/README.md` says Accepted.

### 0.2 One design, two places

- `docs/design/extensions.md` and `docs/design/extensions/` take the shared names of smidja-extensions (`docs/differences.md` there): `app` and `profile` in the manifest, the envelope's `app` object, `ref` and `refs`, `item.changed`.
- The schema, the examples and the use-case views are **copied** from smidja-extensions into `internal/extensions/schema/` (embedded) and `internal/extensions/testdata/`, with the commit they came from in `internal/extensions/schema/SOURCE`; a task `wails3 task ext:sync` copies them again from `../smidja-extensions`, and a test fails when the copies differ from the files `SOURCE` names, if that folder is present.
- `docs/design/extensions/` keeps the app's own parts (the code map, the stores, the phases) and points to smidja-extensions for the protocol.

**Done when** the copies are in, the sync task works, the old schema and examples here are gone or point there. About 200 lines of task and test.

### 0.3 The design system's new components

Done on branch `design/extensions`: BlockFrame, ImageMap, Chart, CanvasFrame, PermissionList and TrustMark, `from` on Toast and Dialog, the chart tokens `chart-1` to `chart-6`, six icons. In Claude Design, on the design system "Atelier Paper", page Components, then synced to `design/system/project/`:

| Component | States to draw |
|---|---|
| Block frame | Head (icon, title, view title, menu); loading; failed with Try again; not reachable; needs something; off; busy |
| Image with hotspots | Rest, hover, focus ring, a ref hotspot's preview, the zoom; keyboard order |
| Chart | Bar, line, scatter, heatmap; the categorical palette checked in both themes; hover and focus of a point; Show as table |
| Canvas frame | The edge, the corner name on hover, the focus inside, the resize limit |
| Permission list | A permission with its line, ticked or not, a warning look for writes |
| Attribution | "From <extension>" in a toast and in a dialog's foot |

**Done when** each is on the system's page with its states, light and dark, and agreed.

### 0.4 The boards

On the design canvas, a new page **Extensions**, boards 189 to 200, from the components of 0.3 only (drawn on branch `design/extensions`, to agree):

1. Settings › Extensions: the list; Add (folder, archive, address) with the notice, the command it starts, the declared hosts and the permissions; an extension's page (permissions, scope, the background line, the log, runtimes found).
2. Extensions › in the context menu and the command palette; an `ask` dialog; the Queue line with progress.
3. The viewer's part: the source lookup (Find source, the matches, Use this source); the claim in Sources, "found by"; the line in Sent.
4. A tool tab with a view (the similarity map) and with a canvas (the gesture timer).
5. A dialog view after a command.
6. The notices: switched off after failures, changed on disk, asks for more, needs a newer app, start without extensions.

**Done when** the owner agrees the boards. 0.3 and 0.4 may run beside stage 1: stage 1 has no interface.

## 3. Stage 1: foundations

Pure Go and the stores; no interface, no feature. Steps 1.1 to 1.7 may run in parallel after 1.1, which the others import.

### 1.1 `internal/extensions`: the schema and the types

- The schema embedded (`schema/explorer-1.json` from 0.2) and a validator over it; the JSON Schema library chosen in [§15](#15-questions-for-the-owner-before-stage-1).
- The types of the envelope, the manifest, the errors and their codes, the given file and the claims, as plain structs; a request built and a reply read through one generic `Decode[T](def string, b []byte) (T, []Problem)`: validated, then unmarshalled.
- The versions: `Protocol = 1`, `Profile = 1`, and the choice of the highest shared version.
- Depguard: `internal/extensions` is pure (no `net`, no `os`).

**Tests**: every example of `testdata/` passes as its def; every negative case of smidja-extensions' `check.py` fails with the same path. **About 500 lines.**

### 1.2 The manifest and its checks

- Parse a manifest from a folder, an archive or bytes served; `locales/<lang>.json`; every `%key%` resolved per language, English required.
- The checks a schema cannot make (smidja-extensions, `docs/core/manifest.md` §6): a command's `hook` is served, `ui.<kind>` and `ui.command` asked, the entries and `locales/en.json` exist, a served manifest asks for nothing more than the file.
- The permissions: the profile's table as data (what each gives, its default, always given), the grant and its check `Allowed(grant, permission) bool`.
- Hashes: the manifest's and the program's SHA-256; for `node` and `python`, every file of the folder.
- The archive: `.smidja-extension` unpacked with every path checked to stay inside the folder (no `..`, no absolute paths, no links), a size cap.

**Tests**: fuzzing of the manifest and the locales; the archive's bad paths; each check's failure. **About 600 lines.**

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

### 1.5 `internal/extensions/exttest`: the fake and the conformance check

- A fake extension on `httptest`, scripted per hook point (an answer, a delay, an error, a crash), recording every request; the profile's examples as its default answers.
- The conformance check as a library (`Check(ctx, address) []Result`): the checks of `core/hooks.md` §9 in smidja-extensions, against generated data only; used by `rl extension check` (2.4) and by the tests.
- The fake also built as a small program (`cmd/extfake`) for live checks.

**Tests**: the check passes the fake, and fails a fake scripted to break each rule. **About 500 lines.**

### 1.6 Runtimes

- `internal/extensions/runtime` (pure): the table of runtimes (`exe`, `node`, `python`, `command`): their program, version command and its pattern, the download page, how each starts; `requires` compared on dotted numbers; `{port}` in `args`.
- `contracts.Platform` gains what the table needs: find a program on `PATH` or a set path, read its version (a short run with a timeout), start a process bound to a job object with a memory cap and a process count, without a window. On Windows in `internal/platform/windows`; the fake platform answers from a table.

**Tests**: the table against fake answers (missing, too old, `py -3` versus `python3`); on Windows, a test program started in a job object and ended with it. **About 450 lines.**

### 1.7 The stores

- A migration pair in `library.db`: `extensions` (id, form, where, address, manifest JSON, its hash, the program's hash, the grant, the scope, on, added, seen, the key) and `extension_results` (file, extension, hook, extension version, payload JSON, at; one per file, extension and hook).
- `contracts.ExtensionStore` and `contracts.ExtensionResultStore`; `sqlitelib`, `memlib`, `libtest`; `libtest/changes.go` rows with the areas they mark.
- The data folder: `logs/extensions/<id>.log` and `logs/extensions.jsonl` named in `internal/datafiles`, removed by `internal/uninstall`; `extensions/<id>/` for unpacked archives.

**Tests**: the shared suite on both stores; the migration down and up. **About 500 lines.**

## 4. Stage 2: the feature and the source lookup

The first milestone, **M1**: the owner adds the sample, agrees to its command, and Find source online fills Sources from it.

### 2.1 The feature

- `internal/app/feature/extensions`: `Extensions` over `base.Base`, taking only the stores it uses. The registry: add from a folder, an archive or an address; the handshake on add, on start, every 10 minutes while in use; the comparison of smidja-extensions' `docs/core/protocol.md` §4; on and off; one switch for all; the switch-off after three failures a minute; the call log (one JSON line a call, rotated as `mcp.jsonl` is).
- `ExtensionService` in `internal/api`: list, add, test, switch, grant, scope, remove (keep or drop results), log lines; DTOs in plain types and Unix milliseconds; `live("extensions")` events.
- The assembly in `internal/app/extensionsuse.go`, wired in `internal/shell`.

**Tests**: with `exttest`: add, handshake refused for another `id`, a new version kept, a hook gone dropped, more permissions asked not granted, three failures switching off. **About 800 lines.**

### 2.2 Starting a tool

- A tool with `run` started when first needed: the runtime checked (1.6), a free loopback port, `SMIDJA_PORT` and `SMIDJA_KEY`, its output to its log, ready when the handshake answers within 15 s; stopped when idle, switched off or the app quits; three exits a minute switch it off.
- The owner's consent to the exact command, kept with the program's hash; a change turns the extension off until agreed again.
- The start after a crash: a marker written while a call runs; at the next start, if it is there, the app offers to switch extensions off and names the one.

**Tests**: with `cmd/extfake` as the program: started, ready, idle stop, a crash counted, a changed hash. **About 500 lines.**

### 2.3 `source.find` on demand

- The given file built from the grant (`file.facts`, `file.md5`, `file.sources`, `file.thumbnail`, `file.preview`, `file.path`, `file.bytes`), the privacy rules applied unless switched off for that extension, `"held": true` when they hold a file back.
- Each part given recorded in `sent_log` ("given to <extension>").
- Claims checked and kept in `extension_results`; `sources.Input.Extra` reads them; a producer `c.ProducerExtension`, not in `c.SourceProducers`, so a read of the sources keeps it; its trust row in `internal/merge`, capped; the sources' version folds in each extension's `id@version`.
- The command Find source online (one file and a selection, up to the manifest's `max`), a line in the Queue, Cancel.

**Tests**: `derive_test` (extension claims settle a site, a re-read keeps them, the cap); the feature with the fake (the grant decides what is sent; `sent_log` rows; `denied`). **About 600 lines.**

### 2.4 `rl`

- `rl extensions list|on|off`, `rl extension check <folder or address>` (the library of 1.5, its report as text and `--json`).
- Rows in `internal/capabilities/capabilities.json`: `rl` may use them, `mcp` may not.

**Tests**: the commands against the fake; the capabilities test. **About 250 lines.**

### 2.5 Settings › Extensions and the viewer's sources

- From boards 1 and 3 of 0.4: the list; Add with the notice, the command, the hosts and the permissions; the extension's page; Test; the log; runtimes found.
- Find source online in the viewer and the context menu; "found by <extension>" on a claim in Sources; Sent showing "given to".
- `frontend/src/api/extensions.ts` alone calls the service; `frontend/src/extensions.ts` holds the state; text in `frontend/src/i18n` in English and Czech.
- The guide's chapter `docs/guide/{en,cs}/extensions.md`.

**Tests**: Vitest for each view and the state module. The app run on generated folders with `cmd/extfake`, looked at against the boards. **About 900 lines.**

### 2.6 Packages and versions

From smidja-extensions' `docs/distribution.md`:

- `rl extension pack <folder> [--key]` writes `META/files.sha256` and the signature; `rl extension keygen` makes an Ed25519 key pair and shows its fingerprint.
- Reading a package: every file listed with its hash and nothing more, the signature verified, the key remembered on first install and required of every update (`crypto/ed25519`, no dependency).
- Versions side by side in `extensions/<id>/<version>/`; the previous one kept for Go back; Remove deletes the app's own folders only.
- The ways in: the file chooser, a drop on the window, and a double-click (the installer registers `.smidja-extension`, the file reaches the running app through `internal/instance`'s pipe).
- The review before installing (board 190) and the update review (board 192); Export as a file.

**Tests**: a package with a missing, an extra and a changed file; a signature by another key refused; a downgrade; Go back and Remove; the double-click through the pipe. **About 600 lines.**

### 2.7 The live check

- `wails3 task livecheck` gains a check `extensions`: generated folders, the sample added from its folder, the consent given by UI Automation, Find source on a file, the claim in the viewer, the line in Sent. No system dialog (the folder is given by `REFLIB_PLACES` and the check's own path field).

**Done when** the check passes in Windows Sandbox. **About 150 lines.** **M1 reached.**

## 5. Stage 3: commands and events

**M2**: an example rule engine tags new files as they come; commands of extensions in the menus.

### 3.1 `files.command` and the menus

- Commands from manifests in a scope `extension` of `commands.ts`, added while running, labelled with the manifest's words; "Extensions ›" in the context menu; the palette; key help.
- The call with the picked files (scope `files`, `folder`, `app`, the manifest's `max`); a Queue line with the streamed progress; Cancel closes the connection.
- `ask` waits for the form block (4.4): until then a command with `ask` is shown disabled with "Needs a newer smidja explorer".

**Tests**: the scope's entries appear and go with the extension; progress lines; cancel. **About 450 lines.**

### 3.2 The profile's replies and writes

- A reply's `tags` (add and remove), `claims`, `open` (a search, a file) and `run` applied after the checks: each write against the grant, refused with `denied` naming the permission; all writes of one reply as one undo step named "<extension>: <command>" through `base.StepOf`; the counts' areas marked.
- A toast "From <extension>".

**Tests**: one reply, one undo step; a write not granted refused and logged; undo restores. **About 350 lines.**

### 3.3 Events

- Per extension: a hub on `event.IDHub`'s pattern, the six events by the grant (`events.files`, `events.tags`), batched every 2 s after commit, in order across events with `seq`, at most 2,000 changes, a `reset` past it or after a dropped batch; held by the pause; nothing kept across a quit.
- `by` from the change's actor; the loop guard: a change made by this extension's reply, or by `rl` during one of its calls (`SMIDJA_CALL` handed to the tool and read back by `rl`), left out of its own events.
- Scope: a file outside the extension's folders never named; leaving the scope sent as a removal.

**Tests**: batches and `seq`; a gap after failures becomes `reset`; the loop guard through a reply and through `rl`. **About 500 lines.**

### 3.4 The background `source.find` line

- A job `extensions` in `job/jobplan.go`, its lines made at run time, one per extension with the background switch on; held by the pause and the light hold; `rate_limited` and `retryAfter` respected; files without a result first.

**Tests**: the job suite; the pause; a rate limit. **About 250 lines.**

### 3.5 The rule engine example and the boards' Queue line

- `examples/rule-engine` in smidja-extensions (Node, no dependencies): rules in a JSON file, events in, tags out.
- The Queue line and the menus checked against board 2.

**Done when** the live check runs the rule engine on generated files. **About 250 lines.** **M2 reached.**

## 6. Stage 4: blocks and places

**M3**: an extension's panel in the viewer, its tabs and dialogs, drawn from the design system.

### 4.1 `internal/extensions/blocks`

- A view parsed and checked: types, limits, ids unique, refs against the library and the scope (through funcs handed in), tag names against the vocabulary, the Markdown subset parsed to a small tree, icons by name; what fails left out with its path and logged; unknown types turned into the "needs a newer app" notice.
- Every use-case view of smidja-extensions in `testdata` as a golden test: the checked view written and compared.

**Tests**: fuzzing of a view; each limit. **About 700 lines.**

### 4.2 The frame and the text blocks

- `frontend/src/ui/blocks/`: types generated from the schema at build time (a dev dependency, [§15](#15-questions-for-the-owner-before-stage-1)); the frame and its states (0.3); `heading`, `text`, `snippet`, `fields`, `facts`, `status`, `notice`, `progress`, `empty`.

**Tests**: each block's Vitest (labels, keys, both themes' classes). **About 600 lines.**

### 4.3 Structure

- `list`, `table` (sort, a chosen row, row actions, the `ref` and `tags` columns), `section`, `card`, `actions`.

**About 600 lines.**

### 4.4 Forms

- `form` and the core's field kinds; the checks before sending; `errors` under fields; values kept across a `patch`.
- Then `ask` for commands (3.1) switched on.

**About 500 lines.**

### 4.5 The profile's blocks and fields

- `files`, `tags`, `swatches` through `GridTile`, `Chip`, `Swatch`, `PaletteStrip`; the `tag`, `folder` and `file` fields through the app's own choosers (never the system's dialog).

**About 350 lines.**

### 4.6 Places and the round trip

- The viewer part (`views/ExtensionPart.tsx`, collapsed until opened, called again when the file changes), the tab kind `extension` in `tabs.ts`, `views/ExtensionDialog.tsx`, the settings place below the app's own rows.
- `view` and `action` through the service; `state`, `refresh` only while shown and the window in view; the busy control; `view`, `patch`, `close`, `errors`, `toast`.

**Tests**: the round trip with a fake service; a patch keeps form values and folds. **About 650 lines.**

### 4.7 The sample's panel

- The sample's viewer place live, compared with board 3; every use case's view drawn in a Vitest render test.

**Done when** the live check opens the panel and presses Use this source. **About 150 lines.** **M3 reached.**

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
| 8.1 | `docker` | The image pinned by digest; `docker version` with the engine answering; `-p 127.0.0.1:{port}:<port>`, the key, `--rm`; the digest as the hash | 200 to 400 |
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

## 11a. Stage 10: the catalogue (later)

A direction, not scheduled (board 200; smidja-extensions' `docs/distribution.md` §6 to §8): the signed index read only when the owner opens Browse or checks for updates; Browse and a catalogue page; Updates; the minimum level setting; revocation switching a version off. Needs the family's service, its key and review first.

## 12. Order, parallel work and the critical path

```
0.1 ─ 0.2 ─┬─ 1.1 ─┬─ 1.2 ─┐
           │       ├─ 1.4 ─┼─ 2.1 ─ 2.2 ─ 2.3 ─┬─ 2.4
           │       ├─ 1.5 ─┤                    ├─ 2.5 ─ 2.6 ─ 2.7 (M1)
           │       ├─ 1.6 ─┘                    │
           ├─ 1.3 ─┘   1.7 ─────────────────────┘
           └─ 0.3 ─ 0.4 (boards; needed by 2.5)
2.7 ─┬─ 3.1 ─ 3.2 ─ 3.3 ─ 3.4 ─ 3.5 (M2)
     └─ 4.1 ─ 4.2 ─ 4.3 ─ 4.4 ─ 4.5 ─ 4.6 ─ 4.7 (M3) ─┬─ 5.1 ─ 5.2 ─ 5.3 (M4)
                                                        └─ 6.1 ─ 6.2 ─ 6.3 (M5)
7.x after 4.7 (the kit's block builders need the blocks settled); 8.x after 2.2; 9.x after M3
```

- **The critical path** to M1: 0.1, 0.2, 1.1, 1.4, 2.1, 2.2, 2.3, 2.5, 2.6, 2.7.
- **In parallel**: after 1.1, the steps 1.2 to 1.7 in separate worktrees (one agent each, as the owner allows); 0.3 and 0.4 beside stage 1; stages 3 and 4 beside each other after M1, as they touch different packages (3 the feature and `commands.ts`, 4 `blocks` and `ui/blocks`), meeting at 3.1's `ask` and 4.4.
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

## 15. Questions for the owner before stage 1

| Question | Recommended | Why |
|---|---|---|
| Which JSON Schema library in Go? | `github.com/santhosh-tekuri/jsonschema/v6` (Apache-2.0, draft 2020-12, no cgo) | One schema file for authors and the app; Apache-2.0 ships with MIT code (a row in `THIRD-PARTY-NOTICES.md` and `docs/build.md`). The other way is hand-written checks, a second description to keep in step |
| How does the schema reach the app? | Copied, with the source commit and a sync task (0.2) | The app builds without the other repository; the sync test catches drift |
| UI types from the schema? | Generated at build time by `json-schema-to-typescript` (MIT, a dev dependency) | The renderer stays strictly typed against the one schema |

And the table of [extensions.md §21](extensions.md#21-decisions-left-to-the-owner), each with its recommendation.
