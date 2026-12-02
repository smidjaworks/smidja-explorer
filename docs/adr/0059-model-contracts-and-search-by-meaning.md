# 0059: Model contracts, their implementations, and search by meaning

Status: Proposed (the owner agreed the direction on 2026-12-02); the image-space source and the joiner are built in phase 4d, the rest with phase 5

## Context

Phase 4 put taggers and embedders behind two small interfaces described by their catalogue entries ([0047](0047-phase-4-fast-models.md) §15). Phase 5 adds a description model run by `llama-server` ([0008](0008-two-tier-image-description.md)), a text embedding model for the descriptions, and search by a sentence over both (board 73, phase 4d first). Three things had to be settled before either is built: the contract a description model answers, how a server the app runs and one the owner runs differ, and how two rankings by meaning become one, without any of it naming a model.

## Decision

### 1. One contract per kind of model; no interface names a model

| Contract | What it does | In code |
|---|---|---|
| `Tagger` | Raw tags for views | `internal/contracts/taggers.go` (0047 §15) |
| `Embedder` | A vector for each view; text lands in the same space as the model's images when its entry says so (section 3) | the same |
| `Captioner` | A description of each image view: `Describe(ctx, []Input) ([]CaptionResult, error)`, `CaptionResult{File, Ref, Caption, Err}`, one result per input in order, a bad input failing alone, as `TagResult` | Phase 5 |
| `ModelServer` | A server that answers OpenAI-style requests: `Start(ctx)`, `Stop(ctx)`, `Health(ctx)` | Phase 5; it replaces the old `List`-only interface |

The UI calls a captioner a "Description model".

### 2. One implementation per place a model runs, never one per model

| Implementation | Contract | How |
|---|---|---|
| `WorkerTagger`, `WorkerEmbedder` | `Tagger`, `Embedder` | The worker over ONNX Runtime (built, `internal/models`) |
| `ServerEmbedder` | `Embedder` | OpenAI-style `/embeddings` on a `ModelServer` |
| `ServerCaptioner` | `Captioner` | OpenAI-style chat with the image, on a `ModelServer` |
| `LlamaServer` | `ModelServer` | The app runs `llama-server` on a loopback address: starts it with the model's files, stops it when the work is held or done |
| `OwnServer` | `ModelServer` | An address the owner gives; the app never starts or stops it, `Start` and `Stop` only check it, `Health` asks it |

Locality comes from the address, never from a setting ([0016](0016-privacy-local-and-remote-producers.md)): a loopback address is local, anything else is remote and shown as such.

**Everything particular to a model is in its catalogue entry**: its files, family, roles (`captioner:image` and `embedder:text` join `tagger:image` and `embedder:image`), the prompt and its version, the output's schema or grammar, the image's long edge, the token limit, temperature 0 and a fixed seed, and the calibration (section 3).

**A captioner's output** is English, two to four sentences, with the fields subject, setting, style, text in the picture and number of people, as the entry's schema asks. Its evidence is keyed by the model and the prompt's version, so a new prompt is new evidence beside the old, as a new model is.

**Every implementation passes a conformance suite** in `internal/models/modeltest`, as `RunTagger` and `RunEmbedder` do now: `RunCaptioner` and `RunModelServer` join them with phase 5, run against fakes, against a scripted local HTTP server, and against the real thing when the owner's models are given.

### 3. Capabilities, not model names

Code asks what an entry can do, never which model it is. An entry declares:

- **Text in its image space**: an embedder whose inputs are image and text; its text vectors can be compared with its image vectors. This is what search by a sentence needs from an image model.
- **Its calibration**: `logit_scale` (already exponentiated) and `logit_bias`, so a cosine of text to an image becomes the model's own estimate, `sigmoid(scale × cosine + bias)`. A raw cosine of text to a picture sits near 0.1 even for a good match, so it is never shown as a percentage.
- **Its token limit**: `text_length`, the pieces its text half reads; past it the text is cut, and the UI says so.

