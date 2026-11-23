# Worker base

The shared part of `rlworker.exe`: what every method needs, and no image or model work yet. The design is in [docs/worker.md](../docs/worker.md); the wire format is [docs/design/protocol.md](../docs/design/protocol.md).

| File | Holds |
|---|---|
| `src/os.zig` | The three standard streams through raw handles, and the Windows set-up that stops crash dialogs |
| `src/protocol.zig` | Envelope parsing, error codes, field reading with validation, the output buffer (JSON strings, base64), the locked reply writer, the stderr log, fatal exit |
| `src/pool.zig` | A generic queue and a fixed thread pool |
| `src/handlers.zig` | One function per method. Only `hello` is real; the rest answer with the right error for a worker that cannot do the work yet |
| `src/main.zig` | Arguments, the line reader with the 8 MiB limit, "first request must be `hello`", dispatch, shutdown on end of input |

## What it does today

- Answers `hello`.
- Answers every malformed line with `id` 0 and `bad_request`, and carries on.
- Refuses any first request that is not `hello`.
- Exits with code 2 on a line longer than 8 MiB or a failed write to stdout; exits 0 when stdin closes.

## Still to add

`image.zig` and `vips_shim.c` (thumbnail, probe), wide and long paths in `os.zig`, `infer.zig`, `models.zig` and `ort_shim.c`, float formatting for vectors, per-model queues, and the golden-transcript test runner.

## Checked with

```
zig test src/main.zig -lc
zig build-exe src/main.zig -lc -O ReleaseSafe --name rlworker
```

Run with the Zig on this machine, a 0.14 development build. The plan pins Zig 0.17.1, which was not available here: `build.zig` has two forms, chosen at compile time: the one from the sketch in [docs/build.md](../docs/build.md) for 0.17.1, which has not been run, and one for older versions, which is what builds the worker here. The sources use little of the standard library on purpose (no standard I/O streams, no standard containers), so the port should be small, but it is not verified.
