# Golden transcripts

Real wire lines for [protocol version 1](../../protocol.md). Each `.jsonl` file is a sequence of pairs: a request line, then the response to it.

[manifest.json](manifest.json) lists every transcript and how it is used:

| File | Mode | Covers |
|---|---|---|
| `lifecycle.jsonl` | shape | `hello`, `load_runtime`, `load_model`, `unload_model` |
| `thumbnail.jsonl` | shape | `thumbnail` with and without `probe`, both formats, a non-ASCII path |
| `inference.jsonl` | shape | `embed_image`, `embed_text`, `tag`, an empty tag list |
| `errors-shape.jsonl` | shape | Error codes that need real files, a runtime or a fault |
| `errors-static.jsonl` | replay | `not_found` and `runtime_missing` |
| `bad-request.jsonl` | replay | Requests the schema rejects |
| `malformed.jsonl` | replay | Lines that are not a request; the response `id` is 0 |
| `first-request.jsonl` | replay | A first request that is not `hello` |

## Modes

- **shape**: not sent to a worker. Every line must validate against the schema. The Go client must encode each request and decode each response. The worker's parser must accept each request.
- **replay**: sent to a real worker that has no runtime and no models. Each response must carry the same `id`, and the same error code where the transcript shows an error or a success where it shows a result. The test runner sends `hello` first unless the manifest says `send_hello: false`.

## Rules for comparing

- JSON is compared as values, not as bytes. Field order and number formatting may differ. The Go encoder escapes `<`, `>` and `&` by default; that is allowed.
- `message` is never compared.
- Values in the shape transcripts are examples. The `data` strings are not real images, and `test-embed-4` is a made-up model with four dimensions, to keep the lines readable.

## Adding a case

1. Add the pair to the right transcript, or add a new file and list it in the manifest.
2. Run `go test ./internal/worker/ -run Schema` (or `wails3 task test`). `internal/worker/schema_test.go` checks every line against the schema, that each response pairs with its request (the same `id`; in a `raw` transcript a request the schema rejects, answered with `id` 0 and `bad_request`; with `requests_valid: false` a request the schema rejects, or one refused for what came before it, answered with `bad_request`), that the folder and the manifest list the same files, and that every method and error code is covered.

## The replay runner

`internal/worker/golden_test.go` runs the replay transcripts in `wails3 task test`, which builds the worker first; it skips when `bin/rlworker.exe` is missing. Each transcript gets a fresh worker. The runner's own `hello` uses an `id` no transcript uses. It sends a request line exactly as written, waits for one response line, and compares as the replay mode says: the `id`, then the error code, or that there is a result. Nothing else in a response is compared, so no line needs a placeholder. No input files are needed: the one path the worker opens, `Z:\does\not\exist.jpg`, must not exist, and every other request is answered before its path is read.

Byte-exact results (thumbnail bytes, hashes, embedding values) are not tested here. They depend on real files and library versions, and are checked against the test corpus instead.
