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
2. Run `python ../validate.py` from this folder. It checks every line against the schema and that every method and error code is covered.

`validate.py` is a stand-in until the Go and Zig test suites exist and do the same checks.

Byte-exact results (thumbnail bytes, hashes, embedding values) are not tested here. They depend on real files and library versions, and are checked against the test corpus instead.
