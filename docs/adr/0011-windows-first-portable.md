# 0011: Windows first, Linux later, no macOS

Status: Accepted

## Context

The owner works on Windows 11. Most of the stack is portable; a few pieces are tied to Windows. The app has one user now and will be shared as a normal app later.

## Decision

Build and test on Windows. A Linux build is later, after the release and outside any phase, with CUDA as on Windows; what is ready and the next steps are in [linux-port.md](../linux-port.md). **macOS is not planned**: it has no CUDA, and the owner chose to keep CUDA only rather than add another GPU path. Windows-specific pieces sit behind small interfaces in `internal/contracts`, implemented once per operating system in `internal/platform`, so Linux means adding a package beside `windows/`. The owner's files are `Files`, the window's side `Desktop`, and the machine `Platform`, the sum of its roles: `Machine` (activity, the card, running programs), `Processes` (children, their priority and lifetime, listeners, memory, starting apart), `Programs` (finding and running the programs extensions use), `Storage` (places, the data folder, drives, names), `LocalChannel`, `Clipboard`, `SystemInfo` (versions, display language, proxy), `SystemUI` (opening a web page, a message box) and `Install` (the user's PATH, the move of starting with the system). A consumer takes only the roles it uses. Each role says what a system without it answers (`ErrNotOnThisSystem`, or a documented value), and a system's implementation passes the shared suites: `filestest` for `Files`, `rolestest` for the roles. What differs:

| Piece                    | Windows                                                                                      | Linux                                           |
|--------------------------|----------------------------------------------------------------------------------------------|-------------------------------------------------|
| Download origin          | `Zone.Identifier` stream                                                                     | Extended attributes, written inconsistently     |
| Creation time            | Always available                                                                             | May fall back to modified time                  |
| Worker dies with the app | Job Object                                                                                   | Parent-death signal                             |
| Reveal in file manager   | Explorer                                                                                     | Desktop-specific                                |
| Recycle bin              | The shell (`IFileOperation`)                                                                 | The freedesktop.org trash, on the file's device |
| Installer                | Installer, not code-signed for now ([0058](0058-release-installer-updates-and-languages.md)) | Package (later)                                 |
| Native libraries         | Prebuilt DLLs                                                                                | System packages, release archive                |

**How names compare is the platform's rule.** On Windows two file or folder names that differ only in case are one name (`a.jpg` and `A.jpg`); on Linux they are two, and the app compares them with case there. The rule lives in `internal/contracts` alone (`NameKey`, `PathKey`, `Within`, `SameName`, `SamePath`, and `NamesFoldCase`, which the UI takes at boot in `BootInfo`); every caller uses those, never its own folding. `internal/platform` sets it once, from its package `init` (`contracts.SetNamesFoldCase`, from `anyos.System.NamesFoldCase`: Windows folds, Linux keeps case), so it is set before `main` runs and before anything keys a name, and it never changes while the app runs; the linter allows the call only in `internal/platform` and the tests. Contracts cannot ask for the system itself (it imports nothing of the module and no package but `internal/platform` checks the system), so a program that never imports `internal/platform`, as the tests of most packages, has Windows's rule. The library records the rule its keys were made by (the table `name_rule`); opened under the other, as after a move from one system to the other, it makes its keys again in one transaction before anything reads them (`dirs.path_key`, `files.name_key`, `sources.site_key`, `written_files.path_key`). Where two names become one under the rule that folds, the row on screen keeps the key and the other is set aside, as a hidden row is.

CUDA is the only GPU backend ([0007](0007-ml-runtime-without-python.md)); Zig cross-compiles the worker ([0018](0018-build-and-dependencies.md)).

**Sharing.** Installer, signing and updates are [0058](0058-release-installer-updates-and-languages.md); nothing may block them: no hard-coded path, settings and data outside the program folder, third-party notices kept, a schema version in every database.

**WebView2 at start.** Without it Wails shows a blank window. First the app reads the `pv` value of the runtime's EdgeUpdate client key, per machine or per user (`SystemInfo.WebViewVersion`), and logs it. If missing, a system message box (`SystemUI.Tell`) says so and the app ends; OK opens the Evergreen Runtime download page. It is the one message written in Go, not the catalogue ([0030](0030-interface-languages.md)).

**Long paths.** Every operation of `Platform` and `Files` takes paths over 260 characters (`MAX_PATH`) or says why not:

- The os package handles them (the process is long-path aware); so does the worker.
- The Win32 calls in `internal/platform/windows` (rename, copy and move, removing an empty folder, the watch, the hidden mark, free space) get `\\?\` or `\\?\UNC\` through `longPath`.
- The shell refuses `\\?\`. Reveal passes a long path as an item list (`SHParseDisplayName`, `SHOpenFolderAndSelectItems`); a short one uses `explorer.exe /select`.
- At 260 characters or more the recycle bin would ask to delete for good, which must never happen ([0033](0033-deleting-is-an-option-with-guards.md)): `Files.Trash` refuses first (`ErrTooLongForBin`, reason `too_long_for_bin`). `ShellExecute` cannot open such a file: `Files.OpenWithSystem` refuses (`ErrTooLong`, reason `open_too_long`); Reveal works.

**The portable build** (`wails3 task portable`) is `bin/portable/smidja-explorer/` and a zip of it: `smidja-explorer.exe`, `smidja.exe`, `smidja-worker.exe`, `libvips-42.dll`, `LICENSE`, `THIRD-PARTY-NOTICES.md`, and `licenses/` with one text per component. Nothing in it is written at run time; the data folder is where [0017](0017-storage-layout-and-query-strategy.md) puts it (bootstrap file in the app data folder, or `REFLIB_DATA`).

**The licences list is generated** by `cmd/notices` on every build into `internal/notices/licences.json`, embedded in the app: Go modules compiled in (`go list`), the UI's npm production packages (lock file, each licence file), the libraries in libvips' DLL (versions from its `versions.json`, texts in `build/licenses/vips/`), and fixed parts (Go and Zig standard libraries, mingw-w64 runtime, fonts). A test fails when a Go module or npm package is missing; the generator fails when libvips brings a library without a licence. "About and diagnostics" lists each component by part with version and licence, and its text when opened.

## Consequences

- Almost no extra cost now; the Linux build is not planned in any phase and not tested until it is. What is built of Linux so far, and what is left, is in [linux-port.md](../linux-port.md). On Linux expect less origin data ([0009](0009-source-capture.md)) and maybe slower scrolling in WebKitGTK.
