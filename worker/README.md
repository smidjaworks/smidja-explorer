# Worker

`rlworker.exe`: the methods every worker needs and the image work; model work is phase 4. The design is [docs/worker.md](../docs/worker.md), the wire format [docs/design/protocol.md](../docs/design/protocol.md).

| File | Holds |
|---|---|
| `src/main.zig` | Arguments, the line reader with the 8 MiB limit, "first request must be `hello`", dispatch, shutdown on end of input |
| `src/protocol.zig` | Envelope parsing, error codes, validated field reading, the output buffer (JSON strings always valid UTF-8, base64, objects written from a struct with `Buf.object`), the locked reply writer, the stderr log, fatal exit |
| `src/handlers.zig` | One function per method. `hello` and `thumbnail` are real; the model methods check their params and answer `runtime_missing` (`unload_model` succeeds) |
| `src/pool.zig` | A generic queue and a fixed thread pool |
| `src/image.zig` | `thumbnail`: reads the file once, MD5 over the bytes, calls the shim |
| `src/os.zig` | The standard streams through raw handles, the set-up that stops crash dialogs, reading a file by UTF-8 path, the system's locks |
| `src/vips_shim.c`, `src/vips_shim.h` | Plain C functions over libvips; the only code that sees its headers. Every log line of libvips and GLib goes to the worker's log, never to stdout |
| `src/shims.zig` | The shim's functions declared by hand for Zig; keep in step with `vips_shim.h` |
| `src/testpng.zig` | Tests only: PNG files of any size, depth and colour type, with text chunks |

`thumbnail` returns WebP or JPEG and the original's size, and with `probe` the MD5, the 32 by 32 grey image, the format and the metadata (EXIF fields, XMP packet, IPTC block, PNG text chunks). Malformed lines get `id` 0 and `bad_request`; a first request other than `hello`, or a second `hello`, is refused. A line over 8 MiB or a failed write to stdout exits 2; closing stdin exits 0. The replay transcripts in `docs/design/protocol/golden` pass (`internal/worker/golden_test.go`).

To add: `infer.zig`, `models.zig`, `ort_shim.c`, float formatting for vectors, per-model queues.

## libvips

`wails3 task worker:deps` (`cmd/fetchdeps`, pinned in `deps.lock.json`) fetches the prebuilt libvips into `deps/vips`. `build.zig` compiles the shim against its headers, links `lib/libvips.lib` and installs `libvips-42.dll` beside the worker. libvips is LGPL, so it stays a separate DLL a user can replace.

## Build and test

```
zig build test
zig build --prefix .. --prefix-exe-dir bin
```

Zig 0.17.1 only. The sources use little of the standard library on purpose: streams, locks and file reads come from the system in `os.zig`, so a change in Zig's I/O library is followed only there.
