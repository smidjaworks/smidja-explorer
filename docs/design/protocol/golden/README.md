# Golden transcripts

Real wire lines for [protocol version 2](../../protocol.md). Each `.jsonl` file is a sequence of pairs: a request line, then the response to it.

[schema.json](../schema.json) and these transcripts are the contract between the app and the worker: neither side's types are made from them, and each side proves itself against the same files ([What checks what](#what-checks-what)).

[manifest.json](manifest.json) lists every transcript and how it is used:

| File                  | Mode   | Covers                                                                                                                                                                                                       |
|-----------------------|--------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `lifecycle.jsonl`     | shape  | `hello` with and without `max_file_mb`, `load_runtime`, `load_model` (embedders, one with a channel-last input, taggers, a detector with and without its outputs named, a face recogniser), `unload_model`   |
| `thumbnail.jsonl`     | shape  | `thumbnail` with and without `probe`, both formats, a non-ASCII path, an animation and the probe of one, a part of a picture; `header`                                                                                            |
| `inference.jsonl`     | shape  | `embed` of an image, of tokens and of a warp, both encodings, `tag` with thresholds per namespace, an empty tag list, `detect` in both encodings and of a warp                                                |
| `errors-shape.jsonl`  | shape  | Error codes that need real files, a runtime or a fault; an input kind or tensor type the worker does not read; a method the model's role does not answer, a matrix with no inverse, an output the file lacks |
| `errors-static.jsonl` | replay | `not_found` and `runtime_missing`                                                                                                                                                                            |
| `bad-request.jsonl`   | replay | Requests the schema rejects                                                                                                                                                                                  |
| `malformed.jsonl`     | replay | Lines that are not a request; the response `id` is 0                                                                                                                                                         |
| `first-request.jsonl` | replay | A first request that is not `hello`                                                                                                                                                                          |

## Modes

- **shape**: not sent to a worker; examples in no order. Every line validates against the schema; the Go client must encode each request and decode each response; the worker's parser and params readers must take each request.
- **replay**: sent to a real worker with no runtime and no models. Each response must carry the same `id`, and the same error code where the transcript shows an error, or a result where it shows one. The runner sends `hello` first unless the manifest says `send_hello: false`.

Both sides' contract tests read the transcripts of both modes.

## What checks what

All of it runs in `wails3 task test`; the worker's part alone is `zig build test` in `worker/`.

