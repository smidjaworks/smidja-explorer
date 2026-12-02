# The next phase: plan

This is the plan for the items in `TODO.md` as of 2026-12-01: items 2 to 15. The owner dropped items 1 and 8 of the first list ("check AI-generated on real pictures" and "push to GitHub"). The "8" used here is the new item 8. This plan replaces the "Suggested order" line in `TODO.md`, which still names item 1.

Each item below says what exists today, found in the code, and what is to be built. It also says which design board, ADR and tests the item needs and what it depends on. Every part follows the rules in `CLAUDE.md`:

- one worktree and branch per change
- a board agreed before any UI code
- an ADR for each new decision
- fmt, lint, build and test before the merge
- a look at `bin/reflib.exe` for every UI change

## Consistency in every part

The owner's rule: every UI element and page is consistent with the rest of the app, and the design system is always up to date. So consistency is part of every step, not only of part 7.

- **Before a board:** draw it only from design-system components. A new pattern, for example the source chip, the medium badge or a queue card, goes into "Atelier Paper" first, with its tokens and its states, before the board uses it.
- **One pattern, one component.** The same thing looks and behaves the same everywhere:
  - opening a picture: a double-click opens the viewer
  - state: one status style
  - headings: one heading component
  - menus: one menu button
  - toasts: one toast host
- **When a change is done:** the design system artifact, the canvas board and their sources in `design/` match the built UI. This is checked before the merge, next to fmt, lint, build and test.
- **Drift a change touches is fixed in that change.** For example, a raw `section-label` span in a view being edited is replaced by the component. Part 7 then only sweeps up what no earlier part touched.
- **Part 7 comes first in the design system.** Its decisions about headings, folding, state and popovers are made in the design system before round A's boards. That way the new boards already use the kept components, and the sweep of the code stays last.

## Overview

| Part | What | Items | Design needed | Can start |
|---|---|---|---|---|
| 0 | The owner's decisions | all | no | now |
| 1 | Groundwork with no design | 5, 6, 7 | no | now, in parallel |
| 2 | Back-end groundwork for the designed items | 4, 8, 10, 11, 14 (Go only) | no | now, in parallel with part 3 |
| 3 | Design round A: seeing pictures and tags | 2, 3 + 8, 9, 12 | yes, one round | after part 0 |
| 4 | Build round A | 2, 3 + 8, 9, 12 | | after the boards of part 3 |
| 5 | Design round B: work, history and groups | 4, 10, 11 + 13, 14 | yes, one round | in parallel with part 4 |
| 6 | Build round B | 4, 10, 11 + 13, 14 | | after the boards of part 5 |
| 7 | Review of the UI components | 15 | design system first | last |

Items 3 and 8 are one piece of work: both are about which tags show where. Items 11 and 13 are one piece too, the Queues screen. Doing each pair together saves a second board and a second pass over the same code.

---

## Part 0: the owner's decisions

These were agreed with the owner on 2026-12-01.

1. **Item 8, the name.** The field on each tag is called "Applies to" in the UI and `media` in the code (`tags.media`). Its values are any, image and video.
2. **Item 2, the groups.** The filter has four groups:
   - **Photo:** photo.
   - **Art:** illustration, sketch, 3D render and pixel art.
   - **AI-generated:** AI-generated.
   - **Screenshot:** screenshot, as a group of its own.

   A file with no medium yet is in none of them.
3. **Item 11, how far "resume now" goes.** "Resume now" may also override running on battery and a full-screen program, behind a confirmation. It still stops on its own after the "run now" limit, which is 2 hours by default.
4. **Item 9, everywhere.** It works the same on every screen that shows a picture. A double-click on the picture opens the viewer in look-only mode, over that screen's own list. This covers Review, Duplicates, Look-alikes, Batches and an import's result. The Batches screen shows no pictures today, so its rows gain a few small pictures, like the rows of Look-alikes.
5. **Item 15** means "make them consistent".

---

## Part 1: groundwork with no design (items 5, 6 and 7)

