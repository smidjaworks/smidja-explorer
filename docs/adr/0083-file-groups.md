# 0083: File groups: several files shown and handled as one

Status: Proposed (the owner asked for it on 2026-12-16: "this should be generic, not just for videos; videos are one of the adapters"). Nothing is built; the screens need boards first.

## Context

Some files only make sense together: a video and its subtitles, a raw photo and its JPEG, a picture and its sidecar. The owner wants them shown as one file, found by adapters or put together by hand.

Two parts of this exist, each for one case:

- **Companions** (`contracts.Companions`): the `.reflib.json` and `.xmp` of a picture go with it on move, copy, rename and delete. The link is a fixed suffix after the whole name, so `film.mp4` and `film.en.srt` do not fit it.
- **Sequences** ([0061](0061-sequences-and-metadata-files.md)): several pictures shown as one tile by `Query.FoldSequences`. The steps are equals in an order, and each stays its own file when moved.

## Decision

### 1. What a group is

- **One lead and its parts.** The lead is the file shown: its thumbnail, tags, name and place in the order. A part has a role as a code (`subtitle`, `sidecar`, `raw`, `part`) and may have a label, such as a language.
- A file is in one group at most, and all its files are in one folder.
- A sequence stays a sequence. Its steps may be leads of groups.

### 2. Adapters find them

`contracts.FileGrouper`, with a shared test suite, as `SequenceFinder` has:

```go
type FileGrouper interface {
	Name() string // "subtitles"; never changed
	Version() int // raised whenever it would group differently
	// Group finds the groups among one folder's files, by name and kind.
	Group(files []GroupInput) []FoundGroup // the lead, and each part's role and label
}
```

It reads no file, so the same code serves the library, a folder outside it and a plan to move files. The first adapters:

| Adapter | Lead | Parts |
|---|---|---|
| `subtitles` | a video | `film.srt`, `film.en.srt`, `film.en.forced.srt`; also `.vtt`, `.ass`, `.ssa` |
| `sidecars` | any file | `<whole name>.xmp`, `<whole name>.reflib.json`: today's companions |
| `rawpair` | the JPEG | the camera raw of the same name |
| by hand | the one the owner picks | the others picked |

- A part belongs to the lead with the longest name that it starts with, ended by a dot. With two leads of the same stem (`film.mp4`, `film.mkv`), it is left alone.
- The names decide, so a group found is used at once, with no suggestion to confirm. Each adapter has a switch; `rawpair` starts off, as some owners sort raws and JPEGs apart.
- **By hand**: Group as one file on a selection in one folder, and Ungroup. Ungroup on a found group is remembered, so it is not found again. A group made by hand wins over a found one.

### 3. What being one file means

| Action | The parts |
|---|---|
| Grid, cards, tables, counts | Folded into the lead, whose tile has a mark with the count |
| Move, copy, delete, undo | Go with the lead, in the same step; the dialog says how many files |
| Rename | A part named after the lead gets the new stem and keeps its ending (`trip.en.srt`); one grouped by hand under another name keeps its own |
| Tags, notes | On the lead; a part's own stay on it and come back when it is ungrouped |
| Search | A part's name finds its lead |
| Viewer | The lead, with the part Files in this group in the panel: open, show, take out |

- A part whose name is taken at the destination stays and is listed as failed, as a companion does now.
- A switch shows every file on its own, as Show sequences as one tile does.
- A lead that goes missing ends the folding: its parts are shown again, so no file is ever hidden with nothing to reach it by.

### 4. How it is kept

- `library.db`: `file_groups` (the lead, the adapter and its version, or by hand), `file_group_parts` (one row per file, its role and label) and the pairs the owner ungrouped. Found again when a folder's listing changes.
- `Query.FoldGroups`, beside `FoldSequences`, leaves out a part while its lead is on disk.
- The moves, copies, renames and deletes ask one function for a file's parts in place of `Companions`. **This replaces the companions' rule rather than adding a second one**, and their tests hold the change.

### 5. Subtitles while a video plays

- The viewer offers the group's subtitles by label, and Off. `/subtitle/<file id>` gives the file as WebVTT, converted in Go: text that is not UTF-8 is decoded first, and `.ass` keeps its words and loses its styling.
- Subtitles inside an MKV are not read.

## Alternatives considered

- **Only for video**: the raw and JPEG pair and the sidecars would each need it again.
- **Groups as sequences**: a sequence has equal steps in an order, is suggested and confirmed, and does not move as one.
- **More suffixes in `Companions`**: no labels, no folding, no groups by hand.

## Consequences

- Every place that lists, counts or moves files is touched, so the risky part is the file operations; those come first, with no change on screen.
- An extension could be an adapter later, through a hook.
