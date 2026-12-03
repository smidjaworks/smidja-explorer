# 0052: Import from a folder, and copy files from subfolders

Status: Accepted (the owner, 2026-12-01), with every point under "Agreed with the owner" on boards 54 and 55 as proposed. Builds on [0050](0050-one-gateway-for-file-operations.md) §9, [0046](0046-phase-3b-views-undo-export-and-update-path.md) §3, [0033](0033-deleting-is-an-option-with-guards.md), [0034](0034-tags-added-by-hand.md) and [0049](0049-tag-identity-aliases-and-relations.md). Drawn on boards 54 and 55 of the [design canvas](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M).

## Context

ADR 0050 §9 names two features that copy many of the owner's files at once: **import from a folder** (a folder of pictures copied into a library folder, keeping its subfolders, skipping what the library folder already has) and **explode** (every file of a folder's subfolders copied into the folder). Both read first and copy second, both may meet a name already taken, and both must be undone as one step. The transfer engine (board 23) already copies one file at a time with the clash question, progress, Cancel and the list of failures.

## Decision

**Both are a look through `Files` that makes a plan, then one transfer of `Kind` `import` or `copyup` through the transfer engine, with a `To` for every file, as one step of undo whose undo is the undo of a copy.**

### 1. The transfer engine takes both

- `transfer.Request` gains `Kind` (`""`, `copyup`, `import`), `Dirs` (the folders made first, parents first, each a step of its own so undo removes them once empty), `Ahead` (the answer for a taken name chosen before the copy: Skip or Keep both; Replace is only ever asked) and `Args` (kept with the step: the number of subfolders, the folder imported from).
- Two files of the pass that would land under one name count as a clash, as a file already there does: the second is asked about, or numbered by Keep both. The clash question names the folder the file lands in (`TransferClash.dirName`), which for these kinds is not always `Dest`.
- `transfer.Library` gains `Arrived`, told of each file as it lands, and `Held`, asked between files: a transfer held waits and says why (`State.Held`), as the export and import of 0046 do. Only an import is held, by the pause and the governor; a copy the owner made by hand is not.
- The step's action is `file.copyup` or `file.import`; its undo is `turnCopy`: the copies to the recycle bin with deleting switched on, a copy changed since left and counted, the folders made removed once empty. The UI says the result as for any copy; it asks first before the undo of an import (board 54, panel 12).

### 2. Copy files from subfolders (board 55)

- `FileOpsAPI.CopyUpPlan(folder)` walks the subfolders at every level through `Files.Walk`, leaving out excluded subfolders (counted), hidden files while they are not shown, and links. It reads the MD5 only of files whose size one in the folder, or one before them in the pass, has: those that match are the same file and skipped without asking. The files go in the order of their subfolder's path, then their name, so Keep both numbers the same way each time. Its progress is `copyup.progress`; `StopCopyUpPlan` ends it.
- `FileOpsAPI.CopyUp(plan, taken)` starts the transfer, `taken` being `ask`, `keep_both` or `skip`. A plan is kept until the next look, and refused (`plan_gone`) after.
- The actor is `job.transfer` for the look and the copy, as any copy the owner starts.

### 3. Import from a folder (board 54)

