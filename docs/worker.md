# The worker: everything written in Zig

`smidja-worker.exe` is the one part of the project that is not Go or TypeScript ([diagram](diagrams/worker.svg)). The decision is [ADR 0005](adr/0005-worker-process.md); the wire format is [protocol.md](design/protocol.md); the shim interfaces and the build are in [build.md](build.md#the-worker-in-detail); what exists today is listed in [worker/README.md](../worker/README.md).

## What the worker is

A small command-line program the app starts and feeds requests. It turns a file path into a thumbnail, hashes, an embedding, a list of tags or a detector's raw outputs.

| The worker does                         | The worker does not                                                    |
|-----------------------------------------|------------------------------------------------------------------------|
| Read image files                        | Write any file                                                         |
| Decode, resize and encode images        | Touch a database                                                       |
| Compute MD5                             | Decide what to work on or in what order                                |
| Reduce an image to 32 by 32 grey pixels | Compute the perceptual hash or tokenize text: both are Go              |
| Read embedded metadata                  | Retry, queue or remember anything                                      |
| Run ONNX models on the GPU              | Download anything or open a network connection                         |
| Answer on stdout                        | Talk to `llama-server`, the description model of phase 5: the app does |

It keeps no state between runs; after a crash the app starts a new one and repeats the set-up requests.

Why not Go: libvips and ONNX Runtime are C libraries, calling them from Go needs cgo, which the app avoids ([ADR 0002](adr/0002-go-wails-preact.md)), and a native decoder that crashes on a corrupt file should not take the app and its databases with it. The MD5 stays here so each file is read from disk once. Each C library is wrapped by a C file exposing a handful of plain functions that Zig declares by hand; `zig build` compiles both.

## Parts

| #  | Part                                          | File                                                                                            |
|----|-----------------------------------------------|-------------------------------------------------------------------------------------------------|
| 1  | Start-up, reader loop, one handler per method | `main.zig`, `handlers.zig`                                                                      |
| 2  | Protocol types, parser and writer             | `protocol.zig`; `contract.zig` (tests only: the schema and the golden transcripts)              |
| 3  | Thread pool and dispatch                      | `pool.zig`                                                                                      |
| 4  | Image work                                    | `image.zig`                                                                                     |
| 5  | Perceptual hash                               | In the Go app                                                                                   |
| 6  | System specifics                              | `os.zig`                                                                                        |
| 7  | libvips shim and its Zig declarations         | `vips_shim.c`, `vips_shim.h`, `shims.zig`                                                       |
| 8  | Inference                                     | `infer.zig`, `prep.zig`, `cache.zig`                                                            |
| 9  | Model families                                | `models.zig`, `labels.zig`                                                                      |
| 10 | ONNX Runtime shim                             | `ort.zig`, `ort_shim.c`, `ort_shim.h`                                                           |
| 11 | Tokenizer                                     | In the Go app                                                                                   |
| 12 | Tests                                         | `test` blocks in each source file; `harness.zig`, `modeltest.zig`, `gputest.zig`, `testpng.zig` |
| 13 | Build script                                  | `build.zig` (no `build.zig.zon`; libraries come from `cmd/fetchdeps`)                           |

### 1. Start-up and reader loop (`main.zig`)

- The one argument is `--log=<level>`. The Windows set-up in `os.zig` runs first, then libvips (its own threading turned down), then the decode pool.
- Loop: read a line, parse, validate, dispatch. Enforce "the first request is `hello`" and the 8 MiB line limit.
- Control methods (`hello`, `load_runtime`, `load_model`, `unload_model`) run on one control thread, in order, so the reader never blocks on a slow model load.
- On end of input: stop reading, finish started requests, drop queued ones, exit 0.

### 2. Protocol (`protocol.zig`)

One struct per request's params and result, matching [protocol.md](design/protocol.md) (`std.json`, unknown fields ignored, defaults applied); validation that names the field in `bad_request`; the error code enum; the reply writer (one mutex, one buffered write and flush per line); base64 straight into the output buffer; vectors as the shortest text that reads back as the same 32-bit float; the stderr logger.

### 3. Thread pool and dispatch (`pool.zig`)

A fixed decode pool sized to the CPU cores, a queue per loaded model, a count of requests in flight for shutdown. No priorities or reordering: the app decides the order.

### 4. Image work (`image.zig`)

- Open the file with the wide-character API and read it once; `not_found` if absent. Files above `max_file_mb` from `hello` (default 256) are `unsupported`.
- MD5 over the bytes with `std.crypto` when `probe` is set.
- The shim gives the thumbnail, the original's size, the 32 by 32 grey image, the detected format, how many frames the file has and how long they play, and the metadata pairs, written as the `metadata` object.
- With `frames`, the shim gives the animation instead ([ADR 0068](adr/0068-animated-previews-in-the-grid.md)): the first frames of a GIF or WebP within `frames` and `max_ms`, shrunk as one strip and written as an animated WebP with each frame's delay, looping. Two limits of the worker's own bound it: 128 million pixels decoded (fewer frames are taken) and 5 MiB written (the frames are halved until it fits), so its reply line stays under 8 MiB; under two frames it is `unsupported`.
- With `cut`, the shim decodes the whole picture upright in sRGB, cuts the part out, shrinks it and turns it (the picture of a tag, [ADR 0078](adr/0078-a-picture-for-a-tag.md)).
- `header` reads the same facts from the header alone: size, format, frames and length; no pixel is decoded.
- For model methods, the shim decodes to a square RGB buffer of the model's size.
- Shim failures map to `decode_failed` or `unsupported` with libvips' message. Shim buffers are freed only by the shim's free function.

### 5. Perceptual hash: in the Go app

The worker returns the 32 by 32 grey image; the app computes the hash in Go (`internal/phash`):

1. Apply a two-dimensional type II discrete cosine transform, unscaled.
2. Keep the 8 by 8 block of lowest frequencies: rows 0 to 7, columns 0 to 7.
3. Take the median of the 63 values left after dropping the first (the average brightness).
4. A bit is 1 when its value is greater than the median by more than 10⁻⁶; the first value's bit is always 0. The margin keeps rounding from setting bits for a plain image, which hashes to 0.
5. Write the bits row by row, the first as the most significant, as 16 hexadecimal characters.

The definition never changes, because stored hashes are compared with new ones. The grey image comes from libvips, so another libvips version may shift a few bits; near-duplicates are found by counting differing bits, and exact equality is never relied on.

### 6. System specifics (`os.zig`)

On Windows:

- Switch off the system's crash and missing-DLL dialogs, which would otherwise hang the worker.
- Standard streams through raw handles, so no carriage returns are added.
- UTF-8 paths to wide strings with the long-path prefix; files opened and read through the wide-character API.
- The locks and condition variables come from the system, not from `std.Io`.

Other systems go through the C library in the same file; that side compiles for Linux and has never run ([linux-port.md](linux-port.md)).

### 7. libvips shim (`vips_shim.c`)

Interface in [build.md](build.md#the-libvips-shim). libvips runs with one thread of its own per image and its operation cache off. A thumbnail shrinks on load, applies the orientation tag, converts to sRGB and encodes WebP or JPEG. libvips' error buffer is one per process: each call takes it under one lock where it returns and keeps a failure's text for its own thread, so a message belongs to its own call. File names never reach libvips.

GLib's own log writer puts info and debug lines on stdout (with `G_MESSAGES_DEBUG` or `VIPS_INFO` set), which would break the protocol; the shim installs a writer that hands every line of libvips and GLib to the worker's log on stderr, with its level, and keeps GLib's rule of what is dropped.

A metadata value is made valid UTF-8 first and cut to 64 KiB after, at a character, because a replacement character is longer than the byte it replaces. An EXIF field arrives from libvips as "value (libexif's reading, format, counts)"; `shim_exif_value_length` finds where the value ends, also for text that holds " (" itself.

### 8. Inference (`infer.zig`)

- The runtime state (not loaded, or loaded from a folder with a version and providers) and a table of loaded models, each with one ONNX session per input kind (image; tokens opened on first use), preprocessing settings, family, and what each session's input reads: element type (`float` or `float16`) and whether its batch size can vary.
- One inference thread per model takes the first waiting request, waits up to `batch_wait_ms` for more and runs them as one batch, up to `max_batch` (1 for a model whose batch size is fixed).
- Each request is read, decoded and turned into its tensor on the decode pool before it is queued; a file that fails is answered alone and never reaches the batch. The resized inputs of every loaded image model are made from one decode and kept 10 seconds, at most 96 MB ([protocol](design/protocol.md#batches)).
- A detector's pictures run one at a time and each is answered with every output it asked for at load, as the runtime gave it (name, shape, numbers): decoding boxes is Go's work, so the worker has no code per detector.
- A `warp` input is decoded like an image and resampled by its affine map (`shim_prepare_warp`) instead of fitted; it is not kept in the cache.
- The output is split into one reply per request. Runtime failures map to `out_of_memory` or `internal`; a sticky CUDA error answers `internal` and exits with code 3.
- `unload_model` stops accepting, finishes the queue, closes the sessions and frees their GPU memory. The CUDA context goes only with the process, so the app restarts the worker without the runtime when the card must be free at once.

### 9. Model families (`models.zig`)

A new model of a known family needs only a manifest entry; a new family needs code here.

| Family                                   | Input                                                                                                                             | Output                                                                                                                  |
|------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------|
| `siglip`, `clip`                         | RGB, resized and normalised per the manifest, channel-first; tokens as given                                                      | The output named in `image_output` or `text_output`, L2-normalised                                                      |
| `danbooru-tagger` (`wd-tagger` the same) | Per the manifest: PixAI squashed RGB with mean 0.5, WD padded BGR channel-last 0 to 255, JoyTag padded RGB with CLIP's mean       | Scores, after `activation`, at or above the namespace's threshold, with name and namespace from the labels file, sorted |
| `arcface`                                | A face recogniser (SFace, AuraFace): RGB or BGR per the manifest, usually a `warp` input, the face aligned by a matrix made in Go | As `siglip`: the output named in `image_output`, L2-normalised; no text half                                            |
| `yunet`                                  | A detector: the picture fitted per the manifest (padded, so its shape is kept)                                                    | Every output, or those named in `outputs`, as they are: name, shape, numbers. Nothing is decoded here                   |

Shared: turning RGB bytes into the expected float tensor (channel order, layout, mean and standard deviation); reading a labels file once at load; a known-answer test per family (fixed image, reference output, tolerance), the only thing that catches a quiet preprocessing mistake.

### 10. ONNX Runtime shim (`ort_shim.c`)

Interface in [build.md](build.md#the-onnx-runtime-shim). It opens `onnxruntime.dll` by full path from the GPU pack at run time, checks the API version, creates a session on CUDA (or on the CPU, for the worker's tests only), reports each input's and output's element type and shape, runs one input tensor to the outputs named (one for an embedder or a tagger, all of a detector's), and returns the runtime's error text.

### 11. Tokenizer: in the Go app

Tokenizing is plain computation, so it is Go ([ADR 0007](adr/0007-ml-runtime-without-python.md)). `embed` receives token numbers as a `tokens` input.

### 12. Tests

| Test                          | Checks                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Built                                                 |
|-------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------|
| Unit tests (`zig build test`) | Parser, validation, the line reader and its 8 MiB limit, JSON strings (always valid UTF-8), base64, the thumbnail and metadata on PNGs made in the test (`testpng.zig`), the EXIF value cut, labels files, the cache, squash, crop and pad, transparency on the padding colour, tensors, score formatting                                                                                                                                                                                                                                                                                                                                                                                                                         | Yes                                                   |
| Golden transcripts, contract  | Every request line of the [golden folder](design/protocol/golden) goes through the parser and its method's params reader, with every field read, and every response line is written again byte for byte by the handlers' own writers; the methods, the error codes and the version are the schema's (`worker/src/contract.zig`)                                                                                                                                                                                                                                                                                                                                                                                                   | Yes                                                   |
| Golden transcripts, replay    | A real worker gives the listed `id` and error codes (`internal/worker/golden_test.go`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Yes                                                   |
| Model path on the CPU         | The CPU build of ONNX Runtime (a test dependency fetched by `cmd/fetchdeps`) and a tiny ONNX model generated once into `worker/testdata` (a 16 by 16 input, a fixed linear layer and a sigmoid head, with its labels and reference outputs): `load_model` with `device` `cpu`, `embed`, `tag`, batching, both input element types, a fixed batch size, `detect` on a tiny model with three outputs of two shapes (a picture stored on its side included), and `warp` inputs against embeddings the generator computed; in `wails3 task test`, without a GPU ([ADR 0047](adr/0047-phase-4-fast-models.md) §16). Generated by `cmd/tinyonnx` (Go, protobuf written by hand), which a Go test keeps in step with the committed files | Yes (`modeltest.zig`)                                 |
| Damaged files of every format | A small JPEG, PNG, GIF, WebP, AVIF, TIFF and SVG in `worker/testdata/formats` (saved once by libvips' `vips.exe` from `tall.jpg`; the SVG by hand; `anim.webp` from `worker/testdata/anim.gif`, six frames, with `vips copy "anim.gif[n=-1]" "anim.webp[lossless]"`) each give a thumbnail whole, the two animations their frames, length and an animated WebP, and cut short at five places or with bytes changed in the middle, a thumbnail with its probe and a model's input both end in a picture, `unsupported` or `decode_failed`, never `internal` or a crash (`image.zig`). libvips may read a file cut short, a JPEG most often, as a picture with its missing part grey                                                | Yes                                                   |
| Corpus run                    | Every corpus file gives a thumbnail or the expected error, never a crash or hang                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | No                                                    |
| Parser fuzzing                | Damaged lines never crash the reader                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | No                                                    |
| Known-answer tests            | SigLIP 2, PixAI and JoyTag on the graphics card match `internal/models/testdata/known-answer`: image cosine at least 0.99, text at least 0.999, the best phrase per image, strong tags within 0.2 (most within 0.01; the checkerboard's fine pattern resizes differently in libvips and Pillow)                                                                                                                                                                                                                                                                                                                                                                                                                                   | Yes, when `REFLIB_TEST_MODELS` is set (`gputest.zig`) |
| Soak run                      | Many thousands of requests with steady memory                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | No                                                    |

### 13. Build script

See [build.md](build.md#build-steps).

## Threads

| Thread      | Count                | Does                                                                                      |
|-------------|----------------------|-------------------------------------------------------------------------------------------|
| Reader      | 1                    | Reads stdin, parses, dispatches; never blocks on work                                     |
| Control     | 1                    | `hello`, `load_runtime`, `load_model`, `unload_model`, in order                           |
| Decode pool | One per CPU core     | A `thumbnail` or a `header` whole (read, hash, shim, reply); the decodes of a model batch |
| Inference   | One per loaded model | Gathers a batch from its queue, runs one tensor, writes one reply per request             |

Shared: the reply writer, the model table and the queues, each behind a mutex of its own.

## Memory

- Each request has an arena freed in one step after its reply is written.
- Long-lived data (model table, label lists, queues) uses the C allocator, a model's settings and labels in an arena freed when it is unloaded.
- Shim memory belongs to the C library and is freed only by the shim.
- The size of a file (256 MB at the default) does not bound its pixels: a flat picture of a few MB can be gigabytes decoded. A picture decoded whole, for a model's input or a part cut out, is held at 3 bytes a pixel (4 with transparency), so one of more than 200 million pixels is refused from its header with `unsupported` (`SHIM_WHOLE_PIXELS_MAX` in `vips_shim.h`: the largest single shot of today's cameras), and an animation decodes at most 128 million (`anim_max_pixels`). A thumbnail is shrunk while it is read and has no such limit; a format that cannot be read in rows (WebP, AVIF, an interlaced PNG) is still whole in its decoder.
- The worst case is pool size times those: up to 800 MB a thread, far less in practice.

## Errors

- Zig error unions inside; only the top of a handler turns an error into a protocol code. A shim returns 0 or a code, with its text from the shim's error function.
- A panic or a crash in a library ends the process, by design: the app sees end of input, restarts the worker and isolates the file in flight ([ADR 0005](adr/0005-worker-process.md)).
- Only the reply writer may write to stdout; a library that prints there would corrupt the stream, so this is checked when a library is added.
- The Zig declarations of the shims are in `worker/src/shims.zig`; a change to a shim header is made there too, and only the tests check that they agree.

## Open points

- Animations of other formats (APNG, animated AVIF, JPEG XL): not designed ([ADR 0068](adr/0068-animated-previews-in-the-grid.md)). Videos are not the worker's: ffmpeg reads them, run from Go ([ADR 0082](adr/0082-video-thumbnails-playing-and-hover.md)).
