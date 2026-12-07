# Root causes of the owner's bugs (2026-12-06)

Read-only analysis at `main` = 029c41ca. Temporary tests ran in a throwaway worktree (now removed).
"Confirmed" = a test failed on `main` the way the owner described; "inferred" = from reading the code.

ADR 0069 steps 4 to 9 move (docs/structure-plan.md): step 4 `job` (job.go, jobrunner.go, jobplan.go, jobparts.go,
jobboard.go, jobline.go, jobsettle.go, background.go, published.go part, problems.go, worklog.go), step 6 `scans`
then `counts` (counts*.go, countheld.go, census.go `waitingNames`, sourceapi.go `siteCounts`), steps 7-9 `base`
(core.go, steps.go, actors.go, convert.go, page.go, scratch.go, sentlist.go, filedialog.go, rows, put, embedder, delete.go).

---

## 1. Escape after "Find images for tag" + opening a picture lands on the main page

**Status: the direct path works; the owner's likely path confirmed by a test.**

What works (tests pass on `main`, App rendered whole):
- A. Browser -> Images for a tag -> double-click a tile -> Escape: back on the Images-for-a-tag tab.
- B. Tag manager -> Find images -> Enter on a tile -> Escape (tab) -> Escape (closes tab): back on the Tag manager.
- C. Full viewer -> tag menu "Find images for this tag" -> open a picture -> Escape: back on the tab.
The original bug (picture opened through `viewer.showFile`, i.e. a new folder tab) was fixed by 3b266a7f
(merged 3a0c548a, 2026-12-05 11:20, `looks.lookInTagMatch`). The owner's build (bin/reflib.exe 12-06 08:11) has it.

What fails (confirmed, test C2): the owner starts **in the viewer** (looking at a picture in a folder tab),
right-clicks a tag -> Find images for this tag. The Images tab opens; opening and closing pictures there works; but
Escape on the Images tab closes it and shows the folder tab **without the viewer**: "the main page, not the
previous one". The viewer is lost the moment the tool tab opens:
- `frontend/src/tabs.ts:302-309` `activate()` calls `closeOver()` (registered by `viewer.ts:633-635`,
  `tabs.over(() => { if (isOpen()) close(); })`) before switching tabs;
- `tabs.ts:278-282` `stash()` saves only `tabstate.save()` (folder, list, selection...), nothing of the viewer;
- `tabs.ts:595-609` `leaveTool` -> `close` -> `successor()` returns to the folder tab (`previous`), which has no viewer.
Old behaviour, not the restructuring: `viewer.close()` in `activate` predates 9fcb2235 (12-05), which only turned it
into the `closeOver` hook. The same happens for every tool opened from the viewer (Manage tag, Review this file...).

**Fix plan** (frontend only):
- `tabs.ts`: let the viewer register a "stash/restore" pair besides `over` (e.g. `tabs.over(close, { keep, restore })`);
  in `activate()` (and `openTool`), before `closeOver()`, if the active tab is a folder tab and the viewer is open
  in **full** mode on the browser list, store `{ viewing: fileId }` on that tab (in `described(t)` / Tab type).
- `show(t)` of a folder tab with `viewing`: after `tabstate.load`, call the viewer's restore (`viewer.open(id)` when
  `s.ids` still has it, else `openInItsFolder`), then clear `viewing`.
- Look-only viewers over tool tabs need nothing (their tab is not a folder tab).
**Test** (fails now, passes after), e.g. in `views/TagMatch.test.tsx`, App rendered:
`tabs.newTab(); v.open(first); tabs.findImagesFor(tag); await screen.findByText("84%"); keyDown(Escape)` ->
expect active tab kind "folder" **and** `v.isOpen() === true && v.file() === first`. (Now: viewer open = false.)
**Effort:** 2-3 h. **Steps 4-9:** no. **Ask the owner** to confirm the path (viewer -> tag menu); if he means
something else, A/B/C above show the direct path works.

---

## 2. After resolving conflicts the page is empty and does not go back

**Status: confirmed by a test** (App rendered, two conflict groups, "Neither" on both).