- `FolderImportAPI.Levels(from)` reads the names of From's subfolders by level and the kinds chosen last for this From (stored in `library.db`'s settings, `folderImportKinds`, by the path's key). The levels start as Not a tag and the checkbox off (Q6).
- `Plan(options)` checks the places: both full paths and folders, Into inside a library folder (`import_into_outside`), From neither inside Into nor holding it (`import_from_into`). Then the look, on the core's background work, one at a time (`import_busy`): `Walk` From (hidden files only while shown, Q10); the MD5 of every file, held by the pause and the governor; then the wait until the library folder imported into has its MD5s, as the import of an export waits (phase `waiting`); then the plan: a file whose size and MD5 the library folder has is `Same` (Q3: that library folder, not every one), a file identical to one before it in From is a twin and skipped; the subfolder names by level and what each becomes; the folders to make and the free space.
- A name becomes the tag of the level's kind with that name or other name; a new name a new tag of the kind, made by the identity rules of 0049, never as an other name; a name that a tag of another kind has, as its name or other name, waits for the owner's answer (`other_kind`), and Start refuses while one does (`import_unanswered`). Each name's menu has Not a tag, the tag of the level's kind, the tag that has the name, and another tag typed as in the tag field (Q7).
- `Start(plan, importSame, answers, batchLabel)` makes the new tags (they stay after an undo, unused, Q8), then starts the transfer with the folders to make first, From becoming a folder in Into (Q2). As each folder's files land they are listed and tagged with the tags for every file and those of their subfolder names, as confirmed tags by hand (0034) with no step of their own: the step of the copy takes them with the copies. A stopped import leaves its copies tagged. Each copy is kept in `library.db` with the tags it gets as it lands (`import_taggings`: path and tag, `PutImportTaggings`) and forgotten once its folder is tagged, so the app stopped before then (a crash, a kill) leaves them listed: at the next start `Core.TagLeftCopies` lists each of their folders and puts the tags on, as the import would have, with no step of undo; a copy gone since is forgotten, one whose folder cannot be listed is kept for the start after. Only the copies are kept, not the plan: the files not yet copied are copied by running the import again, which finds the copies made already in the library folder. The batch label is not put on copies tagged this way. The batches the copies make are labelled with `batchLabel`, "Imported from gallery-dl" in the owner's language (Q9).
- With Ask me the files already there are asked about once, with the whole list, before the preview (Q4). The files skipped as already there do not get the import's tags; their list offers "Add the tags to these too", one more step of undo (`import.tagSkipped`, Q5), and "Save the list as a text file" through `Files.CreateNew`, its save dialog starting in the folder the last list was saved to, else `Documents` ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §5).
- One event, `folderimport.progress`, carries the import's phase (`looking`, `waiting`, `ready`, `copying`, `done`, `stopped`, `failed`), its counts, the plan and the result; the copy's own progress, clash question and failures are the transfer's.
- The actor is `job.import` for the look, the copy and the tags; "Save the list" is the owner's `ui.save-list`.

Proposed, not agreed yet (the owner's feedback of 2026-12-03, board 90: the import is hard to find): one name, "Import a folder here, with tags…", and more ways in, all in the library only: Import… after New folder in a library folder's toolbar, every folder menu of the library and the open folder's empty part, the sidebar's Library folders menu, a folder dropped from Windows Explorer on a library folder, the empty folder's button, and Ctrl+I.

### 4. Limits

- Redo of an import copies again, and each copy takes back its row at its path, with its tags, as a file put back from the recycle bin does: the undo keeps the rows, hidden, for as long as the step is kept ([0024](0024-deleted-and-missing-files.md), 30 days). So the tags come back with the one step, though they rode on no step of their own. A copy whose name was taken meanwhile is left, with its tags on the hidden row.
- The import's result is kept in `library.db` (`import_results`: the step's ID, the `FolderImportResult` as JSON with the path imported from and the library folder, when it was kept) with the step of undo the import made, and goes with that step: when the step is pruned (30 days, the newest 50, [0046](0046-phase-3b-views-undo-export-and-update-path.md) §3) or dropped from the redo line, by the table's foreign key in SQLite and with the step in memory. "Add the tags to these too" writes it again with `taggedSkipped`. An import that made no step (nothing copied) keeps none. The history's `StepDTO.HasResult` says a step has one, and `FolderImportAPI.Result(step)` reads it (`step_unknown` once it is gone), so the result can be shown again after its dialog and toast are gone (board 63): from its History row, its toast and the pill, in the same dialog, with the pictures of the folder it made as it is now.

## Alternatives considered

- **Three events for the import** (`folderimport.progress`, `.asking`, `.done`), as board 54 first said: one event with a phase says the same with one listener and no ordering between them.
- **Tags as their own step**: two steps for one import, undone apart, which the owner did not want; the copies' undo sends the files and their tags to the bin together.
- **A move instead of a copy for explode**: refused in 0050 §9; the subfolders stay as they were.

## Consequences

- The transfer engine knows three kinds of copy; a new kind is a `Kind`, a step action and its undo.
- The look of an import reads every file of From once; a large From takes a while before the preview, said by the progress.
