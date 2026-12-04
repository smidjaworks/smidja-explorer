# 0033: Deleting is an option, and only ever a trip to the recycle bin

Status: Accepted. Adds to [0024](0024-deleted-and-missing-files.md).

## Context

A bug in an app that can delete may destroy files that cannot be made again. The owner's rules: deleting is allowed by the owner, and "always have a trip to recycle bin, never allow full deletes or recycle bin empty".

## Decision

**A file of the owner's leaves only by a trip to the Windows recycle bin**, in every phase:

- No "delete permanently", no Shift+Delete; the app never empties the bin or removes anything from it.
- If Windows cannot put a file in the bin, the delete fails and the file stays. There is no fallback.
- Later features are bound too: removing a duplicate recycles the copy, one file at a time through the guards below, and moves its tags and note to the copy kept only once the bin has it; a copy or move that replaces a file recycles what it replaces.

**One narrow exception: the app's own sidecar files.** A metadata file the app wrote itself beside a picture (`picture.png.reflib.json`, [0061](0061-sequences-and-metadata-files.md) §5.4), recorded with its MD5 when written and unchanged since, may be overwritten in place when the owner asks to write it again, through `Files.ReplaceOwn`, which replaces only such a recorded file and checks its MD5 at the write ([0050](0050-one-gateway-for-file-operations.md)), with the file log's line before and after. It is never a file anyone else wrote, nor one changed since the app wrote it: those are skipped, and another tool's `.xmp` is replaced only by a trip to the bin as below. This keeps thousands of the app's own sidecars out of the bin on a "Write again"; nothing of the owner's is lost by it.

**Deleting is off until the owner turns it on**: Settings › "Files" › "Allow deleting files". While off, no delete command shows and Go refuses the call.

### The guards

| Guard                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Where                                  |
|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|----------------------------------------|
| The switch is checked in Go on every call                                                                                                                                                                                                                                                                                                                                                                                                                        | `internal/app/delete.go`               |
| The UI sends file IDs only; Go builds each path from the library's rows                                                                                                                                                                                                                                                                                                                                                                                          | `internal/app/delete.go`               |
| Files only; folders cannot be deleted in the app                                                                                                                                                                                                                                                                                                                                                                                                                 | `api.LibraryAPI.Delete`, `Files.Trash` |
| Each file must still be a plain file with the size and changed time the library holds, else it is skipped and counted                                                                                                                                                                                                                                                                                                                                            | `internal/app/delete.go`               |
| Before anything moves, every path is checked against the bin of the volume the file is really on, found through junctions, links and mounted folders (`GetFinalPathNameByHandle`, then `GetVolumePathName`), and the shell is given that real path: fixed local volume, bin not switched off (by policy or for that volume), file no larger than the bin may grow. A file on a share or on a drive made with `subst` has no bin. One failing path stops the call | `internal/platform/trash_windows.go`   |
| The shell is never told to answer its questions with yes; "delete this for good?" is never answered by the app, and opens in front of the app's window (`SetOwnerWindow`), not behind it                                                                                                                                                                                                                                                                         | `internal/platform/trash_windows.go`   |
| A path still there after the move is an error                                                                                                                                                                                                                                                                                                                                                                                                                    | `internal/platform/trash_windows.go`   |
| The owner is asked first, with the count and first names; Cancel is the first button                                                                                                                                                                                                                                                                                                                                                                             | `frontend/src/views/DeleteDialog.tsx`  |
| Every moved path and every skip with its reason is logged                                                                                                                                                                                                                                                                                                                                                                                                        | `internal/app/delete.go`               |
| The linter forbids `os.Remove`, `os.RemoveAll`, `windows.DeleteFile` and the calls that empty the bin, outside the named places that remove a file the app made itself                                                                                                                                                                                                                                                                                           | `.golangci.yml` (`forbidigo`)          |

### Copying and moving (board 23)

- **Nothing is replaced by itself.** `CopyFileEx` with `COPY_FILE_FAIL_IF_EXISTS` and `MoveFileWithProgress` without `MOVEFILE_REPLACE_EXISTING`, so Windows refuses a taken name with no gap between check and write.
- **Replace is a trip to the recycle bin**: the owner's answer to the clash question, offered only while deleting is allowed; Go checks the switch again when the answer comes and when the file is replaced. The arriving file is written whole under its part name beside the old one first; only then does the old file go through `Files.Trash` with its guards, its row hidden as a deleted file's, and the new one take its name, so a copy that fails leaves the old file in place. When the bin refuses, the arriving file goes back (a moved one to where it was, a copy to the bin) and is listed as failed.
- **A file is written under a part name and takes its own name only once whole**, so the app stopped midway (a crash, a kill, the power) never leaves a file cut short under the name it goes to. A copy, and a move to another drive, write to `<name>.reflib-part` beside the final name, then `Rename` it to the final name, which never replaces: a name taken meanwhile gets the first free name, as Keep both does. A move on one drive is one rename, tried first; only when Windows answers another drive does the move go through the part name. The file log has two entries for such a file, the copy or move and the rename. A rename that fails leaves the whole file at its part name, listed as failed.
- **A part file left by a stopped transfer is never removed by the app.** It may be the only copy (a move to another drive stopped between its move and its rename), and the app cannot tell from the file alone whether it is whole. The next transfer of that name leaves it as it is, logs it, and writes beside it under a free part name; the file log shows the copy or move to it unfinished, and the owner sees it in the folder and may delete it.
- **A move to another drive** is Windows' own (`MOVEFILE_COPY_ALLOWED`): copy, then take it from the source, so the file is never in neither place. When Windows copied it but could not take the source (held open, read-only), it still reports success; the app looks, and a source still there makes the move fail with both files kept: the copy is never removed to undo it. A copy or move the owner cancels leaves no part behind.
- **Emptied folders** of a move file by file are removed with `RemoveDirectory`, which Windows refuses for a folder that holds anything.
- The portable copy used on other systems and in tests removes only the part of a copy it wrote itself (`internal/platform/copy.go`, named in `.golangci.yml`).

### The row

As in [0024](0024-deleted-and-missing-files.md): kept and hidden with `files.deleted_at`. A file put back from the bin is found by the next listing and shown again with its note and tags. The thumbnail stays until the row is purged, 30 days later; the row is purged also when its folder went missing meanwhile, since the deletion counts.

### What the owner sees

- With the switch on: "Move to the recycle bin" in a file's context menu, the Delete key, and a Delete button in the viewer.
- The question: "Move 3 files to the recycle bin?", the first names, and that they can be put back.
- A toast with the count; files skipped because they changed on disk are given by their count.
- A refusal of the bin is an error saying nothing was deleted.

## Consequences

- A file on a network or removable drive (also when reached through a junction, a link or a mounted folder), on a `subst` drive, on a drive whose bin is off, or larger than its bin cannot be deleted in the app; the owner uses Explorer ("Show in Explorer").
- For a drive whose bin size was never set, the app takes half of Windows' default size as the limit.
- The test that really moves a file to the bin leaves two small files there, so it runs only with `REFLIB_TEST_TRASH=1`.
