# Where Go touches the file system

The inventory behind [ADR 0050](adr/0050-one-gateway-for-file-operations.md), taken on `main` at `866e7cf` (2026-12-01). Every place outside `cmd/` and the tests where Go reads or changes a file, lists a folder, watches one, or hands a path to another program.

## Classes

| Class | Means | Under the gateway |
|---|---|---|
| **OR** | Reads an owner's file or folder: list, stat, open, origin, watch, or hands its path to the worker, which reads it | Yes, as a read |
| **OC** | Changes something on the owner's drives: makes, renames, copies, moves, recycles, restores, or writes a new file in a place the owner chose | Yes, as a change, always recorded |
| **OH** | Hands an owner's path to the system: open with its program, show in Explorer, the file's icon | Yes, as a hand-off; the icon is recorded as a read (ADR §4) |
| **AD** | The app's own data: the databases, the log, the small state files in the data folder, the models folder, the app's own processes | No, or in part; see the ADR's §6 |
| **X** | Build time or tests only | No |

The worker (`worker/`, Zig) reads the owner's images by the path Go gives it and writes nothing (`worker/src/os.zig` has `readFile` only). Its reads are counted where Go hands the path over.

## Counts

| Class | Sites |
|---|---|
| OR | 75 |
| OC | 39 |
| OH | 12 |
| AD | 94, and SQLite's own I/O |
| X | the files listed at the end |

A site is one line number below; a row with three line numbers counts three. Calls inside `internal/platform` are counted with the rest: they become the gateway's real implementation.

## The riskiest places

1. **`internal/exchange/part.go:29`, `:65`, `:93`, `:99`**: the export writes `<name>.part` with `O_TRUNC` in the folder the owner chose, and removes it when stopped. An owner's file that happens to be called `export.jsonl.part` is emptied and then deleted for good; the check at `:26` looks at the final name only. The same code writes model downloads, where the folder is the app's.
2. **`internal/exchange/part.go:83`**: `os.Rename` of the part onto the export's name. On Windows Go's `os.Rename` replaces what is there (`MOVEFILE_REPLACE_EXISTING`); the `Lstat` at `:79` leaves a gap in which a file the owner puts there is replaced.
3. **`internal/app/importrest.go:173`**: "Save the list" writes with `os.Create` to a path the owner picked: it empties an existing file. The save dialog's own question is the only guard.
4. **`internal/app/undofiles.go:332`, `:340`**: undo makes the whole chain of missing folders with `os.MkdirAll`, outside `Platform`, with nothing logged.
5. **`internal/transfer/run.go:77`, `internal/app/fileops.go:81`, `internal/app/undofiles.go:178`**: new folders on the owner's drives with `os.Mkdir`, outside `Platform`. Harmless in effect (a make never replaces), but outside every guard and log.
6. **`internal/models/files.go:100`, `internal/models/move.go:109`, `:174`**: the models folder, which the owner may have placed anywhere, is renamed, copied and sent to the bin through `Platform`. Guarded by the manifest's sizes and SHA-256 (ADR 0047 §4), but not recorded beside the owner's changes.
7. **`internal/app/movedata.go:218`, `:231`**: moving the data folder renames and creates files in a folder the owner chose; `os.Create` empties a file of that name.

Step 3 of the ADR closed 1 to 5: the export and "Save the list" write through `Files.CreateNew`, and the folders through `Files.MakeDir`. 6 and 7 stay outside the gateway by the ADR's §6. Step 5 moved every OR and OH place below outside `internal/platform` onto `Files` (the worker's paths as `HandOver`), and the linter now refuses `os.Open`, `os.ReadFile`, `os.ReadDir`, `os.Stat`, `os.Lstat`, `os.Readlink`, `filepath.Walk`, `WalkDir`, `Glob` and `exec.Command` outside the places ADR 0050 §7 names; the line numbers below are those of the inventory's commit.

Everything else that changes the owner's files already goes through `Platform` (`Trash`, `Restore`, `Rename`, `CopyFile`, `MoveFile`, `RemoveEmptyDir`) with the guards of ADR 0033.

## By package

### `internal/platform` (becomes the gateway's real implementation)

