# The worker: everything written in Zig

Date: 2026-11-22, updated 2026-11-25. Status: parts 1 to 4, 6, 7, 12 and 13 are built for `hello` and `thumbnail` (see `worker/README.md`); the model parts (8 to 10) are design.

`rlworker.exe` is the one part of the project that is not Go or TypeScript. This document lists every part of it, what each part must do, and how the parts fit together ([diagram](diagrams/worker.svg)).

Related: the decision to have a Zig worker is [ADR 0005](adr/0005-worker-process.md); the wire format is [protocol.md](design/protocol.md); the build and the two C shim headers are in [build.md](build.md#the-worker-in-detail).

## What the worker is

A small command-line program that the app starts and feeds requests. It turns a file path into a thumbnail, hashes, an embedding or a list of tags, and sends the answer back.

| The worker does | The worker does not |
|---|---|
| Read image files | Write any file |
| Decode, resize and encode images | Touch either database |
| Compute MD5 | Decide what to work on or in what order |
| Reduce an image to 32 by 32 grey pixels for the hash | Compute the perceptual hash, or turn text into tokens: both are Go |
| Read embedded metadata | Retry, queue or remember anything |
| Run ONNX models on the GPU | Download anything or open a network connection |
| Answer requests on stdout | Talk to the caption server |

It keeps no state between runs. If it crashes, the app starts a new one and repeats the set-up requests.

## Why these parts are not in Go

The rule for the project: anything that can be done in Go is done in Go. The worker holds only what needs the C libraries, plus the MD5, which stays here so that each file is read from disk once.

The two libraries that do the heavy work, libvips and ONNX Runtime, are C libraries. Calling them from Go needs cgo, which the app avoids ([ADR 0002](adr/0002-go-wails-preact.md)). A native decoder can also crash on a corrupt file, and a crash in a separate process cannot take the app and its databases with it.

## Language split inside the worker

| Language | Share | What |
|---|---|---|
| Zig | Almost all of it | Everything in the table of modules below |
| C | Two small files | The calls into libvips and ONNX Runtime |

Zig 0.17 cannot read C headers directly, so each library is wrapped by a C file that exposes about half a dozen plain functions with simple argument types. Zig declares those functions by hand. `zig build` compiles the C files too, so there is still one toolchain for the worker.

## Parts

| # | Part | File | Used from phase | Rough size |
|---|---|---|---|---|
| 1 | Start-up and reader loop; one handler per method | `main.zig`, `handlers.zig` | 1 | Small |
| 2 | Protocol types, parser and writer | `protocol.zig` | 1 | Medium |
| 3 | Thread pool and dispatch | `pool.zig` | 1 | Small |
| 4 | Image work | `image.zig` | 1 | Medium |
| 5 | Perceptual hash | Moved to the Go app | | |
| 6 | Windows specifics | `os.zig` | 1 | Small |
| 7 | libvips shim, and its declarations for Zig | `vips_shim.c`, `vips_shim.h`, `shims.zig` | 1 | Small, C |
| 8 | Inference | `infer.zig` | 4 | Medium |
| 9 | Model families | `models.zig` | 4 | Medium |
| 10 | ONNX Runtime shim | `ort_shim.c`, `ort_shim.h` | 4 | Small, C |
| 11 | Tokenizer | Moved to the Go app | | |
| 12 | Tests | `test` blocks in each source file | 1 onwards | Medium |
| 13 | Build script | `build.zig`; no `build.zig.zon`, the libraries come from `cmd/fetchdeps` ([ADR 0018](adr/0018-build-and-dependencies.md), amended) | 0 | Small |

Sizes are guesses: small is under 200 lines, medium is 200 to 600. The whole worker should land between 1,000 and 2,000 lines of Zig and a few hundred of C.

### 1. Start-up and reader loop (`main.zig`)

- Read the one argument, `--log=<level>`.
- Call the Windows set-up in `os.zig` before anything else.
- Initialise libvips through the shim, with its own threading turned down.
- Start the decode pool.
- Loop: read a line from stdin, parse it, validate it, hand it to the right place.
- Enforce "the first request must be `hello`" and the 8 MiB line limit.
- Handle the control methods (`hello`, `load_runtime`, `load_model`, `unload_model`) on a single control thread, one at a time, so the reader never blocks on a slow model load.
- On end-of-file: stop reading, let started requests finish, drop queued ones, exit 0.

### 2. Protocol (`protocol.zig`)

- One Zig struct per request params and per result, matching [protocol.md](design/protocol.md) field for field.
- Parsing with `std.json`, set to ignore unknown fields and apply defaults.
- Validation of ranges and required fields, producing `bad_request` with a message that names the field.
- The error code enum and its string names.
- The reply writer: one mutex, one buffered write per line, flush after every line. Every thread sends replies through it, so lines never interleave.
- Base64 encoding of image bytes straight into the output buffer, without building an intermediate string.
- Float formatting for vectors: the shortest text that reads back as the same 32-bit float.
- The stderr logger: level, then text, one line per entry.

### 3. Thread pool and dispatch (`pool.zig`)

- A fixed pool for decode work, sized to the number of CPU cores.
- A queue per loaded model for inference requests (see part 8).
- A count of requests in flight, used at shutdown.
- No priorities and no reordering: the app has already decided the order.

### 4. Image work (`image.zig`)

Handles `thumbnail`, and prepares pixels for the model methods.

- Open the file with the wide-character Windows API and read it into memory once. Report `not_found` if it is not there.
- Refuse files above the size limit with `unsupported`, so one huge file cannot exhaust memory. The app sets the limit in `hello` (`max_file_mb`, default 256).
- MD5 over the bytes with `std.crypto`, when `probe` is set.
- Call the shim for the thumbnail. The shim also returns the original's size, a 32 by 32 grey image for the hash, the detected format, and the embedded metadata as pairs of strings (key, value, each ending in a zero byte), which the worker writes as the `metadata` object.
- Return the grey image in the reply. The app computes the perceptual hash from it.
- For model methods: call the shim to decode to a square RGB buffer of the size the model wants.
- Map the shim's failure to `decode_failed` or `unsupported`, with libvips' own message.
- Free every buffer the shim returned with the shim's free function, never with a Zig allocator.

### 5. Perceptual hash: in the Go app

Not part of the worker. The worker returns the 32 by 32 grey image and the app computes the hash, in Go, with no library:

1. Take the 32 by 32 grey image.
2. Apply a two-dimensional discrete cosine transform.
3. Keep the 8 by 8 block of lowest frequencies.
4. Compare each value with the median of the block; one bit each, 64 bits in total.
5. Format as 16 hexadecimal characters.

The exact definition, fixed on 2026-11-24 when the first hashes were stored (`internal/phash`), and never changed afterwards, because stored hashes are compared with new ones:

- The transform is the type II cosine transform, unscaled.
- The block is rows 0 to 7 and columns 0 to 7 of the result.
- The median is taken over the 63 values that are left after dropping the first (the average brightness).
- A bit is 1 when its value is greater than the median by more than 10⁻⁶. The first value's bit is always 0. The margin keeps the rounding of the transform from setting bits for a plain image, which hashes to 0.
- Bits are written row by row, the first as the most significant bit.

The grey image comes from libvips, so a different libvips version may shift a few bits. Near-duplicates are found by counting differing bits, which tolerates that; exact equality of hashes is never relied on.

### 6. Windows specifics (`os.zig`)

- Switch off the system's crash and "missing DLL" dialogs for the process. Without this, a crash shows a dialog and the worker hangs instead of exiting.
- Read and write the standard streams through raw handles, so no carriage returns are added.
- Convert UTF-8 paths to wide strings and add the long-path prefix where needed.
- Open and read files through the wide-character API.
- The locks and condition variables the threads share, taken from the system rather than from Zig's `std.Io`.

The other systems go through the C library in the same file; that branch is not built or run yet.

### 7. libvips shim (`vips_shim.c`)

C, because libvips' API is built on variadic functions and GObject macros that are awkward to declare by hand in Zig. The header is in [build.md](build.md#the-libvips-shim). It does these things:

- Initialise libvips, with one thread of its own per image and its operation cache off.
- List the formats libvips can load, for `hello`.
- Thumbnail from a memory buffer: shrink on load, apply the orientation tag, convert to sRGB, encode as WebP or JPEG; with a probe also the grey image and the metadata.
- Decode from a memory buffer to a square RGB buffer, with transparent areas placed on white (phase 4, not built yet).
- Return libvips' error text. The buffer is one for the process, so when several threads fail at once a text may hold another thread's lines.

File names never reach libvips; it only sees bytes.

### 8. Inference (`infer.zig`)

- Hold the runtime state: not loaded, or loaded from a folder with a version and a provider list.
- Hold a table of loaded models by ID. Each has one or two ONNX sessions (image, and optionally text), its preprocessing settings and its family.
- One inference thread per loaded model. It takes the first waiting request, waits a few milliseconds for more, and runs them as one batch, up to a size limit. Batching is what makes GPU inference fast.
- Decoding for a batch runs on the decode pool, in parallel, before the batch goes to the GPU. A file that fails to decode is answered with its own error and left out of the batch.
- Split the batch output back into one reply per request.
- Map ONNX Runtime failures to `out_of_memory` or `internal`.
- `unload_model`: stop accepting, finish the queue, close the sessions, free GPU memory.

### 9. Model families (`models.zig`)

The code that differs between kinds of model. A new model of a known family needs only a manifest entry; a new family needs code here.

| Family | Input | Output handling |
|---|---|---|
| `siglip`, `clip` | RGB, resized and normalised per the manifest, channel-first | Take the embedding output, L2-normalise it |
| `wd-tagger` | BGR, padded to square on white, channel-last, values 0 to 255 | One score per label; keep those at or above the threshold; attach the name and namespace from the labels file; sort by score |

Shared here:

- Turning an RGB byte buffer into the float tensor the model expects: channel order, layout, mean and standard deviation.
- Reading a tagger's labels file once at load.
- A known-answer test per family: a fixed image, a stored reference output, a tolerance. A mistake in preprocessing does not crash; it quietly gives worse results, and this test is the only thing that catches it.

### 10. ONNX Runtime shim (`ort_shim.c`)

C, because the ONNX Runtime API is one large struct of function pointers that would have to be declared in Zig in exactly the right order. The header is in [build.md](build.md#the-onnx-runtime-shim). It:

- Opens `onnxruntime.dll` by full path from the GPU pack folder, at run time. Nothing is linked at build time.
- Checks that the library's API version matches the header it was compiled against.
- Creates a session for a model file, on CUDA or on the CPU.
- Runs a session on one input tensor and returns one output tensor.
- Returns the runtime's error text.

### 11. Tokenizer: in the Go app

Not part of the worker. Turning text into token numbers is plain computation, so it is Go code in the app ([ADR 0007](adr/0007-ml-runtime-without-python.md)). `embed_text` receives the token numbers and only runs the model's text input.

### 12. Tests

| Test | Checks | Needs |
|---|---|---|
| Unit tests (`zig build test`) | Parser, validation, base64, float formatting | Nothing |
| Golden transcripts, shape | The parser accepts every request in the [golden folder](design/protocol/golden) | Nothing |
| Golden transcripts, replay | A real worker gives the listed `id` and error codes (`internal/worker/golden_test.go`, in `wails3 task test`) | The built worker |
| Corpus run | Every file in the test corpus gives a thumbnail or the expected error, and never a crash or a hang | The corpus, libvips |
| Parser fuzzing | Random and damaged lines never crash the reader | Nothing |
| Known-answer tests | Each model family matches its reference output | The GPU pack and models |
| Soak run | Many thousands of requests with steady memory use | The corpus |

Built so far: the unit tests (without float formatting, which comes with the vectors) and the replay of the golden transcripts.

### 13. Build script

`build.zig` compiles the Zig code and the two C files, links libvips from the prebuilt package, and copies the DLLs beside the executable. Details and a sketch are in [build.md](build.md#build-steps).

## How a request moves through it

`thumbnail`:

1. The reader parses and validates the line and puts the request on the decode pool.
2. A pool thread reads the file, computes the MD5, and calls the shim.
3. The same thread builds the reply, with the grey image from which the app computes the perceptual hash.
4. The reply goes through the locked writer to stdout.

`embed_image` and `tag`:

1. The reader puts the request on the model's queue.
2. The model's inference thread gathers a batch.
3. Pool threads decode each file to an RGB buffer.
4. The inference thread builds one tensor, runs the session, and splits the output.
5. One reply per request goes through the writer.

## Threads

| Thread | Count | Does |
|---|---|---|
| Reader | 1 | Reads stdin, parses, dispatches. Never blocks on work |
| Control | 1 | Runs `hello`, `load_runtime`, `load_model`, `unload_model` in order |
| Decode pool | One per CPU core | File reads, hashing, libvips calls |
| Inference | One per loaded model | Batching and ONNX Runtime calls |

Shared between threads: the reply writer (one mutex), the model table (a read-write lock), and the queues. Nothing else.

## Memory

- Each request gets an arena allocator that is freed in one step when its reply has been written. This removes most chances to leak.
- Long-lived data (the model table, label lists, queues) uses a general-purpose allocator, with leak checking switched on in debug builds.
- Memory returned by a shim belongs to the C library and is freed only by that shim's free function.
- File bytes, the thumbnail and the reply line for one request are the main allocations; with the size limit on input files, the peak is bounded by the pool size times that limit: about 4 GB in the worst case on 16 cores at the default, and far less in practice because most files are a few megabytes.

## Errors

- Zig functions return error unions internally; only the top of each request handler turns an error into a protocol error code.
- A shim function returns 0 or a non-zero code; the text comes from the shim's error function.
- A Zig panic or a crash inside a library ends the process. That is acceptable by design: the app sees end-of-file, restarts the worker, and isolates the file that was in flight ([ADR 0005](adr/0005-worker-process.md)).
- Nothing in the worker may print to stdout except the reply writer. A library that does so would corrupt the stream; this is checked when a library is added.

## What Zig sees of the C shims

A sketch of the hand-written declarations; the real ones are in `worker/src/shims.zig`, built with Zig 0.17.1.

```zig
// shims.zig
pub extern fn rl_vips_init(threads: c_int) c_int;
pub extern fn rl_vips_formats() ?[*:0]u8;
pub extern fn rl_thumbnail(
    file: [*]const u8, file_len: usize,
    size: c_int, quality: c_int, format: c_int,
    out: *?[*]u8, out_len: *usize,
    orig_w: *c_int, orig_h: *c_int,
    source_format: *[16]u8,
    grey32: ?*[32 * 32]u8,
    meta: ?*?[*]u8, meta_len: ?*usize,
) c_int;
pub extern fn rl_decode_rgb( // phase 4, not declared yet
    file: [*]const u8, file_len: usize,
    size: c_int, resize: c_int, rgb: *?[*]u8,
) c_int;
pub extern fn rl_vips_free(p: ?*anyopaque) void;
pub extern fn rl_vips_error() ?[*:0]u8; // freed with rl_vips_free
```

The ONNX Runtime shim is declared the same way. Any change to a shim header must be made in this file too; nothing checks that they agree except the tests.

## Order of work

| Step | Parts | Result |
|---|---|---|
| Phase 0 | 13, 7, a stub of 1 | Proof that Zig links libvips and thumbnails real files |
| Phase 1 | 1 to 4, 6, 12 | `hello` and `thumbnail`: the browser works |
| Phase 4 | 8, 9, 10 | `load_runtime`, `load_model`, `unload_model`, `embed_image`, `tag` |
| Phase 4, last | A second ONNX session for text input | `embed_text`, taking token numbers from the app |

## Open points

| Point | Needed by |
|---|---|
| Batch size and gathering time per model family | Phase 4, by measurement |
| Which Go tokenizer to use; it is the app's concern | End of phase 4 |
| Whether animated images should give more than the first frame | Later |
