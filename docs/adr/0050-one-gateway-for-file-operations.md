# 0050: One gateway for file operations, with a log of every change

Status: Accepted. Adds to [0033](0033-deleting-is-an-option-with-guards.md) and [0046](0046-phase-3b-views-undo-export-and-update-path.md) §3.

Diagram: [one gateway for file operations](../diagrams/file-gateway.svg).

## Context

The owner: "the go file api should go through a single point, a single interface API we create, so each operation can be logged/audited (to not destroy the drive); we should not persist all though, maybe reads etc can be skipped". The record is a rotating, append-only JSON Lines file in the data folder, not a table; changes are always recorded; reads, lists and stats are off by default. Import from a folder and explode ([0052](0052-import-from-a-folder-and-copy-from-subfolders.md)) go through it too.

Before this, most changes went through `contracts.Platform` with the guards of 0033, but a few did not (new folders by `os.Mkdir`, the export's part file opened with `O_TRUNC` and renamed over a taken name, "Save the list" by `os.Create`); reads were spread over many packages, and nothing recorded a change in one place.

## Decision

**Every operation on the owner's files goes through one interface, `contracts.Files`. Its real implementation lives in `internal/platform`; a decorator in `internal/audit` writes a record of every change to its own log before and after the change. The linter forbids changing the disk any other way.**

### 1. The interface

`contracts.Files` takes the file operations out of `contracts.Platform`; `Platform` keeps the machine (places, activity, the card, processes, proxy, message boxes, data folder, free space). One interface, not one per area: the auditing, the fake and the linter rule each have one thing to cover.

```go
// Files is the one way the app reaches the owner's files (ADR 0050). Every
// method takes the context of the action it serves; the audit reads the
// actor from it.
type Files interface {
	// Reads.
	List(ctx context.Context, dir string) ([]Entry, error)
	Stat(ctx context.Context, path string) (Entry, error) // never follows a link
	Walk(ctx context.Context, root string, visit func(Entry) error) error
	Open(ctx context.Context, path string) (ReadFile, error)
	ReadOrigin(ctx context.Context, path string) (Origin, bool, error)
	Watch(ctx context.Context, root string, tree bool, changed func(FolderChange)) (stop func(), err error)
	// HandOver notes a path given to the worker, which reads it itself.
	HandOver(ctx context.Context, path string)

	// Changes. None replaces what is at the destination: ErrNameTaken.
	MakeDir(ctx context.Context, path string) error
	Rename(ctx context.Context, from, to string) error
	CopyFile(ctx context.Context, from, to string, progress func(done int64) bool) error
	MoveFile(ctx context.Context, from, to string, progress func(done int64) bool) error
	RemoveEmptyDir(ctx context.Context, path string) error
	Trash(ctx context.Context, paths []string) error
	Restore(ctx context.Context, path string, after time.Time) error
	RestoreAll(ctx context.Context, items []Binned) []error // Restore of many, the bin read once
	// CreateNew writes a new file at path: under a part name of its own,
	// made only if free, and given path on Commit only if path is free.
	CreateNew(ctx context.Context, path string) (NewFile, error)
	// ReplaceOwn writes over a file of the app's own (its metadata files,
	// 0061 §5.4): on Commit, only while the file at path still has the MD5
	// the app recorded when it wrote it (ErrChangedSince), and is no
	// read-only file, folder or link.
	ReplaceOwn(ctx context.Context, path, md5 string) (NewFile, error)

	// Hand-offs to the system.
	OpenWithSystem(ctx context.Context, path string) error
	Reveal(ctx context.Context, path string) error
	Icon(ctx context.Context, name string, size int) ([]byte, error)
}

// NewFile is a file being written by CreateNew or ReplaceOwn.
type NewFile interface {
	io.Writer
	Commit() error // ErrNameTaken when path was taken meanwhile; the part is dropped
	Abandon()      // drops the part, and only the part this call made
}
```

- **`Entry`** is name, path, size, changed and created times, folder, link, hidden, and for a link where it points (`Target`, read only for links): what the scanner reads from a listing today, so a listing costs no extra call. `Platform.CreatedTime` is gone: `Stat` gives the created time. The transfer follows `Target` to refuse a folder copied into itself through a junction, and tells a file from the one it would replace by opening both (`Open`, the identities of the open files compared).
- **`ReadFile`** is `io.ReadSeekCloser` plus `Stat`.
- **`ErrAuditUnwritten`** is in `contracts` beside the other errors of the gateway. The sources take `Files` itself: they read the origin, the folder and the sidecars through it.
- **The guards of 0033 move with the methods**, unchanged: the bin checked per volume, the shell's questions never answered with yes, no replace on copy, move or rename, the source checked after a move.
- **`CreateNew` closes the holes the export's old part file had** (emptying an owner's `<name>.part`, and a rename that replaced): the part's name is new for each call (`<name>.<random>.part`) and made with `CREATE_NEW`, held open without sharing, so an owner's file is never emptied; `Commit` flushes it and renames it by its handle (`SetFileInformationByHandle`, `FileRenameInfo` with `ReplaceIfExists` false), so nothing that took the name is replaced; `Abandon` marks the part deleted by the same handle (`FileDispositionInfo`), never by name. Other systems make the part with `O_EXCL` and commit it with a hard link, which fails rather than replace.
- **`ReplaceOwn` is the one change that writes over a file**, and only a file of the app's own ([0033](0033-deleting-is-an-option-with-guards.md)'s one exception): its part file is made as `CreateNew`'s; `Commit` opens the file at the path for itself alone (no sharing, `FILE_FLAG_OPEN_REPARSE_POINT`), refuses a folder, a link or a read-only file (`ErrDenied`) and a file whose MD5 is no longer the one the caller recorded (`ErrChangedSince`), then renames that file aside and the part to its name, both by handle, and marks the old one deleted by its handle; a rename that fails puts the old one back. It is logged as `replace`, then `commit`.
- **The actor** rides on the context: `contracts.WithActor(ctx, Actor{By, Action, Job})`, or `Run.Acting(ctx, by, job)` with a new action; `contracts.ActorOf` reads it, `By` `unknown` when there is none. `By` names the caller, one of the `contracts.By…` names: `ui.rename`, `ui.new-folder`, `ui.delete`, `ui.undo`, `ui.open` (open with the system's program, show in Explorer), `ui.drop`, `ui.browse` (what a screen reads: listings, pins, icons, thumbnails asked for), `ui.export`, `ui.metadata-files`, `ui.save-list`, `ui.save-image`, `job.scan`, `job.watch`, `job.transfer`, `job.thumbnail`, `job.sources`, `job.hash`, `job.describe`, `job.compare`, `job.import`, `job.models` (the models folder, unrecorded by §6), `app.start`. `Action` is one ID for everything one owner's action or one job's pass does, `a<the run's start in Unix ms>-<a count>`, given by `contracts.Run`, one value for a run of the app: the shell makes it with the gateway and hands it to the core, the jobs, the models manager and the transfer engine, a test or a tool makes its own, and no package keeps one of its own; `Job` is the job's kind from the Queue (0048). A UI service makes the actor where the call arrives; a job makes one per pass (a walk, a batch of the thumbnails, a turn of the describe jobs, a pass of the sources or the hashing, a batch of a watch's changes). Work an action hands to a goroutine of its own (a thumbnail made for a screen, an export, a transfer) carries the action's actor there; a transfer started by undo runs under the undo's action. A change without an actor is written as `unknown` and said once per op in `reflib.log`.
- **What stays out**: `CheckName` stays on `Platform` (it touches no file). `FreeSpace` and `DriveKind` stay on `Platform`; they read a drive, not a file.

### 2. Where it lives

- **The real implementation** is `internal/platform`'s. OS-specific code stays only under it, in layers: `internal/platform` itself gives the implementation of the running system (`New`, `NewFiles`, `NewDesktop`) and is the only place that picks one, by build tag (`native_windows.go`, `native_linux.go`; `other.go` for a system without one, which hands over `fallback.go`'s answers); `internal/platform/windows` holds all of Windows' code and `internal/platform/linux` Linux's, built over the fallback's answers, each imported by `internal/platform` alone; `internal/platform/anyos` holds what every system shares (the listing and the other reads, the walk, the checked rename and copy) and knows no system. Another system is one package beside `windows` and one line that picks it (`internal/platform`'s package doc). A program's file name on the system (`smidja-worker.exe`), the installer's ending and the comparing of running programs' names are `internal/platform/program`'s, one table by system, standard library only. What the window asks of the system (the owner of the system's questions, the files dragged in from the file manager) is behind `contracts.Desktop`, beside `Platform` and `Files`.
- **The audit** is `internal/audit`: `audit.Wrap(files contracts.Files, log *audit.Log, opt audit.Options) contracts.Files`, where `Options` holds three functions: `Levels` (the read level, read at every read), `Roots` (the library folders by ID) and `Own` (the data folder and the models folder, §6), the last two asked again at most every ten seconds. It knows no system; it calls the files it wraps and writes records.
- **The shell** (`internal/shell/gateway.go`) builds one `Files` at start, right after the data folder is found, wraps it once, and hands the wrapped one to everything, the start-up window included: the scanner, the watches, the sources, the hasher, the thumbnails and the describe jobs (for `HandOver`), the transfer engine, the file services, undo, export and import. Nothing gets the unwrapped one.

### 3. The record

One JSON object per line, in `logs/files.jsonl` in the data folder:

```json
{"t":1764583323123,"seq":4182,"phase":"begin","op":"move","area":"owner","root":3,"from":"a.png","to":"cats\\a.png","by":"job.transfer","action":"a1764583320001-7","job":"transfer"}
{"t":1764583323140,"seq":4183,"phase":"end","op":"move","area":"owner","root":3,"from":"a.png","to":"cats\\a.png","size":482113,"by":"job.transfer","action":"a1764583320001-7","job":"transfer","result":"ok","ms":17}
```

| Field                      | Holds                                                                                                                                                                                                                                                                                                                          |
|----------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `t`                        | Unix milliseconds                                                                                                                                                                                                                                                                                                              |
| `seq`                      | A number that only grows, across files and restarts: a gap shows a lost line                                                                                                                                                                                                                                                   |
| `phase`                    | `begin` before a change, `end` after it; a read has one line, `read`; a change made outside the app that the app saw has one line, `seen` (§12)                                                                                                                                                                                |
| `op`                       | `mkdir`, `rename`, `copy`, `move`, `rmdir`, `trash`, `restore`, `create`, `replace`, `commit`, `abandon`, `open-with`, `reveal`, `list`, `stat`, `open`, `walk`, `origin`, `watch`, `hand-over`, `icon`, `reads` (a count, §4); `outside.appeared`, `outside.changed`, `outside.gone`, `outside.back`, `outside.moved`, `outside.forgotten` (§12) |
| `area`                     | `owner`, the only one written for now (§6)                                                                                                                                                                                                                                                                                     |
| `root`                     | The library folder a path is inside, by its ID; absent for a path outside every library folder                                                                                                                                                                                                                                 |
| `path`, or `from` and `to` | Relative to `root` when there is one, to keep the lines short; full paths otherwise; `paths` for a trash of several. A `{"op":"root"}` line with the folder's full path is written once per log file, before its first use                                                                                                     |
| `size`                     | Bytes moved, copied or written, when known                                                                                                                                                                                                                                                                                     |
| `by`, `action`, `job`      | The actor (§1); `by` is `unknown` when the context has none                                                                                                                                                                                                                                                                    |
| `begin`                    | On an `end` line, the `seq` of its `begin` line, so the two meet when other lines come between them                                                                                                                                                                                                                            |
| `step`                     | The undo step (0046 §3), on a closing `{"op":"step"}` line written when the action's step is stored, and when an undo or redo turns a step of files, so the step's ID and the action's lines meet                                                                                                                              |
| `result`                   | `ok`, `refused` (a guard said no: deleting off, name taken, no bin), `failed`, `stopped`                                                                                                                                                                                                                                       |
| `err`                      | The error's code (`name_taken`, `in_use`, `denied`, `no_recycle_bin`, …), never a sentence                                                                                                                                                                                                                                     |
| `ms`                       | How long it took                                                                                                                                                                                                                                                                                                               |
| `was`, `seen`              | On a `seen` line (§12): the size before, for a file whose size changed; how the app saw it, `watch`, `start`, `again`, `listed` or `content`                                                                                                                                                                                   |

- **A change writes its `begin` line before it touches the disk.** If that line cannot be written, the change is refused (`ErrAuditUnwritten`) and nothing moves. A change that found the log full or the disk unwritable stops; the owner's files are never changed unrecorded.
- **Each line is one write call** to a file opened for appending; the file is flushed to disk at once for `trash`, `restore` and the `step` line that ends an action, and for any other change at most a second after it. The log is opened at its first line and again after a failure, so a data folder that comes back is written to again; the last `seq` is read from the end of the newest log file then.
- **The log never holds file contents**, only paths and sizes. It stays on this machine and is never sent anywhere.

### 4. Levels

| Class     | Methods                                                                                                                                     | Recorded                                                                   |
|-----------|---------------------------------------------------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------|
| Changes   | `MakeDir`, `Rename`, `CopyFile`, `MoveFile`, `RemoveEmptyDir`, `Trash`, `Restore`, `RestoreAll`, `CreateNew` and `ReplaceOwn` with `Commit` and `Abandon` | **Always.** Not a setting                                                  |
| Hand-offs | `OpenWithSystem`, `Reveal`                                                                                                                  | Always (a program opened on a file may change it). `Icon` counts as a read |
| Reads     | `List`, `Stat`, `Walk`, `Open`, `ReadOrigin`, `Watch`, `HandOver`, `Icon`                                                                   | A setting: **Off** (default), **Counted**, **Every read**                  |

- **Counted** writes one `reads` line a minute for each caller that read (its `by` and `job`, not each action: a screen makes an action of every call): how many of each op (`counts`), and the bytes of the files opened (`bytes`). A scan of 150,000 files is a handful of lines. A tally a minute old is written with the next read counted, and every tally when the log closes.
- **Every read** is for finding a fault, and says so in the settings: a full walk writes some 150,000 lines.
- **Counted** is one line a minute per actor rather than one per job pass: the screens read too, and they have no pass.
- **The setting** is Settings › Files › "File log", stored in `library.db`'s settings under `fileLog` (`"off"`, `"counted"`, `"every"`) like the delete switch and checked in Go; it is read when the library opens. Before `library.db` is open (the start-up window), the defaults hold. Its row (boards 7 and 56) is a segmented control "Reads" with the three levels, each explained under it, and a warning with "Turn it off" while Every read is on, which stays on until the owner turns it off, also after a restart.

### 5. Rotation and limits

- `files.jsonl` becomes `files.1.jsonl` when it passes **10 MB**, the older ones move up a number, and **10 files** are kept (100 MB at most, some 500,000 changes). While another program holds `files.jsonl`, so that it cannot move up, no older file goes either (`datafiles.Rotated`). The oldest past ten is removed: it is the app's own file (`internal/datafiles/rotated.go`, named in `.golangci.yml`). Each file starts its own `root` lines, so a file read alone names its roots.
- The app never edits or shortens a log file; it only appends to the newest and renames the older ones.
- Settings › Files shows the newest file's path and size and how many older files there are (`FileLogAPI.Info`, read when the section opens), "Open the file log", which opens the File log tab, the log's viewer in the app (board 62, §11), and "Show in Explorer", which opens Explorer with `files.jsonl` selected, or the logs folder before the first line (`FileLogAPI.Reveal`; the app's own file, so not recorded, §6).
- While the log cannot be written, every change is refused (`audit_unwritten`; the refused action's toast says nothing was changed), and `filelog.state` puts a danger banner across the app with "Show the data folder" until a line is written again.

### 6. The app's own files

The gateway is for the owner's files. The app's own:

| What                                                                                                                                                        | Through the gateway                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Why                                                                                                                                       |
|-------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------|
| `library.db`, `thumbs.db`, `vectors.db`, `textvectors.db`, journals, the copies before a migration                                                          | No                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | SQLite does its own I/O; `internal/sqlitedb` stays the only place that opens or copies them (as now)                                      |
| `reflib.log`, the crash log, the file log itself                                                                                                            | No                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | A log cannot audit its own writes                                                                                                         |
| Small state in the data folder: session, window place, bootstrap, last export, comparison report, the import's unmatched lines, the update cache            | No. The session, window place, bootstrap, last export, comparison report, language, `update.json` and `restore.json` through one small writer, `internal/smallfile` (standard library only, so `smidja` and `dbcopy` write through it too; `base.WriteReplace` in `internal/app`), which writes whole through a temporary file and refuses any path outside the data folder (the bootstrap's, the default folder); the import's unmatched lines are created new, never over a file of the same name | Rewritten on every change of tabs; they are the app's, under names it chose, in a folder that may not be inside a library folder (0025)   |
| The models folder: downloads, the runtime pack, the manifest                                                                                                | No, written by the model manager (`internal/app/feature/modelmanager`) and `internal/models`, through its own part file (`internal/models/fetch/part.go`)                                                                                                                                                                                                                                                                                                                                           | The app's own files, checked by size and SHA-256                                                                                          |
| The export's scratch: its file lines, gathered before the header that counts them                                                                           | No: a file made new in the data folder (`app/base/scratch.go`) and removed when the export ends; a scratch left by an export the app ended in the middle of is removed at the next start                                                                                                                                                                                                                                                                                                            | The app's own, never in the owner's folder                                                                                                |
| The stand-ins ([0056](0056-stand-in-images-for-more-formats.md)): the picture an adapter makes of a file the worker does not decode, for the worker to read | No: written to the data folder's `standins\` (`app/base/scratch.go`), removed a minute after their last use, at shutdown and at the next start. The original they are made from is read through the gateway's `Open`                                                                                                                                                                                                                                                                                | The app's own, never in the owner's folder                                                                                                |
| Moving the models folder (`modelmanager/move.go`), old model files to the bin (`modelmanager/files.go`), moving the data folder (`datafolder/movedata.go`)  | No, as now                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | The owner's choice: these are the app's own folders, moved or cleared at the owner's request, and are not recorded with the owner's files |
| The metadata files beside the pictures ([0061](0061-sequences-and-metadata-files.md) §5)                                                                    | **Yes, area `owner`**, through `CreateNew` and, for the app's own files written again, `ReplaceOwn`                                                                                                                                                                                                                                                                                                                                                                                                 | They write into the owner's folders, when asked                                                                                           |
| The export and "Save the list"                                                                                                                              | **Yes, area `owner`**, through `CreateNew`                                                                                                                                                                                                                                                                                                                                                                                                                                                          | They write into a folder the owner chose                                                                                                  |

Every name the app gives a file in the data folder is in `internal/datafiles`, the one list Settings › Storage sorts the folder by and the uninstaller removes by; the app's own clean-ups at the start (an update's installers, the stand-ins, the scratch files) remove only the names it gives, and a test fails when a constant in `internal/app` names a file that list does not know. The copy a restore waits for (`restore.json`) is never pruned or removed.

The gateway is told the data folder and the models folder (`audit.Options.Own`); a call whose every path is inside them is not recorded, and a path inside neither is `owner`. Where a library folder and one of them overlap, which only one made before board 160's refusals can ([0025](0025-library-folder-rules-and-exclusions.md)), the innermost decides (`ownOnly`): a library folder inside the data or models folder holds the owner's files, recorded as any other; the data or models folder inside a library folder stays the app's own. The models folder's own moves, copies and trash go through the same `Files`, unrecorded by this rule.

### 7. Enforcement

`.golangci.yml` holds, with `forbidigo`'s `analyze-types: true` so a pattern matches the package, not a local name:

```yaml
forbidigo:
  analyze-types: true
  forbid:
    - pattern: ^os\.(Create|CreateTemp|OpenFile|WriteFile|Rename|Mkdir|MkdirAll|MkdirTemp|Chtimes|Chmod|Chown|Lchown|Link|Symlink|Truncate)$
      msg: "A change on disk goes through contracts.Files (ADR 0050); the app's own files are written only in the places named in .golangci.yml."
    - pattern: ^\(\*os\.File\)\.(Truncate|Chmod|Chown)$
      msg: "A change on disk goes through contracts.Files (ADR 0050)."
    - pattern: ^windows\.(MoveFile\w*|CopyFile\w*|ReplaceFile\w*|CreateDirectory\w*|RemoveDirectory\w*|SetFile\w*|CreateHardLink\w*|CreateSymbolicLink\w*)$
      msg: "Only internal/platform changes the disk (ADR 0050)."
    - pattern: ^os\.(Open|ReadFile|ReadDir|Stat|Lstat|Readlink|DirFS)$|^filepath\.(Walk|WalkDir|Glob)$
      msg: "Reading the owner's files goes through contracts.Files (ADR 0050); the app's own files are read only in the places named in .golangci.yml."
    - pattern: ^exec\.Command(Context)?$
      msg: "Programs are started only in internal/platform, internal/worker and the shell (ADR 0050)."
```

The `os.Remove`, `os.RemoveAll`, `windows.DeleteFile` and bin patterns of 0033 stand beside them. The exclusions are named in `.golangci.yml`, each with its reason: tests and the shared test packages, `cmd/`, the implementation in `internal/platform`, the file log in `internal/audit`, the databases in `internal/sqlitedb`, the models folder's own files (`internal/models/fetch`, the model manager's, §6), the data folder's files (`internal/smallfile` and the files of `internal/app` named there, §6), and starting the worker and the app. `internal/exchange` has none: the export writes through `CreateNew`.

`depguard` holds the layers: `system`, `golang.org/x/sys/windows` and `github.com/go-ole/go-ole` only in `internal/platform/windows` (`system-linux`, `golang.org/x/sys/unix` only in `internal/platform/linux`); and `one-door`, a system's package imported only by `internal/platform`. A third, `contracts-start-nothing`, keeps `os/exec` out of `internal/contracts`: the platform says how a child that shows no window is started (`Platform.WindowlessChild`, the system's attributes for the new process), and the caller sets it on its command.

### 8. Testing

- **A conformance suite**, `internal/platform/filestest` (shared code, not `_test` files, as `libtest`): every method's behaviour (no replace, `CreateNew` never empties a file of the part's name, `Commit` refuses a taken name, `ReplaceOwn` refuses a file changed since and makes none, `RemoveEmptyDir` refuses a full folder, a walk sees links without following them), run against the real implementation in `t.TempDir()` and against both fakes.
- **The fake**, `platformtest.FakeFiles` (`internal/platform/platformtest`, a package only tests import), keeps a tree in memory and records every call with its actor. Tests of the code that reads and changes the owner's files may use it; most use `platformtest.Fake`, which answers `Files` on the real disk of a test's temporary folder, with the recycle bin, watches, origins and hand-offs played from its fields, and records each call with its actor as `FakeFiles` does. Its recycle bin takes the files off the disk as the system's does, and refuses a folder, a link or a file that is not there.
- **The audit's tests**: every change writes `begin` and `end`; a log that cannot be written refuses the change and leaves the files as they were; levels; the counted reads; rotation at the limit with ten kept; `seq` carries over a restart. The reader (§11) on logs that cross rotations, with a partial last line, and while the log rotates. One test walks the methods of `contracts.Files` by reflection and fails when the decorator does not record one, so a new method cannot skip the log.
- **A test without an actor fails**: both fakes, `FakeFiles` and `Fake`, refuse a call whose context names none (`platformtest.ErrNoActor`; a hand-over, which returns no error, stops the test), and record every call with its actor, so every caller is named.

### 9. Import from a folder and explode

Both are a plan made with reads, then copies, through the transfer engine and its clash rules (board 23), in one action with one undo step:

- **Import from a folder** copies; the source stays as it was. `Walk` the source; for each file, the MD5 (read through `Open`); a file whose size and MD5 the library folder imported into already has is skipped and listed; the rest are `CopyFile`d into the library folder, keeping their subfolders (`MakeDir` for each). The log shows each copy and each folder made under one `action`.
- **Explode**: `Walk` the folder's subfolders; each file is `CopyFile`d into the folder; a file with the same size and MD5 as one already there is skipped; a different file with a taken name asks the owner, as a copy does (board 23). The subfolders stay as they were.
- **Undo** of either is the undo of a copy (0046 §3): each made file to the bin with the guards of 0033, and the folders made, if empty, removed.

Their screens and their own decisions (clashes, what the owner sees) are in [0052](0052-import-from-a-folder-and-copy-from-subfolders.md).

### 11. Reading the log

The log is read back in Go for the File log tab (board 62), never by the UI from the file:

- **`FileLogAPI.Entries(query)`** reads `files.jsonl` and the older files, newest first, and gives a page of entries. An entry is a change, its `begin` line joined with its `end` line by the `begin` field (an older end line without it, by the op, actor and paths it names), or a read: a `read` line, or a `reads` line of counts. A change whose end line is not there is `unfinished`: it runs, or the app stopped during it; `running` says which, true when its action was given in this run of the app (`Run.ThisRun`). Each entry carries the undo step of its action, from the action's `step` line, and full paths, from its file's `root` lines. The query filters by kind (changes or reads), by any of several ops, results and actors (`by`), by job, undo step, a time range (Unix milliseconds; a day range is from midnight to midnight) and a part of a path in any case, and pages by `before` (a `seq`) and a limit (200, 1,000 at most); the page says the `before` of the next.
- **`filelog.reading`** tells, after each log file read for `Entries` or `Summary`, how many are read of how many the log keeps: the tab's bar for a read that goes far back.
- **`FileLogAPI.RevealEntry(seq)`** shows an entry's file in Explorer: where a done copy, move or rename put it, else where it was; for a file sent to the recycle bin, or one gone since, the folder it was in.
- **`FileLogAPI.Summary(from, to)`** counts the entries of the local days from the one that holds `from` to the one that holds `to`, both included (the same day twice for one day; 0 leaves an end open, for all the log keeps), per op, the counted reads included, and per result, in one pass over the files that hold them: the File log tab's day or range of days (board 62). The changes seen outside the app (§12) are counted apart, per op, in `outside`, and in neither of the others.
- **`FileLogAPI.FileOf(seq)`** is the library's file at the path `RevealEntry` would show, for Show in the browser (board 155); 0 when the library has none there on disk.
- **The reader never holds the writer back.** It takes none of the writer's locks while it reads; the files are read one at a time under a lock of their own that only a rotation takes, as Windows does not rename a file open elsewhere, so a rotation waits at most for one file of 10 MB to be read. A rotation in between is counted, so the next file read is the right one. A last line without its line end is being written and is left out; a line cut short by a crash is skipped.
- It is in `internal/audit` (`read.go`, `join.go`), tested on generated logs that cross rotations, with a partial last line, and with a reader reading while the log rotates.

### 12. Changes made outside the app

The log also holds what the app saw other programs do to the files of the library folders (board 155): a third kind of entry, `outside`, beside the changes and the reads.

- **Six kinds.** `outside.appeared`, a file the library did not list there; `outside.changed`, its size or modified time is not what was listed (the app reads it again: the thumbnail, the hash and the models' reads); `outside.gone`, a file listed before and no longer there, marked missing (ADR 0024), or a subfolder gone, as one entry with the folder's path; `outside.back`, a missing or deleted file found at its path again; `outside.moved`, a new file known by its content as a missing one (ADR 0043), with where it was and where it is, and in `counts` what its row kept (`tags` confirmed, `notes`, `sources`). `outside.forgotten`: a file gone from a folder outside every library, whose row the listing dropped rather than marking it missing (ADR 0024), one entry per file, those below a subfolder gone too. A move is first a gone and an appeared, as the listing saw it, and then a moved once the file's MD5 is read and matched; the gone and the appeared stay.
- **Written by the scanner, not through the gateway.** `index.Scanner` compares each listing of a folder with what the store had listed (`FileStore.ScanState`: name, size, modified time, missing or deleted) and tells `Scanner.Seen` the differences; the identity match (`internal/app/feature/origins`) tells a move. Both reach the log through `Base.SeenOutside`, a func the assembly sets to `audit.Log.Outside`, so neither the scanner nor a feature imports the log or another feature. Nothing is changed, so there is nothing to refuse: a line that cannot be written is said in `reflib.log`.
- **Only the library folders.** A folder only browsed is not recorded: the app does not watch it, and listing it twice would not say who changed it. A folder never listed before has nothing to compare with: a walk's first listing of it (a library folder just added, a folder no longer excluded) records nothing, but a watch's records each file as appeared, since the watch saw the folder come.
- **Never the app's own.** Every change the gateway records notes its paths, at its begin and its end, but not a file opened with another program or shown in the file manager: these are recorded and change nothing, and what is changed there next is another program's work. A seen change at one of those paths, or below one, within ten minutes is the app's and is not recorded. A rename or move the app made is safe already, as the store follows it (ADR 0024); a copy, a file written, a restore from the recycle bin into a library folder needs the paths.
- **One entry per file, always.** No setting: they are few beside the app's own, and a switch would leave the question unanswered on the day it is asked. `by` is `outside`, always: the app cannot tell which program did it. `result` is `ok`; `seen` says how it was seen: `watch`, a library folder's watch while the app ran; `start`, the first walk of a library folder in this run, so a change made while the app was closed is dated by that walk; `again`, a later walk (Look again, a rescan); `listed`, the folder's listing when it was opened; `content`, the identity match. `ms` is absent: the app did not do it.
- **On screen** (board 155): What keeps Every change as the app's own, so the log opens as before, and gains Every change outside the app and its six kinds; By gains Outside the app; Everything is the three kinds together. The summary says how many were seen outside the app on the days chosen and how many are gone, each with Show, which sets What. The chosen entry says what was seen, how and when, and leads to the file in the browser and in Explorer, or, for a file gone, to Missing files and its folder.

## Alternatives considered

- **A table in `library.db`**: decided against by the owner. A file can be read when the database cannot be opened, which is when it is most wanted, and it costs the library nothing.
- **Logging in each caller**: what there is now for the delete. It misses the next caller, and nothing makes it complete.
- **Auditing inside `internal/platform`**: would put a system-free concern in the OS package and make every system's implementation repeat it. A decorator wraps any `Files`, the fake included.
- **Recording every read by default**: a scan writes 150,000 lines and buries the changes. Counted reads give the shape at a few lines a minute.
- **Routing the databases through the gateway**: SQLite does its own I/O; wrapping it would mean a custom VFS for no gain over `internal/sqlitedb` being the only opener.

## Consequences

- One place answers "what did the app do to my drive, and when, and why": the file log, searchable with any tool that reads JSON Lines.
- The ways an owner's file could be emptied or replaced (the export's old part file, its rename, "Save the list") are gone.
- A change costs one more line written, twice; at the rate of copies and moves this is far below the disk's own work.
- A full or unwritable data folder stops every change to the owner's files until it is fixed; reads go on.
- Every caller of a file operation carries a context with an actor; the watches' callbacks get the job's.
