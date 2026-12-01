# Backlog to analyse and split into phases

Written 2026-12-01 against `main` at `767b428`. It is the input for a planning session, not an agreed plan: nothing here changes [plan.md](plan.md) or [phases.md](phases.md) until the owner approves it.

## How to use this file

1. Check the state again (`git log`, `git worktree list`, `git status`). Another session was building round B and round A while this was written.
2. Analyse the items with the owner, one group at a time. Ask the open questions; do not assume the answers.
3. Agree the phases, then write them into `plan.md` and `phases.md`, with ADRs for new decisions. A new or changed screen is a board on the design canvas first.
4. Delete this file once its content lives in the plan.

How much to trust it: sections 1 and 2 come from the documents and from git. Code pointers come from text searches, not from a reading of the code. Sizes (S, M, L) are rough guesses. Suggested places and designs are proposals the owner has not agreed.

## 1. The owner's new features

Given on 2026-12-01. The quotes are the owner's words, typos included. The owner's list may not be complete.

### N1. Thumbnails for more file formats

> "we need a feature to create thumbnails for file formats like clip studio paint files, psd files, or heic dmg files from raw camera this should be done in a n extensible way where we can register adapter for each file type, add this we will research and iterate later"

- **Asked:** thumbnails for Clip Studio Paint (`.clip`), PSD, HEIC and camera raw files, through an extensible design with one registered adapter per file type. Research and iterate later.
- **To confirm:** "dmg" was read as DNG (raw camera); `.dmg` is a macOS disk image.
- **Today:**
  - `internal/index/scanner.go` (the `kinds` map) already counts `heic heif psd raw cr2 cr3 nef arw dng orf rw2` and others as images. `.clip` is not listed.
  - `internal/app/thumbs.go` (`thumbFormats`) lists what gets a thumbnail: JPEG, PNG, GIF, WebP, AVIF, TIFF, SVG. `internal/app/core.go` (`shownByWebview`) lists what the viewer shows without a preview.
  - The libvips `web` build reads no PSD and no HEIC; of the HEIF family only AVIF ([build.md](build.md), `worker/src/vips_shim.c`).
  - Rules: the worker only does decoding and inference; anything that can be Go is Go.
- **Related:** [ADR 0004](adr/0004-thumbnail-cache-and-asset-handler.md), [ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), [worker.md](worker.md).
- **To research (ideas, unverified):**
  - Which formats carry an embedded preview that is cheap to read (`.clip`, PSD, raw files often do), and at what size.
  - Decoder libraries and their licences (MIT code must be able to ship them; LGPL only as a separate library). HEIC may also raise patent questions.
  - Where the adapter registry lives (Go, worker, or both), and what an adapter returns.
  - Whether an adapter also feeds the viewer preview, the probe (size, metadata), the perceptual hash, the taggers and the embeddings, or only thumbnails.
  - How files that failed before are retried once an adapter exists.
- **Suggested place:** research spike, then phase 6. Size L.

### N2. Find similar from any image

> "we need to also add feature like click on image and find similar images in library, we could probably do that as we already have vector but we need UI and some generic way"

- **Mostly built** ([ADR 0047](adr/0047-phase-4-fast-models.md) §5, board 25):
  - "Find similar" on one file and "Find images like these" on several: context menu, selection bar, viewer top bar, Shift+S.
  - Results in their own tab, most alike first, with similarity and a folder scope.
  - Code: `internal/vectors/similar.go`; `frontend/src/actions.ts` and `viewer.ts` (`findSimilar`); `views/ContextMenu.tsx`, `SelectionActions.tsx`, `ViewerBar.tsx`, `LookalikeGroup.tsx`, `Similar.tsx`.
- **Gaps seen in a search of the UI:** no entry found on the Review, Duplicates and Batches screens. The look-only viewer (board 57) leaves it out by design.
- **Needs to work:** the SigLIP 2 model installed, an NVIDIA card with CUDA, and the files embedded. The model download used to get stuck (fixed on 2026-12-01), so the owner may never have seen it working.
- **Open question (asked, not answered): what does "generic way" mean?**
  - a) One shared image action on every screen showing a picture.
  - b) A visible trigger on the image, such as a button on hover.
  - c) Searching with an image from outside the library (drop or paste).
  - d) Choosing what "similar" means (character, style, composition).
  - The guess was a), possibly with b).