Done 2026-12-01, merged into `main`. The timing run of 1b.5 waits for the owner.

These items run as three worktrees in parallel. None of them changes what the owner sees.

### 1a. Cleanup (item 7). Small.

- Remove the `NotTheSamePicture` API call, its binding, the TS wrapper and any test of it.
- `api.undoStep` from Settings should refresh an open Duplicates screen. The Duplicates state should listen for the same undo-done event that History uses. A UI test covers it.
- `Counts.Start`: call `hidden()` before taking the lock, then pass the result in. A test runs it with `-race` alongside a scanner that does take a lock.
- Old folders under `.claude/worktrees/`: run `git worktree prune`, then delete the leftovers by hand. This is not a commit. Report what could not be removed.

### 1b. Remaining slow spots (item 5). Medium.

There is one branch per bullet, so each one can be reviewed and reverted on its own.

1. **Duplicates.** Each answer should recompute only the group it touched, not every group. Keep the groups in memory, keyed by group. A test checks that one answer leaves every other group unchanged.
2. **Look-alike Tighter, Looser and Not alike.**
   - Run the rebuild in the background, not under the build's lock while the owner waits. Show the old groups until the new ones are ready, then swap.
   - Tighter only splits groups, so it can work from the stored `neighbours` alone.
   - Not alike touches one group, so only that group's cells need redoing.
   - This fits ADR 0047 §7; edit it.
3. **Classifier and Describe evidence.** Write the evidence in batches, for example 256 files per transaction. Cache the rules and re-read them only when a rule changes, through the change sequence (ADR 0051), not every 256 files.
4. **Scanner and hasher.**
   - To find files that are gone, select only id and path.
   - The hasher should keep a cursor, the last id it has hashed, so a new run does not re-list every unhashed file.
   - Each new query gets its plan checked in `perf_test.go` against `REFLIB_PERF_DB`. This is a query-plan check, not a timing run.
5. **The timing run** on `J:\reflib-perf` happens only when the owner asks (ADR 0039).

### 1c. Classifier refinement (item 6). Medium.

Item 1 was dropped, so this item no longer waits for it. It is checked on the generated vectors in `classify/classtest` instead.

- **A third Platt parameter.** Learn a weight for the description phrase's score next to the examples, so that a noisy description no longer holds back what the owner's examples teach. Precision and recall in `classtest` must not fall for any medium. Edit ADR 0044.
- **"Find images for this tag" for a medium.** Show its share in the media's softmax (`classify/set.go`), not the rule's own probability. Add a test with two close media.

---

## Part 2: back-end groundwork (Go only, in parallel with the design rounds)

Done 2026-12-01, merged into `main`. The new ADRs are 0053 (which files a tag is for) and 0054 (which tags show where).

These points are still open for the boards:

- Which tags show in the sidebar: ADR 0054 has both a switch per kind in Settings and a quick "hide" in the sidebar's menu. Round A decides whether they become one control.
- "Resume now" with the override of battery and full screen applies to all background work while it is in force, not only the kind resumed; it lifts none of the models' own holds (ADR 0021).
- The file log is read with no index. A deep page, or a filter that rarely matches, can read all ten files, about a second.

Found during parts 1 and 2, for a later cleanup:

- A data race between `JobBoard.send` and `Core.UseEvents`. It shows in `TestTheBacklogAnnouncesWhatItStored` under `-race`, run in WSL.
- `TestRequestsForOneThumbnailShareOneCall` is flaky. It once saw two worker calls, wanting one.
- `-race` cannot run on this Windows machine: there is no gcc, and with `zig cc` ThreadSanitizer cannot allocate.

These pieces do not depend on how the screens will look. They can be built and merged while the boards are being drawn. Each one gets its in-memory version, SQLite version and shared test where a store is touched, plus a row in `libtest/changes.go` for each new write.

### 2a. Which files a tag is for (item 8, data only)