| Where | Call | Class | Note |
|---|---|---|---|
| `trash_windows.go:27` | `Trash` | OC | Entry; checks every path first |
| `trash_windows.go:52` | `os.Lstat` | OR | A path still there after the move is an error |
| `trash_windows.go:89` | `os.Lstat` | OR | Only plain files |
| `trash_windows.go:165` | `windows.CreateFile` | OR | Handle for `GetFinalPathNameByHandle` (the real volume) |
| `trash_windows.go:402` | `IFileOperation.PerformOperations` | OC | The move to the bin |
| `trash_windows.go:445` | `Restore` | OC | Out of the bin, for undo |
| `trash_windows.go:450`, `:456` | `os.Lstat` | OR | Name free before, file there after |
| `trash_windows.go:485` | `InvokeVerb "undelete"` | OC | The shell's own restore |
| `rename_windows.go:30` | `windows.MoveFileEx` (no replace) | OC | `Rename` |
| `platform.go:46`, `:47` | `os.Lstat` | OR | Other systems' `Rename`: a taken name |
| `platform.go:55` | `os.Rename` | OC | Other systems' `Rename`; replaces on some systems, hence the check |
| `copy_windows.go:102` | `CopyFileExW` (fail if exists) | OC | `CopyFile` |
| `copy_windows.go:118` | `MoveFileWithProgressW` | OC | `MoveFile`, also to another drive |
| `copy_windows.go:134`, `:141` | `os.Lstat`, `os.SameFile` | OR | The source still there after a move |
| `copy_windows.go:158` | `windows.RemoveDirectory` | OC | `RemoveEmptyDir` |
| `copy.go:23` | `os.Open` | OR | The portable copy |
| `copy.go:32` | `os.OpenFile(O_EXCL)` | OC | Never replaces |
| `copy.go:44` | `os.Chtimes` | OC | The copy's changed time |
| `copy.go:47` | `os.Remove` | OC | The part this copy wrote (named in `.golangci.yml`) |
| `copy.go:78` | `os.ReadDir` | OR | `RemoveEmptyDir` elsewhere |
| `windows.go:80` | `os.Stat` | OR | `Places`: the known folders that exist |
| `windows.go:102` | `os.Open(":Zone.Identifier")` | OR | `ReadOrigin`: the download's origin |
| `windows.go:118` | `os.Stat` | OR | `ReadOrigin`: no stream or no file |
| `windows.go:212` | `os.Stat` | OR | `CreatedTime` |
| `watch_windows.go:81` | `windows.CreateFile` | OR | The watched folder's handle |
| `watch_windows.go:105` | `ReadDirectoryChanges` | OR | `Watch` |
| `watch_windows.go:170` | `windows.CreateFile` | OR | Watch: the root's identity |
| `watch_windows.go:212`, `:216` | `os.Lstat` | OR | A changed entry is a folder |
| `icon_windows.go:115` | `FileIcon` | OH | Reads a program's or shortcut's own icon |
| `shell_windows.go:35` | `exec.Command("explorer.exe")` | OH | Reveal |
| `shell_windows.go:45` | `os.Stat` | OR | `Open`: the file is there |
| `shell_windows.go:59` | `ShellExecute` | OH | `Open` with the system's program |
| `shell_windows.go:76` | `ShellExecute(verb)` | OH | Open a folder |
| `shell_windows.go:105` | `SHOpenFolderAndSelectItems` | OH | `RevealInFileManager` |
| `other.go:113` | `os.Stat` | OR | `Open` on other systems |
| `other.go:120` | `exec.Command(opener)` | OH | `Open` on other systems |
| `other.go:141` | `os.Stat` | OR | `CreatedTime` on other systems |
| `other.go:158` | `os.Stat` | OR | `Places` on other systems |
| `gpuinfo.go:15` | `os.Stat` | AD | The VC++ DLLs in the system folder; not the owner's |
| `windows.go:57` | `windows.SetFileAttributes` | X | `MarkHidden`, for tests |
| `fake.go:274` | `os.Lstat` | X | The fake |

### `internal/transfer` (copy and move, board 23)