| Check | Side | Test |
|---|---|---|
| Every line validates against the schema; pairs follow the manifest; the folder and the manifest list the same files; every method and error code is covered | Schema | `TestGoldenTranscriptsMatchTheSchema` (`internal/worker/schema_test.go`) |
| Every method has a valid request answered with a result, and every field the schema names under a method's params and result is in at least one line, so a new method or field cannot come without a transcript | Schema | `TestEveryMethodAndFieldOfTheSchemaIsInATranscript` (`internal/worker/contract_test.go`) |
| Every request of a transcript whose requests are valid, and every response, decodes into its type of `internal/contracts/protocol.go` with unknown fields refused, and encoded again holds every field of the line | Go | `TestEveryGoldenLineRoundTripsThroughTheGoTypes` |
| The Go types have the fields the schema names and no others (`RawTag`'s fields for a read of sources aside) | Go | `TestTheGoTypesHaveTheSchemasFieldsAndNoOthers` |
| The Go client writes each valid request as the transcript has it and returns each response without loss | Go | `TestTheClientSpeaksTheGoldenTranscripts` (`golden_client_test.go`), against the fake of `internal/worker/workertest` |
| Every request line goes through the worker's parser (`protocol.parseLine`), the order check and its method's params reader (`handlers.readParams`), the code the handlers run. What they make of it is what the response says: a line they reject is answered `bad_request` under the same `id`, a refusal carries the response's code, and a request they take is not answered `bad_request`. A request of a transcript whose requests are valid is never rejected as a line, so a method the worker does not know fails | Worker | `every golden line is read and written by the worker's own code` (`worker/src/contract.zig`) |
| Of a request the worker takes, every field was asked for by its reader, so a field the app sends and the worker never reads fails (an `input` of a kind the worker has no code for aside: it reads the kind alone) | Worker | the same test |
| Every response line, written again by the worker's own writers and its reply writer from the values read out of the line, is the line byte for byte | Worker | the same test |
| The methods and the error codes are the schema's, no more and no fewer | Worker | `the methods and the error codes are the schema's` |
| `protocol_version` of `schema.json` and `protocol` of the manifest are `contracts.ProtocolVersion` and `protocol.version` | Both | `TestTheProtocolVersionIsTheSchemas`; `the protocol version is the schema's and the manifest's` |
| The built worker answers the replay transcripts with the same `id` and error code, or a result | Worker, built | `TestGoldenTranscriptsReplay` (`golden_test.go`) |
| A worker whose `hello` reports another version is never used | Go, at run time | `TestAWorkerOfAnotherProtocolVersionIsRefused` (`supervisor_test.go`) |

What a field on one side only runs into: a field the worker writes and Go lacks fails Go's decoding; a field Go has and the schema lacks fails the comparison of the Go types with the schema; once in the schema it must be in a transcript; there the worker must read it, in a request, or write it, in a response. A field the worker would read and the app never sends is not caught: the worker's reader is not listed anywhere.

## Rules for comparing

- The Go tests compare JSON as values, not bytes: field order, number formatting and the Go encoder's escaping of `<`, `>` and `&` may differ.
- The worker's test compares each response byte for byte, so a response line is written as the worker writes it: its field order, no spaces, a `tag` score in thousandths (`0.992`, `1`), a float32 as the shortest number that reads back the same.
- `message` is never compared with what a program says: the worker's test writes the transcript's message through its own writer.
- Values in the shape transcripts are examples: the `data` strings are not real images, `test-embed-4` is a made-up four-dimensional model, and `yunet-boxes-only` gives two made-up boxes.

## Adding a case

Add the pair to the right transcript, or a new file listed in the manifest, in `contract_files` of `worker/build.zig` and in `names` of `worker/src/contract.zig`, then run `wails3 task test` (or `go test ./internal/worker/` and `zig build test` in `worker/`). `internal/worker/schema_test.go` checks every line against the schema; that each response pairs with its request (same `id`; in a `raw` transcript a request the schema rejects is answered with `id` 0 and `bad_request`; with `requests_valid: false` a rejected request, or one refused for what came before, is answered with `bad_request`); that the folder and the manifest list the same files; and that every method and error code is covered.

A new method needs its name in the schema, in Go (`contracts`, and `wireTypes` of `contract_test.go`) and in the worker (`protocol.Method`, `handlers.readParams`, and its writer in `contract.zig`), and a request answered with a result here. A new field needs the schema, both sides and a line here that has it.

## The worker's contract test

`worker/src/contract.zig`, in `zig build test`. `build.zig` hands it the schema, the manifest and the transcripts for `@embedFile`, so it does not depend on the folder it runs in and runs again when one of them changes. The worker has no type per method to decode into: its handlers read fields through `protocol.Fields` and write through `protocol.Buf`. The test therefore calls the same reader and writer functions the handlers call (`handlers.readParams`, `handlers.writeHello`, `image.writeResult`, `image.writeHeader`, `ort.writeResult`, `infer.writeEmbed`, `infer.writeTagList`, `infer.writeDetect`, `ReplyWriter.ok` and `fail`), and nothing of the work between them: no file is opened and no model run.

The values a writer is given are read out of the golden line: base64 is decoded and encoded again, a half-precision vector goes through float32 and back, a tag's score through float32 and the thousandths, the metadata through the zero-ended pairs libvips' shim gives. `formats` of `hello` comes to the worker as a JSON array from the shim and is put together again here from the line's strings, so its bytes are the test's, not the shim's.

## The replay runner

`internal/worker/golden_test.go`, in `wails3 task test` (which builds the worker first; it skips without `bin/smidja-worker.exe`). Each transcript gets a fresh worker; the runner's own `hello` uses an `id` no transcript uses. It sends each request line as written, waits for one response and compares the `id`, then the error code or that there is a result; nothing else, so no line needs a placeholder. No input files are needed: the one path the worker opens, `Z:\does\not\exist.jpg`, must not exist, and every other request is answered before its path is read.

Byte-exact results (thumbnails, hashes, embeddings) are checked against the test corpus, not here.
