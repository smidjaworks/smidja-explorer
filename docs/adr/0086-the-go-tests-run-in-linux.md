# 0086: The Go tests run in a Linux container, Windows' own on this computer

Status: Accepted (the owner, 2026-12-23); built.

## Context

Most of what the slow Go tests waited for was the antivirus, not the code. They make, rename and read thousands of small files and open loopback connections, and the scanner looks at each: turning eleven log files over took 20 seconds, writing five 9, and under a full run some loopback connections hung for 10 seconds or more, so tests failed that pass alone. The owner works on the same computer meanwhile. smidja studio runs its tests in Docker for the same reason.

The app ships for Windows only ([0011](0011-windows-first-portable.md)), but its Go code compiles for Linux, and of about 4,900 tests some 110 hold only on Windows: they read `C:\` paths, need names that do not differ by case, a program's `.exe`, a file's zone stream or a file held open.

## Decision

- **`wails3 task test` runs the Go tests in a Linux container**, and beside it, on this computer, the Windows group and the worker's tests; the UI's run after them, as the longest of those pass their time limit when all share the processors. `cmd/dockertest` does both Go parts.
- **The container is fresh for each run.** The image (`build/tests/Dockerfile`) holds Go and the module's packages and is named after the files it is made of, so it is built again when one changes. The working tree is streamed in, what git tracks and the new files, with the times they were changed; nothing of the repository is mounted. Scratch files are in memory. One volume is kept, Go's build cache, which holds the results of tests nothing changed for.
- **One run at a time, on at most 8 processors** (`SMIDJA_TEST_CPUS`), whichever worktree started it: the next one waits. A run that is stopped takes its container with it.
- **A test that holds only on Windows says so**: `testkit.Windows(t)` skips it elsewhere, and `dockertest windows` finds it by that call in the source, so it stands in the test itself; in a helper it is an error. Packages that are Windows' own (`internal/platform`), or need the built worker, this computer's ffmpeg or a sister repository, are in the group whole (`cmd/dockertest/windows.go`).
- **The UI's tests stay on this computer.** They touch no disk and no network; the same quarter of them took 29 seconds here and 60 in the container.
- **`wails3 task test:host` runs everything on this computer**, before a release and where there is no Docker. A pass in Linux does not show that Windows agrees: a file left open can be renamed and removed there and not here, and a path put together by hand may pass. Without Docker, `test` fails and names this task; it never falls back by itself.

## Consequences

- `test` needs Docker with Linux containers.
- A test written and passed on Linux can fail on Windows unseen until `test:host` runs. One about paths, names, open files or programs is marked, or run once on this computer when it is written: `go test ./internal/<package>`.
- A test skipped in the container for something it lacks is run nowhere unless it is marked or its package is in the Windows group; a new `t.Skip` for a missing feature of the system needs one of the two.
- Linux lists a folder in no order and runs the tests at another pace, so it finds tests that lean on either.
- Rejected: Windows containers (the antivirus sees their files), Windows Sandbox (it starts for a minute and is one at a time, [0073](0073-live-checks-in-a-sandbox.md)), an exclusion in the antivirus (it is the owner's setting, not the repository's), and marking by build tag, which would split files by the system outside `internal/platform`.
