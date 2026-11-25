# 0037: Watching library folders

Status: Accepted (2026-11-24). The owner chose the system's own change notices behind the platform interface, one implementation per operating system, with the Windows one built now and Linux later. Adds to [0011](0011-windows-first-portable.md), [0020](0020-explorer-navigation.md) and [0025](0025-library-folder-rules-and-exclusions.md).

## Context

Library folders are walked when they are added and at every start ([0025](0025-library-folder-rules-and-exclusions.md), amended 2026-11-24). A file that lands in one while the app runs is not seen until the next start, or until its folder is opened. The plan's phase 0 asked for a choice of watching mechanism, tried on 150,000 files with the overflow case.

The options:

| Option | For | Against |
|---|---|---|
| `ReadDirectoryChangesW` called by the app | One handle per library folder covers its whole tree; no new dependency (`golang.org/x/sys` is in already) | The app owns the Windows code |
| fsnotify | Maintained, cross-platform, BSD | Its public API has no watch of a whole tree: one watch per folder, thousands of handles, or a fork |
| The NTFS change journal | Knows what changed while the app was closed | NTFS only, a whole drive at a time, may need raised rights; the walk at start already covers that case |
| A walk on a timer | Trivial | Minutes late, and a walk of 150,000 files each time |

## Decision

**The system's own change notices, behind `contracts.Platform`.** `Platform.Watch(root, changed)` follows a folder and everything below it. Each system has its implementation in `internal/platform`, in a file Go builds for that system only:

| File | System | How |
|---|---|---|
| `watch_windows.go` | Windows, now | `ReadDirectoryChangesW` with the subtree flag, one handle per library folder, overlapped reads; a 64 KB buffer |
| `watch_linux.go` | Linux, later | `inotify`, one watch per folder, added as folders appear; the system's limit on watches may need raising for a large library (`fanotify` is the alternative to look at then) |
| `other.go` | Every other system | `ErrWatchNotSupported`: the app relies on its walks, as before |
| `fake.go` | Tests | Changes are played by hand |

**A watch reports which folder changed, not what happened to which file.** `FolderChange` names a folder whose entries changed, a folder that appeared (`New`: walk it whole), changes that were dropped (`Lost`: walk the root again), or the end of the watch (`Ended`: the root went away). Every system can report this much reliably, and the app answers it the same way everywhere: it lists the folder again with the scanner that exists. Renames, moves and overwrites need no logic of their own.

**What is the same everywhere lives in `internal/index`.** Changes are gathered per library folder and handed on once the folder has been quiet for two seconds, so a file still being written is not listed many times, and at least every ten seconds while changes keep coming. A folder inside one that is walked is not listed twice. Folders below a hidden folder are passed over, as the walk passes them over.

**The walks stay.** A library folder is still walked in full when it is added and at every start: that covers what changed while the app was closed. It is watched once its walk has finished; Settings then says "Watching". A watch that ends (the folder was moved away, or its drive went) leads to a walk, which marks the folder "Folder not found" and keeps its rows, or watches it again.

**The UI is told what changed.** After listing changed folders the app sends `dirs.changed` with their IDs; after a whole walk, `files.changed` with `reset`. The open folder is read again when it is named, keeping the place in it, the filter and the selection of what is still there.

## Measured

On a library of 150,000 small files generated in a temporary folder, with the Windows watcher and `library.db` (the test `TestWatchALargeLibrary`, run by `wails3 task test:full`):

| Step | Time |
|---|---|
| Walk of the library when it is added | 2.5 s |
| A burst of about 10,700 changes (5,000 new files in 50 folders, 4,500 removed, a folder of 500 renamed, a folder of 200 moved in), until the store matched the disk exactly | under 4.0 s |
| One new file, until stored | under 2.5 s |

The times include the test's own check, which walks the 150,000 files on disk each time it looks. The burst did not overflow the buffer. The overflow case is proven separately: a test holds the watch while 3,000 files are written and checks that it reports `Lost`.

## Consequences

- The open folder of a non-library folder is not watched yet. [0020](0020-explorer-navigation.md) asks for it; it can use the same watch with the same settle time, and is left for a later change. (Since done: see the amendment below.)
- A root renamed away is reported only to a watch on the folder above it, so the Windows watch checks every two seconds that its path still names the folder it opened.
- Linux needs only `watch_linux.go`; nothing outside `internal/platform` changes.
- The exclusions of [0025](0025-library-folder-rules-and-exclusions.md), when they are built, are checked where the hidden folders are checked now.

## Amended 2026-11-24 (the open folder)

The open folder is watched too when it is not in the library, as [0020](0020-explorer-navigation.md) asks: its own entries only, from when it is opened until another folder is. `Platform.Watch` takes a flag for that, without the subtree on Windows; a folder in the library gets no watch of its own, since the watch of its library folder covers it. A change is listed after the same two quiet seconds and reaches the UI as `dirs.changed`.

When the open folder is renamed, moved or removed outside the app, its watch ends (the same check of its path every two seconds), and the folder above it is listed again and named in `dirs.changed`, so the tree shows the new name.
