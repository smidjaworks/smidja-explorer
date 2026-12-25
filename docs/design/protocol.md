# Worker protocol, version 2

The wire format between the app (`smidja-explorer.exe`, Go) and the worker (`smidja-worker.exe`, Zig): JSON lines over stdin and stdout ([ADR 0006](../adr/0006-worker-protocol.md)). In order of authority, the protocol is this document (meaning and rules), [schema.json](protocol/schema.json) (the exact shape of every message) and the [golden transcripts](protocol/golden) (which both sides must pass). The Go types are in [internal/contracts/protocol.go](../../internal/contracts/protocol.go), the Zig types hand-written in `protocol.zig` ([worker.md](../worker.md)); nothing is generated.

## Transport

| Stream        | Direction     | Carries                             |
|---------------|---------------|-------------------------------------|
| Worker stdin  | App to worker | Requests                            |
| Worker stdout | Worker to app | Responses, and nothing else         |
| Worker stderr | Worker to app | Log lines, never parsed as protocol |

The app owns all three pipes. The worker never sends a request or a notification: every stdout line answers exactly one stdin line.

## Framing

- One message is one JSON object on one line, encoded as UTF-8 with no byte-order mark.
- A line ends with a single line feed (`\n`). A receiver ignores a carriage return before it.
- A line is at most 8 MiB including the line feed, in both directions. A longer request line is a fatal protocol error (see [Fatal errors](#fatal-errors)). The worker never writes a longer response: a result that would not fit is replaced by an `internal` error for that request.
- On Windows the worker's stdout is in binary mode, so no carriage returns are inserted.

## Envelope

Request:

| Field    | Type                   | Required                           | Meaning                                                               |
|----------|------------------------|------------------------------------|-----------------------------------------------------------------------|
| `id`     | integer, 1 to 2^53 - 1 | Yes                                | Chosen by the app; unique among requests still waiting for a response |
| `method` | string                 | Yes                                | One of the methods below                                              |
| `params` | object                 | Yes, for every method in version 2 | Method parameters                                                     |

Response:

| Field    | Type    | Required       | Meaning                                                                                     |
|----------|---------|----------------|---------------------------------------------------------------------------------------------|
| `id`     | integer | Yes            | The request's `id`, or `0` when the request line could not be parsed far enough to read one |
| `result` | object  | One of the two | Present on success; `{}` when a method returns nothing                                      |
| `error`  | object  | One of the two | Present on failure: `code` (string) and `message` (string)                                  |

Exactly one of `result` and `error` is present.

## Rules

- **Unknown fields are ignored** by both sides. A field can be added to a request or a result without a version change.
- **Missing optional fields take their default**, given in each table below.
- **Responses arrive in any order.** The app matches them by `id`.
- **One request, one item.** There are no batch requests. The worker groups model requests into GPU batches internally (see [Batches](#batches)), so one bad file fails only its own request.
- **Control methods are serial.** The worker handles `hello`, `load_runtime`, `load_model` and `unload_model` one at a time, in arrival order. The app waits for the response to `load_model` before sending work for that model.
- **No cancellation.** Every request has a deadline: 10 seconds for `hello`, 60 for `thumbnail`, `header`, `embed`, `tag` and `detect`, 30 for `unload_model`, 2 minutes for `load_runtime`, 5 for `load_model` (`internal/worker/client.go`). An `embed` of `tokens` has the 5 minutes of a load, as it may open the text half, and the model's requests that wait behind it are given that time as well ([ADR 0047](../adr/0047-phase-4-fast-models.md) §13). It holds even when the caller stops waiting; a request past it means the worker is hung, and the app kills and restarts it ([ADR 0005](../adr/0005-worker-process.md)). A thumbnail caller gives up after 30 seconds (`thumbDeadline` in `internal/app/feature/thumbwork/thumbs.go`) and leaves the request to its 60-second deadline, so a slow image is not taken for a hung worker.
- **Flow control** is the pipe: a full pipe blocks the writer. At most 8 `thumbnail` requests are in flight (the backlog 5 of them, the previews 1) ([ADR 0026](../adr/0026-thumbnail-sizes-and-on-screen-priority.md)), and beside them at most 32 `embed`, `tag` and `detect` requests (two batches of 16), so model work never takes a thumbnail's place ([ADR 0047](../adr/0047-phase-4-fast-models.md) §13). Control methods are not counted.
- **Restart.** A worker that exits or is killed is started again after a second, and the app replays `load_runtime` and each `load_model` before model work. An exit while a `load_model` was in flight counts against that model, not the worker: after three, that model is disabled and not replayed. After the third other exit within a minute while the runtime was loaded, the worker is started without the runtime, so thumbnails go on and model work is held for a rest (15 minutes, doubled at each giving up to 4 hours, or until the owner's "Start again"); after the third exit within a minute without it, the app stops and shows the worker as not running ([ADR 0047](../adr/0047-phase-4-fast-models.md) §13).
- **Paths** are absolute, in the operating system's native form, as JSON strings. The worker opens them itself and handles long Windows paths.
- **Binary data** is base64 (standard alphabet, with padding) in a JSON string.
- **Hashes** are lower-case hexadecimal strings. The 64-bit perceptual hash is a 16-character string, not a JSON number, so no tool in between can round it.
- **Vectors** are L2-normalised by the worker: a JSON array of numbers, or base64 of the half-precision vector (IEEE 754 binary16, little endian, as `vectors.db` stores it) when `encoding` is `f16`.
- **Tensors** (a detector's outputs) are base64 of their numbers, row-major and little endian: 4 bytes each as float32, or 2 as half precision when `encoding` is `f16`. A model's float16 output is widened to float32 first.

## Lifecycle

1. The app starts the worker and sends `hello`, first and once; any other first request, or a second `hello`, gets `bad_request`. On a `protocol` mismatch the app stops the worker.
2. With a GPU pack installed and a supported NVIDIA card, the app sends `load_runtime`, then `load_model` per model the work needs. There is no CPU fallback: without the runtime or the card, model features are off with the reason shown.
3. Work requests flow.
4. To stop, the app closes stdin. The worker finishes started requests, discards the rest and exits 0; after 5 seconds the app kills it (1 second when the app itself is closing).

After a restart the app repeats steps 1 and 2 for what was loaded. To free the graphics card at once (a game, another program's GPU use), the app unloads every model and restarts the worker without the runtime, which also ends the CUDA context; thumbnails pause for about a second.

## Methods

### `hello`

Params:

| Field         | Type               | Required        | Meaning                                                                                                                                              |
|---------------|--------------------|-----------------|------------------------------------------------------------------------------------------------------------------------------------------------------|
| `protocol`    | integer            | Yes             | The protocol version the app speaks. This document is version 2                                                                                      |
| `max_file_mb` | integer, 1 to 4096 | No, default 256 | Files larger than this are refused with `unsupported`. It does not bound the pixels: a picture of more than 200 million is refused with `unsupported` where it is decoded whole (`embed`, `tag`, `detect`, a `cut`) |

Result:

| Field         | Type             | Meaning                                                                                                |
|---------------|------------------|--------------------------------------------------------------------------------------------------------|
| `protocol`    | integer          | The protocol version the worker speaks                                                                 |
| `version`     | string           | The worker's own build version                                                                         |
| `formats`     | array of strings | File formats the worker can decode, lower-case: `jpeg`, `png`, `webp`, `gif`, `avif`, `tiff` and so on |
| `ort_version` | string           | The ONNX Runtime version the worker was compiled against                                               |

Errors: `bad_request`.

### `thumbnail`

Reads the file once and returns a downscaled image and the original's size. With `probe`, the same read also yields the hashes and embedded metadata. The app also uses this method at a larger size for viewer previews and, in phase 5, to shrink an image before it goes to the local description model.

Params:

| Field     | Type                 | Required | Default  | Meaning                                                                          |
|-----------|----------------------|----------|----------|----------------------------------------------------------------------------------|
| `path`    | string               | Yes      |          | The file                                                                         |
| `size`    | integer, 16 to 4096  | Yes      |          | Longest side of the result in pixels. An image smaller than this is not enlarged |
| `quality` | integer, 1 to 100    | Yes      |          | Encoder quality                                                                  |
| `format`  | `"webp"` or `"jpeg"` | No       | `"webp"` | Output format                                                                    |
| `probe`   | boolean              | No       | `false`  | Also return `md5`, `grey`, `source_format`, `frames`, `duration_ms` and `metadata` |
| `frames`  | integer, 2 to 256    | No       |          | Return an animation of at most this many frames instead of a still ([ADR 0068](../adr/0068-animated-previews-in-the-grid.md)). Only with `format` `webp` and without `probe` |
| `max_ms`  | integer, 1 to 600000 | No       | 600000   | With `frames`: only the frames that start within this many milliseconds, as played |
| `cut`     | object               | No       |          | A part of the picture in place of the whole ([ADR 0078](../adr/0078-a-picture-for-a-tag.md)): `x`, `y`, `w` and `h` as fractions of the picture after its orientation tag, and `turn`, 0 to 3, the quarter turns clockwise the part is given once cut (default 0). Not with `frames` or `probe` |

Result:

| Field             | Type                       | When    | Meaning                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
|-------------------|----------------------------|---------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `width`, `height` | integer                    | Always  | Size of the original in pixels, after applying its orientation tag                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `data`            | base64 string              | Always  | The encoded image                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `md5`             | 32 hex characters          | `probe` | MD5 of the file's bytes                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `grey`            | base64 of 1,024 bytes      | `probe` | The image reduced to 32 by 32 grey pixels, row by row. The app computes the perceptual hash from it; the hash itself is Go code                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `source_format`   | string                     | `probe` | The format the file really is, from its content, not its extension                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `frames`          | integer                    | `probe` | How many frames the file has; 1 for a still |
| `duration_ms`     | integer                    | `probe` | How long the frames play, in milliseconds; 0 for one frame |
| `metadata`        | object of string to string | `probe` | Embedded metadata, as the file holds it. Keys are prefixed by origin: `exif.` and the tag's name for each EXIF field of the image (`exif.Make`, `exif.DateTimeOriginal`; not those of the embedded thumbnail), `xmp.packet` for the whole XMP packet, `iptc.data` for the IPTC block in base64, and `png.` and the keyword for each PNG text chunk (`png.parameters`). Parsing XMP and IPTC is the app's work. Values are valid UTF-8: bytes that are not become U+FFFD. That includes a letter beyond ASCII in a PNG `tEXt` chunk written in Latin-1, which libvips does not convert; `iTXt` chunks, and `tEXt` chunks holding UTF-8, arrive whole. A value longer than 64 KiB is cut at a character. An empty object when there is none |

For an animated image the result is the first frame, unless `frames` is set. With `frames` the result is an animated WebP: the first frames of the file, at most `frames` of them and only those that start within `max_ms`, each with its own delay, looping for ever; `width` and `height` are still the original's. The worker takes fewer frames to stay within 128 million decoded pixels (frames × width × height) and 5 MiB of output, so the reply stays under the line limit. A file with one frame, one whose orientation tag turns it, or one that leaves fewer than two frames within the limits is `unsupported`.

With `cut` the part is cut from the whole decoded picture and then shrunk to `size`, so a small part of a large picture is as sharp as the file has it; `width` and `height` are still the whole picture's. The part is at least one pixel and is held inside the picture.

`frames` and `duration_ms` of a probe count the whole file: a format without frame delays (a TIFF's pages) is 1 and 0. `duration_ms` is the length as played: a frame's delay of 10 ms or less counts as 100 ms, as browsers play it.

Errors: `not_found`, `decode_failed`, `unsupported`, `bad_request`, `internal`.

### `header`

Reads a file's header: nothing is decoded and nothing is hashed. The app uses it to learn the frames and length of files it read before a probe told them.

Params:

| Field  | Type   | Required | Meaning  |
|--------|--------|----------|----------|
| `path` | string | Yes      | The file |

Result:

| Field             | Type    | Meaning                                                            |
|-------------------|---------|--------------------------------------------------------------------|
| `width`, `height` | integer | Size of the original in pixels, after applying its orientation tag |
| `source_format`   | string  | The format the file really is, from its content                    |
| `frames`          | integer | As a probe's                                                       |
| `duration_ms`     | integer | As a probe's                                                       |

Errors: `not_found`, `decode_failed`, `unsupported`, `bad_request`, `internal`.

### `load_runtime`

Opens ONNX Runtime from the GPU pack folder. Until it succeeds, model methods fail with `runtime_missing`; `thumbnail` is unaffected.

Params:

| Field | Type   | Required | Meaning                                                               |
|-------|--------|----------|-----------------------------------------------------------------------|
| `dir` | string | Yes      | The folder holding `onnxruntime.dll` and the CUDA and cuDNN libraries |

Result:

| Field         | Type             | Meaning                                                  |
|---------------|------------------|----------------------------------------------------------|
| `ort_version` | string           | Version of the library that was loaded                   |
| `providers`   | array of strings | What inference can run on, best first: `"cuda"`, `"cpu"` |

Sending it again with the same `dir` succeeds and changes nothing. Sending a different `dir` after a success is `bad_request`: a process can load the runtime once, so the app restarts the worker to change it.

Errors: `runtime_missing` (the library is absent, or its version does not match what the worker was built against; the message says which), `bad_request`, `internal`.

### `load_model`

Opens one model: its ONNX files, as sessions of ONNX Runtime. The params are the part of the installed catalogue entry the worker needs, not the whole entry ([ADR 0014](../adr/0014-model-management.md), [0047](../adr/0047-phase-4-fast-models.md) §15).

Params:

| Field                         | Type                     | Required              | Default          | Meaning                                                                                                                                                                                                                 |
|-------------------------------|--------------------------|-----------------------|------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `model`                       | string                   | Yes                   |                  | The model ID; later requests name it                                                                                                                                                                                    |
| `family`                      | string                   | Yes                   |                  | Selects worker code, by what the model's output is read as: an embedder (`"siglip"`, `"clip"`, and `"arcface"`, a face recogniser), a tagger (`"danbooru-tagger"`; `"wd-tagger"` is the same) or a detector (`"yunet"`) |
| `dir`                         | string                   | Yes                   |                  | Folder with the model's files                                                                                                                                                                                           |
| `inputs`                      | array of input kinds     | Yes                   |                  | The kinds of input the model reads: `"image"`, `"tokens"`                                                                                                                                                               |
| `image_file`                  | string                   | With an `image` input |                  | The ONNX file for image input, relative to `dir`                                                                                                                                                                        |
| `text_file`                   | string                   | With a `tokens` input |                  | The ONNX file for token input. It is opened on the first `tokens` request, not by `load_model`, so a model used for images only never holds its text half in memory                                                     |
| `labels_file`                 | string                   | Taggers               |                  | Tag names and namespaces, one per output: a CSV with `name` and `category` columns, or a plain list, one name a line, all `general`                                                                                     |
| `image_output`, `text_output` | string                   | No                    | The first output | The output tensor to read, `pooler_output` for SigLIP 2                                                                                                                                                                 |
| `outputs`                     | array of 1 to 32 strings | No                    | Every output     | Detectors: the output tensors `detect` returns, in this order. Without it, every output of the file in the file's order; a file with more than 32 then needs the list                                                   |
| `activation`                  | `"none"` or `"sigmoid"`  | No                    | `"none"`         | Applied to a tagger's output, for a file that gives logits                                                                                                                                                              |
| `dim`                         | integer                  | Embedders             |                  | Length of the embedding                                                                                                                                                                                                 |
| `preprocess`                  | object                   | With an `image` input |                  | One object per input kind that needs one; `image` is described below                                                                                                                                                    |
| `max_batch`                   | integer, 1 to 256        | No                    | `16`             | The most requests run as one batch; `1` runs one at a time. A detector runs one at a time whatever it says                                                                                                              |
| `batch_wait_ms`               | integer, 0 to 1000       | No                    | `10`             | How long the oldest waiting request may wait for a batch to fill                                                                                                                                                        |
| `device`                      | `"cuda"` or `"cpu"`      | No                    | `"cuda"`         | `"cpu"` exists for the worker's own tests with a tiny model; the app never sends it. `"cuda"` when the provider is missing is `unsupported`, never a fallback                                                           |
| `gpu_mem_limit_mb`            | integer                  | No                    | `0`              | Cap on GPU memory for this model; 0 means no cap                                                                                                                                                                        |

`preprocess.image`:

| Field         | Type                            | Required | Default           | Meaning                                                                                       |
|---------------|---------------------------------|----------|-------------------|-----------------------------------------------------------------------------------------------|
| `size`        | integer, 16 to 4096             | Yes      |                   | Square input edge in pixels. A model file whose input has a fixed other size is `unsupported` |
| `resize`      | `"squash"`, `"crop"` or `"pad"` | Yes      |                   | How a non-square image is fitted                                                              |
| `interp`      | `"bilinear"` or `"bicubic"`     | No       | `"bilinear"`      | The resampling                                                                                |
| `pad_rgb`     | array of 3 integers, 0 to 255   | No       | `[255, 255, 255]` | The colour of the padding and of transparent pixels                                           |
| `scale`       | number                          | No       | `1/255`           | Pixel values are multiplied by it before `mean` and `std`; `1` keeps 0 to 255                 |
| `mean`, `std` | array of 3 numbers              | Yes      |                   | Per-channel normalisation                                                                     |
| `bgr`         | boolean                         | No       | `false`           | Channel order is blue, green, red                                                             |
| `nhwc`        | boolean                         | No       | `false`           | Channel-last input                                                                            |

**Roles.** The family gives the model its role, and the role its method: an embedder answers `embed`, a tagger `tag`, a detector `detect`; another method is `unsupported`. A face recogniser (`arcface`: SFace, AuraFace and their like) is an embedder with an `image` input and no text half: one picture in, one vector of `dim` numbers out, L2-normalised by the worker like any other. A detector reads images only (`inputs` is `["image"]`), whole or as a `warp` (the part round a face the owner drew, [ADR 0065](../adr/0065-recognising-a-person-by-face.md) §8), and nothing about its outputs is the worker's to know: `detect` returns them as they are.

**What the worker reads from the model file**: each input's element type (`float` or `float16`; the worker converts to it, so an fp16 export needs no flag) and whether its batch dimension can vary. A fixed batch of 1 runs requests one at a time whatever `max_batch` says; another fixed size, or an element type the worker cannot write (`int8`), is `unsupported` with the input's name in the message. A model has one input. An output is read as `float` or `float16`; a detector's output of another type, or one `outputs` names that the file does not have, is `unsupported` with its name.

Result: `{}`. Loading a model that is already loaded with the same params succeeds and changes nothing.

Errors: `runtime_missing`, `not_found` (a model file), `unsupported` (unknown family, an input it cannot feed, an output it cannot read, or the device is unavailable), `out_of_memory`, `bad_request`, `internal`.

### `unload_model`

Params: `model` (string, required). Requests for that model already accepted are finished first. Unloading a model that is not loaded succeeds.

Result: `{}`. Errors: `bad_request`, `internal`.

### `embed`

Params:

| Field      | Type               | Required | Default | Meaning                                                   |
|------------|--------------------|----------|---------|-----------------------------------------------------------|
| `model`    | string             | Yes      |         | A loaded embedder                                         |
| `input`    | object             | Yes      |         | The input, with its `kind` and that kind's fields (below) |
| `encoding` | `"f32"` or `"f16"` | No       | `"f32"` | How the vector comes back                                 |

`input`:

| `kind`     | Fields                                           | Meaning                                                                                                                                                                               |
|------------|--------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `"image"`  | `path` (string)                                  | An image file, decoded and pre-processed by the worker                                                                                                                                |
| `"tokens"` | `ids` (array of 1 to 4096 non-negative integers) | Token numbers: the app turns text into tokens, in Go, and cuts or pads them to what the model expects                                                                                 |
| `"warp"`   | `path` (string), `matrix` (array of 6 numbers)   | An image file, decoded as an `image` is, then moved into the model's input by an affine map instead of being fitted: an aligned face for a recogniser. For a model that reads `image` |

**A `warp`'s `matrix`** is `[a, b, c, d, tx, ty]`: the point (x, y) of the picture lands at (a·x + b·y + tx, c·x + d·y + ty) of the model's `size` by `size` input. Both are counted in pixels from the centre of the top left one, and the picture is the upright one, after its orientation tag, the one `detect`'s `width` and `height` measure. The file is decoded as for an `image` (orientation, colours to sRGB, the first frame, transparent parts on `pad_rgb`); each input pixel is then read from where the inverse map puts it, between the four pixels around that point (bilinear, whatever `interp` says, and with no smoothing first, as OpenCV's `warpAffine` does), and takes `pad_rgb` outside the picture. `resize` is not used; `scale`, `mean`, `std`, `bgr` and `nhwc` apply as to any image. A matrix that is not six finite numbers, or has no inverse (a·d − b·c is 0), is `bad_request`.

A later kind is a new `kind` value with its own fields (an audio clip: `path`, `start_ms`, `end_ms`), which a worker without its pre-processing answers with `unsupported`.

Result:

| Field        | Type             | When             | Meaning                                                                                                    |
|--------------|------------------|------------------|------------------------------------------------------------------------------------------------------------|
| `model`      | string           | Always           | The model ID                                                                                               |
| `vector`     | array of numbers | `encoding` `f32` | The embedding, L2-normalised, `dim` long                                                                   |
| `vector_f16` | base64 string    | `encoding` `f16` | The same at half precision, `2 × dim` bytes, exactly as `vectors.db` stores it (`internal/vectors.Encode`) |

A `tokens` vector is in the same space as the model's image vectors.

Errors: `not_found`, `decode_failed`, `unsupported` (the model does not read this kind, or is not an embedder), `runtime_missing`, `model_not_ready`, `out_of_memory`, `bad_request`, `internal`.

### `tag`

Params:

| Field        | Type                                  | Required | Meaning                                                                          |
|--------------|---------------------------------------|----------|----------------------------------------------------------------------------------|
| `model`      | string                                | Yes      | A loaded tagger                                                                  |
| `input`      | object                                | Yes      | As for `embed`; taggers read `image` and `warp`                                  |
| `threshold`  | number, 0 to 1                        | Yes      | Tags scoring below this are left out, in any namespace not named in `thresholds` |
| `thresholds` | object of namespace to number, 0 to 1 | No       | A floor per namespace (`{"general": 0.25, "character": 0.5}`)                    |

Result:

| Field   | Type   | Meaning                                                                                                                                                                                   |
|---------|--------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `model` | string | The model ID                                                                                                                                                                              |
| `tags`  | array  | One object per tag, highest score first: `text` (string), `ns` (string: the namespace as the labels file gives it, such as `general`, `character`, `rating`) and `score` (number, 0 to 1, written in thousandths) |

Errors: as `embed`.

### `detect`

Runs one picture through a detector and returns the model's outputs as they are. What they mean (boxes, scores, landmarks, how they are laid out) is the app's to decode, in Go: the worker has no code per detector.

Params:

| Field      | Type               | Required | Default | Meaning                                       |
|------------|--------------------|----------|---------|-----------------------------------------------|
| `model`    | string             | Yes      |         | A loaded detector                             |
| `input`    | object             | Yes      |         | As for `embed`; a detector reads `image` and `warp` |
| `encoding` | `"f32"` or `"f16"` | No       | `"f32"` | How each output's numbers come back           |

The picture is pre-processed as the model's `preprocess.image` says, like any image input; a `warp` is moved by its matrix into the input instead, and `width` and `height` are still the whole upright picture's.

Result:

| Field             | Type    | Meaning                                                                                                                                                                                                                                                                                                                                                                                                    |
|-------------------|---------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `model`           | string  | The model ID                                                                                                                                                                                                                                                                                                                                                                                               |
| `width`, `height` | integer | Size of the picture in pixels, after applying its orientation tag: what the model's coordinates are mapped back to                                                                                                                                                                                                                                                                                         |
| `outputs`         | array   | One object per output, those of `load_model`'s `outputs` in its order, or every output in the file's order: `name` (string), `shape` (array of integers, as the runtime gave it for this one picture, a leading batch dimension of 1 included when the model has one) and `data` (base64 of the numbers, see [Rules](#rules); as many as the product of `shape`, so an empty string when a dimension is 0) |

**From the model's coordinates to the picture's.** With `resize` `pad` the picture is centred on a square of side s = max(`width`, `height`), ⌊(s − `width`)/2⌋ pixels of padding on its left and ⌊(s − `height`)/2⌋ above it, and that square is scaled to `size`. A point (u, v) of the model's input, measured from the input's top left corner, is (u·s/`size` − ⌊(s − `width`)/2⌋, v·s/`size` − ⌊(s − `height`)/2⌋) of the picture, measured from the picture's top left corner. With `squash` it is (u·`width`/`size`, v·`height`/`size`). A `warp`'s matrix counts from the centre of the top left pixel instead, half a pixel further in: a point measured from the corner is ½ less in its terms.

The whole reply is one line, so at most 8 MiB: about 1.5 million numbers as `f32`, 3 million as `f16`; more is `internal`.

Errors: as `embed`; `unsupported` also for a model that is not a detector and for a `tokens` input.

### Batches

Each loaded model has a queue on one inference thread. The thread runs a batch when `max_batch` requests wait, or when the oldest has waited `batch_wait_ms`. Decoding and pre-processing run on the decode threads before a request joins the queue. A file that fails to decode fails only its own request; a batch that fails in ONNX Runtime fails each of its requests with the same code. A detector's pictures wait in the same queue and run one at a time: its outputs are returned whole, so none has to be split by a batch dimension it may not have.

**One decode for several models**: when the worker decodes an image for one model, it makes the resized input of every loaded image model at once and keeps them, keyed by path, size, modified time and the pre-processing, for 10 seconds and at most 96 MB in all, the oldest dropped first. A `tag` right after an `embed` of the same file reuses them; the app sends the two back to back. A `detect` reuses and adds to them the same way, the picture's size kept beside each. The decoded original is never kept, so every `warp` input decodes its file again, several faces of one picture included.

**A sticky CUDA error** (an illegal address, a launch failure: one after which the CUDA context cannot be used again) fails the request with `internal`, then the worker logs it and exits with code 3, which the app treats as a crash and restarts it, replaying the runtime and the models.

## Errors

| Code              | Meaning                                                                                                    | What the app does                                   |
|-------------------|------------------------------------------------------------------------------------------------------------|-----------------------------------------------------|
| `bad_request`     | The request is malformed: not JSON, unknown method, a missing or invalid field, or sent in the wrong state | A bug in one side. Log it, fail the job permanently |
| `not_found`       | A file is not there                                                                                        | Mark the file missing                               |
| `decode_failed`   | The file is corrupt                                                                                        | Fail the job permanently                            |
| `unsupported`     | A format, model family or operation the worker cannot handle                                               | Fail the job permanently                            |
| `runtime_missing` | ONNX Runtime is not loaded, absent, or the wrong version                                                   | Offer the GPU pack download                         |
| `model_not_ready` | The named model is not loaded                                                                              | Load it, retry                                      |
| `out_of_memory`   | GPU or system memory ran out                                                                               | Retry later                                         |
| `internal`        | Anything else                                                                                              | Retry, then fail                                    |

`message` is text for the log and the queue screen, at most 400 bytes of it, valid UTF-8 like every line. The app never branches on it.

### Fatal errors

A request line over 8 MiB and a failed write to stdout cannot be answered, because the stream is no longer trustworthy: the worker logs the reason to stderr and exits with code 2, which the app treats like any other exit. A line that is not valid JSON, or is empty, is not fatal: it gets `id` 0 and `bad_request`. Exit codes: 0 a clean stop, 2 a fatal protocol error, 3 a sticky CUDA error, anything else a crash.

## Log lines on stderr

One line per entry: a level, a space, then free text. Levels are `error`, `warn`, `info` and `debug`.

```
info worker 0.1.0 started, 16 decode threads
warn thumbnail D:\refs\a81f.jpg: premature end of JPEG data
```

libvips' and GLib's own lines come the same way, their source first (`warn VIPS: Unexpected end of GIF source data`). The app copies each line, with the time and the worker's process ID, to its log, cutting it at 4 KiB; lines without a level (a native library's output) are copied the same way. The level is set by `--log=<level>`, the worker's only argument; the worker's own tests log errors only, so a passing `zig build test` prints nothing. Later: keeping the last lines before a crash for the queue screen.

## Versioning

`protocol` is one integer. It goes up only for a change an older peer would misread: a removed or renamed field or method, a changed meaning, a new required field. An optional field, a method or an error code does not change it; an older worker answers an unknown method with `bad_request`. The app and the worker ship together, so a mismatch means a broken install, and the check makes that obvious.

`thumbnail`'s `frames` and `max_ms`, a probe's `frames` and `duration_ms`, and `header` came into version 2 this way ([ADR 0068](../adr/0068-animated-previews-in-the-grid.md)): a worker without them answers `header` with `bad_request` and returns a still for `frames`; the two ship together, so the app does not guard for it.

`thumbnail`'s `cut` came into version 2 this way ([ADR 0078](../adr/0078-a-picture-for-a-tag.md)): a worker without it returns the whole picture.

`detect`, the `warp` input and `load_model`'s `outputs` came into version 2 this way: a worker without them answers `detect` with `bad_request`, a `warp` with `unsupported`, and returns nothing more for `outputs`. `detect` of a `warp` came the same way: an older worker answers it `unsupported`.

Version 2 (phase 4) replaced `embed_image` and `embed_text` with `embed`, moved `tag`'s `path` into `input`, made `load_model`'s `inputs` required and its `preprocess` one object per input kind, and dropped `tokenizer_file`. No version 1 peer ever answered a model method, so nothing else changed.

## Schema and golden transcripts

[schema.json](protocol/schema.json) is JSON Schema (draft 2020-12), used only in tests; it generates no code and neither program loads it. Its `protocol_version` is the one place the version is written outside the two programs, and a test on each side compares its constant with it. The schema and the transcripts are the contract: each side is checked against the same files. A golden transcript is a `.jsonl` file of real wire lines, request then response; the set and its rules are in the [golden folder's README](protocol/golden/README.md).

| Check | Test |
|---|---|
| Every line validates against the schema, pairs follow the manifest, every method and error code is covered | `internal/worker/schema_test.go` |
| Every method has a request answered with a result, and every field the schema names is in a line | `internal/worker/contract_test.go` |
| Every line decodes into the Go types with unknown fields refused and loses no field encoded again; the Go types have the schema's fields and no others | `internal/worker/contract_test.go` |
| The Go client encodes each request to the same JSON and decodes each response without loss (an input kind Go has no fields for, which only the worker is tested with, aside) | `internal/worker/golden_client_test.go`, against the fake of `internal/worker/workertest` |
| The worker's parser and params readers take every request as its response says and read every field of it; its writers give every response line byte for byte; its methods and error codes are the schema's | `worker/src/contract.zig`, in `zig build test` |
| `protocol_version` of the schema is the constant of each side | `internal/worker/contract_test.go`, `worker/src/contract.zig` |
| The worker gives the same `id` and error code, or a result, for the replay transcripts | `internal/worker/golden_test.go` |
| A worker whose `hello` reports another version is refused | `internal/worker/supervisor_test.go` |

Not built: the app validating what the real worker sends against the schema, in test builds.

All of these run in `wails3 task test`. Thumbnail bytes and embedding values depend on files and library versions, so they are checked against the test corpus of real files ([worker.md](../worker.md#12-tests)), not byte for byte.
