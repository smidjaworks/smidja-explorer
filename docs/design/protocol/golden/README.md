# Golden transcripts

Real wire lines for [protocol version 2](../../protocol.md). Each `.jsonl` file is a sequence of pairs: a request line, then the response to it.

[manifest.json](manifest.json) lists every transcript and how it is used:

| File                  | Mode   | Covers                                                                                                                                                                                                       |
|-----------------------|--------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `lifecycle.jsonl`     | shape  | `hello`, `load_runtime`, `load_model` (an embedder, taggers, a detector with and without its outputs named, a face recogniser), `unload_model`                                                               |
| `thumbnail.jsonl`     | shape  | `thumbnail` with and without `probe`, both formats, a non-ASCII path                                                                                                                                         |
| `inference.jsonl`     | shape  | `embed` of an image, of tokens and of a warp, both encodings, `tag` with thresholds per namespace, an empty tag list, `detect` in both encodings                                                             |
| `errors-shape.jsonl`  | shape  | Error codes that need real files, a runtime or a fault; an input kind or tensor type the worker does not read; a method the model's role does not answer, a matrix with no inverse, an output the file lacks |
| `errors-static.jsonl` | replay | `not_found` and `runtime_missing`                                                                                                                                                                            |
| `bad-request.jsonl`   | replay | Requests the schema rejects                                                                                                                                                                                  |
| `malformed.jsonl`     | replay | Lines that are not a request; the response `id` is 0                                                                                                                                                         |
| `first-request.jsonl` | replay | A first request that is not `hello`                                                                                                                                                                          |

## Modes

- **shape**: not sent to a worker. Every line validates against the schema; the Go client must encode each request and decode each response; the worker's parser must accept each request.
- **replay**: sent to a real worker with no runtime and no models. Each response must carry the same `id`, and the same error code where the transcript shows an error, or a result where it shows one. The runner sends `hello` first unless the manifest says `send_hello: false`.

## Rules for comparing

- JSON is compared as values, not bytes: field order, number formatting and the Go encoder's escaping of `<`, `>` and `&` may differ.
- `message` is never compared.
- Values in the shape transcripts are examples: the `data` strings are not real images, `test-embed-4` is a made-up four-dimensional model, and `yunet-boxes-only` gives two made-up boxes.

## Adding a case

Add the pair to the right transcript, or a new file listed in the manifest, then run `go test ./internal/worker/ -run Schema` (or `wails3 task test`). `internal/worker/schema_test.go` checks every line against the schema; that each response pairs with its request (same `id`; in a `raw` transcript a request the schema rejects is answered with `id` 0 and `bad_request`; with `requests_valid: false` a rejected request, or one refused for what came before, is answered with `bad_request`); that the folder and the manifest list the same files; and that every method and error code is covered.

## The replay runner

`internal/worker/golden_test.go`, in `wails3 task test` (which builds the worker first; it skips without `bin/rlworker.exe`). Each transcript gets a fresh worker; the runner's own `hello` uses an `id` no transcript uses. It sends each request line as written, waits for one response and compares the `id`, then the error code or that there is a result; nothing else, so no line needs a placeholder. No input files are needed: the one path the worker opens, `Z:\does\not\exist.jpg`, must not exist, and every other request is answered before its path is read.

Byte-exact results (thumbnails, hashes, embeddings) are checked against the test corpus, not here.
