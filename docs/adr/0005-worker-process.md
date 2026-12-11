# 0005: Native work in a separate worker process, written in Zig

Status: Accepted

## Context

Anything that can be Go is Go; the worker holds only what needs the C libraries (libvips, ONNX Runtime). The perceptual hash, the tokenizer and all scheduling, including when background work may run ([0021](0021-activity-aware-background-work.md)), are Go. A corrupt file crashing a native decoder must not kill the app, and cgo would put a C compiler into every app build. The owner prefers Zig to a Go worker with cgo.

## Decision

All native work runs in `smidja-worker.exe`, written in Zig, started and supervised by the app.

| Zig part            | What it does                                                                                 |
|---------------------|----------------------------------------------------------------------------------------------|
| Protocol loop       | JSON lines from stdin, responses to stdout                                                   |
| Scheduling          | A thread pool for decoding; one inference thread per model with micro-batching               |
| Reading and hashing | Reads each file once; MD5; the grey image for the perceptual hash                            |
| Model glue          | Pre-processing per the manifest, L2 normalisation, tagger thresholds and tag names, batching |

**Two C shims**, over libvips and ONNX Runtime (about 400 to 500 lines). Zig 0.17 has no `@cImport`, so the shims include the headers and expose plain functions Zig declares by hand ([build.md](../build.md#the-worker-in-detail)).

**Go does the rest:** UI bridge, databases, job queue, sources, merge, model downloads, and the descriptions of phase 5 through a local `llama-server` ([0008](0008-two-tier-image-description.md)).

**Supervision:**

- The app's job queue hands the worker a few jobs at a time, so priorities change without a cancel message.
- Every request has a deadline; an overrun is treated as a crash and the worker is killed.
- After a crash, a job alone in flight is the culprit: an attempt is counted, and it fails for good after three. Jobs that shared the flight re-run one at a time with no attempt counted.
- The app restarts the worker and replays `load_runtime` and `load_model`. Exits are counted by cause ([0047](0047-phase-4-fast-models.md) §13): one during a model's load or its batch counts against that model, which is disabled alone after three; three other quick exits with the runtime loaded restart the worker without it, so thumbnails go on; only three quick exits without the runtime stop it. Restarts the app asks for (freeing the card, moving the models folder) are not counted.
- The sources, merge and (phase 5) description jobs run in the app and are unaffected.
- The worker exits when stdin closes and sits in a Windows Job Object.
- At start-up the app returns jobs left running to pending without counting an attempt.
- ONNX Runtime is opened at run time, so the worker serves thumbnails without any GPU files.

## Consequences

- No cgo: `wails3 build` needs no C compiler. All native dependencies are in one Zig project ([0018](0018-build-and-dependencies.md)).
- Three languages and a protocol to maintain ([0006](0006-worker-protocol.md)). Zig is pre-1.0: one pinned release, porting on upgrades. The bindings are hand-written, about 1,500 to 2,500 lines.
- Any worker speaking the protocol can replace this one. The fallback is a Go worker with cgo and `zig cc` (`govips`, `onnxruntime_go`); `translate-c` may replace the ONNX Runtime shim. One process, C/C++, Rust or Python were rejected ([0007](0007-ml-runtime-without-python.md)).
