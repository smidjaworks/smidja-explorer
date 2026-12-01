# 0046: Phase 3b: saved views, favourites and collections, undo, the export and the update path

Status: Accepted (the owner, 2026-11-30), with every point under "Agreed with the owner" as recommended. The design note phase 3b asks for ([phases](../phases.md#phase-3b-views-undo-and-export)). Drawn on boards 40 to 44 of the [design canvas](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M).

## Context

Phase 3 gives tags, the merge, review and search ([0045](0045-phase-3-merge-review-and-search.md)). What phase 3b builds on:

- **The schema** has `saved_views` (name, `name_key`, `query` as JSON, `position`), `collections` (name, `name_key`) and `collection_files` (collection, file, `added_at`) since the second migration, with no store methods ([0029](0029-bun-and-sql-migrations.md)). Undo and favourites have no table.
- **Pins** ([0041](0041-pinned-items-in-the-sidebar.md)) are shortcuts to places: a folder or a file, in the library or not, opened where it is. They are not a set of pictures.
- **A file's row is its identity**: renames and moves in the app keep it; a file moved outside comes back to its row by size and MD5 ([0043](0043-sources-batches-and-file-identity.md)); a row deleted in the app is hidden for 30 days, then purged; a missing row stays until the owner removes it ([0024](0024-deleted-and-missing-files.md)).
- **Deleting** is only a trip to the recycle bin, through `Files.Trash`, behind the switch in the settings ([0033](0033-deleting-is-an-option-with-guards.md)). `Platform` has no way to take a file back out of the bin.
- **There is no undo.** The tag manager asks before a merge or a delete ([0034](0034-tags-added-by-hand.md)); review asks before an answer over more than 100 files "until undo" (0045 §7); the delete toast names the bin.
- **The update path** is the migration in the start-up window with a copy of `library.db` made first and put back on failure (0029). Nothing checks a file that is damaged without a migration. The scheduled backup comes last in phase 7.
- **What cannot be made again** is the owner's work: confirmed and rejected tags, aliases, notes, labels, sources, collections, views ([0003](0003-sqlite-single-store.md)). Thumbnails, vectors, evidence from the files and suggestions can be.

## Decision

### 1. Saved views

**A saved view is a search the owner named: it fills itself.**

- **What it stores**, as JSON in `saved_views.query` (`SavedQuery`, its own type, not `contracts.Query`):

| Part | Holds |
|---|---|
| `text` | The search line in its syntax (0045 §8), chips included: `tag:portrait -tag:sketch site:pixiv armor*` |
| `scope` | `library`, or `folder` / `below` with the folder |
| `kinds` | The kinds the picker had on |
| `order` | The sort keys ([0035](0035-sorting-by-several-keys.md)), "Best match" among them |
| `view` | Grid, list or details, and the tile size |

  Not stored: the selection, the scroll, the expanded view's state outside the scope.
- **Tags are kept by name, in the text, not by ID.** A renamed tag is found by its old name, which became an alias; a merged one by its name, an alias of the tag kept. A deleted tag is named under the field as on board 37 ("No tag named …"), the view finds nothing for that term, and the view is not changed by the app. This answers 0034's note on a view naming a merged or deleted tag.
- **The folder** of a `folder` or `below` view is a row, as a pin's is: a new column `dir_id` (`ON DELETE SET NULL`) with the last known `path`, kept up to date by moves and renames in the app. A folder that is gone shows the view muted with "Not found", like a pin; its menu offers "Search the whole library instead".
- **Where it shows**: a section "Saved views" in the sidebar, under Pinned and Collections, in the owner's order, each with a search icon and its count, counted when the sidebar is drawn and after `tags.changed`, at most once a minute. Opening one fills the open tab with the folder, the search line, the scope strip, the sort and the view mode as saved; the tab's title is the view's name.
- **Saving**: "Save as a view" in the scope strip while a search is typed (board 37), and Ctrl+S. A dialog asks the name, with the text and scope shown below as they will be kept. Names are unique in any case (`name_key`).
- **Changing**: when the open view's search, scope or sort is changed, the strip shows "Save changes" and "Save as a new view". The view's menu: Open, Open in a new tab, Rename (F2), Move up and Move down, Delete. Delete is undone like any edit (section 3), so it does not ask.
- A view searches only the library's files, as search does; a folder outside the library cannot be a view's folder.

### 2. Favourites and collections

**A collection is a hand-picked set of files. Favourites is a collection the app makes, always there, first in the list.**

- **Pins, favourites and collections** do different things:

| | Pin | Favourites | Collection |
|---|---|---|---|
| Holds | One place: a folder or a file | Files | Files |
| Opens | The folder, or the file among its folder's files | A grid of its files, from every folder | The same |
| Made by | The owner, one at a time | The owner, a key on any file | The owner, named |
| A file in it | Stays where it is | Stays where it is, in any number of collections | The same |

  A file can be pinned and a favourite at once; neither changes the other.
- **Favourites** is a row of `collections` with `builtin = 'favourites'`: its name comes from the message catalogue, it cannot be renamed or deleted, and it sits first. Any other code a later phase needs is another value of `builtin`.
- **Ordered**: a collection keeps the owner's order (`collection_files.position`), shown with the sort key "Your order", its default; the other sort keys still apply and are kept per collection like a folder's ([0035](0035-sorting-by-several-keys.md)). In "Your order" files are dragged to a new place; a file added goes to the end.
- **A file in many collections**: any number; the viewer's panel lists them under "Collections" with a chip each (the cross takes it out of that one).
- **Which files**: any file the app has a row for, in the library or not, as tags are ([0034](0034-tags-added-by-hand.md)); a folder holding a file of a collection is not pruned. Only library files are followed when moved outside the app (0043), and only they are in the export with their MD5 (section 4).
- **Adding**: "Add to favourites" (key S, again to take it out) and "Add to a collection" in a file's menu, on the selection bar and in the viewer (a heart button in its bar, and the panel). Favourites is a heart, as on Pixiv: a toggle that says `aria-pressed`, outlined while out and filled while in. Each thumbnail in the grid has the heart in its bottom-right corner, outlined while the pointer is over the tile and always shown filled on a favourite; a click on it adds or takes out without selecting or opening the file, it is a button of its own reached from the focused tile, and S stays the key. "Add to a collection" opens a submenu of the collections, the last used first, with "New collection…" at the end. A drag of files onto a collection in the sidebar adds them. Each add is one step of undo and says so in a toast.
- **Removing**: "Remove from this collection" (Delete, in a collection's grid, when the open tab is the collection: never the file; the key's meaning there is named in the menu and in the key help) and the chip's cross in the viewer.
- **In the sidebar**: a section "Collections" under Pinned: Favourites, then the owner's collections in their order, each with its count. Its menu: Open, Open in a new tab, Rename (F2), Move up and Move down, Export this collection (section 4), Delete (the files are not touched; undone like an edit). "New collection" ends the section.
- **What happens to a file that goes**, following the row:

| Case | In the collection |
|---|---|
| Renamed or moved in the app | Stays, at its new path |
| Moved outside the app | Missing until its MD5 brings it back to its row (0043), then stays where it was in the order |
| Missing | Stays, its tile muted with "Missing"; "Look again" as in the missing files list ([0024](0024-deleted-and-missing-files.md)); counted apart ("64 · 2 missing") |
| Deleted in the app | Hidden, as everywhere; back with the row when restored from the bin or undone (section 3) |
| Purged after 30 days, or removed from the library by hand | Gone with the row (`ON DELETE CASCADE`) |
| Outside the library, its row dropped when its folder is listed without it | Gone with the row |

### 3. Undo and redo

**One step of undo is one action of the owner's, however many files it touched; it is kept in `library.db`, survives a restart, and goes back 50 steps or 30 days.**

- **What it covers**:

| Action | Undone by |
|---|---|
| Tags put on or taken off by hand, on one file or a selection ([0034](0034-tags-added-by-hand.md)) | The rows of `file_tags` as they were |
| Answers in review and in the viewer: confirm, reject, pick, "Confirm all", bulk answers over "All N" | The rows as they were; the files are marked due for the merge, which writes their suggestions and items again |
| New names: "Create the tag", "Another name for…" (the other name), "Not a tag", "Stop ignoring"; Check again | The tag, alias or ignored name removed or put back, and the files due |
| Tag manager: rename, kind, series, other names, description, merge, "Change the kind and merge", delete, "Delete them all", "Not the same", "This is a different tag", "It is the same" | Every row the change wrote or deleted, with their IDs, put back |
| Notes, a batch's label, a duplicate group's "Keep all", and one copy's "Keep" and "Not a duplicate" (board 51) | The value as it was |
| Removing copies of a duplicate (0043): the whole group's move, or one copy's "To the bin" | Each copy put back from the bin (`Files.Restore`), then, once one is back, the rows its fold wrote put back; redo moves them again and folds again |
| Collections and saved views: add, remove, reorder, rename, delete | The rows as they were |
| Rename of a file or folder in the app | Renamed back, if the old name is free and the file is as the app left it |
| Move in the app (board 23) | Each file moved back to where it was, by the same guards |
| Copy in the app | Each copy sent to the recycle bin, through `Files.Trash` and only while deleting is allowed |
| New folder | Removed, if it is still empty (`RemoveDirectory` refuses any other) |
| Move to the recycle bin | Each file put back from the bin to its old path (`Files.Restore`, new); the row is shown again as it was |
| Import of an export (section 4) | Every row it wrote, as one step |

- **What cannot be undone**, and is asked first as now, the dialog saying "This can't be undone":

| Action | Why |
|---|---|
| "Remove from the library" in the missing files list | The rows go with their evidence, by the owner's choice; nothing is left to put back |
| A copy or move that replaced a file | The replaced file is in the bin; the arriving one would have to go first |
| Settings, pins, folding, tabs | Not the owner's library; changed back the same way |
| Background work: the merge, the scan, the hasher, file identity attaching a file | Not the owner's action; the owner's answers on top of it are undone |

  Their toast has no Undo, and the history (below) lists the owner's ones with "Can't be undone" and why. They do not block the steps before them: Ctrl+Z passes over them, and an earlier step undone after one of them leaves out the rows it removed and says how many.
- **Linear, one line**: Ctrl+Z undoes the last step, Ctrl+Y (and Ctrl+Shift+Z) does it again. A new action after an undo drops the steps that could be done again. No step is undone out of order: "Undo to here" in the history undoes every step after it, newest first, and that step itself, one at a time; it stops at the first refused.
- **How it is stored**: a migration adds two tables.

| Table | Holds |
|---|---|
| `undo_steps` | One row per action: `id` (the order), `action` (a code: `tags.add`, `review.confirm`, `tag.merge`, `file.move`, ...), `args` (JSON: the names and counts the label needs), `state` (`open` while its action runs, `done`, `undone`, `blocked`), `undoable` (0 with the reason code when it cannot be), `files` (how many), `created_at`, `undone_at` |
| `undo_rows` | What one step changed, one row per row of a table it wrote: `step_id`, `ord`, `tbl`, `key` (JSON: the row's key), `before` and `after` (JSON: the row's columns, NULL for no row) |

  The store writes the step and its rows **in the transaction of the change**, so no change is kept without its undo. The rows are written by triggers on the tracked tables, which log while a third table, `undo_now`, holds the step being written: a store method that is a step takes the step's ID, sets `undo_now` in its transaction and clears it before the commit, so a cascade of a foreign key is logged too and no method lists its own rows. The rows of one key in one step fold into one (the first before, the last after); a row that ends as it began is dropped. `NewStep` makes the step `open`; it becomes `done` with its first row, and one left empty is dropped by the next step, or after an hour. Undo checks each row is still `after` and writes `before`, in one transaction; redo the reverse. A tagging of 500 files is one step of 500 rows (about 50 KB). Rows are generic over tables (`file_tags`, `tags`, `aliases`, `character_series`, `ignored_names`, `files.note`, `batches`, `batch_files`, `duplicate_answers`, `tag_not_duplicates`, `collections`, `collection_files`, `saved_views`), written by one helper in `sqlitelib` and one in `memlib`, with the shared tests in `libtest`. A file operation's step holds, per file, the row ID with its path before and after, the size and changed time it left, and the time of the change (rows of `tbl` `path`); the app turns them on disk, not the store. A suggestion (`file_tags` with state `suggested`) is the merge's: an undo that finds one rewritten by the merge since does not count it as changed.
- **When a row changed since**: a step of the library's rows is undone whole or not at all. The merge never writes a confirmed or rejected row, and every other writer of these tables is a step, so a conflict means a change outside the log (an import from an older build, a bug): the step is `blocked`, nothing changes, and the toast says "Couldn't undo: the tags changed since" with "Show the history". A file operation is undone file by file: one that changed on disk, was moved again outside the app or is no longer in the bin is left and counted: "Moved 480 of 500 files back. 20 had changed since" with "Show them". A step none of whose files could be turned stays as it was. A move back, and a move or copy done again, go through the transfer engine with its progress; a rename, a new folder, a copy undone and a move to the bin are turned at once. The folders a move made are left, empty, by its undo.
- **How far back**: the last 50 steps, and none older than 30 days, the time a deleted row is kept before the purge ([0024](0024-deleted-and-missing-files.md)), so a delete can be undone for as long as its row exists. Older steps are dropped with each new step and by the daily purge. A step whose files were purged or removed since is undone for the rest and says how many were gone.
- **After a restart** the steps are there; the toast is not. A file step is checked against the disk as any other undo.
- **`Files.Restore(path, after time.Time)`** is new: it finds in the bin of the path's volume the newest item with that original path deleted after the step's time, and puts it back through the shell's own "Restore" (the recycle bin folder's `undelete` verb), never by moving the bin's files by hand. A name taken at the old path refuses, as a rename does. The fake platform keeps what `Trash` took. It is the only way out of the bin, and only for a step the owner undoes.
- **Bulk answers stop asking**: the question over more than 100 files in review (0045 §7) goes, and so do the tag manager's questions before a merge or a delete (0034); each says "Undo" in its toast instead. The questions of section "cannot be undone" stay.
- **What the owner sees** (board 42):
  - a toast after each step, naming it ("Added "rim light" to 500 files") with Undo; after an undo, "Undid: added "rim light" to 500 files" with Redo;
  - "Undo …" and "Redo …" naming the step, at the top of the grid's menus (on a file and on the empty grid), in the viewer's menu and in the tag manager's, with their keys, greyed with "Nothing to undo";
  - a "History" tab, like Settings and the tag manager, opened from those menus ("Show history") and from Settings › Data: the steps newest first with when, what, how many files and their state, "Undo to here", and the ones that cannot be undone with why.
- **Keys**: Ctrl+Z, Ctrl+Y and Ctrl+Shift+Z go in the tabs' map of `keymap.ts`, so they work in the browser, the viewer, review, the tag manager and a collection. None of them is taken today. In a text field they are the field's own undo ([isTyping](../../frontend/src/keymap.ts)). The key help (board 13) lists them.
- Undo sends the events the change sent (`tags.changed`, `pins.changed`, a listing of the folders a file step touched) and `undo.changed`, which the menus and the history read; the counts follow through `counts.changed` (ADR 0051).

### 4. The export

**The export is one file per library, JSON Lines, written where the owner chooses, never into the library folders. It carries the owner's work, matched on another machine by MD5 and size.**

- **The shape**: `reflib-export-2026-11-30.jsonl`, UTF-8, one JSON value per line, so 150,000 files are read and written a line at a time:

| Line | Holds |
|---|---|
| The first | `{"format": "reflib-export", "version": 2, "app": "0.3.0", "exportedAt": …, "roots": [{"id": 1, "path": "D:\\Refs", "library": true, "files": …}], "counts": {…}}`; a root is a library folder, or, with `library: false`, the drive of files tagged outside them; `collection` names the collection exported alone |
| `tag` | An ID local to the file, kind, name, aliases, description, and a character's `series` as a list of IDs in the file (version 2); version 1's single `series` number and a `parent` are read as one series |
| `ignored`, `notSame` | The owner's ignored names; "Not the same" pairs of tags |
| `collection` | Name, or `builtin: "favourites"`; its order of files is in the file lines |
| `view` | Name, the saved query (section 1), its folder as a root and a path below it |
| `batch` | A local ID, site, label, folder as a root and a path |
| `file` | Root and path below it (`/` between parts), size, MD5, created and modified times, note, turn ([0042](0042-viewer-transforms.md)), tags as `[tagID, "confirmed" or "rejected"]`, collections as `[collectionID, position]`, batch, sources (site, post URL, author, caption, hashtags), recorded origin, duplicate answers by the other file's MD5 |

  Only files with something of the owner's are written: a tag confirmed or rejected, a note, a turn, a collection, a source, a batch label, an answer. At 150,000 files with tags, about 300 bytes a line: 45 MB.
- **Not in it**: suggestions, review items and evidence (made again from the files on the other machine), thumbnails, vectors, jobs, the undo log, settings and pins (they name this machine's paths and choices).
- **Versioning**: `version` is a whole number. A reader ignores fields it does not know, so a field added keeps the version; a change of meaning raises it. The app reads every version up to its own and refuses a newer one, naming it and the app's version, as for a newer database.
- **Where it is written**: a folder the owner picks (the system's folder dialog, then the name in the export's dialog), by default the folder of the last export or `Documents`, never a library folder or one inside it, and never over a file of the same name; through `Files.CreateNew` ([0050](0050-one-gateway-for-file-operations.md)), under a part name of its own given the export's name when whole and only if that name is still free, so no file there is emptied or replaced, and a stopped or failed export leaves nothing. The file lines are written first to a scratch file in the data folder, since the header before them counts what they name. The last export of the library (its path and time) is kept in the data folder (`last-export.json`), for Settings › Data and the start-up window. Writing a sidecar file beside each image is not done (open question 7): 150,000 new files in the owner's folders, listed and watched, and a `.json` beside an image is what the app reads as a sidecar ([0009](0009-source-capture.md)).
- **One collection** can be exported alone, from its menu: the same format, holding only its files and the tags they carry.
- **A damaged library can be exported**: the banner of a library opened anyway gains "Export now", and that export runs though the background work is paused (board 44).
- **It is a job**: the export and the import run in the queue, shown in the status pill and in their dialog with a Progress ("Writing 12,400 of 148,210 files"), held by the pause and the governor ([0021](0021-activity-aware-background-work.md)) like the other background work, with Stop (a stopped export leaves no file; a stopped import keeps what it wrote, as one step of undo). The rows are read 1,000 files at a time, each in its own read, so a long pause holds no transaction open.

### 5. The import, on another machine

- **Choosing the file**: the system's file dialog starts in the folder the last export was opened from while it is there, else the folder of the last export made, else `Documents` (the setting `dialogFolders`, by kind of dialog, kept in `library.db`). "Save the list" of the unmatched files starts the same way in the folder the last list was saved to, else `Documents`.
- **The roots first**: the dialog lists each root of the file with the folder it will be on this machine, the same path when it exists, otherwise to be chosen; a root may be left out. A chosen folder of a library root is made a library folder when it is not in one, and the import waits for its listing and for the hasher to read the MD5 of its files ([0043](0043-sources-batches-and-file-identity.md)), saying so in the progress; after a minute in which no MD5 was read it matches all the same (a file the worker cannot read gets none).
- **Two passes**: the file is read once to match every file line, then again to write what the matched ones carry, 1,000 files at a time, all in the one step of undo.
- **Matching a file**:
  1. size and MD5 the same: the file is matched; among several with them, one not matched already, then the one at the same path below the root, then the only one of the same name, then none (listed as "Several copies" with the files not found; choosing among them is left to a later version);
  2. no MD5 in the export (a file over 1 GiB never hashed): the same path below the root, the same size and modified time;
  3. otherwise not matched. A file at the same path with another MD5 is "Changed", not matched.
- **A merge, never a replace**: the import adds and never removes or overrides what this library holds. A tag confirmed or rejected here keeps its state; an empty note takes the export's, a different one is kept and counted; collections and views are matched by name (a view or collection of the same name with other content is imported as "name (imported)"; Favourites is Favourites); batches by site, label and start time, made when missing; tags by kind and name key, made when missing; an other name is added only when its tag here has the export's kind and its text is the name of no tag of another kind here (a person's and an artist's of one name excepted) and no other tag's other name, and the others are counted and listed as skipped ([0049](0049-tag-identity-aliases-and-relations.md) §3). Suggestions on matched files are replaced by the owner's states as any confirm does, and the files are due for the merge. A replace, emptying the library first, is the backup's restore of phase 7.
- **The result**: "148,210 files matched. 312 not found, 4 changed, 2 with several copies", with "Show the files not found", a list with their path, size and what they carried, which can be saved as a text file. The unmatched lines are kept in the data folder (`import-<time>-unmatched.jsonl`, an export in the same format whose header says `rest: true`, its roots the folders chosen), and "Look again" imports it later, when the files arrive.
- **One step of undo**: an import is one step ("Imported tags and notes for 148,210 files"), however large. Its undo takes back the tags, aliases, notes, collections, views, batch labels and membership and the answers it wrote; the batches, sources, recorded origins and turns it added stay, as they are not in the undo log, and so do the library folders it added.

### 6. The update path and the integrity check

- **At start**, before the main window, the app already reads each file's schema state (0029). It adds:
  - **`PRAGMA quick_check` on `library.db`** in the start-up window, on a read connection, after an app update (a version other than the one in the setting `app.lastVersion`; a library with none recorded counts as updated, and so does one with a schema update due) and after a start that follows an unclean end. At other starts it runs in the background a minute after start, on a read connection, and reports by a banner; a start whose window checked the file in the last ten minutes leaves it out.
  - **The running marker** is `session.json` in the data folder: the copy that runs writes its process ID there once it holds the single instance, and a clean end writes 0. The app deletes no file, so the marker is cleared in the file, not by taking the file away. A process ID left behind whose process no longer runs is an unclean end; one that still runs is the copy that takes this start over, and nothing is checked. A record that does not parse is an unclean end. The same file keeps what the window decided (the file is damaged; opened anyway; replaced by a copy) and the last check, for Settings.
  - **How far the check is** is the bytes the start-up window's process has read, from the system (`Platform.ProcessReadBytes`), against the size of the file and its journal: the quick check reads the file about once. The full check runs table by table and says how many of them are done.
  - **Before a migration**, the check runs on `library.db` first; a damaged file is not migrated. **After a migration**, `PRAGMA foreign_key_check` and `quick_check` run on it before the app starts; a failure there is a failed update, and the copy is put back (0029).
  - **`thumbs.db` and `vectors.db`** are not checked at start; they can be made again ([0031](0031-stores-for-thumbnails-and-vectors.md)). A read of either that SQLite reports as corrupt sets the file aside (`thumbs.db.damaged-<time>`) and starts an empty one, with a toast and the thumbnails made again in the background.
  - `PRAGMA integrity_check`, the full check, runs on request: "Check the library" in Settings › About and diagnostics, as a job with progress, on a read connection.
- **On a failed check of `library.db`**, the start-up window (board 44) says so, names the file and the first problem found, and offers, never deleting anything:
  1. **Use the copy saved before the last update**, when one exists: the newest `library.db.before-migration-*.bak` that passes the quick check itself, with its date and that changes made since are lost; the damaged file is set aside as `library.db.damaged-<time>` with its `-wal` and `-shm`, a second later when that name is taken, and the copies stay. The next start checks the copy and updates it as any start after an update, and a toast says which copy is in use;
  2. **Start a new library and import an export**, when the owner has one (section 5); the damaged file is set aside the same way, `session.json` keeps the export's path, and the new library opens the import's dialog for it once. With no export, "Start a new library" starts an empty one and the window says the damaged file stays in the data folder;
  3. **Open it anyway**, not the default, and not offered when a schema update is due (a damaged file is never updated, and this version cannot open it unchanged): the app runs, with a banner over every tab that stays, and the background work paused; the start after that shows the window again;
  4. **Quit**, with "Open the log folder" beside it.
- **A failed check marks the file damaged** in `session.json`, so every start checks it in the window until the owner has chosen. A check that fails in the background does the same, and pauses the background work for the rest of the run.
- **Once backups exist** (phase 7), the first offer is the newest backup that passes the check, with its date; the copy before an update and the export stay as the next offers. The restore reuses this window.
- **Until then**, the safety net is the copies before a migration, the export, and a hint in Settings › Data that the export is the only copy of the owner's work outside the data folder, with the date of the last one.

## Agreed with the owner

Each as recommended. The design system gains a pressed state for Button (the favourites heart, with the icon `heart-filled`), a corner control for GridTile (the heart on each thumbnail) and a submenu for Menu ("Add to a collection") before the UI is built; Toast keeps one action. Favourites is a heart, not a star.


1. **Saved views keep the search line, with tags by name**, not tag IDs. Recommended: a merge or a rename keeps the view working through aliases, and the line is what the owner typed.
2. **Favourites is a built-in collection**, not a mark on the file or a pin. Recommended: one table, one grid, one export path, and pins stay places.
3. **Collections keep the owner's order** ("Your order", by drag), the other sorts still offered. Recommended: a collection for a project is often a sequence; an unordered set is the same with another sort.
4. **Collections take any file, as tags do**, not only library files. Recommended: the same rule as tags (0034); the limit is said plainly: outside the library a moved file is not followed.
5. **Undo goes back 50 steps or 30 days and survives a restart.** Recommended: the 30 days match the purge, so a delete is undoable while its row exists; a step costs a few kilobytes per hundred files.
6. **Undo is linear, with "Undo to here"**, not undoing any step out of order (as board 24 sketched). Recommended: a step out of order can meet rows a later step changed; linear is what Ctrl+Z means everywhere.
7. **One export file per library, written where the owner picks; no sidecar beside each image.** Recommended: it restores a library in one file; sidecars would write 150,000 files into the owner's folders and be read back as evidence. **This changes [0009](0009-source-capture.md)'s line "a sidecar JSON per image is available as an export"**, which is edited once this is agreed; a per-image sidecar, with a name the reader skips (`.reflib.json`), can follow if asked.
8. **Import is a merge that never overrides this library**, and is one step of undo. Recommended: the usual case is a fresh machine, where a merge and a replace are the same; on a library in use, a merge cannot lose work.
9. **The bulk questions go**: review's over 100 files and the tag manager's before a merge or delete, replaced by Undo in the toast. Recommended: they were there "until undo"; the questions of actions that cannot be undone stay.
10. **Undoing a copy sends the copies to the recycle bin, only while deleting is allowed**; otherwise it cannot be undone. Recommended: it is still a delete of files in the owner's folders, so the switch of 0033 rules it.
11. **`Files.Restore` through the shell's own Restore of the recycle bin.** Recommended: the shell writes the bin's bookkeeping; moving its files by hand would need a delete the linter forbids.
12. **The quick check runs in the start-up window after an update or an unclean end, otherwise in the background.** Recommended: a start stays fast; the check is where it matters. Its time on the owner's library is measured only when the owner asks ([0039](0039-measuring-performance-on-request.md)).
13. **S adds to favourites** in the browser and the viewer (free in both maps today), and Ctrl+S saves a view. Recommended: one letter, as T is for tags; Ctrl+D stays the pin's.
14. **History as a tab of its own**, opened from the menus and Settings › Data, rather than a section of Settings. Recommended: it is read while working, beside the folder, like the queue.

## Alternatives considered

- **Favourites as a column of `files`, or a pin**: a second mechanism for the same thing as a collection, or a place where a set is meant.
- **Views storing `contracts.Query` with tag IDs**: breaks on a merge or delete (0034); IDs mean nothing in an export.
- **An undo log of commands with hand-written inverses per action**: every action needs its own inverse and its own test; rows before and after are generic over the tables and written by the store in the same transaction.
- **Undo in memory only**: lost on a restart, and the 500-file step would hold its rows in the UI.
- **A copy of `library.db` as the export**: binds the other machine to the same paths and schema, and carries what can be made again.
- **Per-image sidecars as the export**: see question 7.
- **`integrity_check` at every start**: minutes on a large file with a full-text index; `quick_check` finds damaged pages and is enough to refuse a migration.

## Consequences

- **Migrations** in `internal/library/sqlitelib/migrations`: `saved_views` gains `dir_id` (`ON DELETE SET NULL`) and `path`; `collections` gains `builtin` and `position`, with the Favourites row; `collection_files` gains `position`; new `undo_steps` and `undo_rows`. Each an up and down pair; `memlib` and `libtest` in step.
- **Store methods**: views (list, save, update, move, delete), collections (list, create, rename, move, delete, add, remove, reorder, of a file, counts with missing), the undo log (write a step with its rows in the change's transaction, undo, redo, list, drop old), export reads in chunks and import writes in chunks; every write method that is a step of undo takes the step. `contracts.Platform` gains `Restore`, in `trash_windows.go`, `other.go` and `fake.go`.
- **Go**: `ViewAPI`, `CollectionAPI`, `UndoAPI` (`Undo`, `Redo`, `History`, `UndoTo`) and `ExportAPI` (`Export`, `ReadHeader`, `Import`, `Unmatched`), the export and import jobs, the events `views.changed`, `collections.changed`, `undo.changed`; the quick check and the marker in the start-up path (`startup.go`, `internal/sqlitedb`), the setting `app.lastVersion`.
- **UI**: sidebar sections, the collection's grid with "Your order" and drag, the menus and the heart (in the viewer and on each thumbnail), the toasts with Undo and Redo, the History tab, the export and import dialogs, the start-up window's new state; every string in `i18n/en.ts`.
- **The design system**: Button has a pressed state (`pressed`, `aria-pressed`) and the icons `heart` and `heart-filled`; GridTile has a corner control (`corner`, `cornerShown`); Menu has submenus (an item with `items`). Toast keeps one action; board 41 still notes that one.
- **Done when**, as automated tests on synthetic files: a tagging of 500 files is one step, undone and done again with every row as before; and a library exported, its files copied to another folder tree with other root paths, imported into a new data folder, has the same confirmed and rejected tags, notes, collections, views and batch labels on every file.