- Migration: add `tags.media TEXT NOT NULL DEFAULT 'any'`, with the values any, image and video. Add `contracts.Tag.Media` and expose it in the tag DTO.
- `TagAPI.SetMedia(tag, media)` writes it as one undo step.
- The merge ignores suggestions of an image-only tag on a video, and the reverse. A test is added to `internal/merge`.
- Search needs no change: `kind:video tag:x` already works.
- A new ADR: "A tag says which files it is for".

### 2b. The settings for which tags show (items 3 and 8, data only)

- Add a setting `tagDisplay` with one entry per kind (`contracts.TagKinds`):

  ```
  { sidebar: bool, tiles: "none"|"confirmed"|"suggested", viewer: "confirmed"|"suggested" }
  ```

- Also add `sidebarTags`, a list of tags pinned to the top of "Tags in this view", and `sidebarHiddenKinds`.
- The defaults keep today's behaviour.
- Add the setting to `SettingsDTO` and to the loader in `internal/app/settings.go`.
- A new ADR, or a section in ADR 0049.

### 2c. Look-alike group details (item 10, data only)

- `LookalikeGroup` DTO: add the embedding model's name and the τ the group was built at.
- `LookalikeGroupFiles`: add each member's cosine to the medoid and whether the pair is mutual. These are worked out when the group is opened, from `VectorStore`. That is exact and cheap for one group, and needs no new table.
- For the "why", the reason codes are:
  - `mutual`: within each other's 10 nearest at a cosine of τ or more
  - `split`: taken from a larger group that was split
  - `named`: the file the group is named by
- The UI turns the codes into sentences (ADR 0030).
- **Several tags at once:** `TagAPI.AddMany(files []int64, tags []int64)` adds several tags to many files as one undo step. `TagAll` keeps working.
- Edit ADR 0047 §7.

### 2d. Background work: settable limits and resume now (item 11, data only)

- Move the governor's constants into a setting `backgroundLimits`. The defaults are today's values:

  | Constant | Today |
  |---|---|
  | `governorQuiet` | 2 min |
  | `gpuHoldPct` | 15 |
  | `gpuHoldEncPct` | 10 |
  | `gpuQuietPct` | 5 |
  | `gpuWindow` | 10 s |
  | `runNowAtMost` | 2 h |
  | `modelHeadroomMB` | 1024 |

- Each limit has a minimum and maximum checked in Go, plus `Reset` to go back to the defaults.
- **Make `Pause(kind)` and `Resume(kind)` work per kind.** Today they ignore the kind and pause everything (`app/jobs.go:47`). Keep a set of paused kinds in the backlog.
- Add `JobAPI.ResumeNow(kind, overrideHolds bool)`. It ends that kind's pause and any timed pause, and nothing more: it does not start `RunNow` (the owner's decision of 2026-12-02; Run now stays its own action, with `JobAPI.RunNowPastHolds` for the battery and a full-screen program). With `overrideHolds`, all work also runs past the battery and a full-screen program (decision 3). The UI asks before it sends `overrideHolds`. A test checks that the override ends at the "run now" limit.
- `BackgroundState` gains a list of the paused kinds.
- Edit ADR 0021 and ADR 0048.

### 2e. Reading the file log (item 14, data only)

- Add `FileLogAPI.Entries(query)`. The query takes:
  - `before seq` and `limit` for paging, newest first
  - filters by op, result, actor (`by`), job, undo step, a day range and a path substring
- It reads `files.jsonl` and the rotated files backwards and joins each `begin` with its `end` by seq.
- Add `FileLogAPI.Summary(day)`: counts per op and per result.
- The reader is in `internal/audit` and is tested on generated log files that cross a rotation.
- Edit ADR 0050.

### 2f. Keeping an import's result (item 4, data only)

- Migration: add a table `import_results(step_id, json, created_at)`. It holds the `FolderImportResult` of each import, kept as long as its undo step. Add it in both `memlib` and `sqlitelib`.
- Add `FolderImportAPI.Result(stepID)`.
- `StepDTO` gains `HasResult`.
- Edit ADR 0052.

---

## Part 3: design round A, seeing pictures and tags

