# 0050: One gateway for file operations, with a log of every change

Status: Proposed. Adds to [0033](0033-deleting-is-an-option-with-guards.md) and [0046](0046-phase-3b-views-undo-export-and-update-path.md) §3. Nothing is built until the owner agrees; the questions are at the end.

## Context

The owner: "the go file api should go through a single point, a single interface API we create, so each operation can be logged/audited (to not destroy the drive); we should not persist all though, maybe reads etc can be skipped". Decided already: the record is a rotating, append-only JSON Lines file in the data folder, not a table; changes are always recorded; reads, lists and stats are off by default. Two features to come will use it: **import from a folder** (copy files into a library folder, keeping subfolders, skipping files with an MD5 the library has) and **explode** (copy every file from the subfolders into the folder).

What there is today ([inventory](../file-gateway-inventory.md)):

- **Most changes already go through `contracts.Platform`**: `Trash`, `Restore`, `Rename`, `CopyFile`, `MoveFile`, `RemoveEmptyDir`, each with the guards of 0033. Outside `internal/platform` itself, every change to the owner's drives but nine reaches the disk through `Platform`.
- **Nine do not.** New folders are made with `os.Mkdir` in `internal/transfer/run.go:77`, `internal/app/fileops.go:81` and `internal/app/undofiles.go:178`, and with `os.MkdirAll` in `undofiles.go:332` and `:340`. The export writes `<name>.part` with `O_TRUNC` in the folder the owner chose, then renames it with `os.Rename`, which on Windows replaces a file that took the name meanwhile (`internal/exchange/part.go:29`, `:65`, `:83`, `:93`). "Save the list" writes with `os.Create`, which empties a file the owner picked (`internal/app/importrest.go:173`).
- **Reads are everywhere**: 75 places list, stat, open, walk or watch the owner's files, or hand a path to the worker, in `internal/index`, `internal/sources`, `internal/transfer`, `internal/app` and `internal/platform`.
- **Nothing records a change in one place.** `reflib.log` has some (the delete logs every path, ADR 0033), mixed with everything else, and it is rotated at 5 MB with one old file kept.
- The linter forbids `os.Remove`, `os.RemoveAll`, `windows.DeleteFile` and emptying the bin outside named places. Nothing else.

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
	// CreateNew writes a new file at path: under a part name of its own,
	// made only if free, and given path on Commit only if path is free.
	CreateNew(ctx context.Context, path string) (NewFile, error)

	// Hand-offs to the system.
	OpenWithSystem(ctx context.Context, path string) error
	Reveal(ctx context.Context, path string) error
	Icon(ctx context.Context, name string, size int) ([]byte, error)
}