| Where | Call | Class | Note |
|---|---|---|---|
| `plan.go:62` | `os.Lstat` | OR | The source |
| `plan.go:96` | `os.Lstat` | OR | A link or junction on the way |
| `plan.go:113` | `os.Readlink` | OR | Where a link points |
| `plan.go:125` | `os.Lstat` | OR | The clash at the destination |
| `plan.go:156` | `filepath.WalkDir` | OR | A folder's files |
| `plan.go:189` | `filepath.WalkDir` | OR | A folder's size |
| `plan.go:205`, `:218`, `:223`, `:235` | `os.Lstat`, `os.Stat` | OR | Is a folder, is there, its size |
| `run.go:77` | `os.Mkdir` | OC | **Outside `Platform`**: destination folders |
| `run.go:102` | `Disk.RemoveEmptyDir` | OC | Folders a move emptied |
| `run.go:154` | `Disk.Rename` | OC | A move on one drive |
| `run.go:222`, `:224` | `Disk.MoveFile`, `Disk.CopyFile` | OC | The copy or move itself |
| `run.go:192` | `os.Lstat` | OR | The clash again, at the moment of writing |
| `run.go:248` | `Disk.Rename` | OC | A replacing file takes its name |
| `run.go:264` | `Disk.MoveFile` | OC | A replacing file goes back when the bin refused |
| `run.go:285`, `:286` | `os.Stat`, `os.SameFile` | OR | The same file at both ends |
| `run.go:326` | `os.Lstat` | OR | A stopped move: the source still there |

### `internal/index` (scanner and watches)

| Where | Call | Class | Note |
|---|---|---|---|
| `scanner.go:49` | `os.ReadDir` | OR | Listing a folder |
| `scanner.go:233` | `os.ReadDir` | OR | Walking a library folder |
| `rules.go:35` | `os.Lstat` | OR | The owner's `.ignore` file |
| `watch.go:67` | `Platform.Watch` | OR | Library folders and the open folder |
| `watch.go:284` | `os.Lstat` | OR | The root still there |
| `watch.go:319` | `os.Lstat` | OR | A new folder is hidden |

### `internal/sources` (origins and sidecars)

| Where | Call | Class | Note |
|---|---|---|---|
| `read.go:152` | `Origins.ReadOrigin` | OR | The Zone.Identifier stream |
| `read.go:197` | `os.ReadDir` | OR | Sidecars beside the file |
| `read.go:211` | `os.Open` | OR | A sidecar's text |

### `internal/app`, the owner's files

| Where | Call | Class | Note |
|---|---|---|---|
| `hasher.go:282` | `os.Open` | OR | MD5 of a file |
| `thumbs.go:303` | worker `ThumbnailParams.Path` | OR | The worker reads the file |
| `thumbs.go:389` | worker `ThumbnailParams.Path` | OR | The preview |
| `thumbs.go:413` | `os.Stat` | OR | The folder can be reached |
| `describejob.go:211` | worker `View.ImagePath` | OR | Taggers and embedders read the file |
| `fileops.go:81` | `os.Mkdir` | OC | **Outside `Platform`**: New folder |
| `fileops.go:114` | `Platform.Rename` | OC | Rename a file |
| `fileops.go:167` | `Platform.Rename` | OC | Rename a folder |
| `fileops.go:128`, `:273` | `os.Lstat` | OR | Size and time after; a name free |
| `delete.go:74`, `:128` | `os.Lstat` | OR | The file is as the row says; gone after |
| `delete.go:96` | `Platform.Trash` | OC | Delete (ADR 0033) |
| `transfers.go:30` | `transfer.New(k.Plat, …)` | OC | The engine's disk is `Platform` |
| `transfers.go:136` | `Platform.Trash` | OC | A replaced file to the bin |
| `transfers.go:434` | `os.Stat` | OR | The destination is a folder |
| `undofiles.go:97`, `:115` | `os.Lstat` | OR | The file is as the step left it; the name free |
| `undofiles.go:178` | `os.Mkdir` | OC | **Outside `Platform`**: a new folder made again |
| `undofiles.go:186` | `os.ReadDir` | OR | A new folder is still empty |
| `undofiles.go:189` | `Platform.RemoveEmptyDir` | OC | Undo a new folder |
| `undofiles.go:211` | `Platform.Restore` | OC | Undo a delete |
| `undofiles.go:313` | `Platform.RemoveEmptyDir` | OC | Folders a copy made, undone |
| `undofiles.go:332`, `:340` | `os.MkdirAll` | OC | **Outside `Platform`**: folders a move back needs |
| `missing.go:108` | `os.Lstat` | OR | A missing file is still missing |
| `away.go:39`, `:42` | `os.Stat` | OR | A folder or its drive can be reached |
| `libdirs.go:20` | `os.Stat` | OR | A library folder exists |
| `pins.go:149`, `:226` | `os.Stat` | OR | A pinned place exists |
| `icons.go:91` | `Platform.FileIcon` | OH | A file's own icon |
| `icons.go:118` | `os.Stat` | OR | The icon's cache key |
| `export.go:71` | `os.Lstat` | OR | The export's name is free |
| `export.go:88` | `exchange.NewPart(job.path)` | OC | The export, in a folder the owner chose |
| `export.go:208` | `os.Stat` | OR | The export's size when done |
| `exportapi.go:134` | `os.Stat` | OR | An export's roots exist here |
| `exportapi.go:175` | `Platform.RevealInFileManager` | OH | Show the export |
| `importrest.go:173` | `os.Create` | OC | **Empties an existing file**: "Save the list" to a path the owner picked |
| `import.go:42` | `os.Open` | OR | Reading an export file |
| `lastexport.go:33` | `os.Stat` | OR | The last export still there |
| `library.go:226` | `Platform.RevealInFileManager` | OH | Show in Explorer |
| `library.go:238` | `Platform.Open` | OH | Open with the system's program |
| `nav.go:208` | `Platform.RevealInFileManager` | OH | Show a folder |
| `exclusions.go:151` | `Platform.RevealInFileManager` | OH | Show the `.ignore` file |

