# 0051: Keep the last count, recount it in the background

Status: Accepted. Changes [0019](0019-ui-to-app-communication.md) §2 for counts; adds to [0045](0045-phase-3-merge-review-and-search.md) §7 (the review counts) and to [0048](0048-one-line-per-kind-of-background-work.md).

## Context

The owner: "it is slow sometimes"; "saving in reviews is slow". The measurement of 2026-12-01 ([library queries](../measured-targets.md#library-queries-on-a-large-library), [the review of the Go code](../measured-targets.md#the-review-of-the-go-code-2026-12-01)) on a seeded `library.db` of 150,000 files, after the indexes and the query fixes it made:

| Count                                                                | Store call        | Cost                                 | Read when                                                                                    |
|----------------------------------------------------------------------|-------------------|--------------------------------------|----------------------------------------------------------------------------------------------|
| Review counts (the sidebar's "To review", the review tab's kinds)    | `ReviewCounts`    | 245 to 300 ms                        | after every answer, once a second while the merge runs, after the name census, after an undo |
| Site counts (the sidebar's sites, the review tab's site filter)      | `SiteCounts`      | 160 to 200 ms                        | at the start, on every `sources.changed`                                                     |
| Tag uses (the tag list: the tag field, the sidebar, the tag manager) | `CountTagsIn`     | 72 ms                                | on every `tags.changed`, the merge's included                                                |
| Tags in this view, the whole library (board 53)                      | `CountTagUsesIn`  | 217 ms                               | on every `tags.changed` and every new list                                                   |
| Suggested uses (the tag manager)                                     | `SuggestedCounts` | not measured; steps every suggestion | on every `tags.changed` while the tab is shown                                               |
| The whole-library listing (150,000 IDs)                              | `QueryIDs`        | 142 ms                               | opening the library, every change of its list                                                |

Each steps every library file or every suggestion. With the pure-Go SQLite a row costs 0.5 to 1 µs, and no index makes 150,000 rows cheaper than that. What makes it felt is how they are read:

- **Every read waits for its own count.** An answer in the review screen is the store's write (about 200 ms for 1,713 files), then `sendReviewCount` (about 300 ms) before the call returns.
- **Screens read again on every event.** `tags.changed` has the UI read the vocabulary with its uses, "Tags in this view", and the tag manager when shown (`app.tsx`, `listenToChanges`); `sources.changed` reads the sites and batches; `review.count` reads the review tab's groups. A merge pass sends both once a second.
- **Bursts make several screens wait.** Ten events in a second are ten reads of each count, each on its own connection, each reading the same rows.

The other ways proposed (an event bus, triggers, shared reads) are under Alternatives considered.

## Decision

**A count service in Go holds the last value of each count and returns it at once. The library store does not describe its changes; each write marks the coarse areas it changed, after its transaction commits. When an area is marked, the counts that depend on it are counted again once, in the background, after the burst settles, and the UI gets the new values in one event. Counts are always counted by SQL, never worked out from events, so they cannot drift; they are at most about one recount behind.**

### 1. Areas

An area is a part of `library.db` that a held count is read from. A write marks an area only when it can change a count of that area.

| Area          | What changes it                                                                                                                                                                                  | Writes that mark it                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
|---------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `files`       | Which files count: a file added, back, missing, gone, deleted, moved, set aside, purged, or its hidden mark changed; a folder joining or leaving the library, excluded, hidden, moved or missing | `UpsertScan` (when a file is new or back, or its hidden mark changed), `MarkMissing`, `RemoveMissing`, `MarkDeleted`, `MoveFile`, `SetFileAside`, `MoveDir`, `SetLibrary`, `SetExcluded`, `SetDirHidden`, `MarkDirsMissing`, `MarkGone`, `PruneVisited`, `ClaimNew`, `AttachFile`, `ResolveIdentityChoice`, `PurgeDeleted`, `SetDirsNsfw`, `SetKindByExtension`, `SetFoundGroups`, `GroupFiles`, `Ungroup`; `SetState`, `TakeOff`, `SettleTags` and `MergeTags` when they put the tag NSFW on a file or take it off |
| `tags`        | Confirmed and rejected tags on files; a tag merged or deleted                                                                                                                                    | `SetState`, `TakeOff`, `SettleTags`, `MergeTags`, `DeleteTag`, `DeleteEmptyTags`, `AutoTag`, `TakeBackAutoRun`                                                                                                                                                                                                                                                                                                                                                                                                      |
| `suggestions` | Suggested tags on files                                                                                                                                                                          | `SaveMerges`, `SetState` and `TakeOff` (a suggestion confirmed or rejected by hand), `SettleTags`, `MergeTags`, `DeleteTag`, `AutoTag`, `TakeBackAutoRun`                                                                                                                                                                                                                                                                                                                                                           |
| `review`      | Review items                                                                                                                                                                                     | `SaveMerges`, `SettleTags`, `ResolveReview`, `PutRecheck`, `ResolveRecheck`, `MergeTags`, `DeleteTag`                                                                                                                                                                                                                                                                                                                                                                                                               |
| `sites`       | The site read of each file, and the sources linked to it (a view of a site lists the files of its sources)                                                                                       | `SaveSourceRead`, `ResetSourceReads`, `LinkSource`                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `batches`     | Batches and their files                                                                                                                                                                          | `SaveBatches`, `CreateBatch`, `LabelBatch`                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| `rules`       | The classifier's rules. No count reads it: the classifier holds its rules in memory and reads them again when it is marked (0047 §8). Not part of `AreaAll`                                      | `PutClassifierRule`, `DeleteClassifierRule`                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `sequences`   | Sequences, their steps and the owner's answers about them ([0061](0061-sequences-and-metadata-files.md)). No held count reads it: `CountSequences` is asked when it is needed                    | `MakeSequence`, `SetSequenceSteps`, `RenameSequence`, `ConfirmSequence`, `RejectSequence`, `NotStep`, `SaveFoundSequences`, `AddSequenceNots`                                                                                                                                                                                                                                                                                                                                                                       |

- **A write that touches many tables marks every area**: `UndoStep`, `RedoStep`, `ImportFiles`, `MergeDuplicate` (the removed copy's tags, items, sources, site read and batch move to the copy kept). They are rare.
- **Writes that mark nothing**: probes, notes, turns, hashes, visits, evidence, markers, jobs, the sent log, settings, pins, collections, views, models, routing, the census, look-alikes, the search index, the undo log's own rows, origins and sources (`PutSource`; `LinkSource` marks `sites`), duplicate answers, `NewStep`, `MarkMergeDue*`, `SetIgnored` (an ignored name changes the review items only when the merge saves them), `PutTag`, `PutAlias` and the other edits of names (a new tag has no uses).
- **A method that only sometimes changes what counts marks when it did** (`UpsertScan` marks `files` when it inserted a file, cleared `missing` or `deleted_at`, or changed `hidden`, not for a new size or time; `PruneVisited` when a part removed files). When it cannot tell cheaply, it marks.

### 2. The marks are part of the `Library` contract

```go
// Area is a part of library.db that counts are read from (ADR 0051).
type Area uint8

const (
	AreaFiles Area = 1 << iota
	AreaTags
	AreaSuggestions
	AreaReview
	AreaSites
	AreaBatches
	AreaSequences // sequences, their steps and the owner's answers
	AreaRules     // the classifier's rules; no count reads it
	AreaAll = AreaFiles | AreaTags | AreaSuggestions | AreaReview | AreaSites | AreaBatches | AreaSequences
)

// Change is one committed write: the areas it changed, and its place in
// the order of the library's writes since it was opened.
type Change struct {
	Seq   uint64
	Areas Area
}

// ChangeStore tells which areas each write changed (ADR 0051).
type ChangeStore interface {
	// OnChange sets the function told of each write after it commits; a
	// write that fails or is rolled back tells nothing. It is called on
	// the writer's goroutine, outside the store's transactions and locks;
	// it must not block or call the store.
	OnChange(fn func(Change))
	// LastMarked is the Seq of the last write told that marked any of the
	// areas, 0 when none has since the library opened.
	LastMarked(areas Area) uint64
}
```

`Library` embeds `ChangeStore`. Each store implements it in the same change, as every store method is:

- **Both stores** share `internal/library/changes`: the `Teller` holds the function, the sequence and the last `Seq` of each area (`LastMarked`, for a cache in the app that is not a count: the classifier's rules) (a counter of the open `Library`, not stored), and a write method defers `Told(areas, &err)` on its named error as its first statement. It runs after the method returns: after `RunInTx` returned and its locks were released, so a rollback or a failed `COMMIT` tells nothing; a single statement outside a transaction tells after its `Exec` succeeds. A method that learns its areas as it writes (`UpsertScan`, `PruneVisited` in memory) defers `ToldAs(&areas, &err)` and fills `areas` in its transaction. A method that commits in parts (`PruneVisited`, `ResolveRecheck` on SQLite) tells each part as it commits, so a part written before a later one fails is still told. A method that only calls another write (`MarkMissing`, `MarkDirsMissing` call `MarkGone`) is told by it.
- **`memlib`**: defers before taking its lock, so it tells after the change is whole and the lock released, only when it returns nil.
- **`Seq`** is taken when the write is told, after its commit, so a recount that starts after the service saw `Seq` S reads every write numbered S or lower.
- **`libtest`** runs on both (§6); the areas each count is read from are constants beside `Area` in `contracts` (`ReviewCountAreas`, `SiteCountAreas`, `TagUseAreas`, `SuggestedAreas`, `InViewAreas(q)`), read by the tests and the service alike.

### 3. The count service

`internal/app/counts/counts.go`, one `Counts` on the `Core`. It is the only caller of the counting store methods it holds; services read through it.

- **One held value per count**, written once with type parameters (`heldCount[K comparable, V any]`, `countheld.go`): the value, the `Seq` its recount started after (`asOf`), whether an area it depends on was marked since, and the recount running.
- **A read returns the held value at once**, with its `asOf`. A read when nothing is held yet (the start, a new key) waits for the recount, and every read that comes meanwhile shares it: one store call however many ask.
- **On a mark**, the counts depending on the marked areas are due. They are counted again when no mark has come for the **settle time** (200 ms), and at the latest **1 s** after the first mark of a burst, so a merge that marks every chunk still gets its counts once a second.
- **One recount at a time.** One goroutine counts the due counts one after another, in the order of §5. A mark during a recount makes its count due again; it runs once more after the current one, never two at once. Each recount reads in one read transaction, so the parts of a count (the review's kinds, its files) are of one moment.
- **When values change, one event.** `counts.changed` carries the new values of the small counts and says which large ones changed (§4). A recount that gives the value held sends nothing, and neither does a first value: the screens read it.
- **The start**: when the library opens (`Counts.Start` at the shell's start; the first read starts the service when nothing did), every held count is counted once in the background, in the order of §5 (about 0.8 s on 150,000 files). A read before the first value waits for it. Until it comes the screens show what they have: the review counts are zeros (`review.ts`, `none`) and the sidebar shows no "To review"; the sites are an empty list and the sidebar shows none; the tag field has no tags yet. No placeholder is added.
- **The stop**: `Core.Stop` stops the service before the databases close; a recount running is cancelled through its context.
- **One read transaction**: the review counts are read in one read-only transaction (`readTx` in `sqlitelib`), so their parts agree with each other and with the sequence the round started after.
- **Values the app adds**: the review counts' `Waiting` (the names waiting for the census) is a stored setting, read at each read and each send at no cost; the census, after writing it, asks the service to send the review counts again without a recount.

### 4. What the UI gets

`counts.changed` replaces `review.count`:

```go
const EvCountsChanged = "counts.changed" // CountsChanged

// CountsChanged is the counts that changed in one recount round (ADR 0051).
type CountsChanged struct {
	Rev
	AsOf      int64         `json:"asOf"`      // the library's write sequence the counts include
	Review    *ReviewCount  `json:"review"`    // nil when unchanged
	Sites     []SiteCount   `json:"sites"`     // nil when unchanged
	TagUses   bool          `json:"tagUses"`   // the tag list's uses changed: read Tags again
	Suggested bool          `json:"suggested"` // the tag manager's suggested uses changed
	InView    bool          `json:"inView"`    // a held "Tags in this view" changed: read the one shown again
}
```

- **Small counts come with their values**: the review counts and the sites (tens of rows). **Large ones are named**: the tag list (some 3,000 tags), the suggested uses and "Tags in this view"; the screen reads them again, and the read returns the held value at once.
- **Events that served only counts stop reading counts**:
  - `review.count` is gone. The sidebar and the review tab take `review` from `counts.changed`; the review tab takes the counts but does not read its lists again for them: they hold still while the owner works and are read at the next answer, group, kind or find; when the count of the kind shown has grown past what it was as the list was read and has held still for 5 seconds, a banner says how many arrived, with "Show them" to read the list again (board 4), the files new to the group shown coming in as in a fresh list of its kind (a suggestion's ticked) and those the owner unticked staying unticked; and a `tags.changed` of a file shown only takes out the files that left the group; the viewer's suggestions panel reads its file again on the same.
  - `tags.changed` stays for what it names (the files' rows, the viewer, the suggestions panel, a tag filter, and "Tags in this view", which for a held view returns the held value at once and for any other is counted as before), but no longer has the UI read the vocabulary or the tag manager (except with `reset`, sent after the tag manager renamed, merged or deleted a tag: a change of names that marks no count), "Tags in this view" or the tag manager: those follow `tagUses`, `inView` and `suggested`. This is the Go review's "confirmed tags changed": the merge marks `suggestions` and `review`, never `tags`, so a merge pass never has the tag list read again.
  - `sources.changed` stays for the batches and a view across the library; the sites come in `counts.changed`, and a read of them under way when they come is not taken.
  - Nothing sends the review counts after an answer, a recheck, an undo or a merge pass: the store's marks do that work. The census sends them without a recount (§3).
- **The missed event check** (0019 §2) checks `counts.changed` in place of `review.count`; a gap reads the held counts again, which costs nothing.
- **Where staleness would be seen, the screen moves its own number at once and the recount confirms it.** An answer in the review screen lowers the kind's count and the total by what it answered (the rows of a suggestion group, the items of an unsure or conflict group, one new name when every file of its group is answered); `files` waits for the recount. The answer methods of `ReviewAPI` return the write's sequence (`Counts.Answered` after the store call); `CreateTags` and `MapToNewTag` keep the tag they return, and the UI calls `ReviewAPI.Seq` after them. The service sends the review counts on the first round as of an answer even when they equal those sent last, or the screen would keep its own number until the next change; the review screen keeps its own numbers until a `counts.changed` with `asOf` at or past it, so a recount that started before the answer cannot put the old number back. The same holds for the review tab's kind counts and the sidebar's "To review" (`frontend/src/reviewcounts.ts`).

### 5. Which counts move, in order

| Order | Count                             | Depends on                                                                                                                                 | Held as                                           |
|-------|-----------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------------|
| 1     | Review counts                     | `files`, `suggestions`, `review`, `sites` (the new names from sites)                                                                       | one value                                         |
| 2     | Site counts                       | `files`, `sites`                                                                                                                           | one list                                          |
| 3     | Tag uses of the tag list          | `files`, `tags`                                                                                                                            | one map per "show hidden" and NSFW choice (two at most) |
| 4     | Tags in this view                 | `files`, `tags`, `suggestions`, `review` (its Not sure items count as suggested), and `sites` or `batches` for a view of a site or a batch | one map per view, for the views read last (below) |
| 5     | Suggested uses of the tag manager | `files`, `suggestions`                                                                                                                     | one map                                           |

- **A count is held for the files the settings show**, files marked NSFW or not ([0079](0079-files-and-folders-marked-nsfw.md)): when that switch changes, every count but Tags in this view is counted again at once (`Counts.Switched`), and a view is counted at its next read, its query being another key.
- **Tags in this view** is held only for views whose query reads nothing outside the areas: the whole library, a folder with or without its subfolders, a site, a batch (`heldView` in `internal/app/counts/countsview.go`: the query without its order, written out as JSON, is the key; `Query.NarrowedBy` says what narrows a query, and a test asks it of every field). With sequences folded the view is read from `sequences` too. A view with a search (words, colours, sizes, sequences), a collection or any other filter is counted at each read; those are narrow and cheap (8 ms for a site). It is held for the four views read last. On a mark the view read most recently is counted again at once; the others are marked stale, and their next read returns the held value and counts it again behind it.
- **Not moved**: the batches of the sidebar (11 ms since board 52), the folders' file counts, the answered files of the tagger comparison (read on opening it), the Queue's job counts, and the duplicates' groups (about 250 ms, a list worked out in Go; its own change). **The whole-library listing** is not a count but a list of 150,000 IDs for one query and order; holding it is a separate decision.

### 6. Tests

On both stores (`libtest`), unless named:

- **Each write marks its areas**: a table of every write method with the areas it must mark; the test calls each and checks the areas told include them.
- **A write that fails tells nothing**: `SettleTags` whose last decision names an unknown tag (`ErrNoRow`): the store is as before and nothing was told. On `sqlitelib`, also a `COMMIT` that fails: a query hook cancels the write's context after its last statement, so every statement worked and the `COMMIT` is refused.
- **Every method is in the table or the reads**: a test walks the methods of `contracts.Library` by reflection and fails on one in neither list, so a new write cannot skip marking.
- **No count changes without a mark it depends on**: a seeded sequence of writes from the table; after each, every held count is read straight from the store, and a count that changed must have had an area of its own marked. This catches a missing mark and a wrong dependency in §5.
- **The service** (`internal/app`, on `memlib` with a clock of the test's):
  - a burst of a hundred marks in 50 ms causes one recount of each count due, and a merge marking every 100 ms for 5 s causes one recount a second;
  - a mark during a recount causes exactly one more, after it;
  - ten reads before the first value cause one store call, and all get its value;
  - **a count is never returned stale after its recount finished**: after a write with sequence S and a recount that started after S, every read returns a value with `asOf` ≥ S, equal to the store's own count;
  - an unchanged value sends no event; a changed one sends one, with only what changed;
  - stopping cancels a running recount and sends nothing after.
- **The UI** (Vitest): the review screen's own number stays until an event with `asOf` at or past its answer's sequence, and an older event does not put the old number back.

## Settled with the owner

- A burst is counted again 200 ms after its last mark, and at the latest 1 s after its first (§3).
- The counts move in the order of §5.
- No screen shows that a count is being recounted.
- No periodic recount: every count is counted by SQL in full, the tests of §6 catch a write that does not mark, and every count is counted afresh at each start.

## Alternatives considered

- **Semantic events from the store, counts kept by applying them** (the owner's first idea: file added or removed, tag state changed, review answered; a periodic recount and a drift test as safety nets). Not chosen for now: every write method would have to know the state before and after in both stores (was the file counted before it went missing, was the row suggested before it was confirmed); every future write would have to emit the right events, and a wrong one leaves a wrong number rather than an old one; distinct counts (new names by key, waiting files) need a count per key or per file; and it copies by hand what SQL already knows. The area marks are its first step: if a count ever needs to be exact at once, the events can be added on top of the marks for that count alone.
- **Triggers keeping count tables** (`review_totals`, `site_totals`, `tag_totals`, the Go review's first proposal). Not chosen: every write of `file_tags`, `review_items` and `source_reads` pays for the triggers, the merge's writes the most; a file's state or folder changing moves many totals at once, so those writes would recount in full anyway; distinct counts need a table per key; it needs a migration; and a wrong trigger gives wrong numbers until a full recount, with nothing to say they are wrong.
- **Only sharing reads that run at the same time** (the Go review's second proposal), with no held value. Not chosen alone: ten events cost two reads instead of ten, but the first reader still waits the whole count, after every answer. It is part of §3: a read with nothing held shares the recount running.
- **More indexes, or a covering index of the files' state**: tried (measured targets); the counts are spent stepping 150,000 rows, not finding them.

## Consequences

- Reading a count costs nothing after the first; an answer in the review screen returns after its write, not after its write and a count.
- A burst of events costs one recount of each count it touches, on one goroutine in the background, not a read per screen per event.
- A count shown can be up to about 1.5 s old, except where the screen moved it itself.
- Every write method of the library names the areas it changes; a new write method is not done until it is in the table of §6, as a new store method is not done until both stores have it.
- `counts.changed`, which carries values, replaces `review.count`; 0019 §2 ("events say what changed, not carry it") gets this as a stated exception, as `review.count` was one already.
- The answers of `ReviewAPI` return the write's sequence.