// NewFile is a file being written by CreateNew.
type NewFile interface {
	io.Writer
	Commit() error // ErrNameTaken when path was taken meanwhile; the part is dropped
	Abandon()      // drops the part, and only the part this call made
}
```

- **`Entry`** is name, path, size, changed and created times, folder, link, hidden: what the scanner reads from a listing today, so a listing costs no extra call.
- **`ReadFile`** is `io.ReadSeekCloser` plus `Stat`.
- **The guards of 0033 move with the methods**, unchanged: the bin checked per volume, the shell's questions never answered with yes, no replace on copy, move or rename, the source checked after a move.
- **`CreateNew` closes the holes of `exchange.Part`**: the part's name is new for each call (`<name>.<random>.part`) and made with `CREATE_NEW`, so an owner's file is never emptied; `Commit` renames with `MoveFileEx` without `MOVEFILE_REPLACE_EXISTING`, so nothing that took the name is replaced; `Abandon` removes the part by the handle it holds, never by name.
- **The actor** rides on the context: `contracts.WithActor(ctx, Actor{By, Action, Job})`. `By` names the caller (`ui.rename`, `ui.delete`, `ui.undo`, `job.transfer`, `job.scan`, `job.import`); `Action` is one ID for everything one owner's action or one job's pass does; `Job` is the job's kind from the Queue (0048). A UI service makes the actor where the call arrives; a job makes one per pass.
- **What stays out**: `CheckName` stays on `Platform` (it touches no file). `FreeSpace` and `DriveKind` stay on `Platform`; they read a drive, not a file.

### 2. Where it lives

- **The real implementation** is `internal/platform`'s, built from the code that is there now (`trash_windows.go`, `copy_windows.go`, `rename_windows.go`, `watch_windows.go`, `shell_windows.go`, `icon_windows.go`, the listing). OS-specific code stays only there, as now.
- **The audit** is `internal/audit`: `audit.Wrap(files contracts.Files, log *audit.Log, levels func() audit.Levels) contracts.Files`. It knows no system; it calls the files it wraps and writes records.
- **The shell** builds one `Files` at start, wraps it once, and hands the wrapped one to everything: the scanner, the watches, the sources, the hasher, the thumbnails and the describe jobs (for `HandOver`), the transfer engine, the file services, undo, export and import. Nothing gets the unwrapped one.
- `transfer.Disk` becomes `contracts.Files`.

### 3. The record

One JSON object per line, in `logs/files.jsonl` in the data folder:

```json
{"t":1764583323123,"seq":4182,"phase":"begin","op":"move","area":"owner","from":"D:\\Ref\\a.png","to":"D:\\Ref\\cats\\a.png","by":"job.transfer","action":"a1764583320001-7","job":"transfer"}
{"t":1764583323140,"seq":4183,"phase":"end","op":"move","area":"owner","from":"D:\\Ref\\a.png","to":"D:\\Ref\\cats\\a.png","size":482113,"by":"job.transfer","action":"a1764583320001-7","job":"transfer","result":"ok","ms":17}
```

| Field | Holds |
|---|---|
| `t` | Unix milliseconds |
| `seq` | A number that only grows, across files and restarts: a gap shows a lost line |
| `phase` | `begin` before a change, `end` after it; a read has one line, `read` |
| `op` | `mkdir`, `rename`, `copy`, `move`, `rmdir`, `trash`, `restore`, `create`, `commit`, `abandon`, `open-with`, `reveal`, `list`, `stat`, `open`, `walk`, `origin`, `watch`, `hand-over`, `reads` (a count, §4) |
| `area` | `owner` or `app` (§6) |
| `path`, or `from` and `to` | Full paths, as given; `paths` for a trash of several |
| `size` | Bytes moved, copied or written, when known |
| `by`, `action`, `job` | The actor (§1); `by` is `unknown` when the context has none |
| `step` | The undo step (0046 §3), on a closing `{"op":"step"}` line written when the action's step is stored, so the step's ID and the action's lines meet |
| `result` | `ok`, `refused` (a guard said no: deleting off, name taken, no bin), `failed`, `stopped` |
| `err` | The error's code (`name_taken`, `in_use`, `denied`, `no_recycle_bin`, …), never a sentence |
| `ms` | How long it took |

- **A change writes its `begin` line before it touches the disk.** If that line cannot be written, the change is refused (`ErrAuditUnwritten`) and nothing moves. A change that found the log full or the disk unwritable stops; the owner's files are never changed unrecorded.
- **Each line is one write call** to a file opened for appending; the file is flushed to disk at the end of every action, and at once for `trash` and `restore`.
- **The log never holds file contents**, only paths and sizes. It stays on this machine and is never sent anywhere.

### 4. Levels

| Class | Methods | Recorded |
|---|---|---|
| Changes | `MakeDir`, `Rename`, `CopyFile`, `MoveFile`, `RemoveEmptyDir`, `Trash`, `Restore`, `CreateNew` with `Commit` and `Abandon` | **Always.** Not a setting |
| Hand-offs | `OpenWithSystem`, `Reveal` | Always (a program opened on a file may change it). `Icon` counts as a read |
| Reads | `List`, `Stat`, `Walk`, `Open`, `ReadOrigin`, `Watch`, `HandOver`, `Icon` | A setting: **Off** (default), **Counted**, **Every read** |

- **Counted** writes one `reads` line a minute for each actor that read: how many of each op, and the bytes opened. A scan of 150,000 files is a handful of lines.
- **Every read** is for finding a fault, and says so in the settings: a full walk writes some 150,000 lines.
- **The setting** is Settings › Files › "File log", stored in `library.db`'s settings like the delete switch and checked in Go. Before `library.db` is open (the start-up window), the defaults hold.

### 5. Rotation and limits

- `files.jsonl` becomes `files.1.jsonl` when it passes **10 MB**, the older ones move up a number, and **10 files** are kept (100 MB at most, some 500,000 changes). The oldest past ten is removed: it is the app's own file (named in `.golangci.yml`).
- The app never edits or shortens a log file; it only appends to the newest and renames the older ones.
- Settings › Files shows "Show the file log", which opens the logs folder in Explorer.

### 6. The app's own files

The gateway is for the owner's files. The app's own:

| What | Through the gateway | Why |
|---|---|---|
| `library.db`, `thumbs.db`, `vectors.db`, journals, the copies before a migration | No | SQLite does its own I/O; `internal/sqlitedb` stays the only place that opens or copies them (as now) |
| `reflib.log`, the crash log, the file log itself | No | A log cannot audit its own writes |
| Small state in the data folder: session, window place, bootstrap, last export, comparison report, the import's unmatched lines, the update cache | No, but through one small writer, `internal/app`'s `writeReplace`, which refuses any path outside the data folder | Rewritten on every change of tabs; they are the app's, under names it chose, in a folder that may not be inside a library folder (0025) |
| The models folder: downloads, the runtime pack, the manifest | No, written in `internal/models` as now | The app's own files, checked by size and SHA-256 |
| **Changes that may reach a place the owner uses**: moving the models folder (`models/move.go`), old model files to the bin (`models/files.go:100`), moving the data folder (`app/movedata.go`) | **Yes, area `app`**, always recorded | The folder is one the owner chose, possibly beside their own files; a bin trip belongs in the same record as the owner's |
| The export and "Save the list" | **Yes, area `owner`**, through `CreateNew` | They write into a folder the owner chose |

The gateway is told the data folder and the models folder at start; a path inside neither is `owner`.

### 7. Enforcement

`.golangci.yml` gets, in the step that turns it on (§10), with `forbidigo`'s `analyze-types: true` so a pattern matches the package, not a local name:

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
    # with the last step: reads too
    - pattern: ^os\.(Open|ReadFile|ReadDir|Stat|Lstat|Readlink|DirFS)$|^filepath\.(Walk|WalkDir|Glob)$
      msg: "Reading the owner's files goes through contracts.Files (ADR 0050)."
    - pattern: ^exec\.Command(Context)?$
      msg: "Programs are started only in internal/platform, internal/worker and the shell (ADR 0050)."
```

