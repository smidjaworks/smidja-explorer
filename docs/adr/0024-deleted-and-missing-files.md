# 0024: What happens to the records of deleted and missing files

Status: Accepted.

## Context

A file's row holds what cannot be rebuilt: confirmed tags, a note, its source. Files leave by a delete in the app, or by something outside the app.

## Decision

Diagram: [the life of a file's row](../diagrams/lifecycle.svg).

| Case                                                 | The file                                                                     | The row                                                                                                      |
|------------------------------------------------------|------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------|
| Deleted in the app                                   | Moved to the recycle bin ([0033](0033-deleting-is-an-option-with-guards.md)) | Marked deleted (`files.deleted_at`), hidden everywhere, removed for good 30 days later                       |
| Restored from the bin within 30 days                 | Back at its old path                                                         | A listing that finds it at its path clears `deleted_at`; tags, note and source are as they were              |
| Missing: gone without the app, from a library folder | Unknown                                                                      | Marked missing; hidden by default, shown by a filter; never removed automatically                            |
| Gone from a folder outside every library             | Unknown                                                                      | Forgotten: the row and what was stored for it are dropped, and the file log records it (`outside.forgotten`) |
| Missing file reappears                               | Found by the scan                                                            | Matched by file identity and re-attached ([0043](0043-sources-batches-and-file-identity.md))                 |
| Missing rows no longer wanted                        |                                                                              | Removed by hand from the missing-files list: one, a selection, or all                                        |

- Deleting is off until switched on in the settings, is only ever a move to the recycle bin, fails when the bin cannot take the file, and applies only to files ([0033](0033-deleting-is-an-option-with-guards.md)).
- "Removed for good" deletes the row, its evidence, tags and thumbnail. The scheduled copies of the library ([0058](0058-release-installer-updates-and-languages.md)) hold it until rotated out.
- The 30 days are fixed; a setting can follow if asked for. The delete question does not name them.
- **The purge** runs a few minutes after the start and then daily (`internal/app/feature/browse/purge.go`): rows marked deleted more than 30 days before go, with their thumbnails. The deletion in the app is what counts: a deleted row also marked missing (its folder went since) goes all the same, and file identity never gives a deleted row to a new file ([0043](0043-sources-batches-and-file-identity.md)). A row that is only missing is never purged.
- An unreachable library folder (an unplugged drive) marks nothing missing until it can be read again. A file marked missing before its drive or library folder went away is shown in the list as away, in a muted group with the reason, never chosen and never removed (board 170).
- The toast after a delete names the recycle bin and offers Undo ([0046](0046-phase-3b-views-undo-export-and-update-path.md)).
- A file gone from a visited folder that is not in the library is not kept as missing: its row is dropped, with any tag or note it holds ([0034](0034-tags-added-by-hand.md)). Only one that counts as NSFW stays, marked missing ([0079](0079-files-and-folders-marked-nsfw.md)).

### Renames in the app

A renamed file or folder keeps its row: the disk is renamed first, the row at once after, so the watch's listing finds nothing to change. A rename never replaces another file ([0033](0033-deleting-is-an-option-with-guards.md)). If the name belongs to a hidden row (missing or deleted), that row is set aside: its key gets a mark no name or path can hold (`//aside/<id>`), so no listing matches it, and it keeps its tags and notes until removed as any missing row. A row on screen with the name refuses the rename. Renaming a folder moves the paths of every folder below it in the same transaction; files follow by their folder.

### The missing-files list

- **Last seen** is `files.seen_at`, set by every listing that finds the file; a missing file keeps the time of the last listing that found it.
- **The list** is library-wide and covers the library folders only, newest last-seen first; its count in the sidebar is the same. A folder outside the library that was browsed has rows too; a file gone from it is forgotten when the folder is next listed (the table above), but never a file at or below a library folder: a library folder renamed or away whose parent is browsed, and an excluded folder inside a library, keep their rows, marked missing; and its row, still missing from before that, is neither listed nor counted. The list is opened from the sidebar row "Missing files", which shows while any file of the library folders is missing. It is drawn over the open folder's tab as a filter chip ([design](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M), board 18); its cross, the sidebar row again or opening another folder goes back. Its order is fixed; the sort control does not apply. "Look again" rescans the library folders.
- **Remove from the library** never touches the disk. Each chosen file is looked for at its path first; one found is kept, and the toast says how many, since the next listing will find it. The rest lose their rows with tags, note, sources, evidence, jobs and thumbnail. A row not marked missing is never removed this way.
- A missing file keeps its thumbnails and preview in `thumbs.db`, since the list shows them and the file may come back. They go only with the row. The clean-up of `thumbs.db` ([0031](0031-stores-for-thumbnails-and-vectors.md)) deletes only thumbnails whose file has no row, never those of a missing or deleted file.

## Consequences

- A delete by mistake is recoverable for a month without an undo feature.
- A file moved in Explorer shows as one missing row and one new file until its MD5 is read (by the worker's first probe of an image it draws, by Go's hasher for any other file); file identity then gives it its row back ([0043](0043-sources-batches-and-file-identity.md)).
