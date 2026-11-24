# Worker

`rlworker.exe`: what every method needs, and the image work. No model work yet. The design is in [docs/worker.md](../docs/worker.md); the wire format is [docs/design/protocol.md](../docs/design/protocol.md).

| File | Holds |
|---|---|
| `src/os.zig` | The three standard streams through raw handles, the Windows set-up that stops crash dialogs, and reading a file by a UTF-8 path |
| `src/image.zig` | The `thumbnail` method: reads the file once, MD5 over the bytes, calls the shim |
| `src/vips_shim.c`, `src/vips_shim.h` | Plain C functions over libvips; the only code that sees its headers |
| `src/shims.zig` | The shim's functions declared by hand for Zig |
| `src/protocol.zig` | Envelope parsing, error codes, field reading with validation, the output buffer (JSON strings, base64), the locked reply writer, the stderr log, fatal exit |
| `src/pool.zig` | A generic queue and a fixed thread pool |
| `src/handlers.zig` | One function per method. `hello` and `thumbnail` are real; the model methods answer with the right error for a worker that has no runtime |
| `src/main.zig` | Arguments, the line reader with the 8 MiB limit, "first request must be `hello`", dispatch, shutdown on end of input |

## What it does today

- Answers `hello`, with the formats libvips can load.
- Answers `thumbnail`: WebP or JPEG, the original's size, and with `probe` the MD5, the 32 by 32 grey image and the format. `metadata` is sent empty.
- Answers every malformed line with `id` 0 and `bad_request`, and carries on.
- Refuses any first request that is not `hello`.
- Exits with code 2 on a line longer than 8 MiB or a failed write to stdout; exits 0 when stdin closes.

## Still to add

Embedded metadata in a probe, `infer.zig`, `models.zig` and `ort_shim.c`, float formatting for vectors, per-model queues, and the golden-transcript test runner.

## libvips

The prebuilt libvips is fetched into `deps/vips` by `wails3 task worker:deps` (`cmd/fetchdeps`, pinned in `deps.lock.json`). `build.zig` compiles the shim against its headers, links `lib/libvips.lib` and installs `libvips-42.dll` beside the worker. libvips is LGPL: it stays a separate DLL that a user can replace.

## Checked with

```
zig build test
zig build --prefix .. --prefix-exe-dir bin
```

Run with the Zig on this machine, a 0.14 development build. The plan pins Zig 0.17.1, which was not available here: `build.zig` has two forms, chosen at compile time: the one from the sketch in [docs/build.md](../docs/build.md) for 0.17.1, which has not been run, and one for older versions, which is what builds the worker here. The sources use little of the standard library on purpose (no standard I/O streams, no standard containers), so the port should be small, but it is not verified.
