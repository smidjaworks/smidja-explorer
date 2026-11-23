# 0005: Native work in a separate worker process, written in Zig

Status: Accepted (2026-11-22). The owner chose Zig over a Go worker with cgo: easier to maintain, and they are happy to write it. Phase 0 still tests the build.

## Context

Rule set by the owner on 2026-11-22: anything that can be done in Go is done in Go. The worker holds only what needs the C libraries. The perceptual hash, the tokenizer and all scheduling decisions, including when background work may run ([0021](0021-activity-aware-background-work.md)), are Go.

Decoding and inference depend on native libraries (libvips, ONNX Runtime). Three problems follow:

- The collection is 150k files from the internet. Some will be corrupt, and a crash inside a native decoder kills the whole process.
- Calling C from Go needs cgo: a C compiler in the Go build, slower builds, pointer-passing rules, and no easy cross-compilation. With Wails in the same build, that friction lands on every build of the app.
- Either way, the Windows toolchain for these libraries is unproven for this project and has to be tested in phase 0.

The owner is fluent in Go, comfortable with Zig, and asked which parts should be Zig.

## Decision

All native work runs in a worker process, `rlworker.exe`, which the app starts and supervises. The worker is a separate program written in Zig.

**In Zig (the worker):**

| Part | What it does |
|---|---|
| Protocol loop | Reads JSON lines from stdin, dispatches, writes responses to stdout |
| Scheduling | A thread pool for decode jobs; one inference thread per loaded model with micro-batching |
| File reading and hashing | Reads each file once; MD5 over the bytes; perceptual hash from the decoded pixels |
| Model glue | Pre-processing per the manifest, L2 normalisation, tagger thresholding and tag-name lookup, batching |
| Text tokenizer | For text search; approach still open ([0007](0007-ml-runtime-without-python.md)) |

**In C: two small shim files**, one over libvips and one over ONNX Runtime, an estimated 400 to 500 lines together. Zig 0.17 removed `@cImport`, so library headers can no longer be used from Zig directly. The shims include the real headers, call the few functions needed, and expose plain functions that Zig declares by hand. They are compiled by Zig's bundled C compiler. Details and signatures are in [build.md](../build.md#the-worker-in-detail).

**In Go (the app):** everything else. The UI bridge, both databases, the job queue, sources and capture, the merge step, model downloads, and HTTP calls to the caption server.

**Supervision:**

- **Hand-out.** The job queue lives in the app and hands the worker a few jobs at a time, so priorities change without a cancel message.
- **Deadlines.** Every request has a deadline. One that passes it means a hung decoder or GPU call; the app kills the worker and treats it as a crash.
- **Crash isolation.** After a crash, a job that was alone in flight is the culprit: it gets an attempt counted and fails for good after three. Jobs that shared the flight are marked suspect and re-run one at a time with no attempt counted, so one bad file cannot fail its neighbours.
- **Restart.** The app restarts the worker and replays `load_runtime` and `load_model` for whatever was loaded.
- **Scope.** Only jobs that run in the worker are affected by a worker crash. Caption, enrich and merge jobs run in the app.
- **Lifetime.** The worker exits when its stdin closes. On Windows it is also placed in a Job Object so it cannot outlive the app.
- **App crash.** At start-up the app returns any job left in the running state to pending, without counting an attempt.
- **No GPU runtime.** ONNX Runtime is opened at run time, so the worker starts and serves thumbnails on a machine with nothing but the installer's files.

## Alternatives considered

- **Go worker with cgo, `zig cc` as the C compiler** (the first draft). Reuses the maintained bindings `govips` and `onnxruntime_go`. Rejected as the starting point because it stacks four tools (Go, cgo, `zig cc`, pkg-config) where the Zig worker needs one, and because it keeps cgo in the repository. It is the fallback if phase 0 shows the Zig route failing.
- **The `translate-c` package in place of the shims**: generates Zig declarations from the headers. Plausible for ONNX Runtime's plain header, risky for libvips' macros. To be tried in phase 0.
- **Everything in one process**: one bad file crashes the app.
- **Worker entirely in C or C++**: manual memory management throughout, for no speed gain.
- **Worker in Rust**: the owner is not fluent in it.
- **A Python service**: ruled out by [0007](0007-ml-runtime-without-python.md).

## Consequences

- The Go build has no cgo at all: `wails3 build` needs no C compiler.
- All native dependencies are concentrated in one Zig project with one build file ([0018](0018-build-and-dependencies.md)).
- Three languages in the repository (Go, Zig, a little C) and a protocol to maintain ([0006](0006-worker-protocol.md)).
- Zig is pre-1.0 and removes features between releases, as `@cImport` shows. Pin one release; expect porting work on upgrades.
- There are no ready-made Zig bindings for these libraries. The shims and the Zig around them are written by hand, an estimated one and a half to two and a half thousand lines in total.
- The process boundary makes the language reversible: a Go or C worker speaking the same protocol can replace this one without touching the app.
