# 0037: Watching library folders

Status: Accepted. Adds to [0011](0011-windows-first-portable.md), [0020](0020-explorer-navigation.md) and [0025](0025-library-folder-rules-and-exclusions.md).

## Context

Library folders are walked when added and at every start ([0025](0025-library-folder-rules-and-exclusions.md)); a file arriving while the app runs must be seen without a restart, on 150,000 files, including the overflow case.

## Decision

**The system's own change notices, behind `contracts.Files` ([0050](0050-one-gateway-for-file-operations.md)).** `Files.Watch(ctx, root, tree, changed)` follows a folder and everything below it; with a flag it follows the folder's own entries only. Each system has its file in its package under `internal/platform`:

| File                       | System             | How                                                                                                                               |
|----------------------------|--------------------|-----------------------------------------------------------------------------------------------------------------------------------|
| `windows/watch_windows.go` | Windows            | `ReadDirectoryChangesW` with the subtree flag (or without, for the flag), one handle per folder, overlapped reads, a 64 KB buffer |
| `linux/`, later            | Linux              | `inotify`, one watch per folder, added as folders appear; the watch limit may need raising (`fanotify` is the alternative)        |
| `fallback.go`              | Every other system | `ErrWatchNotSupported`: the app relies on its walks (Linux too, until its watch is built)                                         |
| `platformtest/`            | Tests              | Changes are played by hand                                                                                                        |

**A watch reports which folder changed, not what happened to which file.** `FolderChange` names a folder whose entries changed, a folder that appeared (`New`: walk it whole), dropped changes (`Lost`: walk the root again), or the end of the watch (`Ended`: the root went away). The app lists the folder again with the existing scanner, so renames, moves and overwrites need no logic of their own.

**What is the same everywhere lives in `internal/index`** (`watch.go`). Changes are gathered per watched folder and handed on once it has been quiet for two seconds, and at least every ten seconds while changes keep coming. A folder inside one that is walked is not listed twice. Folders below a hidden or excluded folder are passed over, as the walk passes them over.

**The walks stay.** A library folder is walked in full when added and at every start, covering changes made while the app was closed, and is watched once its walk has finished; Settings then says "Watching". A watch that ends leads to a walk, which marks the folder "Folder not found" and keeps its rows, or watches it again. A root renamed away is reported only to a watch on the folder above it, so the Windows watch checks every two seconds that its path still names the folder it opened. Windows ends a read when the thread that asked for it exits, so each watch keeps a thread of its own for all its reads.

**The open folder** is watched too when it is not in the library ([0020](0020-explorer-navigation.md)): its own entries only, from when it is opened until another folder is. A folder in the library gets no watch of its own; its library folder's watch covers it. When the open folder is renamed, moved or removed outside the app, its watch ends and the folder above it is listed again and named in `dirs.changed`, so the tree shows the new name.

**The UI is told what changed.** After listing changed folders the app sends `dirs.changed` with their IDs; after a whole walk, `files.changed` with `reset`. The open folder is read again when named, keeping the place, the filter and the selection of what is still there.

## Measured

150,000 small files in a temporary folder, Windows watcher and `library.db` (`TestWatchALargeLibrary`, run by `wails3 task test:full`); times include the test's own walk of the disk:

| Step                                                                                                                                                                | Time        |
|---------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------|
| Walk of the library when added                                                                                                                                      | 2.5 s       |
| A burst of about 10,700 changes (5,000 new files in 50 folders, 4,500 removed, a folder of 500 renamed, a folder of 200 moved in), until the store matched the disk | under 4.0 s |
| One new file, until stored                                                                                                                                          | under 2.5 s |

No overflow; a separate test holds the watch while 3,000 files are written and checks it reports `Lost`.

## Alternatives considered

Rejected: fsnotify (no watch of a whole tree: thousands of handles, or a fork), the NTFS change journal (NTFS only, a whole drive, may need raised rights; the walk at start covers closed time), a walk on a timer (minutes late). `ReadDirectoryChangesW` needs no new dependency (`golang.org/x/sys`).

## Consequences

- Linux needs only its package's watch; nothing outside `internal/platform` changes.
