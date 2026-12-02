# Phase 4c: hardening, the implementation plan

Written 2026-12-01 from a review of the code (three read-only investigations), for the work items of phase 4c in [plan.md](plan.md#phase-4c-hardening). File and line references are as of `main` at `c46bcdf`. Each step runs in its own worktree and branch, with fmt, lint, build and test before its merge, and a look at `bin/reflib.exe` for a UI change (on generated folders only).

## Day 1 (today): no new design needed

Ordered by value. Steps 1 to 3 are independent and can run in parallel worktrees.

### 1. Review holds still (the owner's bug), branch `fix/review-stable`

**Cause, found in the code.** While the Review tab is open, every `counts.changed` and every `tags.changed` naming a shown file makes it read the groups and the open group's files again in full (`frontend/src/review.ts:422-426, 434-438`, `load()` at 200-207). A background merge pass sends both about once a second (`internal/app/merge.go:31-36`, `internal/app/counts.go`), and each answer starts a merge of its own files (`internal/app/review.go:193-204`). Each reload:

- replaces the files with a list re-sorted by confidence, so the count, the tiles and their order move (`tookFiles`, `review.ts:224-236`);
- ticks the files that newly arrive (`reviewTicks.ts:20-28`), so "Confirm N ticked" grows by itself;
- moves the cursor's index, and `VirtualGrid` scrolls to the cursor on any index change (`ui/VirtualGrid.tsx:211-215`), pulling the grid back;
- draws new files as loading tiles until their rows are read (`ReviewGroup.tsx:236`);
- when the open group leaves the page, opens another one and empties the files (`review.ts:178-197`), which unmounts the grid and, under the look-only viewer, empties its live list so it closes (`viewer.ts:300-326`): the "whole view reset" after a double-click.

"Show more" pages by OFFSET over this moving list (`review.ts:210-221`, `sqlitelib/review.go:237-263`) and can skip or repeat groups.

**Changes:**

1. `counts.changed` only updates the counts; it never reloads the lists.
2. `tags.changed` takes out of the open group the files that were answered or no longer have the suggestion, in place: no new files added, no reordering. New suggestions are counted as waiting and shown in the screen's existing status line as "N new" with Refresh. (Wording through the catalogue; if it needs more than the existing status line, a board first.)
3. A full reload only on the screen's own answers, on `missed`, on Refresh and on opening the tab.
4. A file that arrives by Refresh starts unticked.
5. The grid scrolls to the cursor only on a move made by the owner or the viewer, not when a reload changes the cursor's index: the effect keyed on a reveal token, not on the index.
6. The look-only viewer takes a copy of the list when it opens. A reload cannot empty or close it, and a file that left is skipped on the next step.
7. The groups' order is the same in Go and the UI: Go orders by kind, then files, then tag. "Show more" pages by key (the last group's kind, count and tag), not by offset; keys are deduplicated.
8. The numbers say what they count: suggestions, tags or files, read from one snapshot.

**Tests:** rewrite the two tests that lock in the old behaviour (`review.test.ts:115` new files ticked, `:128` reload on counts). Add tests for: a reload while the viewer is open; the open group leaving; the cursor's index shifting without a scroll; "Show more" over a shifting list. Go: keyset paging in `libtest`.

**Check live:** a generated library with a merge pass running (`cmd/modelrig` or a tag rule change), Review open, scroll and double-click.

Size: the larger part of the day.

### 2. The data race and the flaky test, branch `fix/jobboard-race`

- `JobBoard.Emit` is written by `Core.UseEvents` (`internal/app/core.go:222`) without the board's lock, and read without it in `send()` (`internal/app/jobboard.go:178-187`). Make the field unexported, set it through `UseEmit` under `b.mu`, and read it in `send()` through a locked getter. Do the same for `State` (`core.go:237`, read in `Status`). Update the tests that write the field (`backlog_test.go:42`, `jobboard_test.go:106, 126`, `sequence_test.go:47`).
- `TestRequestsForOneThumbnailShareOneCall` (`internal/app/thumbs_test.go:166-190`): a request that misses the store before the first one's `Put` and joins after its `finish` asks the worker again, because `make()` skips its store re-check when a probe is wanted (`thumbs.go:300-305`). Fix the code: when the thumbnail is stored and the file's probe is already kept, skip the worker. This also saves a real duplicate decode. Correct the test's comment.

