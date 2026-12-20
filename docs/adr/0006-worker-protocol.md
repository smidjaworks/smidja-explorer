# 0006: JSON lines over stdin/stdout

Status: Accepted. The full specification is [protocol.md](../design/protocol.md), with a JSON Schema and golden transcripts beside it.

## Context

The app and the worker ([0005](0005-worker-process.md)) exchange requests carrying file paths, never image data. The largest replies are a thumbnail (about 10 KB) and an embedding.

## Decision

- The worker's stdin and stdout (anonymous pipes), one JSON object per line, shaped like JSON-RPC:

```
{"id":101,"method":"thumbnail","params":{"path":"D:\\refs\\a81f.jpg","size":256,"quality":80,"probe":true}}
{"id":101,"result":{"width":1920,"height":2716,"data":"UklGRi4kAABXRUJQ...","md5":"9e107d9d...","grey":"AAcOFRwj...","source_format":"jpeg","metadata":{}}}
{"id":103,"error":{"code":"decode_failed","message":"truncated JPEG"}}
```

- Replies echo the `id` and may arrive out of order. Binary results are base64. The worker returns a 32 by 32 grey image; the app computes the perceptual hash.
- One request, one item; the worker batches for the GPU internally, so a bad file fails only its request.
- `hello` carries each side's protocol version; the app stops a mismatched worker.
- The JSON Schema is for tests; golden transcripts are what both sides must pass. Nothing is generated.
- Stdout carries protocol only; logs go to stderr, read by the app into a log file.
- Requests have app-side deadlines and no cancel message: an overrun means a hung worker, killed and restarted.

| Method                       | Purpose                                                                                                                                                  |
|------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------|
| `hello`                      | Worker version, formats, the ONNX Runtime version it was built against                                                                                   |
| `thumbnail`                  | Read the file once; a thumbnail and the original's size; with `probe`, MD5, grey image and metadata. Also downscales an image for the description model. |
| `header`                     | A file's header only, nothing decoded or hashed: its frames and length                                                                                   |
| `load_runtime`               | Open the GPU pack in a folder; returns version and providers                                                                                             |
| `load_model`, `unload_model` | ONNX sessions and GPU memory                                                                                                                             |
| `embed`                      | An embedding of one input with its kind: an image file, or token numbers made in Go                                                                      |
| `tag`                        | Raw tags with scores for one input                                                                                                                       |
| `detect`                     | A detector's raw outputs for one picture, decoded in Go (faces)                                                                                          |

| Code              | Meaning                  | App action                   |
|-------------------|--------------------------|------------------------------|
| `bad_request`     | Malformed or wrong state | A bug: log, fail permanently |
| `decode_failed`   | Corrupt file             | Fail permanently             |
| `unsupported`     | Unreadable format        | Fail permanently             |
| `not_found`       | File gone                | Mark missing                 |
| `runtime_missing` | No `load_runtime` yet    | Offer the GPU pack           |
| `model_not_ready` | Model not loaded         | Load, retry                  |
| `out_of_memory`   | GPU memory               | Retry later                  |
| `internal`        | Anything else            | Retry, then fail             |

Go types: [internal/contracts](../../internal/contracts/protocol.go).

## Consequences

- No ports or configuration. End-of-file signals a dead side at once; a full pipe gives flow control; logs are readable.
- A native library printing to stdout would corrupt the stream; check when adding one.
- `encoding/json` and `std.json` suffice; works on Linux and macOS.
- Length-prefixed frames are the upgrade path if base64 shows in profiling. TCP, named pipes, gRPC and shared memory were rejected.