### `internal/exchange` (part files: exports and model downloads)

| Where | Call | Class | Note |
|---|---|---|---|
| `part.go:26`, `:41`, `:79` | `os.Lstat` | OR | The final name is free |
| `part.go:29` | `os.OpenFile(O_TRUNC)` | OC | **Empties an existing `<name>.part`** |
| `part.go:44` | `os.OpenFile` | OC | A download's part, resumed |
| `part.go:65` | `os.OpenFile(O_TRUNC)` | OC | **Empties an existing scratch part** |
| `part.go:83` | `os.Rename` | OC | **Replaces** what took the name since `:79` |
| `part.go:93`, `:99` | `os.Remove` | OC | The part and the scratch (named in `.golangci.yml`) |

### The app's own data

| Where | Call | Class | Note |
|---|---|---|---|
| `sqlitedb/db.go:45` | `os.MkdirAll` | AD | The data folder |
| `sqlitedb/db.go:70`, `:87` | `os.Stat` | AD | A database exists |
| `sqlitedb/state.go:34`, `:135` | `os.Stat` | AD | |
| `sqlitedb/state.go:138` | `os.Rename` | AD | A database put back |
| `sqlitedb/state.go:143`, `:148` | `os.Open`, `os.OpenFile(O_EXCL)` | AD | A database copied |
| `sqlitedb/state.go:104`, `migrate.go:93` | `fs.Glob` | AD | Embedded migrations, not the disk |
| `sqlitedb/migrate.go:183` | `os.Rename` | AD | The copy before a migration |
| `sqlitedb/migrate.go:208` | `os.Remove` | AD | That copy, after (named in `.golangci.yml`) |
| `sqlitedb/backup.go:38` | `os.ReadDir` | AD | Copies kept |
| `sqlitedb/aside.go:73`, `:121` | `os.Stat` | AD | Journals; a copy set aside |
| `sqlitedb/check.go:121` | `os.Stat` | AD | The size checked |
| SQLite through Bun | the driver's own I/O | AD | `library.db`, `thumbs.db`, `vectors.db` and their journals |
| `app/logfile.go:31`, `:42`, `:79` | `os.MkdirAll`, `os.OpenFile`, `os.Rename` | AD | `logs/reflib.log`, rotated at 5 MB |
| `shell.go:93` | `os.OpenFile` | AD | The crash log |
| `app/datafolder.go:59`, `:121`, `:198` | `os.ReadFile`, `os.Stat`, `os.ReadDir` | AD | The bootstrap file; databases in a folder |
| `app/datafolder.go:111`, `:134` | `os.MkdirAll` | AD | The data folder |
| `app/datafolder.go:147`–`:152` | `os.WriteFile`, `os.Rename` | AD | `writeReplace`: bootstrap, window place, tagger comparison |
| `app/datafolder.go:175` | `Platform.Open` | AD | Open the data folder |
| `app/movedata.go:82` | `Platform.Open` | AD | Open the folder kept |
| `app/movedata.go:120`, `:215` | `os.Stat`, `os.Lstat` | AD | The new data folder |
| `app/movedata.go:218` | `os.Rename` | AD | Copies of a failed move set aside, in a folder the owner chose |
| `app/movedata.go:226`, `:231` | `os.Open`, `os.Create` | AD | Copying the databases; `os.Create` empties a file of that name |
| `app/session.go:55`, `:73` | `os.ReadFile`, `os.WriteFile` | AD | The open tabs |
| `app/windowplace.go:32`, `:49` | `os.ReadFile`, `writeReplace` | AD | The window's place |
| `app/lastexport.go:25`, `:46` | `os.ReadFile`, `os.WriteFile` | AD | The last export's record |
| `app/comparisonrun.go:231`, `:237` | `writeReplace`, `os.ReadFile` | AD | The tagger comparison's report |
| `app/importrest.go:28` | `os.Create` | AD | The unmatched lines of an import, in the data folder |
| `app/importrest.go:97` | `filepath.Glob` | AD | Those files |
| `app/about.go:73`, `:77`, `:124`, `:130` | `os.Executable`, `os.Stat`, `filepath.Glob` | AD | The app's build; database copies |
| `app/startcheck.go:71` | `os.Stat` | AD | Journals at start |
| `databases.go:119` | `RevealInFileManager` | AD | Show the log |
| `databases.go:125` | `os.Stat` | AD | |
| `app/app.go:58` | `RevealInFileManager` | AD | Show the log |
| `app/workermodels.go:105` | `os.Stat` | AD | The tokenizer file |
| `models/download.go:99` | `exchange.OpenPart` | AD | A model's download |
| `models/download.go:187` | `os.Open` | AD | Its SHA-256 |
| `models/files.go:100` | `Platform.Trash` | AD | **Old model files to the bin** after a move to another drive |
| `models/files.go:117` | `filepath.WalkDir` | AD | Folders left empty |
| `models/files.go:125` | `Platform.RemoveEmptyDir` | AD | Those folders |
| `models/folder.go:106`, `:147` | `os.Stat` | AD | The models folder |
| `models/folder.go:135` | `exchange.NewPart` | AD | The write probe |
| `models/check.go:158`, `:172` | `os.MkdirAll`, `os.WriteFile` | AD | The known-answer check's output |
| `models/install.go:163`, `:170` | `os.MkdirAll`, `os.WriteFile` | AD | The manifest |
| `models/install.go:223`, `:299` | `os.Stat` | AD | |
| `models/labels.go:29` | `os.ReadFile` | AD | A model's labels |
| `models/pack.go:187`, `:210`, `:258` | `os.Stat`, `os.ReadFile`, `os.Open` | AD | The runtime pack |
| `models/pack.go:222`, `:349` | `os.WriteFile` | AD | Its record; text files from the zip |
| `models/pack.go:238`, `:291`, `:346` | `os.MkdirAll` | AD | Its folders |
| `models/pack.go:294` | `exchange.NewPart` | AD | A file from the zip |
| `models/move.go:67`, `:171` | `os.MkdirAll` | AD | The new models folder |
| `models/move.go:109`, `:111` | `Platform.Rename` | AD | Moving the models folder on one drive, and back |
| `models/move.go:174` | `Platform.CopyFile` | AD | To another drive |
| `models/status.go:121` | `os.ReadFile` | AD | A licence text |
| `models/updates.go:74`, `:308`, `:311` | `os.ReadFile`, `os.WriteFile`, `os.Rename` | AD | The catalogue's update cache |
| `models/screen.go:45` | `RevealInFileManager` | AD | Show a model's folder |
| `worker/client.go:73`, `:78`, `:136` | `os.Executable`, `os.Stat`, `exec.Command` | AD | Starting `rlworker.exe` |
| `startup.go:139`, `:143` | `os.Executable`, `exec.Command` | AD | Restarting the app |
| `shell.go:206` | `os.Executable` | AD | |

### Build time and tests only (X)

`internal/notices/collect.go` and `build.go` (run by `cmd/notices` at build), `internal/worker/workertest/`, `internal/models/modeltest/conformance.go:168`, `internal/sqlitedb/dbtest/`, `internal/platform/fake.go`, `internal/platform/windows.go:57` (`MarkHidden`), and the `cmd/` tools.