The app's code, the UI and the reason codes say "the image similarity model", "the description model", never a model's name.

### 4. Search by meaning: sources joined by reciprocal rank fusion

A **meaning source** ranks the files for a sentence:

```go
type Source interface {
	Name() string
	Rank(ctx context.Context, sentence string, scope Scope, limit int) ([]Scored, error)
}
```

`Scored` is a file and the source's own estimate, 0 to 1. `Scope` says which files may be found: the other terms of the search line and board 37's strip.

**The sources are joined by reciprocal rank fusion** (the owner's choice): a file's fused score is the sum over the sources of `1 / (60 + rank)`, so a file missing from one source still counts through the others, and no source's scale has to match another's. Ties go to the higher estimate, then the file. The badge shows a file's best estimate among the sources, as a percentage. One source alone keeps its own order.

| Source | Phase | Reads |
|---|---|---|
| The image-space source | 4d | Any embedder with text in its image space and the vectors held for it: the sentence embedded once, then the scan of find similar (0047 §5) |
| The descriptions' source | 5 | The `embedder:text` model and the description vectors in `vectors.db` |

The package is `internal/meaning`; it is pure except for the source's own calls, and its joiner is tested alone.

### 5. The search line

`like:"…"` is one more key of the search syntax ([0045](0045-phase-3-merge-review-and-search.md) §8, board 73), parsed in Go with the others so the command line and the MCP server read it too ([0028](0028-command-line-and-mcp-server.md)):

- It shows as a chip "Looks like: …"; one sentence at a time, the last one counts; it has no minus.
- A sentence is embedded once it is a chip: picked from the list, or `like:"…"` closed with a space or Enter. While it is being typed nothing is embedded; the words beside it search names as before. The last eight sentences are kept embedded per model (`meaning.Sentences`), so the same one in another order or scope, and the counts beside the files, are not read again.
- The text half of the model may open on the first sentence, which on a card busy with the backlog takes long: a text input has `load_model`'s time (0047 §13), and a slow open never restarts the worker.
- The other terms narrow the files; the sentence orders the best 200 of them in the scope. "Best match" is the sentence's order while one is in the line, the view's keys breaking ties; it is never stored as a folder's order.
- Without a model that reads text in its image space the line in the field's list is disabled with the reason, and a typed `like:` is an error under the field with a banner to Models; nothing is searched.
- Past the token limit, a hint says so once the sentence is searched; the chip keeps the whole sentence. The hint, and any error of the field, floats under it (`Field` `below="float"`), so the toolbar keeps its height.
- The tags of the files and their media are counted over the files shown, the best 200, while a sentence orders them, so the counts match the grid.
- Files the model has not read are left out, and a banner counts them. Folders outside the library still match names only.
- "Find images for a tag" by its description shows the same estimate, so a sentence and a description read alike.

## Alternatives considered

- **One interface per model** (a `MiniCPMCaptioner`, a `SigLIPEmbedder`): every new model would be code; the catalogue entry already carries what differs.
- **A weighted sum of the sources' scores** instead of reciprocal rank fusion: the scores of an image model and a text model are not on one scale, and the weights would need tuning per pair of models.
- **The raw cosine on the badge**: reads as "10%" for a good match.
- **A switch in the field between words and meaning**: hides that the two can be combined; a key combines with tags and words in one line.

## Consequences

- Phase 4d adds `internal/meaning` (the source, the joiner, the image-space source), `like:` in `internal/search`, and the estimate in "Find images for a tag". No `Captioner`, `ModelServer` or server implementation is written in 4d.
- Phase 5 adds `Captioner`, rewrites `ModelServer` and adds the server implementations and their conformance tests, then the descriptions' source; search by a sentence changes nowhere else.
- A model that embeds text in its image space and gives a calibration works for search by a sentence with only its catalogue entry.