After each answer `reviewAnswers.ts:39-45` `settle()` runs `review.load()` + `review.recount()`. `load()` keeps the
**kind** shown (`review.ts:236-239`, `paged.load` with `kind.value`); `kindToOpen()` (`review.ts:357-361`), which
picks the first kind with something waiting, is used only by `open()` (`review.ts:364-384`) when the tab comes on
screen. So when the last conflict is answered, `groups = []`, `Body()` (`views/Review.tsx:126-145`) draws
`Nothing` -> "Nothing of this kind waits for review" (with 2 suggestions still waiting), or "Nothing to review".
Nothing returns the owner to where he came from when Review was opened on one group from elsewhere
(`tabs.reviewGroup` from the viewer's "Review this file" `ViewerSuggestions.tsx:348`, tag manager's `reviewTag`).
Test output on main:
`after 2 kind conflict groups [] ... Suggested 2 ... Conflicts 0 ... Nothing of this kind waits for review`, active tab still `review`.
Old behaviour: since a75e74bd / 36691e0e (2026-11-26, Review screen); not the restructuring.
(Related owner note in ideas.md, separate: a conflict is answered for **all** files of the group,
`reviewAnswers.ts:83-88` uses `review.fileIds()`; per-file answers are a feature, not this bug.)

**Fix plan:**
- `review.ts`: export `afterAnswer()` used by `settle()` instead of plain `load()`: after `recount()`, if the kind
  shown has no groups left (`countOf(kind) === 0` and `groups` empty, not `narrowed()`), then
  (a) if the tab was aimed at one group from another screen (record `cameFrom = true` in `pointAt()` when called by
  `reviewGroup`/`reviewTag`), leave the tool: `tabs.closeReview()` -> back to `previous` (the viewer's folder tab;
  with bug 1's fix the viewer comes back too);
  (b) else switch to `kindToOpen(kind, counts)` (`aim(k, "", false)` + `load()`); `Nothing` only when all is empty.
  The choice (a) vs (b) is the owner's; recommend both as above.
**Test** (`views/Review.test.tsx`): conflicts `,40,41,` and `,41,42,` plus one suggested group; open with
`tabs.reviewGroup("conflict", ",40,41,", 2)`; click Neither twice -> expect `review.kind.value === "suggested"` and
the suggested group's files shown (now: kind stays "conflict", "Nothing of this kind"). Second test with only
conflicts, opened from a folder tab via `reviewGroup`: expect the active tab back to the folder tab.
**Effort:** 1-2 h. **Steps 4-9:** no.

---

## 3. Tags chosen in Import from a folder are not added

**Status: two causes, both confirmed by failing tests.**

(a) **A tag typed but not confirmed with Enter is dropped (UI).** `views/FolderImport.tsx:157-186` `TagsForAll`
keeps the typed text in local `useState`; only the inner `<form onSubmit>` (Enter) calls `fi.addTag`. The dialog's
"Look through the folder" runs `fi.look()` (`folderimport.ts:280-300`), which sends `c.tags` only. Typing
"reference" and clicking Look sends `tags: []` (confirmed: vitest, `planFolderImport` called with `[]`).
The hint says "As in the tag field..." and nothing shows the tag is not taken until it is a chip.
Since 359a3e4c (2026-12-01, the import UI).

(b) **When every file is already in the library folder, nothing is tagged, and "Add the tags to these too" fails.**
`internal/app/folderimportrun.go:57-63` (`Start`): with `len(req.Sources) == 0` (all files "same", skip chosen) it
sets Done and returns **before** `x.run, x.step = run, 0` (line 66). `TagSkipped` -> `skipped()`
(`folderimportmore.go:114-121`) needs `x.run` -> `errPlanGone` "The plan is no longer there; look through the
folder again" (confirmed: Go test). The result also lacks DestPath/From/Library, and the tags were still made by
`settleFolderTags` (line 53) while `NewTags` says `[]`. Re-importing a folder already in the library is the
easiest way for the owner to try this. Since 9806f9cb (2026-12-01).
By design (ADR 0052 Q5) skipped files are tagged only by "Add the tags to these too"; files copied are tagged
(`TestImportFromAFolderCopiesTagsAndSkips` passes), twins in From are never tagged.

**Fix plan:**
- (a) Move the typed text into `folderimport.ts` (a `pending` signal set by the field's `onChange`); `look()` runs
  `addTag(pending)` first. Or `ChoicesDialog`'s onConfirm adds it. Keep `TagsForAll` reading the signal.
- (b) In `Start`, set `x.run, x.step = run, 0` before the empty branch and put `run.result(nil)` (with `Skipped`)
  into the Done state, so `TagSkipped` works and the result names the places and `NewTags`. Consider the result
  dialog offering "Add the tags to these too" prominently when `Copied == 0 && Skipped > 0`.
**Tests:**
- vitest `views/FolderImport.test.tsx`: input "reference", click "Look through the folder" ->
  `planFolderImport` called with `tags: ["reference"]` (now `[]`).
- Go `internal/app/folderimport_test.go`: From with one file whose bytes the library has (`"png-bytes"`), Tags
  `["reference"]`, `Start(plan, false, nil, "")`, Done, then `TagSkipped()` must succeed and a.png carry the tag
  (now: `invalid: The plan is no longer there`).
**Effort:** 1-2 h together. **Steps 4-9:** no (folderimport is a later feature step).

---

## 4. Tools and the progress pill are not on one line in the window strip

**Status: inferred from the CSS and the board (jsdom has no layout); geometry below.**

`frontend/src/style.css:55-93`. The strip is `display:flex; align-items:flex-end; padding: 8px 0 0 8px`; tabs are
34 px (`.ap-tab`), so the strip is 42 px.
- `.window-strip .ap-pill { margin-bottom: var(--space-half) }` (l.75-77): the pill (30 px, `.ap-pill`) sits at the
  bottom: y 10..40, **middle at 25**.
- `.window-strip__tools { align-self:flex-start; height: var(--caption-h) /*36px*/; margin-top:-8px; align-items:center }`
  (l.80-86): Tools' box is y 0..36, the 28 px button (`.ap-btn--sm`) **middle at 18**, the window buttons' line.
So Tools sits 7 px above the pills. "Still": 211133e6 (12-04) put Tools on the pills' line (`margin-bottom: space-half`);
8893e856 (2026-12-05, "The Tools button sits on the line of the window's buttons") moved it up to the caption
buttons' middle, leaving the pills (and IndexPill, TransferPill, ExchangePill, CheckPill...) at the bottom.
Board 130 (`design/canvas/project/UiToolsMenu.dc.html:25-33`) puts the pill and Tools on **one** line: both
`align-self:flex-start` under the 8 px padding, the caption buttons at `margin-top:-8px` above them. Neither the
built rule set nor the board agrees with the window buttons' line for the pills.
**Fix plan:** one line for every item between the tabs and the window buttons: e.g. `.window-strip .ap-pill,
.window-strip__tools { align-self: center; margin: 0 }` (both middles at 25, the tabs' middle), dropping Tools'
`height`/`margin-top`; or both on the caption line (`align-self:flex-start; height: var(--caption-h);
margin-top: calc(-1 * var(--space-2)); display:flex; align-items:center` on a wrapper holding the pills and Tools).
Pick one with the owner (recommend the tabs' middle, as board 130 draws pill and Tools level), update board 130 and
`design/canvas/project/UiToolsMenu.dc.html` in the same change; look at it in the running app (no unit test can
measure it; a Vitest of computed styles proves nothing in jsdom).
**Effort:** 30 min + board. **Steps 4-9:** no.

---

## 5. Settings say rows/sections can be dragged into order; dragging does nothing

**Status: drag is wired and unit-tested; it cannot reach the page in the real window. Inferred by reading;
needs one live check.**

Texts: `settings.parts.move` "Drag, or Ctrl+Shift+Up and Down, to order" (`i18n/en.ts:2061`, used by
`views/PartsOrder.tsx:115`, `TagSettings.tsx:158`, `SidebarRowsSettings.tsx:91`), `settings.rows.lead`/`rule`
(l.2063, 2071), `tags.shownFirst.order` (l.1452). All use `ui/ReorderList.tsx`, which is HTML5 drag and drop:
`draggable` on the `<li>`, `dragstart`/`dragover`/`drop` (l.94-135, 233-265); `ReorderList.test.tsx` fires synthetic
drag events and passes, so the component logic is fine and Ctrl+Shift+Up/Down works.

Why no drag reaches it in the app: the window uses `Windows.WebView2CompositionHosting` (ADR 0022, since 1d5760b4,
11-24). A web view hosted by composition has no window of its own: OLE drags over the app go to the drop target the
**window** registers, and the host must forward them to WebView2 (`ICoreWebView2CompositionController3.DragEnter/
Over/Drop`). Since c6cd1ee2 (12-03) the window registers its own target
(`internal/platform/windows/filedrop_windows.go:106-190`), which reads only file paths and answers
`DROPEFFECT_NONE` for anything else (`effect()` l.180-190; comment l.199-200 "nil when it carries none, as a drag of
text or of the page's own items") and forwards nothing to WebView2. Wails v3.1.0 never calls
`CompositionController3.DragEnter` either (only the interface file exists, `internal/webview2/...`, an internal
package we cannot import). A drag started in the page (Chromium uses OLE `DoDragDrop`) therefore never produces
`dragover`/`drop` in the page: the row cannot be dropped.
Consequence to check: every in-page HTML5 drag shares this (files onto a folder or tag, `dragging.ts`, `tagdrop.ts`;
pins and collection order). **Live check first** (scratch data and generated folders, REFLIB_BACKGROUND): drag a
row in Settings > Sidebar rows, and a file onto a tree folder. If both fail, the cause is this.

**Fix plan:** do not depend on OS drag for drags inside the page. Smallest: make `ReorderList` drag with pointer
events (`pointerdown` on the row, `setPointerCapture`, `pointermove` computes the drop line with the same
`lineOver`/`droppedAt`, `pointerup` calls `move`), keeping its props. If the live check shows file drags broken
too, the same pointer-based drag in `dragging.ts` (the app already draws its own label, `DragLabel`), or (bigger,
in `internal/platform/windows`) forward non-file drags to WebView2's composition controller, which needs the
controller pointer Wails keeps internal.
**Test:** `ui/ReorderList.test.tsx`: `pointerDown` on row 3, `pointerMove` over row 1's top half, `pointerUp` ->
`onMove("c", 0)` (fails now: no pointer handlers). Plus the live look in the app (AGENTS.md rule for UI changes).
**Effort:** ReorderList 3-4 h; all in-page drags 1-2 days. **Steps 4-9:** no.

---

## 6. Flaky `TestTagsInViewAreHeldForTheViewsReadLast`

**Status: confirmed.** `-count=3000`: 10 failures (5x l.429 `the other view after the recount behind its read:
{Confirmed:0 Suggested:3}`, 4x l.419 `the event says {... InView:false}`, 1x l.422). With the fix below, 5000 of
5000 passed. `-race`: not run: no gcc/clang; `CC="zig cc"` fails to link the race runtime (`WaitOnAddress`
undefined; `-lsynchronization` not found).

Cause (a test assumption, not a product bug): the test drives rounds by hand with `r.k.tick(tctx)`, but its first
read of a view with no value starts the real loop: `countheld.go:76-95` `get()` -> `h.k.run()` ->
`counts.go:134-137` `jobLoop.Start(); Kick()`. From then on `told()` (`counts.go:153-170`) and a stale read
(`countheld.go:84-86`, `Kick`) wake that goroutine too. The loop and the test's `tick` race for the round:
if the loop's `startRound`/`takeDue` (`countheld.go:162-174`, sets `busy`, clears `now`/`due`) wins, the test's
`tick` finds nothing due and returns at once, and the test reads before the loop's `took()` stores the value (l.429),
or before its `send` (l.419).
**Fix (test only)**, `internal/app/counts_test.go` after `uses(whole) // read last` (l.414):
`r.k.jobLoop.Stop() // the first reads started the loop; from here only the test counts` (verified 5000/5000).
Alternative: a rig option so `get()` never starts the loop and the first reads are answered by a `tick` on another
goroutine. Check the other tests of `newCountRig` that read a held value first (same pattern).
**Test:** the test itself with `-count=3000` (fails ~1 in 300 now).
**Effort:** 30 min. **Steps 4-9:** yes, the counts' test of step 6; the plan already says fix it before step 6.

---

## 7. `zig build test` prints `failed command: ... test.exe ... --listen=-` but exits 0

**Status: confirmed by running it** (copy of `worker/deps`, Zig 0.17.1): exit 0, `Build Summary: 7/7 steps
succeeded; 44/45 tests passed (1 skipped)`; 1,140 `warn VIPS: ...` lines plus `info model ...` lines; the header
is `test +- run test stderr` (yellow "stderr", not "failure").

Why the runner prints it (Zig 0.17.1, `lib/compiler/`):
- `Maker.zig:2894-2902`: "No matter the result, we want to display error/warning messages": any step with
  `result_stderr.len > 0` goes through `printErrorMessages`, even on success.
- `Maker.zig:3393-3400`: it prints `failed command:` whenever `result_failed_command` is set.
- `Maker/Step/Run.zig:2696-2704` sets the failed command before every run "regardless"; it is cleared on success
  only at `Run.zig:734-737`, which the path taken here never reaches: the early `return` at `Run.zig:580-607`
  (`!any_discovered_inputs`) skips `clearFailedCommand`. A runner bug: a passing test step with stderr says "failed".
- `Run.zig:1880-1886`: the test binary's stderr is kept as the step's diagnostic.
Where the stderr comes from: libvips' warnings on the deliberately broken test images (truncated GIF/JPEG, "not
enough data"), routed by `worker/src/vips_shim.c:26-43` to the worker's log, and the worker's own `info` lines;
`worker/src/protocol.zig:669, 690-710` logs `.info` and above to stderr, also in tests.

**Fix plan:** make a passing test run write nothing to stderr: in `protocol.zig` start tests at `.err`
(`var log_level: Level = if (builtin.is_test) .err else .info;`) so `info` and libvips' `warn` lines are dropped,
real errors still shown; a test that wants the log sets the level itself. Do not `captureStdErr()` the run: it would
hide real failure output. Optionally note the runner bug upstream.
**Test:** `zig build test 2>&1 | grep -c "failed command"` is 0 and the summary unchanged (44 pass, 1 skip); a
failing assertion still prints its message (try one locally).
**Effort:** 30-60 min. **Steps 4-9:** no.

---

## 8. The order trap: Core values copied when a job is wired

**Status: inferred by reading.** `UseEvents` (`internal/app/core.go:351-375`) sets `k.emit` and the hubs; it is called
only from `StartThumbWork` (`thumbwork.go:11-24`), early in `shell.assemble` (`shell.go:162-187`). Places that copy
a Core field's value at wiring time (a func or pointer field, not a method value):

`k.emit` copied:
- `core.go:381` `UseBacklog`: `b.Emit = k.emit` (safe today only because `StartThumbWork` calls `UseEvents` first)
- `cleanupsched.go:101` `UseCleanup`: `u.Emit = k.emit`
- `copies.go:124` `UseCopies`: `u.Emit = k.emit`
- `lookalike.go:92` `UseLookalikes`: `l.changed.Emit = k.emit`
- `modelroles.go:207` `wireDescribe`: `d.Emit = k.emit`
- `searchindex.go:161` `UseSearchIndex`: `x.Emit = k.emit`
- `comparisonapi.go:23` `UseComparison`: `cmp.UseEmit(k.emit)`
`emit` copied inside `UseEvents` itself into hubs and `changeEvent`s (`k.pins.emit`, `k.Counts.emit`, `k.undo`,
`k.views`, `k.colls`, `k.storage.done`, `k.exch.state.Use`, `k.look.emit`, `k.folderImport.state.Use`,
`k.Jobs.UseEmit`, `k.Work.UseEmit`): the source, fine as long as it runs once.
Other Core values copied (order-dependent):
- `comparisonapi.go:24-26` `cmp.Governor = k.Governor` (and `UseGovernor`, `core.go:286-299`, pushes it the other way: both orders handled by hand)
- `modelservers.go:497` `s.CanLoad = k.Governor.CanLoad` (same, guarded in `UseGovernor`)
- `thumbwork.go:14-16` `k.Thumbs.Coloured = k.Palettes.Made` (handled both ways, comment)
- `suggest.go:40` `k.Merge.Leftovers = k.Describe.LeftoversChanged` (only when both are made: `UseSuggest` must follow `UseMerge`; today it does: `useBackground` (`shell.go:175`, `UseMerge` at l.448) runs before `useModels` (`shell.go:182`, `UseSuggest` at l.374))
- `facematch.go:128-129` `k.FaceMatch.Models = k.faceModels` (method value, fine) / `cl.Faces = k.FaceMatch` (pointer copy, order-dependent)
- `core.go:305, 382, 384`, `modelroles.go:214, 217`: `k.Problems`, `k.Work`, `k.Jobs`: made in `NewCore` (`core.go:327-345`): safe.
Method values (`k.showsHidden`, `k.probed`, `k.refillDone`, `k.sendServer`, `k.sourceFiles`, ...) bind the pointer
and read at call time: safe.

**Smallest change:** one method on Core that reads the emitter at call time, `func (k *Core) send(name string, data any)
{ if e := k.emit; e != nil { e(name, data) } }` (type `event.Emit`), and replace the seven `X.Emit = k.emit` /
`UseEmit(k.emit)` with `k.send`. `k.emit` is written once during assembly, before any job starts, so no lock is
needed. Leave the Governor/Palettes pairs (already both-way) and fix `cl.Faces`/`Leftovers` only if a test shows the order matters.
**Test:** in `internal/app` (e.g. `core_test.go`): `k := NewCore(...)`; `k.UseCleanup(u)` **before**
`k.UseEvents(rec.add)`; make the cleanup send its event; expect `rec` to have it (now: `u.Emit` is nil, nothing
sent or a nil call). Same for one more setter (`UseSearchIndex`).
**Effort:** 1 h. **Steps 4-9:** yes: `core.go` (steps 7-9) and the job wiring next to `job` (step 4); the plan
schedules it after step 4.
