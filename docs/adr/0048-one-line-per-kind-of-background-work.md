# 0048: One line per kind of background work

Status: Accepted. Drawn on board 6 of the design canvas ("Queue: every kind of background work") and agreed with the owner. Adds to [0021](0021-activity-aware-background-work.md) and [0047](0047-phase-4-fast-models.md) §12.

## Context

Until now the Queue showed the thumbnail backlog alone: `jobs.progress` carried one `JobStatus`, sent by the backlog itself, and the other background work (scans, sources, hashing, the models, the classifier, the merge, the census, the look-alike groups, the search index, the clean-up, the library check, the pruning) said nothing there, or only on its own screen. The owner could not see why a line did not move, what had just finished, or when it last ran.

## Decision

**Every kind of background work reports to one small board in `internal/app` (`JobBoard`), through a line of its own (`JobLine`); the board makes the Queue's lines, `jobs.progress` and Recent activity.**

- **Lines.** The board has a line for every kind, always, in the order of the Queue: scan, thumbnail, sources, hash, one describe line per model that holds a role (with its model and role), classify, merge, census, lookalike, search, cleanup, check, prune. Export, import, each model's download, a copy or move and the comparison of the taggers (held as heavy work) have a line only while they run. The kinds and states are `api.JobStatus`'s constants.
- **What a job says.** A job starts a pass when it has work, counts what it did (`Done` of `Total`, 0 when the total is not known without a scan), says what it does now when it has it at hand (the folder listed, the batch, the tags being fitted; nothing is read from disk for it), what is due (`Pending`), what is to be read again later (`Later`), and ends the pass as done, stopped or failed. A job that waits says for what: `more_tags`, `quiet`, `watching`, or `waits:<kind>`. The thumbnails and the describe lines are read from the job queue when the board sends them; `Failed` comes from the queue's failed jobs (thumbnails, and each model's describe jobs). The merge's due files are counted by `CountMergeDue` at the start of each pass.
- **Held and paused are the board's.** A working line is paused by the owner's pause of all work or of its own kind ([0021](0021-activity-aware-background-work.md), "The owner's pauses"; `Paused` says so per line, and the background state lists the kinds paused one by one), held with the pill's reason by any other hold of the background work, and a heavy line (describe, classify, lookalike) also by the governor's hold of heavy work. While image similarity has files to read, the classifier, the look-alike groups and a conditional tagger (the photo tagger) wait for it, unless they work. No job works out these states itself. The board also dates each line's held, paused or waiting state (`SinceMs`, "since 09:40" on a card, board 61): it keeps, per line, the state and its reason as it last read them and when it first read them so, keeps that time while both last (a paused line with nothing to do is still paused, so a pass that ends under a pause keeps its date), and starts again when either changes; working and idle lines have none. It is kept in memory and read at every `jobs.progress`, which every change of a line or of the background state brings within a second; after a restart it counts from the first read.
- **`jobs.progress`** carries every line, at most once a second; a change within the second is sent when it ends, so the last state always arrives. `describe.progress`, `search.index`, `library.scan` and `thumbs.cleanup` stay for their own screens.
- **Recent activity** is the last 20 passes that ended in this run, newest first, kept in memory only: kind, model, start and end, result, the reason of a stop, counts (files, failed, later, made). Each goes out with `jobs.activity` as it ends, and is written to the log, which keeps the history.
- **The last finish** of each line (`lastMs`) is kept in `library.db`'s settings (`jobs.last`), so "Last finished" survives a restart; the activity does not.
- **Failures** take a kind: `""` the thumbnails, `"all"` every kind, `"describe:<model>"` one model's; a describe failure says its kind that way. Retry takes the same kinds.
- The start-up window's work (the check before opening, database updates, moving the data folder) runs before the board exists and is not on it.

## Consequences

- A new kind of background work gets a line by asking the board for one and calling a few methods on it; a job built without a board (tests) reports to no one, since every method does nothing on nil.
- One reader of the Queue's state: the tray, About and the UI read the same lines.
- The lines read a little of `library.db` each time they are sent: the job counts of the thumbnails and of each model, at most once a second.
