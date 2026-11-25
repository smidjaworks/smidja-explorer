# Design review, 2026-11-22

An independent read of every document under `docs`, looking for contradictions, gaps and undecided questions, plus a fact-check of the Wails claims against Wails v2.17.1. Nothing was built then, so every finding is about the design. The states below were brought up to date on 2026-11-25 against the code.

Summary:

| Kind | Found | State |
|---|---|---|
| Contradictions between documents | 12 | All fixed in the documents |
| Gaps: things the design needs and no document specifies | 11 | Recorded here; six added to phase 1 of the [plan](plan.md#phases); eight built by 2026-11-25 |
| Open questions that block a phase | 11 | Two block phase 1 and need the owner |
| Wails facts that differed from what the documents assumed | 4 | Fixed in [wails.md](wails.md) and ADRs [0002](adr/0002-go-wails-preact.md), [0019](adr/0019-ui-to-app-communication.md) |
| Places that may be over-designed | 10 | Listed for the owner to decide; nothing was cut |

## Decisions needed from the owner

1. ~~Wails v2 or v3.~~ Decided after this review: Wails v3 and Preact 11 ([ADR 0002](adr/0002-go-wails-preact.md)). The v2 findings below are kept as the record; [wails.md](wails.md) now describes v3.
2. **Which formats are in the collection.** Blocks the choice of libvips build. (The other half of this question, flat folder or subfolders, was settled by [ADR 0020](adr/0020-explorer-navigation.md): the app browses any folder tree.)
3. **Which of the over-design items to cut** (last section).

## Decisions taken after the review

| Decision | Record |
|---|---|
| Wails v3 and Preact 11 | [ADR 0002](adr/0002-go-wails-preact.md) |
| The app is a general file explorer; library folders get the full pipeline | [ADR 0020](adr/0020-explorer-navigation.md) |
| Background work yields to games and other load; detection in Go | [ADR 0021](adr/0021-activity-aware-background-work.md) |
| Phase 1 is split into 1a (browse and view) and 1b (full explorer); the installer moves to 1b | [plan](plan.md#phases) |
| Coverage check of 2026-11-23: states table, numeric targets in phase 0, done-when for every phase, backup moved to phase 2 | [plan](plan.md#phases) |
| UI direction Atelier in the Paper palette, with a design system of tokens and coded components | [ADR 0023](adr/0023-ui-foundation-and-design-system.md) |
| Tabs in place of the title bar, in phase 1a | [ADR 0022](adr/0022-tabs-and-window-chrome.md) |
| Deleted files keep their record for 30 days; missing files are removed by hand | [ADR 0024](adr/0024-deleted-and-missing-files.md) |
| Go by default; Zig only for what needs the C libraries. The perceptual hash and the tokenizer moved to Go | [ADR 0005](adr/0005-worker-process.md), [protocol](design/protocol.md) |

## Contradictions, now fixed

| # | What disagreed | Resolution |
|---|---|---|
| C1 | CPU fallback was promised in one place and forbidden in the protocol | The worker never falls back silently. The app reloads the model on the CPU and shows that it did |
| C2 | Previews for PSD were promised, but the planned libvips build cannot read PSD | PSD dropped from the promise. Formats neither side can decode show a file-type tile |
| C3 | The worker's file-size limit was "a setting" with no way to set it | The app sends it in `hello` as `max_file_mb`, default 256 |
| C4 | Caption jobs would have been treated as worker jobs after a worker crash | Whether a job runs in the worker now depends on its kind and its producer |
| C5 | Phase 1 wrote metadata to a table that was created in phase 2 | The evidence table moves to phase 1 |
| C6 | The detected file format was returned but stored nowhere | Added to the probe results; it decides between the original and a preview |
| C7 | Originals were to be served the way another record warned against, untested | A phase 0 check with a 30 MB original |
| C8 | Settings were stored in the database whose location they hold | The data folder's location lives in a small bootstrap file |
| C9 | Two documents listed the worker's modules differently | One list: batching is in `infer.zig`; the control thread and `shims.zig` are named in both |
| C10 | Small mismatches between the protocol text, the schema and the examples | Text, schema and Go types aligned; transcripts still validate |
| C11 | "One thumbnail size" against size and quality settings; a setting for deferred hard-disk tuning | One size at a time, set in settings; the hard-disk setting removed |
| C12 | Preview parameter name, embedding size estimate, two diagram labels, one status word | Aligned |

## Wails facts that changed the design

These were found against Wails v2.17.1. The move to v3 afterwards changed most of them for the better: calls can be cancelled, errors are structured, and image routes are services that work in dev mode. What carried over unchanged: buffered responses, the 304 problem, no drag-out, no window-state persistence.

| Finding | Effect |
|---|---|
| The fallback asset handler is not reached in dev mode with Vite 5 or later; asset-server middleware is | The image routes are middleware. The dev loop needs no workaround |
| A rejected call carries an `Error` object whose message is the Go error text | The Go error renders itself as JSON; the UI parses `error.message` |
| On Windows a 304 answer becomes a 500 | The routes never send 304 and ignore conditional headers |
| Bound methods cannot take a context | No cancellation; slow work is a job |
| Wails v3 is released | Decision 1 above |

Confirmed as assumed: lifecycle hooks, generated bindings and TypeScript models, events, the single-instance option, no built-in window-state persistence, no drag-out, folder dialogs from Go only, the installer flag for the WebView2 runtime, no cgo on Windows. Not found anywhere: a size limit or a performance note for large call results.

## Gaps

Each needs a short design before the phase that uses it. The last column says where a gap stands on 2026-11-25.

| # | Gap | Phase | Proposed direction | State |
|---|---|---|---|---|
| G1 | Supervision has no numbers: deadline per method, in-flight cap, restart back-off, a worker that never starts | 1 | A table of deadlines that includes queue time in the worker; stop after several quick restarts and show the worker as failed | Built: a restart after a second, given up after three quick ones within a minute (`internal/worker/supervisor.go`); eight requests in flight (`worker.MaxInFlight`) |
| G2 | An overwritten file keeps its old thumbnail, hashes, evidence, vectors and suggestions | 1 and 2 | One "content changed" routine that the scanner and the watcher both call | Built for phase 1: a listing that finds another size or time clears the probe and the content evidence ([ADR 0012](adr/0012-evidence-and-merge-pipeline.md), amended 2026-11-24) |
| G3 | Missing files and unplugged drives: an unreachable folder would mark everything missing | 1 | Skip the scan when a root is unreachable; hide missing rows; never purge automatically | Built: an unreachable library folder keeps its rows and is not walked (`internal/app/away.go`); missing files are removed only by hand ([ADR 0024](adr/0024-deleted-and-missing-files.md)) |
| G4 | Start-up rescan, how deletions are found, watcher overflow, half-downloaded files | 1 | Full directory-entry rescan at start and on overflow; a settle delay before a new file is queued | Built: every library folder is walked at each start; a lost watch (`FolderChange.Lost`) lists again; changes settle before a listing (`internal/index/watch.go`) |
| G5 | The preview path: priority against the backlog, caching, behaviour during a worker restart | 1 | A priority lane ahead of the backlog; a small disk cache; a capped size | Built: the preview cache with its own lane ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), amended 2026-11-25) |
| G6 | Disk full or a failed database write would burn retry attempts across the whole queue | 1 | Pause the queue and show a banner; check free space before a model download | Built for the stores: a full drive or a write that cannot succeed stops the background work (`sqlitedb.FaultOf`, board 28); model downloads come in phase 4 |
| G7 | Migrations and backup were planned for phase 3, but the schema changes in phase 2 and the owner types notes from phase 1 | 1 | Schema version, copy before migrate, refuse a newer database | Built: a copy before a migration, a newer file refused, the start-up dialogs ([ADR 0029](adr/0029-bun-and-sql-migrations.md), amended 2026-11-25) |
| G8 | Confirming 500 mixed suggestions would be 500 transactions, with an unclear re-merge after each | 3 | One batch call in one transaction; re-classify once afterwards | Open |
| G9 | Changing the thumbnail size re-queues only what is on screen | 1 | A background refill at backlog priority; no re-probe | Built: the refill (`internal/app/thumbsettings.go`, [ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), amended 2026-11-25) |
| G10 | Switching the embedding model: who queues the re-embed, whether both models fit in GPU memory, how to cancel | 4 | Decide together with the over-design item on pending and active models | Open |
| G11 | Identical files are processed separately, and move detection is ambiguous when two rows share a hash | 2 | Reuse results by MD5; define the move rule for duplicates | Open |

## Open questions

| Question | Blocks | Who |
|---|---|---|
| Which file-watching mechanism; and the undecided points of [ADR 0020](adr/0020-explorer-navigation.md): pruning period, excluding a subfolder from a library folder, network and removable drives | Phase 1 | Answered: the system's change notices ([ADR 0037](adr/0037-watching-library-folders.md)); pruning after 30 days ([ADR 0020](adr/0020-explorer-navigation.md), amended 2026-11-25); excluded subfolders and fixed local drives only ([ADR 0025](adr/0025-library-folder-rules-and-exclusions.md)) |
| Exact perceptual hash definition | Phase 1 | Built in `internal/phash`, as [worker.md](worker.md#5-perceptual-hash-in-the-go-app) defines it; the definition is now fixed |
| Which libvips build, and so which formats | Phases 0 and 1 | Phase 0, once the formats in the collection are known |
| How long a 150,000-ID call takes; the real scroll-height limit | Phase 1 | Phase 0 measurement; results in [measured-targets.md](measured-targets.md) |
| One stored thumbnail size or two for high-density screens | Phase 1 | Answered 2026-11-23: two |
| File identity after a move, including merging two rows | Phase 2 | Design |
| Near-duplicate threshold | Phase 2 | Measurement on the real collection |
| Are manual tags evidence, or direct state | Phase 3 | Design; the two documents can be read either way |
| Confidence formula and thresholds for the merge | Phase 3 | Design |
| Embedding model, vector precision, clustering method, batch sizes | Phase 4 | Measurement |
| Which Go tokenizer; some text models need two input tensors and the ONNX shim passes one | End of phase 4 | The tokenizer moved to Go after this review ([ADR 0007](adr/0007-ml-runtime-without-python.md)); untested |

All since answered on 2026-11-23 (see the plan); listed here as they stood: how images are downloaded today, whether a Qwen pipeline already exists, what "tags from file" means, whether dragging files out matters, and whether the app will be shared.

## Possibly over-designed for a single-user tool

The reviewer's list. None of these was removed; each is a choice between less work now and less rework later.

| Item | Reviewer's suggestion | My view |
|---|---|---|
| Three sources of truth for the protocol, plus fuzzing and a soak test | Keep the transcripts; treat the schema as optional | Agree. The schema exists now and costs nothing to keep; do not let it block anything |
| Privacy rules per producer, folder and kind, with a sent log | A master switch and per-producer toggles until phase 5 | Agree |
| Extractor and aggregator interfaces and video and document kinds from the first version | Keep the columns, postpone the interfaces | Agree. The owner asked for a generic design, and the columns are what keeps that open |
| Pending and active embedding model with a background swap | A plain re-embed | Agree for a first version |
| Hard-disk tuning setting | Remove | Done |
| Revision counters on events | Refetch-on-event is enough | Keep: it is a few lines and catches silent staleness |
| A synthetic library of a million rows | 150,000 is the target | Done: reduced to 150,000 |
| An installer in phase 1 | Ship as a folder | Agree; move the installer to when the app is shared |
| Generators and a CI check for the lock file | Hand-maintained pins | Agree |
| Ten items in phase 3 | Split it; only tags, review and search are core | Agree. Proposed split: 3a tags, merge, review, search; 3b tag manager, saved views, undo, export, backup |

The "agree" items have not been applied to the plan. They change scope, so they wait for the owner.

## Review of 2026-11-23: designs against the documents

Done by a second reader after the screens were rebuilt from design-system components, six screens were added (keyboard help, first run, rename, start-up dialogs, about and diagnostics, missing files) and tabs and the UI foundation were written into [wails.md](wails.md) and [components.md](components.md). It read the plan, wails.md, components.md, ADRs 0019 to 0024, every screen and the design system. Nothing was run or rendered.

Clean: the counts (25 components, 16 icons, 10 services) agree everywhere; every mounted component exists and every prop used is read; no hand-drawn buttons, inputs or icons remain; every link in the documents resolves.

| # | Finding | Outcome |
|---|---|---|
| 1 | List and details views had a key and a control but no phase | Fixed: phase 1b; said so in the plan and the key map |
| 2 | `Ctrl+click` meant both "add to selection" and "open in a new tab" | Fixed: new tab is middle click only (ADR 0022, key map, board 13) |
| 3 | The keyboard board shows keys of later phases | Fixed: the board is labelled as the whole map; the plan lists what 1a leaves out |
| 4 | Pause controls: the 1a list, the states table and the Queue and Settings boards disagree | Answered 2026-11-23: 1a has the automatic pause and one button; the rest is phase 4 |
| 5 | "Undo" drawn before phase 3 | Fixed: removed from the rename and example toasts; the Toast rule no longer requires it |
| 6 | The 1a boards show more later-phase features than the plan admitted | Fixed: a table in the plan's UI design section |
| 7 | Missing-files board ahead of ADR 0024 | Fixed: last-seen time and "Look again" added to the ADR; the list is a filter in a folder tab; the Tags column and the 30-day setting removed |
| 8 | `api.go` lacks `RemoveMissing`, `RestartWorker` and the settings for tabs and theme | Fixed: `RemoveMissing` is built, with `Missing` and `MissingCount`; `JobAPI.RestartWorker`; `SettingsDTO.Theme`, `SettingsDTO.Tabs` and `SaveTabs` |
| 9 | The Tabs component identifies a tab by its title, closes only the active one, and has no place for the status pill or the window buttons | Partly fixed: `Tabs` identifies a tab by its value; the status pill and the window buttons sit beside it in `WindowStrip`. It still closes only the active tab |
| 10 | The four browser boards have three different toolbars | Open: one toolbar to be settled when list and details are drawn |
| 11 | 1a items with no drawing | Fixed in the plan: added to "Not drawn yet". Still to draw |
| 12 | The two Settings boards listed different sections | Fixed: one list; "Models" removed, "Captions and privacy" is "Privacy" |
| 13 | "Two start-up dialogs" where there are four | Fixed in wails.md, components.md and the plan |
| 14 | Theme setting defaulted to Paper | Fixed: "Same as Windows" |
| 15, 16 | Stale phases in components.md; WebView2 row in wails.md | Fixed |
| 17 | Four text links act as buttons; Dialog has two actions where the unreachable-folder dialog needs three | Skipped for now (owner, 2026-11-25): Dialog keeps two actions |
| 18 | Tables and rows on Queue, Tags, Settings, Review and the viewer are still laid out by hand | Open: needs a table component in the design system |
| 19 | ADRs 0019 and 0020 predate tabs and the two new events | Fixed: dated amendments |
| 20, 21 | Lower-case type labels in the viewer; the design system still described upper-case labels | Fixed |
| 22 | Some props the screens use are not in the typings or the component pages | Open, low |
| 23, 24 | "Cut" tile state reused for an offline folder; Flip and Grey drawn as exclusive choices | Open, low |
| 25, 26 | 1b Stop button on a 1a state; sample numbers on the diagnostics board contradicted the plan | Noted in the plan; numbers fixed |
| 27 to 30 | Key map sat inside the grid section; "status bar" naming; rename errors; small leftovers | Fixed |

## Review of 2026-11-23 (second): the owner's answers against the documents

An independent read of the plan, phases, wails, components, ADRs 0019 to 0026, the Go sketches and the diagram labels, after the owner's answers were written in. Links between documents and Go types were checked by script and were clean.

| # | Finding | Outcome |
|---|---|---|
| 1 | Plan still said dropping files in was "not planned" and drag-out was undecided; build.md kept drag-out as a phase 0 check | Fixed |
| 2 | Caption server still described as Ollama with a pull by the app (plan, build.md, ADR 0014, `ModelServer.Pull`) | Fixed; ADR 0014 amended, `Pull` removed |
| 3 | Installer and NSIS still in phase 1b (components, wails, build.md, ADR 0011) | Fixed: portable folder now, installer when shared |
| 4 | One thumbnail per file in the plan, ADR 0019, `api.go` route and `ThumbStore` | Fixed; `ThumbStore` takes a size |
| 5 | "Run now" and set hours shown in 1a texts | Fixed: one pause and resume button in 1a |
| 6 | Browser extension given as phase 5 in one place | Fixed: phase 6 |
| 7 | `.yaml` sidecars missing in components, contracts and the pipeline diagram | Fixed |
| 8 | "Only `NavAPI.Open` takes a path" was no longer true | Fixed: three calls take paths |
| 9 | System icons shown as phase 1; they are 1b | Fixed |
| 10 | phases.md disagreed with the plan on phase 0 checks, 1b contents and where the installer sits | Fixed |
| 11 | No way to tell a fixed drive; no field for "may be a library folder" or "excluded" | `Platform.DriveKind`, `DirNode.CanBeLibrary`, `DirNode.Excluded` added |
| 12 | One global pause button had no method; caption server states were untyped; no missing-files filter | `Pause("")` and `Resume("")` mean everything; `EndpointDTO.State`; `Filter.Missing`, `FileRow.LastSeen` |
| 13 | Exclusions are one flat list in `SettingsDTO`, while ADR 0025 says per library folder; core `Settings` has no exclusion, theme or tabs fields | Settled as built ([ADR 0025](adr/0025-library-folder-rules-and-exclusions.md), amended 2026-11-25): one list of folders, each inside a library folder, and one of names; they, the theme and the tabs are stored as settings by key, not as fields of `contracts.Settings` |
| 14 | No methods yet for duplicates, backup and restore, saved views, undo, export, clusters, the sent list, moving the data folder | Open: to be added with the phase that builds each. Moving the data folder is built (`AppAPI.MoveDataFolder`) |
| 15 | `LibraryAPI.Delete` and `FileOpsAPI.Delete` overlap | Fixed: only `LibraryAPI.Delete` is left |
| 16 | Older documents (build.md, worker.md, ADRs 0001 to 0018) were only searched for stale terms, not re-read | Not checked |