Size: small.

### 3. The gallery-dl leftovers, branch `chore/no-capture`

Remove:

- `internal/contracts/capture.go`
- `contracts.Settings`: unused, with `Downloader`, `DownloaderBackground`, `AllowRemote` and `RemoteRules`
- `RuntimeManifest` (`internal/contracts/models.go:53-60`): unused
- `JobEnrich` and `JobCapture` (`internal/contracts/jobs.go:18-19`) and their comments
- `internal/api/capture.go`
- `EvCaptureProgress` (`internal/api/events.go:24`)

Keep `ProducerSourcePost`: the merge, the review list and the UI read it. Its comment becomes "reserved: a source post, nothing writes it now". No migration; the comment in the first migration stays. Keep the sidecar reader's gallery-dl `.json` handling.

The design canvas still draws a Downloader section (`design/canvas/project/UiSettings.dc.html` and the sidebar rows of four other boards) and the diagrams show gallery-dl. Those are fixed in the design step of day 2 and the diagrams step.

Size: small.

### 4. "Resume now" ends only its own pause, branch `fix/resume-now`, once the owner agrees

Today `JobService.ResumeNow` (`internal/app/jobs.go:69-85`) also calls `Governor.ResumeNow`, which sets the run-now window for all heavy work. Inside that window `heavyReason` (`governor.go:466-487`) skips the mode, the program list, the GPU-busy check and set hours. So "Resume now" on thumbnails runs every model for two hours.

**Changes:**

- `ResumeNow` only resumes the kind.
- Passing the battery and full-screen holds gets its own field (`holdsUntil`) instead of riding on `runUntil`.
- On a held card the action becomes "Run now" (`frontend/src/views/jobCards.ts:56-65`), which already exists as `jobs.runNow()`.
- Toasts in `resumenow.ts`; strings `resume.battery.*` and `resume.game.*`.
- ADR 0021 line 51, `next-phase.md:169` and `plan.md` corrected; board 61 updated.
- Tests: `backlogkinds_test.go:91-138`, `QueueCards.test.tsx:76-133`, `jobs.test.ts`, `fakeQueue.ts`.

The other "Resume now" buttons (`ModelPill.tsx:115`, `Queue.tsx:105`, `QueueModels.tsx:146`, `WindowStrip.tsx:202`) resume a held state. Each is checked: it becomes Run now or stays.

Size: small to medium.

### 5. `-race` on Windows, branch `chore/test-race`

The Go first on `PATH` is windows/386, which has no race detector. The amd64 Go needs cgo with a C compiler; `zig cc` fails with ThreadSanitizer.

- Add a `test:race` task (`GOARCH=amd64`, `CGO_ENABLED=1`, `go test -race -short ./internal/...`), with a precondition that names the missing gcc and the WSL fallback.
- Add it to `docs/build.md`.
- The app's build stays cgo-off.
- **Needs the owner:** install mingw-w64 gcc (MSYS2 or winlibs), or keep running `-race` in WSL.

Size: small.

### 6. Upkeep

- Merge `docs/plan-gaps` once the owner says what `TODO.md`'s deletion is.
- Remove the leftover worktree folders with the session's own folder not inside them. Some are locked by Windows; those are listed for the owner.

## Day 2 (tomorrow): one design round, then building

### 7. The design round, all boards agreed with the owner before code

| Board | What | Decision needed |
|---|---|---|
| Sidebar | Sections that read as sections: headings with more room above than below, rows indented under them or a divider between sections; the lone rows (Missing, Duplicates, Look-alikes, Review) put under one heading; the tag kinds' level-4 headings matched to the rest (`views/Sidebar.tsx`, `style.css:281-368`, `ui/components.css:246-314`) | The owner's screenshot |
| Sidebar tags | Per kind: all, pinned only, off (`tagDisplay.sidebar` becomes three values, an old stored bool read as all or off; ADR 0054 edited) | Pinned-only or a hide per tag |
| Tabs | The × on every tab on hover and focus, space reserved so tabs do not jump; a middle click on a tab closes it (`ui/Tabs.tsx:76-80`; `tabs.close` already takes any tab) | Agreed? |
| Tile size | Steps 120, 168, 240, 320, 480 and 640; the Slider (exists, unused) in the toolbar; one size for every grid of pictures; kept between starts | The sharpness rule at 640 |
| Gone tile | A tile state of its own for a gone or unreachable file, in place of "cut" in `DuplicatesGroup.tsx:81` (dimmed twice there today) | |
| Table | One table component, sortable, for Queue and the hand-laid settings and tag rows | |
| Sweep findings | Panel titles on one Heading level; the sort popover and keyboard help on Popover and Dialog; "Add a program" on MenuButton; the renaming row on ListRow; 39 boards off SectionLabel, GroupHeader and StatusPill | |
| Storage page | Phase 4d's page, drawn now so the backup's numbers fit it | |
| Settings › Downloader | Removed from the canvas | |

