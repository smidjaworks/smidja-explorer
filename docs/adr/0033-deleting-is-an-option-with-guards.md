# 0033: Deleting is an option, and only ever a trip to the recycle bin

Status: Accepted (2026-11-24). Adds to [0024](0024-deleted-and-missing-files.md).

## Context

Delete to the recycle bin was the next item of phase 1a. The owner's worry: a bug in an app that can delete may destroy files that cannot be made again. Two rules came out of it, in the owner's words: deleting must be something the owner allows, and "always have a trip to recycle bin, never allow full deletes or recycle bin empty".

## Decision

**A file of the owner's leaves only by a trip to the Windows recycle bin.** This is a hard rule for every phase:

- The app has no "delete permanently", no Shift+Delete, and never empties the recycle bin or removes anything from it.
- If Windows could not put a file in the bin, the delete fails and the file stays. The app never falls back to deleting for good.
- Later features are bound by it too: removing a duplicate (phase 2) recycles the copy, and a move or copy that would overwrite a file (1b) recycles what it replaces.

**Deleting is off until the owner turns it on.** Settings has a section "Files" with one switch, "Allow deleting files". While it is off the app shows no delete command and the Go side refuses the call.

### The guards

| Guard | Where |
|---|---|
| The switch is checked in Go on every call, not only hidden in the UI | `internal/app/delete.go` |
| The UI sends file IDs only. Go builds each path from the library's own rows; no path from the UI is ever deleted | `internal/app/delete.go` |
| Files only. Folders cannot be deleted in the app | `api.LibraryAPI.Delete`, `Platform.Trash` |
| Before each file: it must still be a plain file with the size and the changed time the library holds. Otherwise it is skipped and counted | `internal/app/delete.go` |
| Before anything is moved, every path is checked against the bin of its drive: a fixed local drive, the bin not switched off (by a policy or for that drive), and the file no larger than the bin may grow. One path that fails stops the whole call | `internal/platform/trash_windows.go` |
| The shell is never told to answer its questions with yes. The one question left to it is "delete this for good?", and the app must not be the one to answer it | `internal/platform/trash_windows.go` |
| After the move, a path that is still there is an error | `internal/platform/trash_windows.go` |
| The owner is asked first, with the count and the first names. Cancel is the first button, so it is where the keyboard lands | `frontend/src/views/DeleteDialog.tsx` |
| Every moved path, and every skip with its reason, is written to the log | `internal/app/delete.go` |
| The linter forbids `os.Remove`, `os.RemoveAll` and the calls that empty the bin, outside the few named places that remove a file the app made itself | `.golangci.yml` (`forbidigo`) |

### What happens to the row

As [0024](0024-deleted-and-missing-files.md) says: the row is kept and hidden, with the time of the delete (`files.deleted_at`). A file put back from the recycle bin is found by the next listing of its folder and shown again with its note and tags. The thumbnail is kept until the row is purged.

### What the owner sees

- With the switch on: "Move to the recycle bin" at the end of a file's context menu, the Delete key in the browser and the viewer, and a Delete button in the viewer.
- The question: "Move 3 files to the recycle bin?", the first names, and that they can be put back.
- Afterwards a toast with the count. Files that were skipped because they changed on disk are named by their count instead.
- A refusal of the bin is an error message that says nothing was deleted.

## Consequences

- A file on a network or removable drive, on a drive whose bin is switched off, or larger than its drive's bin cannot be deleted in the app. The owner deletes it in Explorer ("Show in Explorer").
- For a drive whose bin size was never set, Windows keeps no number; the app then takes half of Windows' default size as the limit, to stay on the safe side.
- The refusal for a switched-off or too-small bin is tested as a decision over the settings read; it is not tested against a real drive set up that way.
- The test that really moves a file to the bin leaves two small files there, so it runs only when asked for (`REFLIB_TEST_TRASH=1`).
- Nothing purges deleted rows yet; the 30 days of [0024](0024-deleted-and-missing-files.md) start with phase 2.

## Amendment 2026-11-24: copying and moving

Copy and move (board 23) follow the rule this way:

- **Nothing is replaced by itself.** Every copy and move uses the system's own calls without the replace flag (`CopyFileEx` with `COPY_FILE_FAIL_IF_EXISTS`, `MoveFileWithProgress` without `MOVEFILE_REPLACE_EXISTING`), so a taken name is refused by Windows, with no gap between a check and the write.
- **Replace is a trip to the recycle bin.** It is the owner's answer to the clash question, and it is offered only while the switch that allows deleting is on; Go checks the switch again when the answer comes and when the file is replaced. The file that was there goes through `Platform.Trash`, with its guards, and its row is hidden as a deleted file's is. When the bin refuses, the arriving file is not written and is listed as failed.
- **A move to another drive** is done by Windows (`MOVEFILE_COPY_ALLOWED`): it copies the file and then takes it from where it was. The file is never in neither place, so this is not a delete. A stopped copy or move leaves no part behind: Windows removes the part it wrote.
- **Emptied folders.** A folder moved file by file (to another drive, or into a folder of the same name) is removed afterwards with `RemoveDirectory`, which Windows refuses for a folder that holds anything; a folder still holding a file that failed stays.
- The linter also forbids `windows.DeleteFile`. The portable copy used on other systems and in the tests removes only the part of a copy it wrote itself (`internal/platform/copy.go`, named in `.golangci.yml`).
