# Worker

`rlworker.exe`: the methods every worker needs, the image work, and inference with ONNX Runtime (phase 4). The design is [docs/worker.md](../docs/worker.md), the wire format [docs/design/protocol.md](../docs/design/protocol.md).

| File | Holds |
|---|---|
| `src/main.zig` | Arguments, the line reader with the 8 MiB limit, "first request must be `hello`", dispatch, shutdown on end of input |
| `src/protocol.zig` | Envelope parsing, error codes, validated field reading, the output buffer (JSON strings always valid UTF-8, base64, objects written from a struct with `Buf.object`), the locked reply writer, the stderr log, fatal exit |
| `src/handlers.zig` | One function per method, dispatching the model methods to `ort.zig`, `models.zig` and `infer.zig` |
| `src/pool.zig` | A generic queue and a fixed thread pool |
| `src/image.zig` | `thumbnail`: reads the file once, MD5 over the bytes, calls the shim |
| `src/os.zig` | The standard streams through raw handles, the set-up that stops crash dialogs, reading a file by UTF-8 path, the system's locks |
| `src/vips_shim.c`, `src/vips_shim.h` | Plain C functions over libvips; the only code that sees its headers. Every log line of libvips and GLib goes to the worker's log, never to stdout |
| `src/shims.zig` | The shim's functions declared by hand for Zig; keep in step with `vips_shim.h` |
| `src/ort.zig` | `load_runtime` (once per process; the same folder again is no change), the classification of runtime errors (sticky CUDA, out of memory), `Head`: one ONNX session with its input read from the file (element type, rank, a batch that varies or is 1) and its output |
| `src/models.zig` | `load_model` and `unload_model`: the params checked, the labels read, the image session opened, checked against the pre-processing and warmed up with a batch of 1; the table of loaded models |
| `src/infer.zig` | `embed` and `tag`: the input checked and turned into a tensor on the decode pool, one queue and inference thread per model that gathers a batch (`max_batch`, `batch_wait_ms`), the text session opened on first use and closed after 5 idle minutes, vectors L2-normalised (f32 or `f16` base64), tag scores after `activation`, floors per namespace, sorted; a sticky CUDA error exits 3 |
| `src/prep.zig` | Pixels to a tensor: mean and standard deviation, channel order and layout, float or float16; the resized inputs of every loaded image model from one decode, through the cache |
| `src/cache.zig` | The resized inputs by file (path, size, time) and pre-processing: 96 MB at most, 10 seconds each |
| `src/labels.zig` | A tagger's labels: a CSV with `name` and `category` (Danbooru's numbers as namespaces) or a plain list |
| `src/ort_shim.c`, `src/ort_shim.h` | Plain C functions over ONNX Runtime's C API; the only code that sees its header |
| `src/testpng.zig` | Tests only: PNG files of any size, depth and colour type, with text chunks |
| `src/harness.zig`, `src/modeltest.zig` | Tests only: requests sent through the handlers, replies read back; the model path on the CPU build of ONNX Runtime and the tiny models |
| `src/gputest.zig` | Tests only, a test binary of its own: the phase 4 models on the graphics card against the known answers, when `REFLIB_TEST_MODELS` is set |
| `testdata/` | Written by `go run ./cmd/tinyonnx`, never by hand: tiny ONNX models (an image head with `logits`, `prediction` and `pooler_output`; in float16, with a batch of 1, with an int8 input; a text model), their labels, the reference outputs in `tiny.json`, and small images |

`thumbnail` returns WebP or JPEG and the original's size, and with `probe` the MD5, the 32 by 32 grey image, the format and the metadata (EXIF fields, XMP packet, IPTC block, PNG text chunks). Malformed lines get `id` 0 and `bad_request`; a first request other than `hello`, or a second `hello`, is refused. A line over 8 MiB or a failed write to stdout exits 2; closing stdin exits 0. The replay transcripts in `docs/design/protocol/golden` pass (`internal/worker/golden_test.go`).

`load_runtime` opens `onnxruntime.dll` by full path from the folder given ([build.md](../docs/build.md#the-onnx-runtime-shim)); a CUDA session must get the CUDA provider or `load_model` fails, with no fall-back to the CPU (`"device":"cpu"` exists for the tests). Per-input errors (`not_found`, `decode_failed`, `unsupported`) are answered alone; the rest of the batch runs.

## libvips

`wails3 task worker:deps` (`cmd/fetchdeps`, pinned in `deps.lock.json`) fetches the prebuilt libvips into `deps/vips`. `build.zig` compiles the shim against its headers, links `lib/libvips.lib` and installs `libvips-42.dll` beside the worker. libvips is LGPL, so it stays a separate DLL a user can replace.

## ONNX Runtime

The worker is compiled against the header of ONNX Runtime 1.32.0 and links nothing of it. For the tests, `cmd/fetchdeps` also fetches the CPU package `Microsoft.ML.OnnxRuntime` (only its headers, DLLs and licence) into `deps/onnxruntime`; the GPU build comes in the user's GPU pack.

## Build and test

```
zig build test
zig build --prefix .. --prefix-exe-dir bin
```

`zig build test` runs two test binaries: the unit tests with the model path on the CPU (no graphics card, no models), and `gputest.zig`, skipped unless `REFLIB_TEST_MODELS` names a folder with `runtime` (the GPU pack: ONNX Runtime with the CUDA provider, CUDA and cuDNN), `siglip2/onnx` (`vision_model_fp16.onnx`, `text_model_fp16.onnx`), `pixai` (`model.onnx`, `selected_tags.csv`) and `joytag` (`model.onnx`, `top_tags.txt`). It compares them with `internal/models/testdata/known-answer`.

Zig 0.17.1 only. The sources use little of the standard library on purpose: streams, locks and file reads come from the system in `os.zig`, so a change in Zig's I/O library is followed only there.
