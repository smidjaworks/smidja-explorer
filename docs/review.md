# Design review: open findings

What the design reviews found that is still open. Fixed and settled findings are not listed; the ids are kept so references stay valid.

Checked against the code on 2026-12-01; what is still open is planned in phase 4c of the [plan](plan.md).

## Gaps

| # | Gap | State |
|---|---|---|
| G11 | Identical files are processed separately: each copy is thumbnailed, tagged and embedded on its own | Open, low: copies are few once Duplicates has been worked through; reusing results by MD5 is not planned |

Closed on 2026-12-01: G10 (switching the embedding model: the new one is pending until its re-embed ends, `internal/app/describeswitch.go`, `vecsweep.go`); G11's move rule (several candidates: the tie rules of `internal/index/identity.go`). The decisions on formats (now [0056](adr/0056-stand-in-images-for-more-formats.md)) and on the over-design items are settled: the protocol keeps its transcripts and schema; privacy is "nothing sent by default" ([0016](adr/0016-privacy-local-and-remote-producers.md)); the extractor and aggregator interfaces waited ([0047](adr/0047-phase-4-fast-models.md)); the pending and active model was built; the lock file is `deps.lock.json` with `cmd/fetchdeps`. The open questions of phases 0 to 4 are answered by ADRs 0043 to 0047, except the measurements of phase 0, which stay in the plan.

## Designs against the documents

| # | Finding | State |
|---|---|---|
| 9 | The Tabs component shows a close button only on the active tab; Ctrl+W closes the active one and a middle click opens a folder in a new tab, so another tab is closed only by first selecting it | Closed (board 67, agreed 2026-12-02): every tab has its close button, shown on the active tab, on hover and on focus with its room kept, and a middle click closes any tab, the active one too |
| 10 | The four browser boards have three different toolbars | The code has one `Toolbar` (`views/Toolbar.tsx`); open for the boards only, redrawn to it |
| 17 | Four text links act as buttons; Dialog has two actions where the unreachable-folder dialog needs three | Skipped: Dialog keeps two actions |
| 18 | Tables and rows on Queue, Tags, Settings, Review and the viewer are laid out by hand | Open: `views/Queue.tsx` writes a raw `<table>`, and about ten settings and tag views lay out their rows by hand; a table component (sortable, as the owner asked for lists) goes into the design system first |
| 22 | Some props the screens use are not in the typings or the component pages | Closed in the final sweep (item 15): the typings and pages of Button, Field, Chip, SidebarRow, GridTile, Picker and IconPicker list every prop `frontend/src/ui` takes; only the controlled props (`defaultChecked`) and Popover's `at` and `closable` differ, as `frontend/src/ui/README.md` says |
| 23 | The tile state "cut" stands for things that are not cut | Closed: `GridTile` has a state `gone` of its own, used for a copy in the recycle bin, a missing or not-found file and the files of a library folder not connected; the folders of such a folder stay dimmed, `FolderTile` having no gone state |
| 25 | The final sweep: views drawing their own copy of a system component (13px strong spans as panel titles, a hand-made sort popover and keyboard help, "Add a program" opening its Menu by hand, the renaming row copying ListRow) and boards still on `SectionLabel`, `GroupHeader` and `StatusPill` | Closed 2026-12-02 (board 69): panel and bar titles are level 2 `Heading`s, card labels level 3; the sort is a `Popover`, the keyboard help a `Dialog` with `width`; "Add a program" a `MenuButton`; the renaming row a `ListRow` with the `Field` in its name cell; every board on `Heading` and `Status`, and the three aliases removed from the design system (39 components) |
| 24 | Flip and Grey drawn as exclusive choices | The code has the flips as buttons and Grey as a switch; open for the board only: `AtelierViewer` still draws "Fit, 100%, Flip, Grey" as one segmented control |

## The owner's answers against the documents

| # | Finding | State |
|---|---|---|
| 14 | No methods yet for duplicates, saved views, undo, export, clusters, the sent list, backup and restore | Built except the sent list (with the first remote producer), the scheduled backup and a restore from Settings (phase 4c) |
| 16 | Older documents (build.md, worker.md, ADRs 0001 to 0018) were only searched for stale terms, not re-read | Open: phase 4c. On 2026-12-01 `build.md` and `components.md` still described gallery-dl, now removed |