The owner agreed all of round A on 2026-12-01; each board ends with an "Agreed 2026-12-01" note:

- **57:** opened from Review or from a list of similar pictures ("Find similar", look-alikes), the viewer does not offer everything the full viewer does when opened from the library or a folder. That is the look-only mode as drawn, and the Find similar tab joins its screens.
- **58:** variant A, a section in the sidebar; the chip row is not built.
- **59:** variant 2, one control: `tagDisplay[kind].sidebar` is the one switch, and `sidebarHiddenKinds` goes (ADR 0054).
- **60:** as drawn: "Image model (SigLIP 2)", each source's score on its chip, sources on every suggestion, one Found from line per tagger model, description and your examples as two lines.
- **Components board:** agreed.

One round on the design canvas. Each board is agreed before part 4 starts on it. A component the design system lacks is added to "Atelier Paper" first.

Drawn and agreed on 2026-12-01: boards 57 to 60 below, and on the Components page the board "Components: one pattern, one component (round A)". The design system gained MediumBadge, SourceChip, Popover, MenuButton and ToastHost, and merged Heading, Status and Toast patterns (ADR 0023, "One pattern, one component").

| Board | Item | Shows |
|---|---|---|
| 57 Viewer: look-only mode (Browse and view) | 9 | The viewer opened by a double-click on a picture in Review, Find similar, Duplicates, Look-alikes, Batches and an import's result, over that screen's own list of pictures. The Batches rows gain a few small pictures. The side panel keeps the file facts, metadata and source. It hides tag editing, collections, the note and the suggestions; in Review it keeps the current item's suggestions, read-only. Shows how to step through the list and how to go back. |
| 58 Medium filter and badge (Browse and view) | 2 | A Photo / Art / AI-generated / Screenshot section in the sidebar. Shows the small medium badge on tiles: where it sits, and how it differs when the medium is confirmed or only suggested. |
| 59 Which tags show (Tags and review) | 3 + 8 | Settings → Tags: one row per kind with sidebar, tiles and viewer choices. "Applies to" in the tag manager and the tag menu. In the sidebar, pinned tags first, hidden kinds folded away, and a small "Choose tags" entry; one switch per kind. |
| 60 Where a suggestion came from (Tags and review) | 12 | On each suggestion in Review and the viewer, a source chip: file name, metadata, sidecar, origin, tagger with the model's name, "image model (SigLIP): description" or "image model (SigLIP): your examples". The "Found from" filter is split the same way. |

Item 12 needs no new data. The evidence already carries producer `classifier`, with `Model = "<rule>:<embedding model>"` and `Rule`. Today `evidenceLabel` (`frontend/src/reviewText.ts:25`) shows "Description" or "Your examples" without saying it was the image model. The fix is mostly labels, plus a new value in `FOUND_FROM` (`api.ts:1085`).

## Part 4: build round A

Done 2026-12-01: items 9, 12, 3 + 8 and 2 are built and merged, and boards 57 to 60 are in step with what was built. Nothing is left of this part.

Each item is its own worktree. The order follows what each depends on.

1. **Item 9, the viewer.**
   - Today `viewer.ts` works on `s.ids`, the browser's list, and `tabs.showFile` opens a folder tab first.
   - Split the viewer's state from the browser: the viewer takes a list source, the ids plus what happens on close, and a mode, `full` or `look`.
   - The browser passes its own list as before. Review, Find similar, Duplicates, Look-alikes, Batches and the import's result pass theirs. A double-click on a picture opens the viewer over that screen, without moving to a folder.
  - Batches: `BatchListDTO` gains the ids of a few pictures for each batch, for the row's small pictures. Opening the viewer from a batch loads that batch's files.
   - Tests in `viewer.test.ts` cover the list source and the closing.
   - This is the biggest change of the round, so do it first.
   - Built 2026-12-01 on `feat/viewer-look`; the look-only viewer shows the file's Source whatever folder the browser shows.
