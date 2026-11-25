# 0024: What happens to the records of deleted and missing files

Status: Accepted in principle (the owner agreed to the 30 days and to removal by hand on 2026-11-23) (2026-11-23). Written when the owner asked for the open questions to be settled; the 30 days come from the delete dialog in the design.

## Context

A file's row holds things that cannot be rebuilt: confirmed tags, a note, its source. Files leave in two ways. The owner deletes them in the app, or they vanish from disk because something outside the app moved, renamed or deleted them. The plan said missing files are "hidden, never purged automatically", the delete dialog in the design promises that tags and notes are kept for 30 days, and an open question asked how missing files are ever removed.

## Decision

Diagram, as built with the amendments below: [the life of a file's row](../diagrams/lifecycle.svg).

| Case | The file | The row |
|---|---|---|
| Deleted in the app | Moved to the Windows recycle bin | Marked deleted, with the time. Hidden everywhere. Removed for good 30 days later |
| Restored from the recycle bin within 30 days | Back at its old path | Found by the scan and unmarked; tags, note and source are as they were |
| Missing: gone from disk without the app | Unknown | Marked missing. Hidden by default; a filter shows missing files. Never removed automatically |
| Missing file reappears, at the same or another path | Found by the scan | From phase 2, matched by file identity and re-attached; before that, only at the same path |
| Missing rows the owner no longer wants | | Removed by hand from the missing-files view: one, a selection, or all |

Details:

- "Removed for good" deletes the row, its evidence, its tags and its thumbnail. The scheduled backup (the last step of phase 7 since 2026-11-25) still holds it until that backup is rotated out.
- The 30 days are fixed in the first version. A setting can follow if it is ever asked for.
- A library folder that is unreachable (a drive that is unplugged) does not make its files missing. Nothing is marked until the folder can be read again.
- The delete confirmation says how long tags and notes are kept. The toast after a delete names the recycle bin and offers no undo until phase 3 has one.
- Files in visited folders that are not library folders hold no tags or notes, so their rows are simply dropped when the file goes.

### Phases

- 1a: the deleted and missing marks, the missing-files filter, removal by hand.
- 2: the purge after 30 days, on its own schedule (the backup it was to run with moved to the last step of phase 7 on 2026-11-25); re-attachment through file identity.

### What the missing-files list needs

The list is a filter inside a folder tab ([design](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M), board 18). Each row records when the file was last seen on disk, so the list can show and sort by it. "Look again" rescans the library folders. "Remove from the library" deletes the selected rows and everything attached to them.

## Consequences

- Deleting by mistake is recoverable for a month without any undo feature.
- The database grows with missing rows until the owner removes them; at 150,000 files this is small.
- A file moved in Explorer shows as one missing row and one new file until phase 2 lands. That is the main reason file identity is the first item of phase 2.

## Amended 2026-11-24

[0033](0033-deleting-is-an-option-with-guards.md) adds to this record: deleting is off until the owner switches it on in the settings, a delete is only ever a move to the recycle bin and fails when the bin cannot take the file, and only files can be deleted. The deleted mark is the column `files.deleted_at`; it is cleared when a listing finds the file at its path again. The delete question no longer names the 30 days, because the purge does not exist before phase 2.

## Amended 2026-11-24: renames in the app

A file or folder renamed in the app keeps its row: the disk is renamed first, the row at once after, so the watch's listing finds nothing to change and tags, notes and sources stay. A rename never replaces another file ([0033](0033-deleting-is-an-option-with-guards.md)), but the name may still belong to a hidden row, missing or deleted. Such a row is set aside: its key gets a mark no name or path can hold (`//aside/<id>`), so no listing matches it again, and it keeps its tags and notes until it is removed as any missing row is. A row on screen with the name refuses the rename. Renaming a folder moves the paths of every folder below it in the same transaction; their files follow by their folder.

## Amended 2026-11-24: the missing-files list as built

- **Last seen** is the column `files.seen_at`, set by every listing that finds the file. A missing file keeps the time of the last listing that found it. Rows stored before the column existed take the time their folder was last listed.
- **The list** is library-wide: missing files from every library folder, newest last-seen first. It is opened from the row "Missing files" in the sidebar, which shows while any file is missing. It is drawn over the open folder's tab as a filter chip; its cross, the sidebar row again or opening another folder goes back to the folder. Its order is fixed, so the sort control does not apply to it.
- **Remove from the library** never touches the disk. Each chosen file is looked for at its path first. A file found there again is kept, and the toast says how many were kept, because the next listing will find it. The rest lose their rows with their tags, note, sources, evidence, jobs and thumbnail. A row not marked missing is never removed this way.

## Amended 2026-11-25: thumbnails of missing files

A missing file keeps its row, and with it its thumbnails and its preview in `thumbs.db`: the missing-files list shows them, and the file may come back. They go only with the row, when the owner removes the file from the library, or when a visited folder that is not a library folder is dropped. The clean-up of `thumbs.db` ([0031](0031-stores-for-thumbnails-and-vectors.md), amended the same day) deletes only thumbnails whose file has no row in `library.db`, so it never takes those of a missing or deleted file.
