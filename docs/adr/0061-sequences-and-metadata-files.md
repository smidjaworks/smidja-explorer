# 0061: Sequences, and metadata files beside the pictures

Status: Accepted. Sequences (§1 to §4) are built; of the metadata files (§5, board 118) the JSON sidecar and the sequence file are built, over the public JSON shape of [0062](0062-the-public-json-shape.md); the XMP sidecar is later.

## Context

Two of the owner's ideas for 2026-12-04 (what is left of them: [plan](../plan.md#sequences-and-metadata-files)):

- **Sequences.** Many references are the steps of one drawing: a sketch, the lines, flat colour, the render, the finished piece. Artists post them as one post of several pages (pixiv's `123_p0` to `123_p4`), or save them as `knight_01.png` to `knight_05.png`, `knight_wip.png` and `knight_final.png`. Today they are separate files; the viewer steps through the folder, not through the drawing. The owner wants them found by name pattern, time and likeness, stepped through in the viewer, and described in a metadata file other tools can read.
- **Metadata files beside the pictures.** A sidecar of a picture's tags, description and source that other programs read, written only when asked, its format and versioning shared with the export ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §4, `internal/exchange`) and phase 7's JSON shape. "XMP, later" in the plan (the owner, 2026-12-03) is the same wish for the photo tools' format.

What is there to build on: the probe's dimensions, MD5 and times; the batches by a 10-minute gap in one folder ([0043](0043-sources-batches-and-file-identity.md)); the site list's post and page (`internal/sites`, pixiv's pattern already captures `page`); the perceptual hash and the near-duplicate distance of 6 bits (`internal/dupes`); the SigLIP 2 image vectors and the look-alike groups ([0047](0047-phase-4-fast-models.md) §7); the gateway's `Files.CreateNew` and the file log ([0050](0050-one-gateway-for-file-operations.md)); the export's versioning rule. ADR 0046's open question 7 left "a per-image sidecar, with a name the reader skips (`.reflib.json`)" to follow if asked: it is asked now.

## Decision

### 1. What a sequence is

- **An ordered list of two or more pictures that are steps of one piece of work**, with a name (the shared stem, or the owner's), each step a position and an optional role.
- **Roles** are a short fixed list, in the order a drawing usually takes: Sketch, Lines, Flats, Shading, Final, and none (codes `sketch`, `lines`, `flats`, `shading`, `final`, `''`). The list is the app's (codes in Go, words in the catalogue, [0030](0030-interface-languages.md)); the owner cannot add one; a step with no role is shown by its number alone.
- **A sequence is its own thing**, not a collection with an order: it is found and suggested, has roles, and a picture is in one at most; collections stay the owner's free lists ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §2).
- **A picture is in one sequence at most.** Two sequences sharing a picture would make "the next step" ambiguous; a picture put in another sequence leaves the one it was in, and the toast says so.
- **Suggested or confirmed**, as tags are: the app suggests, the owner confirms, edits or answers "Not a sequence". Nothing found is ever confirmed silently, as a suggested tag is never put on by itself ([0034](0034-tags-added-by-hand.md), [0045](0045-phase-3-merge-review-and-search.md)). A sequence the owner made or confirmed is never changed by a later finding; a new picture that fits it is offered as a suggested step (an *offered* step, dashed in the strip), which Confirm takes in and "Not a step of this" sends away.
- **The owner's answers are remembered as pairs.** "Not a sequence" keeps every pair of its pictures apart; "Not a step of this" keeps the picture apart from each other step. A pair kept apart is never joined by a finding again.
- Pictures only (the images the worker draws and the stand-ins of [0056](0056-stand-in-images-for-more-formats.md)); not video, not documents.

### 2. Finding them

A background job on the `jobLoop`, a line of its own in the Queue ("Sequences", among the found work after the look-alike groups), held by the backlog's hold and the owner's pause like other light work. At start it looks at every folder of the library that the finders of today did not look at last (below), then at a folder again when a listing finds it changed (a file added, renamed or removed; a walk of a whole library folder makes every folder due) or its pictures get image vectors. The job (`internal/app/sequences.go`) and its service (`sequenceapi.go`) in `internal/app`. A pass keeps a suggested sequence whose pictures it finds again (its ID and the owner's edits stay; its signals and finders are brought up to date), drops one it no longer finds, and writes what changed in one transaction (`SaveFoundSequences`), which is not a step of undo. **Only what the finders are almost sure of is suggested** (the owner, 2026-12-04: "a lot is marked as a sequence; show it only if we are almost sure"): each found sequence carries a confidence (`FoundSequence.Confidence`, above 0 and at most 1), and the job keeps those at `contracts.SequenceSureAt` (0.75) or above. The steps offered to a confirmed sequence follow the same rule: when those found differ from those offered, the old ones are taken off (a confirmed ID in `SaveFoundSequences`' drop loses its offered steps, its own stay) and the new ones offered. A due folder dropped from the library meanwhile is done with (`LookedAtSequences`' `ErrNoRow` is not an error of the pass), and a read that fails while taking the due folders leaves them due.

**Finders.** What finds sequences is an interface, `contracts.SequenceFinder`, so there can be several (the owner, 2026-12-04): `Name()` (lower-case letters and digits, never changed), `Version()` (1 or more, raised whenever what it finds changes) and `Find(ctx, pictures, not) ([]FoundSequence, error)`, over one folder's pictures (`SequencePicture`: the library's `SequenceInput`, with the width and height, the size in bytes and the perceptual hash, and the image vector and the palette) with the owner's "not together" pairs. A cancelled `ctx` stops it with `ctx`'s error. Every finder passes the shared suite `internal/sequences/seqtest` (run with `suite.Run`, as the stores' suites): named and versioned; nothing in fewer than two pictures; each sequence passes `CheckSequence` (2 to 50 different pictures of those given, known roles, a name) and has a confidence above 0 and at most 1; pictures saved in one batch, of other canvases, with names that say no step and no vectors, are nothing it is sure of; a picture in one sequence at most; the same result whatever the order of the pictures, and twice; no "not together" pair in one sequence, and nothing when every pair is apart; listed by the first step's file; the pictures given left as they were; a cancel honoured; one picture saved twice never two steps. The rules of this section are the finder `sequences.Rules` (name `rules`, version `RulesVersion` and its table's hash), pure, in `internal/sequences` with `StepOf` and `Generic`. The finders are listed in one place, the shell's wiring (`sequenceFinders` in `shell.go`), in the order of their priority.

**Versions.** Each suggested sequence records the finders that found it at their versions (`found_with`, `rules@1`, or `rules@1,other@2`); one the owner made records none. Each folder records the finders that last looked at it (`sequence_dirs`), written after every look. At start, a folder whose record is not the finders of today (another finder, another version, a finder added or taken away, or none yet) is due: raising a finder's version has every folder looked at again, as `palette.Version` and the stand-ins' versions have their work done again.

**Joining several finders** (`sequences.FindAll`, `Join`): each finder runs over the folder in the list's order, and what they found is joined:

- **The same set of pictures** from two or more finders is one suggestion: its name, order and roles those of the first finder in the list that found it, its signals the union of theirs, its confidence the highest of theirs, its `found_with` naming each.
- **Sets that overlap but differ**: the set of the earlier finder in the list (or the earlier set of one finder) is kept, and a later set that shares any picture with a kept one is left out, whole. A picture stays in one sequence, the result does not depend on how sets are counted or scored across finders, and the list's order says which finder is trusted more. Taking the larger set instead would let a looser finder swallow a stricter one's chains.
- What is joined then meets the folder's sequences as one finder's result did: **confirmed sequences and the owner's "not" answers are never changed by any finder**; a chain that meets one confirmed sequence offers it its other pictures, as above.

**The clues between two pictures of one folder, weighed by one table** (`sequences.Rules`, `RulesVersion` 3). The owner, 2026-12-04: "sequences tend to have either same name maybe with (1), or numbers which increase"; "we should check image similarity, file names, file sizes and file colour palettes"; "each of the steps should have some weight, and combining we get result weight and can set threshold". Each clue is a feature with a value from 0 (absent, or not known) to 1; a pair's confidence is

  p = 1 / (1 + e^−(bias + Σ weightᵢ · featureᵢ))

and two pictures are linked when p reaches `Sure`. All the weights, the bias and the thresholds are one table, `sequences.Weights` (`Default`, below), that the finder takes (`Rules{Table: …}`), so a fitting on the owner's answers replaces it whole; the finder's version is `RulesVersion` × 1,000,000 plus the table's hash modulo 1,000,000, so a new table looks at every folder again.

| Feature | Value | Weight |
|---|---|---|
| `post` | The same site and post from `sites.Match`, another page (pixiv `_p<n>`) | 3 |
| `stem` | The same stem once a step token is taken off the end of both names, the tokens different, the stem not generic (below). A token is a number (`_01`, ` 01`, ` (2)`, `-v3`, `_step2`) or a role word (`sketch`, `rough`, `lines`, `lineart`, `inks`, `flats`, `colour`, `color`, `shading`, `render`, `wip`, `final`, `fin`, `done`); a name with no token beside one of its stem numbered in brackets (`drawing.png` beside `drawing (1).png`) is step 0 | 2.5 |
| `number` | Both numbered steps of the stem, of one rank: 1 a step apart, 0.9 two, 0.8 three, 0 further (`maxGap` 3: a step or two may be missing; `tree 3` and `tree 200` are no steps) | 3 |
| `role` | Both role words of the stem, of other ranks (`knight_sketch`, `knight_final`): the names say plainly they are steps | 5.5 |
| `noName` | Neither the post nor the stem links them | −6 |
| `sameSize` | The same width and height: one canvas | 1.5 |
| `sameShape` | The same width to height within 2 % | 1 |
| `otherShape` | Another width to height: steps of one drawing share a canvas | −6 |
| `likeness` | The image vectors' cosine, 0 at 0.75 rising to 1 at 0.9 (`sequences.Likeness`) | 2.5 |
| `unlike` | The cosine below 0.75, 0 there rising to 1 at 0.45: two pictures of other things (a pack of numbered wallpapers) | −4 |
| `layout` | The perceptual hashes' closeness (the worker's 32 by 32 grey image, `internal/phash`, kept for every image without an image model): 0 at 24 bits apart (unrelated pictures differ in 31.5 of 63, 24 or fewer about 1 in 100), 1 at `dupes.NearDistance` | 2 |
| `palette` | The palettes' closeness ([0057](0057-colour-palette-and-search-by-colour.md), `palette.Distance`): 0 at 150, 1 at the same palette. Colour steps and the final share colours; a sketch has none like the final, so the palette only ever adds | 1 |
| `bytes` | The smaller file's size over the larger's; a sketch and its final differ a lot in bytes, so it adds little | 0.3 |
| `batch` | In the same batch ([0043](0043-sources-batches-and-file-identity.md)) | 0.3 |
| `time` | Outside a batch, how close the times saved are: 1 at once, 0 at 10 minutes (`sequences.Window`). Most files are downloads, so the time is when the owner saved them | 0.3 |
| bias | | −6 |
| `Sure` | The confidence a pair needs to be linked, and a chain to be suggested: `contracts.SequenceSureAt` | 0.75 |
| `Candidate` | The lower confidence a pass the owner asks for links at ("Look for sequences here", below), never the background | 0.5 |
| `CoverageFloor` | Below | 0.4 |

What the table gives (log-odds; 1.1 is 0.75): two numbered names of one stem a step apart on one canvas, nothing else known, 2.0 (0.88), three steps apart 1.4 (0.80); the same on a canvas of one shape but another size, 0.5 (0.62: a copy saved smaller is likelier), made sure by the layout or the palette; a size not known yet −0.5; two role words of one stem 2.0 with the size not known yet, 4.5 on one canvas; a post's pages on one canvas alone −0.5, with the likeness of steps (cosine 0.86) 1.3; pictures no name links, whatever else they share, below −3.

- **Two hard rules outside the sum**: **a copy is never a pair** — the same MD5, the vectors' cosine at 0.985 (`sequences.Copy`) or above, or the hashes within `dupes.NearDistance` (6 bits): `x.png` and `x (1).png` downloaded twice; and **a generic stem is never a pair** unless the post links them. A stem is generic (`sequences.Generic`, after `tagkey.Fold`) when its first word is one a program, a site or a camera gives — `image`, `img`, `download`, `unknown`, `untitled`, `screenshot`, `screen`, `shot`, `capture`, `photo`, `scan`, `new`, `file`, `picture`, `pic`, `clipboard`, `pasted`, `export`, `copy`, and the cameras' `dsc`, `dscn`, `dscf`, `pxl`, `mvimg`, `vid`, `sam`, `gopr`, `dji`, `imgp`, `pict` — and every other word is one of them, a number or a word of one or two letters (`Screenshot 2026-12-04 at 10.22`); or when it is a number only (`20261204`, a pixiv post's `123456789`), or a hash of 16 hex digits or more. A generic stem also gives no `stem` and counts for no coverage.
- **A sequence** is a chain of linked pairs in one folder, 2 to 50 pictures (more is a folder of variants). Its confidence is the mean of its linked pairs' times the share of its post or stem it holds (`coverage`, with `CoverageFloor` 0.4; 60 % or more keeps it all): the steps of one drawing are the whole post or every picture of the stem, while a few alike among many pages of one post are a set of different pictures. Its order: the post's page, else the name's number, else the role's order, else the creation time. Its name: the stem the names share, else the post's number, else the first name without its extension. Its `found_by` lists the kinds of clue that joined it, each named when one of its features is 0.5 or more in a linked pair: `post`, `name` (the stem), `time` (the batch or the time), `likeness` (the vectors, the layout or the palette).
- **Pairs compared**: those of one post, those of one stem that is not generic, and each picture with its 30 nearest by the time saved (in one batch or within the window).
- **Measured** on fixtures like the owner's folders (`internal/sequences/fixtures_test.go`, `fixtures_owner_test.go`: a batch of unrelated downloads, a post whose pages are a set, numbered files of a pack, look-alikes saved together, pictures saved twice, a camera's bursts, true step sequences; and the owner's names: `drawing`, `drawing (1)`, `drawing (2)`, `knight 01` to `05`, `knight_1` to `_4`, `fox_1` to `_4`, `study_3` to `_5`, steps exported at another size that the layout or the palette makes sure of, and `image (n)`, `download (n)`, `Untitled-n`, `IMG_2041` to `2045`, a picture downloaded twice, one saved again with its hash 2 bits off, `name (1)` and `name (2)` on other canvases, `tree 3` and `tree 200`, most with no image vectors): 15 true sequences. Version 1 suggested 20 of the first seven folders, 6 right (precision 0.30, recall 0.86); version 2 (a name or post needed the likeness) all 7 there right, but on the whole set 7 of 15 (precision 1.00, recall 0.47): no name sequence without vectors at 0.85. Version 3 suggests 15, all right (precision 1.00, recall 1.00). Each clue's part (`TestEachClueOnTheFixtures`, its weight at 0): without `number` recall 0.47, without `stem` precision 0.75 and recall 0.60, without `post`, `sameSize` or `likeness` recall 0.80, without `sameShape` 0.87, without `layout`, `palette` or `role` 0.93, without `unlike` precision 0.94; `bytes`, `batch`, `time`, `noName` and `otherShape` move nothing there. The table is set by hand on these fixtures, to be fitted on the owner's labelled pairs (§3).
- **Near duplicates** in the dupes sense are copies here: a WIP and its final within 6 bits are not linked; Duplicates still lists them.
- **"Look for sequences here"** (board 126): on a library folder not left out, the folder's menu (in the tree or on the grid's ground) looks at that folder at once with the table's `Sure` set to its `Candidate` (`Rules.Looser`, `SequenceAPI.LookHere`), under the job's lock. A chain found at `Sure` or above is suggested as the background suggests it; one between `Candidate` and `Sure` is suggested as **Maybe** (`sequences.maybe`, §3). A Maybe is listed only in the Sequences tab ("Maybe" in How sure, after Likely, its heading saying it was found on asking); never on the tiles, in the viewer's strip, in the film opened by default, in search or by `rl` and MCP. The background never suggests below `Sure`, and keeps a Maybe it does not find until the owner answers it, or until a chain it finds at `Sure` takes one of its pictures, which takes its place; a Maybe found again at `Sure` loses the mark. The answers are the others', recorded as labelled pairs. A toast says how many are suggested there and how many as Maybe, with Show them.
- **"Why isn't this a sequence?"** (board 127): for two to 50 pictures picked (the selection bar and the picture's menu), in the grid's order, and as "Why this?" for a suggestion's steps in the Sequences tab: each picture with the next, what `Rules.Explain` reads of the pair as by themselves (`SequenceAPI.Explain`): each clue seen in words, how much it was seen, its weight in the table in use and its part of the sum, the bias as the starting point, the sum, the confidence against `Sure`; or the hard rule that decides (a copy, a generic stem with no post, two folders), with no table. Go sends codes and numbers; the words are the UI's. Only the clues seen are listed (the others add nothing, which a line says).
- **The table fitted on the owner's answers** (board 128, `sequences.Fit`): logistic regression over the labelled pairs' features (§3; the last answer about each pair, pairs of other `RulesVersion`s, copies and generic stems with no post left out), an L2 penalty of weight 1 holding each weight near the starting table's (the bias held by 0.01), solved by Newton's method with a halving step in a fixed order, so the same answers give the same table in pure Go. One pair in four, chosen by their files' IDs, is held out: the fitted `Sure` is the lowest of the held-out pairs' own confidences (within 0.5 to 0.99) at which those it links are 95% steps of one; `Candidate` is 0.25 below it. The fitted table is used only when it does no worse than `Default` on the held-out pairs (as precise as 0.95 or the start, and no lower in F1); otherwise the starting table stays and the reason is kept (`no_sure`, `not_better`). It is fitted once there are 30 answers of each kind, and again each time 20 more pairs are recorded, between two passes of the job. The record is `sequence-rules.json` in the data folder (`datafiles.SequenceRules`, written whole through `smallfile`): the `RulesVersion` it was fitted for, the table, the counts, when, the outcome, both tables' scores, and whether the owner went back. Settings › Background work has a row Sequences under Tags from descriptions, in its PropertyList and its words: "Using your answers, fitted on 105 answers on 4 Dec 2026.", or "Using the starting rules until you have answered 30 pairs of each kind (19 answers so far: …)", or why a fitting was not used, or that the owner went back; under it "Go back to the starting rules" (kept across starts, until "Use what your answers teach"). The finder's version follows the table's hash, so a new table, or going back, looks at every folder again.
- **Without vectors** (no embedder in its role, or not yet run) the names, the canvas, the layout and the palette find what they can; the vectors add to it when they arrive and the folder is looked at again.
- Reading files: none. Every clue is in `library.db` (the names, sizes, hashes, palettes, batches) and `vectors.db` already; the job reads no picture.

### 3. Storage

`library.db`, one migration pair (`20261218000010_sequences`):

```sql
CREATE TABLE sequences (
  id         INTEGER PRIMARY KEY,
  uid        TEXT    NOT NULL UNIQUE,          -- a UUID, stable across export and import; the metadata files name it
  name       TEXT    NOT NULL CHECK (name <> ''),  -- the shared stem, or the owner's
  state      TEXT    NOT NULL CHECK (state IN ('suggested', 'confirmed')),
  found_by   TEXT    NOT NULL DEFAULT '',      -- signals as codes: 'post,name', or 'owner'
  created_at INTEGER NOT NULL,                 -- Unix nanoseconds, as the library's other times
  changed_at INTEGER NOT NULL
) STRICT;

CREATE TABLE sequence_steps (
  file_id     INTEGER NOT NULL PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,  -- one sequence per picture
  sequence_id INTEGER NOT NULL REFERENCES sequences (id) ON DELETE CASCADE,
  position    INTEGER NOT NULL,                -- 0 first
  role        TEXT    NOT NULL DEFAULT '' CHECK (role IN ('', 'sketch', 'lines', 'flats', 'shading', 'final')),
  offered     INTEGER NOT NULL DEFAULT 0 CHECK (offered IN (0, 1))  -- found to fit a confirmed sequence, not confirmed yet
) STRICT, WITHOUT ROWID;                       -- with an index on (sequence_id, position)

CREATE TABLE sequence_not (                    -- the owner's answers: never suggested together again
  file_a INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
  file_b INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
  CHECK (file_a < file_b),
  PRIMARY KEY (file_a, file_b)
) STRICT, WITHOUT ROWID;
```

A second migration pair (`20261220000010_sequence_finders`) adds what the finders need (§2): `sequences.found_with TEXT NOT NULL DEFAULT ''` (the finders as `name@version`, comma-separated; followed by the undo triggers), and

```sql
CREATE TABLE sequence_dirs (                   -- the finders that last looked at a folder
  dir_id     INTEGER NOT NULL PRIMARY KEY REFERENCES dirs (id) ON DELETE CASCADE,
  found_with TEXT    NOT NULL
) STRICT, WITHOUT ROWID;
```

**The labelled pairs**, for fitting the table of §2 (the owner agreed a learning plan, 2026-12-04). A third migration pair (`20261228000010_sequence_labels`): every answer of the owner's about a sequence becomes pairs of pictures, steps of one piece of work or not.

```sql
CREATE TABLE sequence_labels (
  id          INTEGER PRIMARY KEY,
  file_a      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
  file_b      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,  -- file_a < file_b
  same        INTEGER NOT NULL,       -- 1: steps of one piece of work; 0: not
  source      TEXT    NOT NULL CHECK (source IN ('confirm', 'not_sequence', 'not_step', 'add', 'make')),
  missed      INTEGER NOT NULL,       -- 1: a pair the owner joined that was not in one sequence before
  answered_at INTEGER NOT NULL,       -- Unix nanoseconds
  finder      TEXT    NOT NULL,       -- the rules at their version, 'rules@3…'
  features    TEXT    NOT NULL        -- JSON: what the rules read of the pair then
) STRICT;                             -- with an index on each file
```

| Answer | Pairs |
|---|---|
| Confirm | every two steps (the offered ones too): yes |
| Not a sequence | every two steps: no |
| Not a step of this | that picture with each other step: no |
| Add a picture… | each picture added with each step it had: yes, missed |
| Make a sequence of the selection (the selection bar and its menu, one service call) | every two: yes; missed unless the two were steps of one sequence before |

- `features` is `sequences.PairRecord`: `version` (`RulesVersion`: the order and meaning of the features), `features` (the values in the order of `sequences.FeatureNames`, the table's order, what a fitting reads), `confidence` (by the table then), and the raw values: `copy`, `generic`, `cosine` (−1 without vectors), `layout` (bits apart, −1), `palette` (the distance, −1), `gap` (the step numbers apart, −1), `timeGap` (seconds). It is worked out from the pair alone (`Rules.Explain`), with the vectors, palettes and hashes stored at that moment.
- The pairs are written in the answer's own step of undo (`RecordSequenceLabels`), so undoing the answer takes them away and doing it again puts them back; the undo log tracks the table, its key holding the two files. They mark no area: no count changes.
- **Never in the answer's way**: when they cannot be worked out or written, the answer stands and the log says why ([failure paths](../failure-paths.md)).
- The fitting of §2 reads them, and the Settings line counts them (the last answer about each pair).

- A step is keyed by its file, not its position, so an undo that puts steps back in another order never meets a taken place.
- Undo triggers on the tables as on `tags`, so a make, an edit, a confirm or an answer is one step of undo; an undo that touches them sends `sequences.changed` for all.
- A sequence left with fewer than two steps goes; a step whose file is deleted is not read (the row stays while the file's row is kept, so a moved file is followed, [0043](0043-sources-batches-and-file-identity.md)).
- `Library` has the reads (`Sequence`, `SequenceOf`, `SequenceMarks`, `SequencesIn`, `SequenceNots`, `SequenceInputs`, `SequenceDirs`, `SequenceDirsDue`, `CountSequences`, `SuggestedSequences`, `SequenceLabels`) and the writes (`MakeSequence`, `SetSequenceSteps`, `RenameSequence`, `ConfirmSequence`, `RejectSequence`, `NotStep`, `SaveFoundSequences`, `LookedAtSequences`, `RecordSequenceLabels`) with their SQLite, in-memory and shared tests, and a new area `sequences` in `libtest/changes.go` ([0051](0051-keep-the-last-count-recount-in-the-background.md)); the counts of suggested and confirmed sequences are read with the files' and the sequences' areas.
- The confidence decides what is suggested, the threshold applied before the write, and is kept on the sequence (`sequences.confidence`, 0 for one the owner made), set by the finding on a new suggestion and on one found again: the Sequences tab lists the surest first and says how sure in a word (§4). The migration that added it had every folder looked at again, so older suggestions got theirs.
- **Maybe**: a fourth migration pair (`20261231000010_sequence_maybe`) adds `sequences.maybe INTEGER NOT NULL DEFAULT 0 CHECK (maybe IN (0, 1))`, set on a suggestion found below `Sure` by a look the owner asked for (§2), with the undo triggers carrying it. `SequenceOf`'s readers, the tiles' marks and the search leave a suggested Maybe out; `SuggestedSequences` lists it. `ConfirmedSequences` lists the confirmed ones for the export.
- Each file's row carries its step (`FileRow.sequence`: the sequence, its name, the step and how many, the role, the state, offered), so the tile's badge needs no other call.
- **The export** has a line type `sequence` per confirmed sequence (its uid, name, state, and its steps in order, each by root, path, MD5 and role); its steps' files are exported with it. An added line type, so the format stays version 2 ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §4). The import makes each again as a confirmed sequence, in the import's one step of undo, unless a step is already in a confirmed sequence. The not-pairs are not exported: the owner's answers stay in the library.
- **The app's own sidecars** (`.reflib.json`, §5) are never hashed and never have a folder looked at again: the hashing skips them in the store, and the job keeps a print of each folder's pictures as the finders read them, so a folder whose pictures did not change is not looked at again when a sidecar is written.

### 4. Browse and the viewer (board 117)

- **On a tile**: the GridTile's badge, bottom left, says the step, "2 / 5" (as a page count); the tile's tooltip names the sequence, the step and the role. Only a confirmed sequence's step shows unless the owner turns "Show suggested sequences" on (the switch beside the tile size, shown in Grid and Cards, whose card draws the grid's tile; off at first), so the grid does not fill with guesses.
- **Sequences as one tile** (board 128): a switch beside it, off at first, shown in every view. While on, a confirmed sequence shows as its first step on disk alone (`Query.FoldSequences`: a step, not offered, is left out while an earlier step of its confirmed sequence, not offered, is on disk), in every view; in Grid and Cards its tile is a stack (GridTile's `stack`: two sheets' edges behind it, the count at the top left, a press of which opens the film on it). A collection never folds.
- **In the viewer**: a second strip, over the folder's strip, headed by the sequence's name (Suggested beside it until confirmed, "Up and Down step through it" at its end), with the steps as GridTiles of the same 72 px (the role as the caption, the current one selected, an offered step dashed), shown only while the picture is in a sequence and hidden in the look-only viewer and full screen. A click shows that step. **Up and Down step through the sequence**; Left and Right still go through the folder. Home and End are not taken; Up and Down are taken only while the picture shown is a step, otherwise they scroll the panel. A step that is not in the viewer's list (a filter left it out) opens the film on it (below).
- **The panel's part Sequence** (a Disclosure like every part, board 88, after Source; in Settings › Viewer with the others, [board 102](../../design/canvas/project/UiViewerPanelParts.dc.html); open at first): folded, it says the step ("Step 3 of 5"); open, a suggested one says Suggested and the signals that found it, the steps, then Confirm and Not a sequence; a confirmed one with steps offered says how many and offers Confirm. The steps are a ReorderList (drag, or Ctrl+Shift+Up and Down), each with its role as a note and a menu: Open, Role ›, Move earlier, Move later, Not a step of this. Write metadata files… comes with §5. The part names the signals, not the finders: with one finder, its name says nothing; when a second finder is added, naming it in the part is drawn on board 117 first.
- **Making one by hand**: two or more pictures picked in the browse grid, Make a sequence from the right-click menu and the files' bar (`FilesBar`, after Add to a collection; only the browse grid's: the results of Find similar, Palette like and a look-alike group span folders, ranked by likeness, so their bars leave it out); the order the grid's, the roles those the names say, the name the part the names share; then dragged in the panel. It is confirmed at once. Adding a picture is Add a picture… (board 124).
- **"This might be a sequence"** (boards 124 and 125): a row of the sidebar's To sort out, after Look-alikes by default and in the owner's order as the list's other rows ([0063](0063-the-order-of-the-sidebars-rows-and-the-kinds.md)), counting every suggestion of the library (`SequenceAPI.SuggestedCount`, read at the start and a moment after `sequences.changed`); a press opens the **Sequences tab**, as To review and Duplicates open theirs. No row when none is suggested.
- **The Sequences tab** (board 125; the owner, 2026-12-04: "this might be a sequence should get its own page like the review, or duplicates"): a tool tab laid out as Duplicates. At the left the suggestions on the Table, the surest first, 20 at a time (`SequenceAPI.Suggested`, a page with the total, the count of all and each folder's count), with Name, Folder, Steps and How sure ("Almost sure" from `contracts.SequenceAlmostSureAt` 0.9, else "Likely"; never the number), each sorting; the find over the names and the folders' paths and the Folder picker of the folders that have one (board 50). At the right the one chosen: the question as its heading, the folder, what found it and how sure, the steps as tiles in their order with their roles, the × in a tile's corner being Not a step of this, the keys, and Open as film, Not a sequence and Confirm sequence. Keys: Up and Down (or J and K) choose a sequence, Left and Right a step, A confirms, R is Not a sequence, Delete takes the step under the keys out, Enter opens the film on it. The answers are the film's calls (`Confirm`, `NotSequence`, `NotStep`), so the labelled pairs are kept the same; after Confirm or Not a sequence the next at the same place is chosen. While the Sequences line of the Queue works the bar says "Still looking: 212 of 940 folders", and with none found yet the tab says it is looking. No Confirmed tab: neither Duplicates nor Review keeps one.
- **The film** (board 124): a suggestion opened from the Sequences tab (Open as film, Enter, or a double click on a step) or a step outside the viewer's list is shown alone in the full viewer: its steps are the viewer's list (`SequenceAPI.Get` reads it again after each change), the counter says "2 of 4 in knight", Left and Right and Up and Down go through the steps, and the sequence's strip takes the folder's strip's place with the question as its heading ("This might be a sequence: knight") and the answers: Confirm sequence, Not a sequence, Add a picture… and Not a step of this for the step shown. Confirmed, the film stays, its heading "Sequence: knight"; Not a sequence, or a step taken out leaving one, closes it. Back returns to where it was opened from: the Sequences tab, or the folder with the step selected.
- **Add a picture…** (board 124), in the film and the panel's part for any sequence: a dialog of the other pictures of the sequence's folder by name (`SequenceAPI.Pickable`), a click picking or leaving one, the button adding those picked at the end as one step of undo (`Add`).
- **Add to a sequence…** (board 128), from a picture's menu and the selection bar: a dialog of the sequences with a step in its folder by name, confirmed and suggested (no Maybe; `SequenceAPI.InFolder`), the one chosen taking the pictures at its end as one step of undo; a folder with none says to make one.
- **Rename** (board 128): the Rename of the film's heading and of the chosen suggestion's in the Sequences tab opens "Rename sequence", one step of undo.
- **Every change is one step of undo**, its toast naming it with Undo; Go sends `sequences.changed` with the files whose step changed.
- **Search**: `sequence:any`, `sequence:confirmed`, `sequence:suggested` and `sequence:"knight"` (a name, in quotes or one word that is not a state, matched without case), with minus to leave them out (`Query.Sequences`); any is confirmed or suggested, never a Maybe nor an offered step. The keys of [0045](0045-phase-3-merge-review-and-search.md) took it without a change of syntax.
- **`rl` and MCP**: `FileDetail` carries `sequence` (its name, the step, how many, the role, the state; none for an offered step or a Maybe) in `rl info` and MCP's file tool, the part `sequence`; an added optional field, so the shape stays version 1 ([0062](0062-the-public-json-shape.md)).

### 5. Metadata files (board 118)

The JSON sidecar and the sequence file are built (`internal/exchange/metafiles.go`, `internal/app/metafiles*.go`, `frontend/src/metafiles.ts`, `views/MetadataFiles.tsx`); the sidecar's tags take their shape from the public JSON shape ([0062](0062-the-public-json-shape.md), `internal/shape`). The XMP sidecar is later (§6).

Written **only when the owner asks**, for the pictures picked, a folder (with or without its subfolders), or a sequence; from the browse grid's menu, a folder's menu, the viewer's Sequence part. Its dialog shows Go's counts before anything is written (`MetadataAPI.Plan`): the files to write, those already there, those that cannot be. The writing is an exchange of kind `metadata` (`MetadataAPI.Write`), one at a time with the export and the import: a line in the Queue, held by the pause and the governor, with a Progress, Hide and Stop; stopped, what it wrote stays as one step. Any folder the owner can write to; a folder the system refuses a write in (`ErrDenied`) is skipped and listed as read-only. A folder's read-only attribute is not read as that: Windows sets it on Pictures, Downloads and any folder with a custom icon, and it stops no write. Every file through the gateway and the file log, by `ui.metadata-files`. Only confirmed sequences, and only their confirmed steps, go into the files.

#### 5.1 What other tools read, checked

From what is known of the standards (to be checked against their texts before building; marked where not sure):

- **XMP sidecars** (`.xmp`, an RDF/XML packet in `<x:xmpmeta xmlns:x="adobe:ns:meta/">`) are the one format the photo tools share. Namespaces and properties used here, all published:
  - Dublin Core, `http://purl.org/dc/elements/1.1/` (prefix `dc`): `dc:subject` (a bag of keywords), `dc:description` (a language alternative, `x-default`), `dc:source` (text), `dc:relation` (a bag of text: related resources), `dc:title`.
  - Lightroom, `http://ns.adobe.com/lightroom/1.0/` (`lr`): `lr:hierarchicalSubject`, a bag of paths with `|` between levels (`Character|Shen He`). Read by Lightroom, Bridge, digiKam, darktable and exiftool.
  - XMP Media Management, `http://ns.adobe.com/xap/1.0/mm/` (`xmpMM`): `xmpMM:DocumentID`, `xmpMM:DerivedFrom` (one `stRef` ResourceRef: "the resource this one is derived from"), `xmpMM:Ingredients` (a bag of ResourceRefs); ResourceRef is `http://ns.adobe.com/xap/1.0/sType/ResourceRef#` (`stRef`) with `stRef:documentID`, `stRef:instanceID`, `stRef:filePath`. `xmpMM:Ingredients` is in the 2010 and later specification (fairly sure; to check).
  - Not used: the MWG keyword schema (`mwg-kw`) and digiKam's `digiKam:TagsList`; `lr:hierarchicalSubject` is read more widely.
- **Which tools read a sidecar for which pictures (not sure; to check on each tool):** digiKam reads and writes `picture.jpg.xmp` (with an option for `picture.xmp`); darktable reads and writes `picture.jpg.xmp` and imports `dc:subject` and `lr:hierarchicalSubject`; exiftool reads either. Lightroom Classic and Bridge read `picture.xmp` beside **raw** files; for JPEG, PNG, TIFF and PSD they read the XMP inside the file, not a sidecar, as far as known. So a sidecar beside a JPEG serves digiKam, darktable and exiftool, not Lightroom. The app never writes into a picture: the owner's pictures are not changed, and their MD5 is their identity ([0043](0043-sources-batches-and-file-identity.md)).
- **IIIF Presentation 3** (`@context` `http://iiif.io/api/presentation/3/context.json`): a Manifest (`id`, `type`, `label` as a language map, `metadata`, `summary`, `behavior`, `navDate`) with `items`, one Canvas per picture (`width`, `height`), each with an AnnotationPage holding a `painting` Annotation whose body is the Image. It is the standard for an ordered list of images that viewers (Mirador, Universal Viewer) open. **The catch**: the specification requires `id` to be an HTTP(S) URI (sure for Manifest and Canvas; the exact wording of 3.0 §3.2 to check), and those viewers fetch the manifest and images over HTTP: a manifest naming `file:///D:/Refs/…` is not conforming and a browser-based viewer will not open it from disk. `navDate` is defined for Collection, Manifest and Range (not sure whether Canvas is allowed; per-step dates go in each Canvas's `metadata`). So IIIF is later, and only if the owner uses an IIIF viewer.
- **Nothing standard** names roles of steps in a drawing. They go in the app's own namespace.

#### 5.2 The files

| File | Name | What it holds | When |
|---|---|---|---|
| **JSON sidecar** | `picture.png.reflib.json` | The app's own format (5.3): tags with kinds, the description, the note, the sources and origin, the sequence and step | When asked, the first built |
| **XMP sidecar** | `picture.png.xmp` (digiKam's and darktable's default, no clash between `a.jpg` and `a.png`; `picture.xmp` a choice in the dialog for raw files only) | `dc:subject` (confirmed tags), `lr:hierarchicalSubject` (`Kind|Name`), `dc:description` (the owner's words, else the model's, marked by `by`; the model's can be left out by a tick in the dialog), `dc:source` (the post's address), and for a step: `dc:relation` (the other steps' file names), `xmpMM:DerivedFrom` (the step before: `stRef:filePath` its file name, `stRef:documentID` only when that picture has one), and the app's namespace: `reflib:sequence` (uid), `reflib:sequenceName`, `reflib:step` (1-based), `reflib:steps`, `reflib:role` | When asked; after the JSON sidecar |
| **Sequence file** | `<name>.sequence.reflib.json`, in the folder of the first step; a second sequence of the same name there gets its UID's first eight characters after the name (`<name> <uid8>.sequence.reflib.json`) | The sequence in the app's format: uid, name, state, each step's file name, MD5, dimensions, role, created and modified times | Written with the steps' sidecars when a sequence is chosen |
| **IIIF manifest** | `<name>.iiif.json` | A Manifest, a Canvas per step in order, `behavior: ["individuals"]`, the role as each Canvas's `label`, dates in `metadata` | Later, only if the owner uses an IIIF tool |

- **The app's own namespace** for XMP: a URI the app owns for good, `reflib` as prefix. Which URI waits for the app's name (phase 7's last item); it is decided with the name; nothing XMP is built before it, so no file names a URI that changes.
- **Never `dc:creator` or `xmpMM:DocumentID` invented**: the app writes what it knows; a step without a DocumentID is referred to by its file name.
- **The app's own JSON sidecar is not read back as a sidecar.** `internal/sources` reads `picture.json` and `picture.png.json` (gallery-dl's); `picture.png.reflib.json` matches neither, and the reader skips names ending in `.reflib.json` explicitly, with a test. The app's own `.xmp` is not read either (reading other tools' `.xmp` is later, the plan's "XMP, later").
- **In the grid**: the app's own files (`*.reflib.json`) are left out of every listing of the library (`Query.AppFiles`) unless the setting "Show this app's metadata files" in Settings › Library, under "Show hidden and system files", is on (off by default), as hidden files are hidden ([0020](0020-explorer-navigation.md)). The `.xmp` the app writes will join them when XMP is built.

#### 5.3 Format and versioning, shared with the export

```json
{"format": "reflib-sidecar", "version": 1, "app": "0.4.0", "writtenAt": 1796342400000,
 "file": {"name": "knight_03.png", "size": 1884210, "md5": "9b2f…4c41", "width": 2480, "height": 3508,
          "created": 1796256000000, "modified": 1796169600000},
 "tags": [{"name": "rim light", "kind": "general", "by": "hand"},
          {"name": "Shen He", "kind": "character", "by": "accepted", "series": ["Genshin Impact"]}],
 "description": {"text": "A knight lit from behind at dusk.", "by": "owner"},
 "note": "Fold direction for the back panel.",
 "sources": [{"site": "pixiv", "postUrl": "https://www.pixiv.net/artworks/123", "author": "painter"}],
 "origin": {"zone": 3, "hostUrl": "https://i.pximg.net/…/123_p2.png", "referrerUrl": "https://www.pixiv.net/artworks/123"},
 "sequence": {"uid": "5f0c…", "name": "knight", "state": "confirmed", "step": 3, "steps": 5, "role": "shading",
              "previous": "knight_02.png", "next": "knight_04.png"}}
```

```json
{"format": "reflib-sequence", "version": 1, "app": "0.4.0", "writtenAt": 1796342400000,
 "uid": "5f0c…", "name": "knight", "state": "confirmed",
 "steps": [{"name": "knight_01.png", "size": 912003, "md5": "1a7c…", "width": 2480, "height": 3508,
            "created": 1796256000000, "modified": 1796169600000, "role": "sketch"}, …]}
```

- A model's description, written only when ticked, is `{"text": …, "by": "model", "model": "<its catalogue ID>"}`. The sequence file is written in the folder of the sequence's first step, named after the sequence (the characters a file name cannot hold made `_`; its UID when nothing is left). The golden files are `internal/exchange/testdata/reflib-sidecar-v1.json` and `reflib-sequence-v1.json`.

- **One JSON object** per sidecar (not JSON Lines): it describes one picture.
- **Versioning by the export's rule** ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §4): `format` names the kind of file, `version` is a whole number, a reader ignores fields it does not know, a field added keeps the version, a change of meaning raises it, and the app refuses a newer one by naming it. Each format has its own number: `reflib-export` stays 2, `reflib-sidecar` and `reflib-sequence` start at 1.
- **One definition of the shared parts**: `exchange.Source` and `exchange.Origin` as the export has them, the file as `exchange.FileRef` in both formats; a tag by name, kind, who gave it and a character's series (a sidecar has no vocabulary of IDs), the same shape as the tag of the public JSON shape ([0062](0062-the-public-json-shape.md), `internal/shape`) that `rl --json` and MCP's `get_file` send. The sidecar takes those parts from there, so a change to one is a change to all, and raises every format that carries it.
- Only confirmed tags; a rejected tag, suggestions, evidence and vectors are not written (the export's rule).

#### 5.4 Writing through the gateway

- **A new file** is written with `Files.CreateNew` (a part file, given its name only when whole and only if free), logged in `logs/files.jsonl` as the export is. Every file written is recorded in `library.db`'s `written_files` (path, MD5, size, changed time, when, the step, and what a file written again held before).
- **A sidecar of the app's own** (a `.reflib.json` it wrote, recorded with its MD5 at the write in a table `written_files (path, md5, written_at)` of `library.db`, and unchanged since) is **overwritten in place** when the owner chose "Write it again": through `Files.ReplaceOwn(path, md5)` ([0050](0050-one-gateway-for-file-operations.md)), which writes a part file and, at the commit, opens the file there for itself alone, refuses it unless its MD5 is still the one recorded (`ErrChangedSince`), a read-only file or a link, and only then swaps the part in by handle, with the file log's line before and after. The dialog's plan finds the app's own by the record's size and changed time; the MD5 is checked at the write. This is the one exception to [0033](0033-deleting-is-an-option-with-guards.md)'s recycle bin: it never touches a file anyone else wrote, so thousands of old sidecars do not fill the bin. A `.reflib.json` the app did not write, or one changed since, is skipped and said so.
- **An `.xmp` another program wrote** (or one the app wrote and someone changed): never replaced in place. With "Add ours, keep theirs" the app reads it, keeps every property it does not own, sets its own (`dc:subject` gets the app's tags added to the bag, never removed; `lr:hierarchicalSubject` the same; `dc:description` only when it has none; the `reflib:` properties replaced), writes the result as a new file, and the old one goes to the recycle bin through `Files.Trash`, only while deleting is allowed; else skipped.
- **Undo**: a writing is one step of undo (`file.metadata`). Undo sends the new files to the recycle bin, only while deleting is allowed, as undoing a copy does ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §3, question 10); a file of the app's own written again gets back, in place through `ReplaceOwn`, the bytes `written_files` kept. A file changed since by anyone else is left and said. Redo writes the step's files again from the library as it is then, with the ticks the step kept. (With XMP: a replaced `.xmp` comes back from the bin through `Files.Restore`.)
- A read-only folder, a full disk, a name too long: the file is skipped, counted, and listed in the result as the export's failures are.

### 6. What is built and what later

| Built | Next | Later |
|---|---|---|
| Sequences found by one weighted table of clues (post, names, canvas, vectors, layout, palette, sizes, batch, time), only the sure ones suggested; stored, confirmed, made by hand, answered, every change a step of undo; each answer kept as labelled pairs, the table fitted on them with its Settings line; "Look for sequences here" and Maybe; "Why isn't this a sequence?"; the Sequences tab of every suggestion, the surest first, from the sidebar, each opened as a film; Add a picture…, Add to a sequence…, Rename | A layout-likeness clue at low resolution, colour ignored (with a board first) | Side by side and onion skin in the viewer |
| The viewer's strip, Up and Down, the panel's part, the tile badge and its switch, a sequence folded into one tile, the Queue's line; `sequence:` in search; `sequence` in `rl` and MCP's file detail | | The XMP sidecar with merge into another tool's `.xmp` (an XMP reader and writer in Go: a dependency, its licence checked, or a small writer of our own) |
| The JSON sidecar and the sequence file (board 118), through `CreateNew`, the file log and `ReplaceOwn` for the app's own files; the export's `sequence` line | | The IIIF manifest, if an IIIF tool is used; reading other tools' `.xmp` as evidence; keeping both in step |

The XMP sidecar is the more useful file for other tools, but it is the one with the hard part (merging into a file another tool owns); the JSON sidecar has none and takes the shared shape first.

## The owner's answers

The owner agreed every recommendation of the questions drawn with this ADR (2026-12-04), and for the writing over the app's own sidecars chose the in-place write of §5.4 over the recycle bin. Their decisions are in the sections above: a sequence of its own (§1); the signals and the rule of §2; a near duplicate can be a step (§2); the fixed roles (§1); suggested sequences on the tiles only with the switch (§4); folding later (§4); Up and Down (§4); answers in the viewer's part, the Sequences list with its own board (§4); one version number per format (§5.3); IIIF later (§5.1); `lr:hierarchicalSubject` (§5.1); the JSON sidecar first (§6); `picture.png.xmp` (§5.2); the owner's description first (§5.2); the namespace with the app's name (§5.2); the app's sidecars hidden by default (§5.2); the app's own sidecars written again in place, another tool's file never (§5.4); any folder the owner can write to (§5); the sequence's strip as a second row (§4). After seeing too many suggestions, the owner asked for only the sure ones, in the sidebar, opened as a film with confirm, add and remove (2026-12-04), and to go with the recommendations: board 124's D1 to D10, in §2 and §4. When version 2 found no sequence in their library, the owner said how theirs are named (the same name with ` (1)`, or numbers that increase), asked for the image's likeness, the names, the sizes and the palettes as clues, and for one weighted sum with a threshold (2026-12-04): §2's table, and the labelled pairs of §3 to fit it on. For the second round (boards 126 to 128) the owner again asked to go with the recommendations: D1 to D12 there, in §2, §3 and §4.

## Alternatives considered

- **Sequences as collections with "Your order"**: no roles, no finding, a picture in several; the strip and Up and Down would have to pick one.
- **Sequences from look-alike groups**: a look-alike group is pictures that look alike, not steps; a sketch and its render are often far apart in the vectors while the post and the name say plainly they belong together.
- **One metadata file per folder** in place of one per picture: fewer files, but no other tool reads it; the export already is the one file.
- **Writing into the pictures' own XMP**: changes the owner's files and their MD5, which the library's identity rests on ([0043](0043-sources-batches-and-file-identity.md)). Never.
- **Writing again over the app's own sidecars through the recycle bin**, as [0033](0033-deleting-is-an-option-with-guards.md) has every other file leave: thousands of sidecars in the bin for a rare "Write again", files no one but the app wrote.
- **Inventing a sequence format**: the steps' order and roles are the app's, so they are in its own namespace and format; everything a standard has (keywords, description, source, relation, derivation) uses the standard.
- **IIIF first**: the one standard for an ordered set of images, but it wants web addresses and a server; nothing local opens it.

## Consequences

- A new package `internal/sequences` (pure: the finder `Rules`, the joining, the finders' suite `seqtest`), a job over the finders listed in the shell and a service, three migration pairs, a line in the Queue, a part in the viewer's panel, Up and Down in the viewer's keys, the tile badge and its setting (`suggestedSequences`); the export's `sequence` line to come.
- `internal/exchange` grows from the export's file into the app's JSON formats; phase 7's JSON shape takes its parts from there.
- New files in the owner's folders, only when asked, each in the file log, each undoable while deleting is allowed; the app's own sidecars overwritten in place through `Files.ReplaceOwn`, the one narrow exception to [0033](0033-deleting-is-an-option-with-guards.md).
- The XMP part needs an XMP reader and writer in Go (a dependency with a licence MIT can ship, in `THIRD-PARTY-NOTICES.md` and `docs/build.md`, or a small one of our own over `encoding/xml`), decided when XMP is built.