2. **Item 12, the source chips and labels.**
   - Change `reviewText.ts` and add the i18n keys. Use one chip component, from the design system, in `ReviewFile`, `ReviewGroup`, `ViewerSuggestions` and `ViewerTaggers`.
   - Built 2026-12-01 on `feat/suggestion-sources`.
3. **Items 3 and 8, which tags show.** Built 2026-12-01 on `feat/tag-display-ui`.
   - Built on parts 2a and 2b.
   - Add the Settings section, then "Applies to" in the tag manager and the tag menu.
   - `SidebarTags.tsx` reads the setting. The tiles and the viewer read it too.
   - One switch per kind (board 59, variant 2; ADR 0054): remove `sidebarHiddenKinds` and `SaveSidebarHiddenKinds` from `internal/app/tagdisplay.go`, `internal/api/settings.go` and their tests.
4. **Item 2, the medium filter and badge.** Built 2026-12-01 on `feat/medium-ui`.
   - Built on part 3 of this list, because the badge uses the tiles' tag setting.
   - The filter is a fixed tag filter on the medium tags, so the search code only gains a group, for example `medium:art`, which takes the media of that group.
   - Add the badge to `GridTile`, through a prop with a test.

## Part 5: design round B, work, history and groups

This round can be drawn while part 4 is being built.

Agreed with the owner 2026-12-01; each board ends with an "Agreed 2026-12-01" note of the answers. Two Go additions come with them, for build round B: `JobStatus.sinceMs`, when a card's state began ("since 09:40" on paused and held cards), and `FileLogAPI.Summary(from, to)`, the counts of a range of days in one call. The file log has no Job filter: By covers the jobs. An import's result shows the pictures of its folder as it is now, files already there included. The design system gained `JobCard`, one card per kind of background work, and a `tone` on `ListRow` for a row that must stand out; it has 41 components.

| Board | Page | Item | Shows |
|---|---|---|---|
| 61 Queue: one card per kind of work | Settings and system | 11 + 13 | One `JobCard` per kind of work with a clear state (working, waiting and why, held by the machine, paused by you, stopped) in one status style. Pause on each card of a pausable kind (the models share one, on their heading); "Resume now" on each paused or held card, which asks first when it would override running on battery or a full-screen program, and says the override then covers all background work until the run-now limit. A summary strip at the top: the first reason, then light work, models, the kinds paused by you and your override, from `BackgroundState`. A Settings › Background work "Limits" section with the seven values of part 2d, each with its default and range, and "Back to the defaults". |
| 62 File log tab | Settings and system | 14 | A tab listing the log: time, what was done, the file, who or which job did it, the result, how long it took. Filters (what, result, by, part of a path), a day picker with ranges, and the day's summary by what was done and by result. A chosen entry links to its History step, to the file in Explorer and to its action's other entries. Failures and refusals carry a danger bar, stopped and unfinished a warn bar. |
| 63 An import's result, again | Library and sources | 4 | "Show the result" on the import's History row (heading button, row menu, double-click) and on its toast, opening the same `ImportResult` dialog of board 54, now with the pictures of the folder it made; a double-click opens the look-only viewer of board 57. Undone and no-longer-kept results. |
| 64 Why these look alike | Duplicates and look-alikes | 10 | Under each group's heading: the model, how alike the files are, and the bar (τ) they were joined at, with split groups marked. On each file its likeness to the file the group is named by and its reason in words (names the group, close to it, through others, from a split group), and a "Why it is here" popover. A tag field taking several tags, with "Tag all" for every tag in it (`TagAPI.AddMany`). |

## Part 6: build round B

Done 2026-12-01: items 11 + 13, 14, 4 and 10 are built and merged, each board with its "As built" note. What is left is in those notes: an import's result has no Not copied list and no danger toast, as it keeps no count of failures.

These items do not depend on each other and can run in parallel.