- **Suggested place:** soon. Size S–M for a and b; c and d are larger.

### N3. macOS and Linux

> "we need to make the app availablet for mac and linux this should be in the later phases"

- **Today:** phase 6 lists a Linux build; macOS is nowhere in the plan. OS code is confined to `internal/platform` (`*_windows.go`, `other.go`) behind `contracts.Platform` and `contracts.Files`. `CLAUDE.md` says "Windows first, CUDA only".
- **Work to analyse:**
  - Recycle bin, folder watching, tray, file icons, "Show in Explorer", download origin, GPU use and game detection, proxy, single instance.
  - Build and packaging: libvips, ONNX Runtime and the worker per system; `cmd/fetchdeps` and `deps.lock.json`; macOS signing and notarising.
  - Paths: stored paths and code may assume Windows (drive letters, backslashes, case-insensitive names). The UI splits paths on `\` (for example `frontend/src/actions.ts`).
  - Keys: `frontend/src/keymap.ts` reads `ctrlKey`; a search found no `metaKey`.
  - Interface text naming Explorer and the recycle bin.
  - Whether Wails v3 is good enough on both.
- **Decision needed:** Macs have no CUDA, so tagging, find similar and look-alike groups would be off there. Ship macOS without model features, or change "CUDA only" (for example Core ML), which changes ADR 0007 and 0047.
- **Suggested place:** a late release phase. Size L or more.

### N4. Installer

> "we should create installer -> last phase"

- **Today:** [plan.md](plan.md) has "the installer with signing and updates, once the app is shared" outside the numbered phases, with no design. `wails3 task portable` makes a portable folder and zip.
- **To settle:** whether signing and automatic updates come with it; one package per system (with N3); NVIDIA's terms for fetching CUDA and cuDNN for another user (a listed risk); uninstall and what happens to the data folder.
- **Suggested place:** last phase, as the owner said. Size M.

### N5. Interface languages

> "we should add i18n support -> later phase too"

- **Groundwork built** ([ADR 0030](adr/0030-interface-languages.md)): a typed catalogue (`frontend/src/i18n/en.ts`), plural rules, one formatting module, `language.ts`; Go sends codes. Phase 6 already lists "a second interface language".
- **Left:** the choice in Settings, the translations, layout checks with longer text, text outside the web UI (tray menu, system dialogs; not checked), whether shipped tag and category names are translated.
- **Related but separate:** search inside Japanese and Chinese text (F6).
- **Open question (asked, not answered):** which languages? CJK needs font checks; right-to-left needs layout work.
- **Suggested place:** late. Size M.

### N6. Search by colour palette

> "interesting feature will be finding images by color pallette, we need to create table DB where we store image metadata like color palletes (we need to processes images, like when we do thumnails etc..), and then search by colors or something similar this can be late phase 5 or phase 6"

- **Today:** plan.md, phase 4, lists "The colour palette of an image in the viewer. Search by colour is not planned." Searches found no palette code (only a pin icon of that name). **This request reverses the "not planned" part**, and the viewer palette fits in here.
- **Ideas (unverified):**
  - Extract colours in the same pass that makes the thumbnail and perceptual hash. The worker returns a 32 by 32 *grey* image today, so colour needs a new reply field or reading stored thumbnails.
  - A new table by migration (up and down), probably in `library.db` so colour filters join tags and search; the SQLite, in-memory and shared-test rule applies, and `libtest/changes.go`.
  - A background job to backfill existing files, pausable, as a line in the Queue.
  - Compare in a perceptual colour space (CIELAB or OKLab); index it for 150,000 files.
  - Version the extraction so it can be recomputed, as the perceptual hash definition cannot change.
- **To decide:** how to search (swatch, hex code, "like this image's palette"); whether the share of a colour matters; where it is shown; whether it joins the search syntax (`internal/search`).
- **Suggested place:** phase 6 (depends on neither capture nor captions). Size M–L.

### N7. Proper name and icon

> "we need to add proper name for the project and proper icon, for tray and app current is bad I will provide that in later phase"

- **Owner provides** the name and the icon, later. Suggested format: SVG, or a square PNG of at least 1024 px, plus a simpler tray version.
- **A rename touches:** window title, tray, icons (`build/`), interface text, documents; `reflib.exe`, `rlworker.exe`, `bin/portable/reflib`; the planned `rl` and MCP names; the default data folder (`appFolder = "reflib"` in `internal/platform/platform.go`), which needs a safe move or fallback for the existing library; the user agent; `REFLIB_*` variables; log and file names; the module name (optional).
- **Suggested order:** before phase 7 and the installer, which fix the name in public. Size S–M.

## 2. Open work already known

### A. The current round ([next-phase.md](next-phase.md); boards agreed)

| ID | What | Board | State at `767b428` | Size |
|---|---|---|---|---|
| A1 | Which tags show where, Settings › Tags, "Applies to" (items 3, 8; ADR 0053, 0054) | 59 | Built on `feat/tag-display-ui`, not merged | S |
| A2 | Medium filter and tile badge: Photo, Art, AI-generated, Screenshot (item 2) | 58 | Built on `feat/medium-ui` (contains A1), not merged | S |
| A3 | File log tab (item 14) | 62 | **Merged** (`767b428`) | done |
| A4 | Queue: one card per kind, "Resume now", Settings › Background work › Limits (items 11, 13; data built) | 61 | Branch `feat/queue-cards` just started | M–L |
| A5 | Why look-alikes were grouped; add several tags to a group (item 10; data built) | 64 | No branch yet | M |
| A6 | Reopen an import's result (item 4; data built) | 63 | Branch `feat/import-again` just started | S–M |
| A7 | Last sweep of UI components against the typed-props rules (item 15) | – | Merges of components done; do after the rest | S–M |

Done and merged: the look-only viewer over any list (item 9, board 57), where a suggestion came from (item 12, board 60), cleanup, slow spots and the classifier refinement (items 5–7). Item 1, the check of AI-generated on real pictures, was dropped.

### B. Leftovers and upkeep

| ID | What | Where noted | Size |
|---|---|---|---|
| B1 | Queue: the merge line says what it is updating and counts new suggestions; folder scans count files added by the watch | plan.md, WP11 | S |
| B2 | Data race between `JobBoard.send` and `Core.UseEvents`; flaky `TestRequestsForOneThumbnailShareOneCall`; `-race` runs only in WSL here | next-phase.md, part 2 | S |
| B3 | The owner's checks: timing run on `J:\reflib-perf`, no dropped frame in a game, find similar under 200 ms, PixAI against WD on the owner's tags, memory in the tray, run on a clean machine. Only on request ([ADR 0039](adr/0039-measuring-performance-on-request.md)) | plan.md | owner |
| B4 | Unticked phase 0 checks (window visible, grid scrolling, scroll height, `Zone.Identifier` sample, routes, pipe throughput, lock file for ONNX Runtime and the GPU pack): close the outdated, keep the real | plan.md, build.md | S |
| B5 | Documents are stale: `phases.md` shows 3, 3b, 4 as "Design" and 4b as in progress; plan.md leaves built phase 4 items unticked | phases.md, plan.md | S |
| B6 | Viewer colour palette, listed in phase 4, no code found: fold into N6 | plan.md | – |
| B7 | Keeping counts, duplicates and look-alikes: remaining proposals of the Go review; confirm which are still open after items 5–7 | measured-targets.md | ? |
| B8 | Medium AI-generated: such images skip the photo tagger unless confirmed photo; an older general or meta tag `ai-generated` has the same name as the medium. Check whether still wanted | session notes | S |
| B9 | Many leftover folders under `.claude/worktrees/` that are no longer worktrees | next-phase.md, 1a | S |
| B10 | `TODO.md` on `main` has the owner's uncommitted notes (items 2–15); do not overwrite | git status | – |

### C. Phase 5: capture and captions

Present today: the `Fetcher` interface (`internal/contracts/capture.go`), sent records (`SentFor`), the curated site list (`internal/sites`). The rest is unbuilt.

| ID | What | Notes | Size |
|---|---|---|---|
| C0 | Owner's decisions: privacy defaults; whether the caption server may be on another machine; the Qwen API's address, model name and request shape; site sign-ins | blocks C1–C7 | owner |
| C1 | Privacy rules, their UI and the list of everything sent | first: the rest sends data out; ADR 0016 is Proposed | M–L |
| C2 | Downloader settings: download, update, remove gallery-dl; two switches, off by default | ADR 0032 | M |
| C3 | Paste an address to save; an image already held gains the source; "Fetch this post's details" (background only with the second switch) | ADR 0009, 0032 | L |
| C4 | Hashtags and site tags mapped through other names | must keep the identity rules of ADR 0049 | M |
| C5 | Qwen captions: new files, and the backlog as a pausable job | ADR 0008 is Proposed | L |
| C6 | Leftover resolver with a fixed candidate list | risk: invented names | M |
| C7 | Qwen check for "Suggest tags", with count and estimate, fallback to embeddings | ADR 0036 | M |
| C8 | Search by a sentence through SigLIP's text half | local form needs no C0; ADR 0047 §9 | M |

Done when a pasted post address arrives with source and site tags, a new file gets a caption from the owner's server, and the sent list shows nothing excluded left the machine.

### E. Phase 7: command line and MCP server ([ADR 0028](adr/0028-command-line-and-mcp-server.md), Proposed)

| ID | What | Size |
|---|---|---|
| E1 | `rl.exe`: `ls`, `find`, `info`, `tags`, `similar`, `tag add`, `tag rm`, `status`, `--json`; reads `library.db` read-only, writes through the app over a named pipe; versioned JSON | L |
| E2 | `rl mcp` over stdin and stdout; off by default; "never send" rules; thumbnails only | M |
| E3 | Scheduled backup of `library.db` and a restore command (the plan puts it last) | S–M |

Open: are MCP answers recorded in the sent list? Is `rl ls` outside the library allowed? Captions from phase 5 appear in `info`. A named pipe is Windows-specific (see N3).

### F. Listed for later, no design

| ID | What |
|---|---|
| F1 | Video: frame extractor, aggregation, per-frame search, video taggers |
| F2 | Documents and text: extractor, text embeddings, summaries |
| F3 | Browser extension for one-click save with metadata |
| F4 | Tuning for hard disks |
| F5 | Approximate vector index and in-memory tag bitmaps past a million files |
| F6 | Search inside Japanese and Chinese text (ADR 0045) |
| F7 | Merge several tags into one, one undo step (ADR 0047, question 18) |
| F8 | Signing, updates, clean uninstall (with N4) |
| F9 | Grid checked at 100, 150 and 200% scaling, several monitors |

## 3. Proposed split, not agreed

| Order | Contents | Why |
|---|---|---|
| 1. Now | A, then B | Finish what is started |
| 2. Next | N2, C8, F7, E3 | Small, few decisions; a backup protects the library and should not wait for phase 7 |
| 3. Phase 5 | C0–C7 | Capture and captions |
| 4. Phase 6, media and search | N1, N6, F1–F6 | N1 starts with research |
| 5. Phase 7 | N7, then E1, E2 | Name before public commands |
| 6. Phase 8, release | N3, N5, N4, F8, F9 | The owner put macOS, Linux, languages and the installer late |

## 4. Questions for the owner

1. N2: what does "generic way" mean (a, b, c, d)?
2. N1: is "dmg" DNG? Which formats matter most?
3. N3: macOS without model features, or add a non-CUDA path?
4. N5: which languages?
5. N4: signing and automatic updates with the installer?
6. N6: how should colour search be asked, and should the palette be shown in the viewer?
7. C0: privacy defaults, Qwen's API, a remote server, sign-ins.
8. Is the proposed split right, and is a phase 8 wanted?
9. Are there more features to add?

## Dependencies

```
A ─► B
C0 ─► C1 ─► C2 ─► C3 ─► C4
      C1 ─► C5 ─► C6, C7
C8, F7, E3, N2   independent
N1 research ─► N1 adapters (helps N6 and F1 reuse them)
N7 ─► E1 ─► E2          (E needs phases 3 to 5)
N7, N3 ─► N4, F8
```