The existing `os.Remove`, `os.RemoveAll`, `windows.DeleteFile` and bin patterns stay. Exclusions, each with its reason as today: `_test.go` and the shared test packages; `^cmd/`; `^internal/platform/` (the implementation); `^internal/audit/` (the log); `^internal/sqlitedb/` (the databases); `^internal/models/` (the models folder, §6); `^internal/app/(logfile|datafolder|session|windowplace|lastexport|comparisonrun|importrest|about|startcheck)\.go$` (the data folder, §6); `^internal/worker/client\.go$` and `^startup\.go$` (starting the worker and the app); `^shell\.go$` (the crash log). `internal/exchange` loses its exclusion: `Part` goes to the models only, which pass it a path in their folder, and the export moves to `CreateNew`.

`depguard` is turned on with one rule: `golang.org/x/sys/windows` and `github.com/go-ole/go-ole` only in `internal/platform`. That is the rule in AGENTS.md today, written down by convention only.

### 8. Testing

- **A conformance suite**, `internal/platform/filestest` (shared code, not `_test` files, as `libtest`): every method's behaviour (no replace, `CreateNew` never empties a file of the part's name, `Commit` refuses a taken name, `RemoveEmptyDir` refuses a full folder, a walk sees links without following them), run against the real implementation in `t.TempDir()` and against the fake.
- **The fake**, `platform.FakeFiles`, keeps a tree in memory and records every call with its actor. Tests of the scanner, transfer, undo, export and import use it instead of the disk where they can.
- **The audit's tests**: every change writes `begin` and `end`; a log that cannot be written refuses the change and leaves the files as they were; levels; the counted reads; rotation at the limit with ten kept; `seq` carries over a restart. One test walks the methods of `contracts.Files` by reflection and fails when the decorator does not record one, so a new method cannot skip the log.
- **A test without an actor fails**: the fake refuses a context with none, so every caller is named.

### 9. Import from a folder and explode

Both are a plan made with reads, then copies, through the transfer engine and its clash rules (board 23), in one action with one undo step:

- **Import from a folder**: `Walk` the source; for each file, the MD5 (read through `Open`); a file whose size and MD5 the library has is skipped and listed; the rest are `CopyFile`d into the library folder, keeping their subfolders (`MakeDir` for each). The log shows each copy and each folder made under one `action`.
- **Explode**: `Walk` the folder's subfolders; each file is `CopyFile`d into the folder; a file with the same size and MD5 as one already there is skipped; a different file with a taken name gets a free name (question 7). The subfolders stay as they were.
- **Undo** of either is the undo of a copy (0046 §3): each made file to the bin with the guards of 0033, and the folders made, if empty, removed.

