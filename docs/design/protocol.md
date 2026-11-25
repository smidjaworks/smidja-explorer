# Worker protocol, version 1

The wire format between the app (`reflib.exe`, Go) and the worker (`rlworker.exe`, Zig). The decision to use JSON lines over stdin and stdout is [ADR 0006](../adr/0006-worker-protocol.md); this document is the field-by-field specification.

Three things define the protocol, in this order of authority:

1. This document, for meaning and rules.
2. [schema.json](protocol/schema.json), for the exact shape of every message.
3. The [golden transcripts](protocol/golden), which both implementations must pass.

The Go types are in [internal/contracts/protocol.go](../../internal/contracts/protocol.go). The Zig types are hand-written in the worker's `protocol.zig` ([worker.md](../worker.md)). Nothing is generated; the golden transcripts are what keeps the two in step.

## Transport

| Stream | Direction | Carries |
|---|---|---|
| Worker stdin | App to worker | Requests |
| Worker stdout | Worker to app | Responses, and nothing else |
| Worker stderr | Worker to app | Log lines, never parsed as protocol |

- The app starts the worker as a child process and owns all three pipes.
- The worker writes nothing to stdout until it has a response to send.
- The worker never sends a request or a notification. Every stdout line answers exactly one stdin line.

## Framing

