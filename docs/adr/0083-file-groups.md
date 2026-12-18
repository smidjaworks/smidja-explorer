# 0083: File groups: several files shown and handled as one

Status: Accepted (asked for by the owner on 2026-12-16: "this should be generic, not just for videos; videos are one of the adapters"; boards 257 and 258 agreed 2026-12-17). All of it is built.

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
| `sidecars` | any file; a picture or a video for the source files | `<whole name>.xmp`, `<whole name>.reflib.json`: today's companions; `<whole name>.json`, `.txt`, `.yaml`, `.yml`: the source files a downloader saves ([0084](0084-media-source-sidecar.md)), never the name without its ending |
| `rawpair` | the JPEG | the camera raw of the same name |
| by hand | the one the owner picks | the others picked |

- A part belongs to the lead with the longest name that it starts with, ended by a dot. With two leads of the same stem (`film.mp4`, `film.mkv`), it is left alone.
- The names decide, so a group found is used at once, with no suggestion to confirm. Each adapter has a switch; `rawpair` starts off, as some owners sort raws and JPEGs apart.
- **By hand**: Group as one file on a selection of at most 100 files in one library folder, and Ungroup. Ungroup on a found group is remembered, so it is not found again. A group made by hand wins over a found one.

### 3. What being one file means

| Action | The parts |
|---|---|
| Grid, cards, tables, counts | Folded into the lead, whose tile in the grid and the cards has a mark with the count |
| Move, copy, delete, undo | Go with the lead, in the same step; the question before a delete says how many files |
| Rename | A part named after the lead gets the new stem and keeps its ending (`trip.en.srt`); one grouped by hand under another name keeps its own. The files renamed too stand under the name while it is typed, and the toast counts them, or those that kept their names as theirs was taken. The undo turns back the files the rename turned, whatever the group is by then |
| Tags, notes | On the lead; a part's own stay on it and come back when it is ungrouped |
| Search | A part's name finds its lead |
| Viewer | The lead, with the part Files in this group in the panel: open, show, take out |

- A part whose name is taken at the destination stays and is listed as failed, as a companion does now.
- A lead skipped because it is there already: a copy still brings the parts that are not there, so a copy made again brings the subtitles added since. A move leaves them with their lead. The files skipped are counted.
- Copy files from subfolders and the import from a folder take only the files their plan names.
- Cut and copied files stand on the system's clipboard with their parts, so another program takes them along.
- **A traveller belongs to its file, not to the group.** A file's travellers (`contracts.Travellers`) are its companions, `.reflib.json` and `.xmp`, and, of a picture or a video, its source files `<whole name>.json`, `.txt`, `.yaml` and `.yml` ([0084](0084-media-source-sidecar.md)). They go with it on every move, copy, rename, delete and Replace whatever the switches say, under the name it takes (`sea (2).jpg.json`), with their ending spelled as it was. A raw taken out of its JPEG's group, or put in another, takes its `.xmp` along; otherwise deleting the JPEG would delete the raw's edits. A traveller picked with its file goes once, with it. A source file the window lists is counted by the question before a delete and by the toast of a rename; with the sidecars grouper on it is a part as well, counted once. The undo of a rename names no traveller, as it goes back with its file; the undo of a copy bins only the files the copy wrote.
- A lead hidden as NSFW hides its parts too, as their names tell its name; Show NSFW files brings them back.
- A step of a sequence folded into a group stands for no later step: the next one has the tile.
- A switch shows every file on its own, as Show sequences as one tile does.
- The counts name only the files the window lists: not the app's own `.reflib.json` files, nor files hidden as NSFW. Those still go with their lead.
- Choosing one kind of file or an ending in the filter, or the missing files, folds nothing, so subtitles can be looked for on their own.
- A lead that goes missing ends the folding: its parts are shown again, so no file is ever hidden with nothing to reach it by.

### 4. How it is kept

- `library.db`: `file_group_parts` (one row per part: its lead, role, label, and the adapter or by hand) and `file_ungrouped`, the pairs the owner took apart. Found again when a folder's listing changes, and over the library when a switch changes.
- `Query.FoldGroups`, beside `FoldSequences`, leaves out a part while its lead is on disk.
- The moves, copies, renames and deletes ask one function for a file's parts, and `contracts.Travellers` for what goes with each file whatever the groups say (`base.TravellersOf`, `base.GoingWith`, `transfer`'s followers). The scanner, the hashing, the folder import and the metadata files keep to `contracts.Companions` and `IsCompanionName`, so a source file is still listed, hashed and read.

### 5. Subtitles while a video plays

- The viewer offers the group's subtitles by language, and Off; a file whose name says no language is called by its name. C turns them off and on. The language chosen is kept (`subtitleLanguage`, `subtitlesOff`): the next film starts with it, the first one with the app's own.
- `/subtitle/<file id>` gives the file as WebVTT, converted in Go (`internal/subtitles`): `.ass` keeps its words and loses its styling, as does the markup in an `.srt`. Text that is not Unicode is decoded by the language in the file's name, then by its letters, then by the app's language.
- The web engine times the words and the app draws them, so they stand above the player's bar in full screen and look the same on every system.
- Files in this group is a part of the viewer's panel, for every group.
- Subtitles inside an MKV are not read.

## Limits

- The tables have no mark of a group yet, as they have none of a sequence.
- The tag counts count each file on its own, so a tag only a part has is never taken for one no file has.
- Two letters such as `hi` are read as a language, though some files mean "hard of hearing".
- Duplicates deletes a copy with its travellers only (`contracts.Travellers`: its companions and its own source files), so a film's subtitles are never deleted because the film has a twin.
- A copy of a group made by hand is not grouped, as its parts are known by file and not by name.
- Groups made by hand are not in the metadata files or the export.

## Alternatives considered

- **Only for video**: the raw and JPEG pair and the sidecars would each need it again.
- **Groups as sequences**: a sequence has equal steps in an order, is suggested and confirmed, and does not move as one.
- **More suffixes in `Companions`**: no labels, no folding, no groups by hand.

## Consequences

- Every place that lists, counts or moves files is touched, so the risky part is the file operations; those come first, with no change on screen.
- An extension could be an adapter later, through a hook.