Their screens are drawn on the canvas before any code, as every screen is; their own decisions (clashes, what the owner sees) go into their own ADR.

### 10. The way there, in small steps

Each step is one change, merged on its own, with the tests passing and the app behaving as before:

1. **The interface and the real implementation.** `contracts.Files`, `Entry`, `NewFile`, `Actor`; `internal/platform` implements it from the code it has; `Platform` loses the file methods; the fake and the conformance suite. Callers switch mechanically, the actor `unknown` for now. No behaviour changes.
2. **The audit.** `internal/audit` with the log, rotation, the decorator and its tests; the shell wraps `Files` once. Changes are recorded from here on; reads at the default, off.
3. **The changes that went around.** `os.Mkdir` and `os.MkdirAll` in transfer, file operations and undo become `MakeDir`; the export and "Save the list" use `CreateNew`; `exchange.Part` is left to the models. The linter's rules for changes go on, with their exclusions.
4. **Actors.** Every UI service and every job puts its actor on the context; undo writes the `step` line. The fake refuses a call without one.
5. **The app's area.** Moving the models folder, its files to the bin and moving the data folder go through `Files` with area `app`.
6. **Reads.** The scanner, the watches, the sources, the hasher, the transfer's plan, the delete's and undo's checks and the worker's hand-overs through `Files`; the setting and the counted reads; the linter's rules for reads and `exec` go on. The settings' row is drawn on the canvas first.
7. Import from a folder and explode, on their own boards and ADR.

## Alternatives considered

- **A table in `library.db`**: decided against by the owner. A file can be read when the database cannot be opened, which is when it is most wanted, and it costs the library nothing.
- **Logging in each caller**: what there is now for the delete. It misses the next caller, and nothing makes it complete.
- **Auditing inside `internal/platform`**: would put a system-free concern in the OS package and make every system's implementation repeat it. A decorator wraps any `Files`, the fake included.
- **Recording every read by default**: a scan writes 150,000 lines and buries the changes. Counted reads give the shape at a few lines a minute.
- **Routing the databases through the gateway**: SQLite does its own I/O; wrapping it would mean a custom VFS for no gain over `internal/sqlitedb` being the only opener.

## Consequences

- One place answers "what did the app do to my drive, and when, and why": the file log, searchable with any tool that reads JSON Lines.
- The three ways an owner's file can be emptied or replaced today (the export's part, its rename, "Save the list") are gone with step 3.
- A change costs one more line written, twice; at the rate of copies and moves this is far below the disk's own work.
- A full or unwritable data folder stops every change to the owner's files until it is fixed; reads go on.
- Every caller of a file operation carries a context with an actor; the few that have none now (the watches' callbacks) get the job's.

## Questions for the owner

1. **When the log cannot be written, is the change refused?** Recommended: yes. Nothing on the drive changes unrecorded; the cost is that a full data drive stops copies, moves and deletes until there is room.
2. **Are "Open with the system's program" and "Show in Explorer" recorded always, like changes?** Recommended: yes for "Open with" (the program may change the file), and "Show in Explorer" with it, since both are rare and the owner's own clicks.
3. **Size of the log: 10 MB a file and 10 files kept (100 MB, some 500,000 changes)?** And may the app remove the oldest file past ten, as its own file, or should old files be kept until the owner removes them?
4. **Counted reads: one line a minute per caller**, or one per job pass?
5. **The app's small state files** (session, window place, the update cache and the like) **not recorded**, written only inside the data folder by one writer that refuses any other path. Agreed?
6. **Moving the models folder, its old files to the bin, and moving the data folder recorded with the owner's changes** (area `app`). Agreed?
7. **Explode: a file with a name already taken in the folder but different content** gets a free name (`name (2).png`), or the owner is asked as in a copy (board 23)? And is a file with the same size and MD5 skipped, or counted as a duplicate (0043)?
8. **Import from a folder: is "skip same MD5" against the whole library, or only the library folder imported into?** And does import copy (the source stays) or move?
9. **Should the app show the file log on a screen** (a list with filters by action and op), or is "Show the file log" in Explorer enough for now?
10. **Full paths in the log**: the log stays on this machine; is a full path per line acceptable, or should paths inside a library folder be written relative to it?