### 8. Building after the boards, in parallel worktrees

| Item | Where | Size |
|---|---|---|
| Tile size everywhere | `tilesize.ts` with the new steps and a stored setting; `ReviewGroup.tsx:26-28`, `TagMatch.tsx:21-23` and `FoundTiles.tsx:18-23` read it instead of their 136/110 constants; Duplicates, Look-alikes, Similar and the import result size from it; `savedviews.ts` `sizeOf` | Medium |
| Sidebar layout and pinned-only | `Sidebar.tsx`, `SidebarHeading.tsx`, `SidebarTags.tsx`, `tagdisplay.ts` `inViewLayout`, `internal/app/tagdisplay.go` with the old bool read, `TagSettings.tsx`, `ChooseTags.tsx`, tests | Medium |
| Tabs | `Tabs.tsx`, `components.css:123-126`, `Tabs.test.tsx` | Small |
| Gone tile | `GridTile.tsx:10`, `components.css:161`, `DuplicatesGroup.tsx:81`, tests | Small |
| Table component | `ui/` with its test, then Queue first | Medium |
| Sweep findings | One branch per finding | Small each |

### 9. The scheduled backup, branch `feat/scheduled-backup`

Postponed by the owner on 2026-12-02. The findings below are kept for when it comes back.

- **Copy:** `VACUUM INTO`, as `backUp` already does (`internal/sqlitedb/migrate.go:166-188`), exported as `sqlitedb.BackUpAs(ctx, db, path, infix)`, with a `CopyTo` on `sqlitelib.Library`.
- **Name:** a second name, `.scheduled-<when>.bak`. `Backups`, `BackupGlob` and `SoundBackup` take both names, so the start-up window restores from either. Each name is pruned on its own.
- **Schedule:** on the pattern of `Cleanup` (`internal/app/cleanupsched.go`): due daily by default, caught up after the machine was off, held like other work, copied only after a quick check passes (next to `Integrity`), with a line on the Queue.
- **Settings:** how often and how many kept, beside the clean-up.
- **Restore from Settings:** the choice is written to the session and applied at the next start before opening, as the start-up window does (`sqlitedb.UseCopy`).
- A board first for Settings, and the `libtest` and `dbtest` rules for any new store method.

Size: medium.

### 10. Seen working with models (generated folders only)

Install the pack and models on a scratch data folder (`cmd/modelrig`), then look at:

- find similar and look-alike groups end to end
- the look-alike "why" and Tag all (board 64)
- the source chips and "Found from" per model (board 60)
- the file log tab for moves and trashes (board 62)

Fix what does not work.

## Later in phase 4c

- **Failure paths:** a corrupt or cut-off file of each format, the worker killed mid-batch, the app killed in a write of each database, a full or read-only disk, a library folder that goes away. Each with a test or a written reason why not.
- **Known limits:** the file log's index; "Found from" per tag and with counts; the Medium counts cached; "Show only this action's entries" for every entry.
- **The Go review's remaining proposals:** each confirmed open or closed.
- **The medium AI-generated** and the older tag of the same name, settled with the owner.
- **The diagrams** without gallery-dl, the caption server as the local `llama-server`, and the diagram artifact republished.
- **The older documents re-read;** phase 0's checks closed or kept; phase 4's list ticked.
- **The owner's checks,** only on request.

## Open for the owner

1. What happened to `TODO.md`? This decides when the plan branch merges.
2. "Resume now" ends only its own kind's pause; held cards get Run now.
3. Sidebar tags: pinned-only per kind, or a hide per tag.
4. The sidebar screenshot.
5. A C compiler for `-race` on Windows, or WSL only.