- One message is one JSON object on one line, encoded as UTF-8 with no byte-order mark.
- A line ends with a single line feed (`\n`). A receiver ignores a carriage return before it.
- JSON strings never contain a raw line feed, so no escaping scheme is needed beyond JSON's own.
- A line is at most 8 MiB including the line feed, in both directions. A longer request line is a fatal protocol error (see [Fatal errors](#fatal-errors)). The worker never writes a longer response: a result that would not fit is replaced by an `internal` error for that request.
- On Windows the worker's stdout must be in binary mode, so that no carriage returns are inserted.

## Envelope

Request:

| Field | Type | Required | Meaning |
|---|---|---|---|
| `id` | integer, 1 to 2^53 - 1 | Yes | Chosen by the app; unique among requests still waiting for a response |
| `method` | string | Yes | One of the methods below |
| `params` | object | Yes, for every method in version 1 | Method parameters |

Response:

| Field | Type | Required | Meaning |
|---|---|---|---|
| `id` | integer | Yes | The request's `id`, or `0` when the request line could not be parsed far enough to read one |
| `result` | object | One of the two | Present on success; `{}` when a method returns nothing |
| `error` | object | One of the two | Present on failure: `code` (string) and `message` (string) |

Exactly one of `result` and `error` is present.

## Rules

- **Unknown fields are ignored** by both sides. A field can be added to a request or a result without a version change.
- **Missing optional fields take their default**, given in each table below.
- **Responses arrive in any order.** The app matches them by `id`.
- **One request, one item.** There are no batch requests. The worker groups model requests into GPU batches internally, so one bad file fails only its own request.
- **Control methods are serial.** The worker handles `hello`, `load_runtime`, `load_model` and `unload_model` one at a time, in arrival order. The app waits for the response to `load_model` before sending work for that model.
- **No cancellation.** The app puts a deadline on every request: 10 seconds for `hello`, 60 for `thumbnail`, `embed_image` and `tag`, 30 for `embed_text` and `unload_model`, 2 minutes for `load_runtime` and 5 for `load_model`. The deadline holds when the caller stops waiting. A request that passes it means the worker is hung; the app kills and restarts it ([ADR 0005](../adr/0005-worker-process.md)). The thumbnails set a shorter wait of their own, 30 seconds (`thumbDeadline` in `internal/app/thumbs.go`): the caller gives up on that image and the request is left to its 60-second deadline, so a slow image is not taken for a hung worker.
- **Flow control** is the pipe: a full pipe blocks the writer. The app also has at most 8 requests in flight; a ninth waits for one to end. The backlog has 5 of them at most, the previews 1 ([ADR 0026](../adr/0026-thumbnail-sizes-and-on-screen-priority.md)).
- **Restart.** A worker that exits or is killed is started again after a second. After the third exit within a minute the app stops trying and shows the worker as not running.
- **Paths** are absolute, in the operating system's native form, as JSON strings. The worker opens them itself and handles long Windows paths.
- **Binary data** is base64 (standard alphabet, with padding) in a JSON string.
- **Hashes** are lower-case hexadecimal strings. The 64-bit perceptual hash is a 16-character string, not a JSON number, so no tool in between can round it.
- **Vectors** are JSON arrays of numbers, already L2-normalised by the worker.

## Lifecycle

1. The app starts the worker.
2. The app sends `hello`. It must be the first request, and is sent once. Any other first request, and a second `hello`, gets `bad_request`.
3. The app compares `protocol` in the result with its own version and stops the worker on a mismatch.
4. If a GPU pack is installed, the app sends `load_runtime`, then `load_model` for each selected model.
5. Work requests flow.
6. To stop the worker, the app closes the worker's stdin. The worker finishes requests it has started, discards requests it has not, and exits with code 0. The app kills it if it has not exited after 5 seconds.

After any restart the app repeats steps 2 to 4. The worker keeps no state between runs.

## Methods

### `hello`

Params:

| Field | Type | Required | Meaning |
|---|---|---|---|
| `protocol` | integer | Yes | The protocol version the app speaks. This document is version 1 |
| `max_file_mb` | integer, 1 to 4096 | No, default 256 | Files larger than this are refused with `unsupported`. It bounds the worker's memory: the peak is about this size times the number of decode threads |

Result:

| Field | Type | Meaning |
|---|---|---|
| `protocol` | integer | The protocol version the worker speaks |
| `version` | string | The worker's own build version |
| `formats` | array of strings | File formats the worker can decode, lower-case: `jpeg`, `png`, `webp`, `gif`, `avif`, `tiff` and so on |
| `ort_version` | string | The ONNX Runtime version the worker was compiled against |

Errors: `bad_request`.

### `thumbnail`

Reads the file once and returns a downscaled image and the original's size. With `probe`, the same read also yields the hashes and embedded metadata. The app also uses this method at a larger size for viewer previews and to shrink an image before sending it to the caption server.

Params:

| Field | Type | Required | Default | Meaning |
|---|---|---|---|---|
| `path` | string | Yes | | The file |
| `size` | integer, 16 to 4096 | Yes | | Longest side of the result in pixels. An image smaller than this is not enlarged |
| `quality` | integer, 1 to 100 | Yes | | Encoder quality |
| `format` | `"webp"` or `"jpeg"` | No | `"webp"` | Output format |
| `probe` | boolean | No | `false` | Also return `md5`, `grey`, `source_format` and `metadata` |

Result:

| Field | Type | When | Meaning |
|---|---|---|---|
| `width`, `height` | integer | Always | Size of the original in pixels, after applying its orientation tag |
| `data` | base64 string | Always | The encoded image |
| `md5` | 32 hex characters | `probe` | MD5 of the file's bytes |
| `grey` | base64 of 1,024 bytes | `probe` | The image reduced to 32 by 32 grey pixels, row by row. The app computes the perceptual hash from it; the hash itself is Go code |
| `source_format` | string | `probe` | The format the file really is, from its content, not its extension |
| `metadata` | object of string to string | `probe` | Embedded metadata, as the file holds it. Keys are prefixed by origin: `exif.` and the tag's name for each EXIF field of the image (`exif.Make`, `exif.DateTimeOriginal`; not those of the embedded thumbnail), `xmp.packet` for the whole XMP packet, `iptc.data` for the IPTC block in base64, and `png.` and the keyword for each PNG text chunk (`png.parameters`). Parsing XMP and IPTC is the app's work. Values are valid UTF-8: bytes that are not become U+FFFD. That includes a letter beyond ASCII in a PNG `tEXt` chunk written in Latin-1, which libvips does not convert; `iTXt` chunks, and `tEXt` chunks holding UTF-8, arrive whole. A value longer than 64 KiB is cut at a character. An empty object when there is none |

For an animated image the result is the first frame.

Errors: `not_found`, `decode_failed`, `unsupported`, `bad_request`, `internal`.

### `load_runtime`

Opens ONNX Runtime from the GPU pack folder. Until it succeeds, model methods fail with `runtime_missing`; `thumbnail` is unaffected.

Params:

| Field | Type | Required | Meaning |
|---|---|---|---|
| `dir` | string | Yes | The folder holding `onnxruntime.dll` and the CUDA and cuDNN libraries |

Result:

| Field | Type | Meaning |
|---|---|---|
| `ort_version` | string | Version of the library that was loaded |
| `providers` | array of strings | What inference can run on, best first: `"cuda"`, `"cpu"` |

Sending it again with the same `dir` succeeds and changes nothing. Sending a different `dir` after a success is `bad_request`: a process can load the runtime once, so the app restarts the worker to change it.

Errors: `runtime_missing` (the library is absent, or its version does not match what the worker was built against; the message says which), `bad_request`, `internal`.

### `load_model`

Opens one ONNX model. The params are the part of the model manifest the worker needs, not the whole manifest ([ADR 0014](../adr/0014-model-management.md)).

Params:

| Field | Type | Required | Default | Meaning |
|---|---|---|---|---|
| `model` | string | Yes | | The model ID; later requests name it |
| `family` | string | Yes | | Selects worker code: `"siglip"`, `"clip"`, `"wd-tagger"` |
| `dir` | string | Yes | | Folder with the model's files |
| `image_file` | string | Embedders and taggers | | The ONNX file for image input, relative to `dir` |
| `text_file` | string | No | | The ONNX file for text input; without it `embed_text` is `unsupported` |
| `labels_file` | string | Taggers | | Tag names and namespaces, one per output |
| `dim` | integer | Embedders | | Length of the embedding |
| `preprocess` | object | Yes | | See below |
| `device` | `"cuda"` or `"cpu"` | No | `"cuda"` | Where to run. `"cuda"` when the provider is missing is `unsupported`, not a silent fallback; the app decides whether to load again with `"cpu"` |
| `gpu_mem_limit_mb` | integer | No | `0` | Cap on GPU memory for this model; 0 means no cap |

`preprocess`:

| Field | Type | Required | Default | Meaning |
|---|---|---|---|---|
| `size` | integer, 16 to 4096 | Yes | | Square input edge in pixels |
| `resize` | `"squash"`, `"crop"` or `"pad"` | Yes | | How a non-square image is fitted |
| `mean`, `std` | array of 3 numbers | Yes | | Per-channel normalisation |
| `bgr` | boolean | No | `false` | Channel order is blue, green, red |
| `nhwc` | boolean | No | `false` | Channel-last input |

Result: `{}`. Loading a model that is already loaded with the same params succeeds and changes nothing.

Errors: `runtime_missing`, `not_found` (a model file), `unsupported` (unknown family, or the device is unavailable), `out_of_memory`, `bad_request`, `internal`.

### `unload_model`

Params: `model` (string, required). Requests for that model already accepted are finished first. Unloading a model that is not loaded succeeds.

Result: `{}`. Errors: `bad_request`, `internal`.

### `embed_image`

Params: `path` (string, required), `model` (string, required).

Result:

| Field | Type | Meaning |
|---|---|---|
| `model` | string | The model ID |
| `vector` | array of numbers | The embedding, L2-normalised, `dim` long |

Errors: `not_found`, `decode_failed`, `unsupported`, `runtime_missing`, `model_not_ready`, `out_of_memory`, `bad_request`, `internal`.

### `embed_text`

Params: `ids` (array of 1 to 4096 non-negative integers, required), `model` (string, required). `ids` are token numbers: the app turns text into tokens, in Go, and cuts or pads them to what the model expects. The worker only runs the model.

Result: as `embed_image`. The vector is in the same space as the model's image vectors.

Errors: `unsupported` (the model has no text input), `runtime_missing`, `model_not_ready`, `out_of_memory`, `bad_request`, `internal`.

### `tag`

Params:

| Field | Type | Required | Meaning |
|---|---|---|---|
| `path` | string | Yes | The file |
| `model` | string | Yes | A loaded tagger |
| `threshold` | number, 0 to 1 | Yes | Tags scoring below this are left out |

Result:

| Field | Type | Meaning |
|---|---|---|
| `model` | string | The model ID |
| `tags` | array | One object per tag, highest score first: `text` (string), `ns` (string: the model's own grouping, such as `general`, `character`, `rating`) and `score` (number, 0 to 1) |

Errors: as `embed_image`.

## Errors

| Code | Meaning | What the app does |
|---|---|---|
| `bad_request` | The request is malformed: not JSON, unknown method, a missing or invalid field, or sent in the wrong state | A bug in one side. Log it, fail the job permanently |
| `not_found` | A file is not there | Mark the file missing |
| `decode_failed` | The file is corrupt | Fail the job permanently |
| `unsupported` | A format, model family or operation the worker cannot handle | Fail the job permanently |
| `runtime_missing` | ONNX Runtime is not loaded, absent, or the wrong version | Offer the GPU pack download |
| `model_not_ready` | The named model is not loaded | Load it, retry |
| `out_of_memory` | GPU or system memory ran out | Retry later |
| `internal` | Anything else | Retry, then fail |

`message` is text for the log and the queue screen. The app never branches on it.

### Fatal errors

Two conditions cannot be answered with a response, because the stream itself is no longer trustworthy:

- A request line longer than 8 MiB.
- A failed write to stdout.

The worker logs the reason to stderr and exits with code 2. The app treats this like any other worker exit.

A line that is not valid JSON is not fatal: the worker answers with `id` 0 and `bad_request`, and carries on with the next line. An empty line is treated the same way.

Exit codes: 0 for a clean stop, 2 for a fatal protocol error. Anything else is a crash.

## Log lines on stderr

One line per entry: a level, a space, then free text. Levels are `error`, `warn`, `info` and `debug`.

```
info worker 0.1.0 started, 16 decode threads
warn thumbnail D:\refs\a81f.jpg: premature end of JPEG data
```

The app copies each line as it is to its log file, with the time and the worker's process ID; a line longer than 4 KiB is cut. Lines that do not start with a level, such as output from a native library, are copied the same way. Not built yet: keeping the last lines before a crash for the queue screen.

The level is set when the worker starts, with the `--log=<level>` argument. It is the worker's only argument.

## Versioning

- `protocol` is one integer. It goes up only for a change an older peer would misread: a removed or renamed field, a changed meaning, a new required field.
- Adding an optional field, a method or an error code does not change it. An older worker answers a method it does not know with `bad_request`.
- The app and the worker ship together in one installer, so a mismatch means a broken install. The check exists to make that failure obvious.

## Schema and golden transcripts

[schema.json](protocol/schema.json) is a JSON Schema (draft 2020-12). It is used only in tests:

- to validate every line of the golden transcripts;
- in the app's test builds, to validate what the real worker sends back.

It does not generate code, and neither program loads it at run time. Every golden transcript is checked against it by `internal/worker/schema_test.go`, part of `go test ./...` and so of `wails3 task test`. The app does not yet check what the real worker sends against it.

A golden transcript is a `.jsonl` file of real wire lines: a request, then its response, in pairs. A line with a `method` is a request. The set is described in the [golden folder's README](protocol/golden/README.md).

Each side must pass them:

| Side | Test |
|---|---|
| Go client | Encodes each request from its Go value and gets the same JSON; decodes each response into its Go type without loss |
| Zig worker | Parses every request; for the replay transcripts, gives the same `id` and error code, or a result where the transcript has one. The runner is `internal/worker/golden_test.go`, part of `wails3 task test` |
| Both | Every line validates against the schema; checked by `internal/worker/schema_test.go`, with the pairing rules of the manifest and the coverage of every method and error code |

Built so far: the replay of the worker. The Go client's encode and decode check, and the worker's parse of every request, are not written yet.

Responses that depend on real files and on the library versions, such as thumbnail bytes and embedding values, cannot be compared byte for byte. Those are checked against a test corpus of real files, which phase 0 of the [plan](../plan.md#phases) collects.