- **Items 11 and 13, Queues.**
  - Built on part 2d.
  - Split `Queue.tsx` along the new cards.
  - Board 61's `JobCard` gives each card its state's tone, so the Queue's title has none: the wrapper `queue__lead--{tone}` is gone.
  - `queuelines.ts` gains the per-kind pause state.
  - Add the Settings Limits section.
  - Built 2026-12-01 on its branch: `JobCard` ported to `ui/` with its test; the Queue's cards, strip and facts, the two questions of "Resume now" (`resumenow.ts`, mounted once beside the pill), the pill's new states, and the Limits section (`limits.ts`). The run-now limit replaces the "2 hours" written in the Queue and in Settings. Board 61 was brought in step with what was built (its "As built" note).
- **Item 14, the file log tab.**
  - Built on part 2e.
  - A new tab in `tabs.ts`, a state module with paging and filters and its tests, and a `VirtualGrid` of rows.
  - Built 2026-12-01 on its branch (plan, across phases, file gateway step 8). Go gained what the board needed: lists of ops, results and callers and a kind in `FileLogQuery`, `FileLogEntry.running`, `FileLogAPI.RevealEntry` and the `filelog.reading` event for the bar. Board 62 was brought in step with what was built (its "As built" note).
- **Item 4, reopening an import's result.**
  - Built on part 2f.
  - `fi.resultOpen` gets an opener that loads the result by its step. The History row and the toast get the action.
  - Built 2026-12-01 on its branch: `folderimport.ts` has `showKept(step)`, `showLast()` and one view of a result for both; History's heading, Enter, its menu and a double-click, the toast and the pill "Import done" open it. `FolderImportResult` gained `from` and `library`. Board 63 has its "As built" note: Not copied and the danger toast are not built, the result keeps no count of failures.
- **Item 10, look-alike details.**
  - Built on part 2c.
  - `LookalikeGroup.tsx` gets the heading line and the likeness per file.
  - `TagAll` becomes a field taking several tags and calls `AddMany`.
  - Built 2026-12-01 on its branch: `lookalikes.ts` reads the members (`members`, `whyOf`, `inOrder`, `spread`, `isSplit`, `fileOrder`, `why`, `taken`), and `views/lookalikeText.ts` words them. Under the heading the three facts; "split" in the list; each tile captioned with its likeness and reason, the whole sentence as its tooltip; "Why it is here" from the menu or I; most or least alike first. "Tags for all" is the tag field with its tags as chips; Tag all makes new names with `TagAPI.Create` and calls `AddMany` once. The step of `AddMany` keeps the second tag's name, so the toast of two names both. Board 64 has its "As built" note.

## Part 7: review of the UI components (item 15)

Done 2026-12-01 with the final sweep (`chore/final-sweep`):

- Every component in `frontend/src/ui` and `frontend/src/views` has an exported `interface` props type, destructures its props in the signature (or hands them on whole to a part), returns `JSX.Element` and has a one-line doc comment; there is no `any`, `as` cast or `@ts-ignore`, and the only `!` are on refs read inside effects. The last few were fixed: `PairProps` exported, `RenamingLine` given its own props type, doc comments on `WindowStrip` and four helpers.
- One pattern, one component: an other name's menu in the tag manager floats through `Floating` as every chip's menu does, where it was drawn in the row; the import's From and Into pickers take their press through `Picker`'s `onClick`.
- No interface text outside `i18n`. Four row heights use `--control-sm` in place of 28px; three unused rules are gone from `style.css`.
- `Switch` and `Slider` have their tests; every `ui/` component with behaviour has one.
- The design system's typings and pages list every prop `ui/` takes (`docs/review.md`, finding 22): Button `muted`, `type`, `aria-label`; Field `aria-label`, `rounded`; Chip and SidebarRow `onContextMenu`; GridTile `mediumTitle`; Picker `expanded`; IconPicker `iconLabel`. The canvas has the new bundle.

Left, because each would change a screen visibly and needs a board first:

- Panel titles drawn as styled spans, not `Heading`: Review, Tags, Duplicates, a tag pair, the Settings bar, the Batches bar, the model cards, the join help and the keyboard help's groups. Their 13 px strong type is none of `Heading`'s four levels; the design system has to say whether a level is added or the titles move to level 2.
- The sort panel behind "More" is a hand-made popover, and the keyboard help a hand-made dialog; `Popover` and `Dialog` draw a different head and footer.
- "Add a program" in Settings › Background work opens its `Menu` by hand; as a `MenuButton` it would gain a chevron.
- The details view's renaming row is a copy of `ListRow`, because the name field's error must show outside the row.
- The design system keeps its three thin aliases (`SectionLabel`, `GroupHeader`, `StatusPill`): 39 boards still use them, and moving the boards to `Heading` and `Status` is a design change of its own.

The choices below are made in the design system early, before design round A, as the section "Consistency in every part" says. The sweep of the code comes last. Then bring the canvas sources in `design/` into step. Found today:

- **Four kinds of heading:**
  - `Heading` and `SectionLabel`, both an `h2`
  - `GroupHeader`
  - raw `<span class="section-label">` in 9 places in views (`TagEditor`, `TagManager`, `ViewerCollections`, `ViewerInfo`, `ViewerMetadata`)
  - 13 raw `<h2 class=…>` in views

  Keep one heading component with levels. `Queue.tsx:59` defines its own `Heading`, which hides `ui/Heading`.
- **Two ways to fold a section:** `Disclosure`, and `SectionLabel` with `onToggle`. Keep one.
- **Three ways to show a state:** `Status`, `StatusPill` and `Badge`. Decide each one's role, or merge two. The Queues redraw in part 6 is the first user of whichever is kept.
- **The generic popover** sits in `views/Popover.tsx`. Move it to `ui/`, with a test.
- **Two toast hosts:** `Notice.tsx` and `ExchangeToast`. Use one host, with actions.
- **Pickers opened by hand** with `Picker` and `Menu`, as in `ReviewNames` and `BatchesTop`. Add one "menu button" component.
- Check every component against the rules for typed props and doc comments in `CLAUDE.md`.

Do this after parts 4 and 6, so each component is changed once, not twice.

Done before part 4, so round A builds on the kept components: `frontend/src/ui` follows the design system of round A. `Heading` has its four levels and fold, and every view uses it (no `SectionLabel`, `GroupHeader`, `section-label` span or raw heading is left; `Queue.tsx`'s own heading is `QueueHeading`). `Disclosure` is a folding `Heading`. `StatusPill` is `Status` with `shape="pill"`. `Popover` and `Floating` are in `ui/` (every right click's menu floats through `Floating`). `MenuButton` opens every menu from a button, the collection picker included. `Notice` and the export's toast share one `ToastHost`; a toast leaves after 6 s, 10 s with an action, is held under the pointer, a failure stays until closed, and files copied or moved have Undo and Show. `SourceChip`, `MediumBadge` and the `GridTile` medium are ready for items 12 and 2. What is left for the sweep: the check of every older component against the typed-props rules.

---

## Dependencies at a glance

```
part 0 decisions ──► part 3 boards ──► part 4 (9 → 12 → 3+8 → 2)
part 1 (5, 6, 7)  independent
part 2a, 2b ─────────────────────────► part 4 items 3+8, 2
part 2c, 2d, 2e, 2f ──► part 5 boards ──► part 6 (10, 11+13, 14, 4)
parts 4 and 6 ──► part 7 (15)
```

## Sizes, roughly

| Item | Size | Main risk |
|---|---|---|
| 7 Cleanup | S | none |
| 5 Slow spots | M | keeping look-alike groups right when rebuilt in the background |
| 6 Classifier | M | the third parameter overfitting on few examples |
| 8 + 3 Which tags show | M | the merge rule for image-only and video-only tags |
| 2 Medium filter | S | after 3 + 8 |
| 9 Viewer over any list | M–L | separating the viewer from the browser's state |
| 12 Sources | S | labels only |
| 10 Look-alike details | M | likeness worked out when a group opens |
| 11 + 13 Queues | M–L | per-kind pause in the backlog |
| 14 File log | M | reading backwards across rotated files |
| 4 Import result | S–M | a new table, kept with its undo step |
| 15 Components | M | touches many views; do last |
