# 0006: JSON lines over stdin/stdout

Status: Accepted (2026-11-22). The full specification is [protocol.md](../design/protocol.md), with a JSON Schema and golden transcripts beside it.

## Context

The app and the worker ([0005](0005-worker-process.md)) need to exchange requests and results. Requests carry file paths, never image data. The largest replies are a thumbnail (about 10 KB) and an embedding (a few kilobytes).

## Decision

- Transport: the worker's stdin and stdout, which are anonymous OS pipes created when the app starts it.
- Framing: one JSON object per line.
- Shape, borrowed from JSON-RPC without the full spec:

```
{"id":101,"method":"thumbnail","params":{"path":"D:\\refs\\a81f.jpg","size":256,"quality":80,"probe":true}}
{"id":101,"result":{"width":1920,"height":2716,"data":"UklGRi4kAABXRUJQ...","md5":"9e107d9d...","grey":"AAcOFRwj...","source_format":"jpeg","metadata":{}}}
{"id":103,"error":{"code":"decode_failed","message":"truncated JPEG"}}
```

- Every request has an `id`; the reply echoes it, so replies may arrive out of order.
- Binary results (thumbnails) are base64 strings inside the JSON. The worker returns a 32 by 32 grey image, and the app computes the perceptual hash from it.
- One request carries one item. The worker forms GPU batches internally, so a bad file fails only its own request.
- `hello` carries a protocol version from each side; the app stops a worker that does not match.
- A JSON Schema describes every message and is used in tests only. Golden transcripts of real wire lines are what both implementations must pass; nothing is generated from the schema, because no tool generates the Zig side.
- Stdout carries protocol messages only. All logging goes to stderr, which the app reads on its own goroutine and writes to a log file.
- Every request has a deadline on the app side. There is no cancel message: a request that overruns means the worker is hung, and the app kills and restarts it.

Methods:

| Method | Purpose |
|---|---|
| `hello` | Worker version, decodable formats, the ONNX Runtime version it was built against |
| `thumbnail` | Read the file once and return a thumbnail and the original's size; with `probe`, also MD5, perceptual hash and embedded metadata. Also used at a larger size to downscale an image for the caption server. |
| `load_runtime` | Open the GPU pack in a given folder; returns the loaded version and available providers |
| `load_model`, `unload_model` | Manage ONNX sessions and GPU memory |
| `embed_image`, `embed_text` | Return an embedding vector. `embed_text` takes token numbers; the app does the tokenizing |
| `tag` | Return raw tags with scores |

Error codes and what the app does with each:

| Code | Meaning | App action |
|---|---|---|
| `bad_request` | The request is malformed or sent in the wrong state | A bug: log it, fail the job permanently |
| `decode_failed` | The file is corrupt | Fail the job permanently |
| `unsupported` | A format the worker cannot read | Fail the job permanently |
| `not_found` | The file is gone | Mark the file missing |
| `runtime_missing` | `load_runtime` has not succeeded | Offer the GPU pack download |
| `model_not_ready` | The model is not loaded | Load it, retry |
| `out_of_memory` | GPU memory | Retry later |
| `internal` | Anything else | Retry, then fail |

Field tables, rules, lifecycle and log format are in [protocol.md](../design/protocol.md). The Go types are in [internal/contracts](../../internal/contracts/protocol.go).

## Alternatives considered

- **Length-prefixed frames (LSP style)**: needed for raw binary payloads. The upgrade path if base64 thumbnails or JSON number arrays show up in profiling.
- **Local TCP or HTTP**: reachable by other local programs, can trigger firewall prompts, and needs port management.
- **Named pipes or sockets**: for several clients or a worker that outlives the app. Neither applies.
- **gRPC**: tooling and code generation overhead with no benefit for two processes on one machine.
- **Shared memory**: for streaming pixel data at high rates. Not needed.

## Consequences

- No ports or configuration; only the two processes hold the pipe handles.
- When either side exits, the other sees end-of-file at once, so a dead worker needs no heartbeat to detect. A hung one is caught by the request deadline.
- A full pipe blocks the writer, which gives flow control for free.
- Traffic is human-readable in logs.
- Any library that prints to stdout inside the worker would corrupt the stream. Check this when adding native libraries.
- Both ends are easy to write: `encoding/json` in Go, `std.json` in Zig.
- Works unchanged on Linux and macOS.
