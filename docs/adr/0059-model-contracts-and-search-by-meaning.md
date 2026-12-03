# 0059: Model contracts, their implementations, and search by meaning

Status: Proposed (the owner agreed the direction on 2026-12-02); the image-space source and the joiner are built in phase 4d; the contracts, the servers and the server runners with their conformance tests are built against fakes in phase 5, before the spike; the UI of boards 83 to 87 (the viewer's description, the Model server block, the Queue's cards, search by both sources) is agreed with the owner and built (2026-12-03); describing on demand and the Descriptions tab (boards 96 and 97) are agreed and built; after the [spike](../phase5-spike.md), the catalogue offers the description models, the text model and `llama-server` b12774, the install's check runs through the server, and the Model server block shows each server's live state (built); the rest with phase 5

## Context

Phase 4 put taggers and embedders behind two small interfaces described by their catalogue entries ([0047](0047-phase-4-fast-models.md) §15). Phase 5 adds a description model run by `llama-server` ([0008](0008-two-tier-image-description.md)), a text embedding model for the descriptions, and search by a sentence over both (board 73, phase 4d first). Three things had to be settled before either is built: the contract a description model answers, how a server the app runs and one the owner runs differ, and how two rankings by meaning become one, without any of it naming a model.

## Decision

### 1. One contract per kind of model; no interface names a model

| Contract | What it does | In code |
|---|---|---|
| `Tagger` | Raw tags for views | `internal/contracts/taggers.go` (0047 §15) |
| `Embedder` | A vector for each view; text lands in the same space as the model's images when its entry says so (section 3) | the same |
| `Captioner` | A description of each image view: `Info()`, `Describe(ctx, []Input) ([]CaptionResult, error)`, `CaptionResult{File, Ref, Caption, Err}`, one result per input in order, a bad input failing alone, as `TagResult`; `Caption` is the evidence's `{Text, Fields}` | `internal/contracts/captioners.go` |
| `ModelServer` | A server that answers OpenAI-style requests: `Start(ctx)`, `Stop(ctx)`, `Health(ctx)`, and `BaseURL()`, the address of its API that the runners send to (empty while a server the app runs is stopped). Starting a running server and stopping a stopped one are no-ops | `internal/contracts/models.go`; it replaces the old `List`-only interface |

The UI calls a captioner a "Description model". A captioner's `ModelInfo` carries its prompt's version (`PromptVersion`).

The description model has two more tasks on the same server, each its own contract: `LeftoverResolver` (`Resolve(ctx, []ResolveInput) ([]ResolveResult, error)`: a file's new names, each with its candidate tags, and its descriptions; an answer per name, a tag or none; [0045](0045-phase-3-merge-review-and-search.md) §10) and `Matcher` (`Match(ctx, []MatchInput) ([]MatchResult, error)`: an image and the described tags to check; the tags that apply; [0036](0036-tags-with-a-description-matched-on-demand.md)). A role whose model is a captioner served by `llama-server` carries all three.

### 2. One implementation per place a model runs, never one per model

| Implementation | Contract | How |
|---|---|---|
| `WorkerTagger`, `WorkerEmbedder` | `Tagger`, `Embedder` | The worker over ONNX Runtime (built, `internal/models`) |
| `ServerEmbedder` | `Embedder` | OpenAI-style `/embeddings` on a `ModelServer` |
| `ServerCaptioner` | `Captioner` | OpenAI-style chat with the image, on a `ModelServer` |
| `ServerResolver`, `ServerMatcher` | `LeftoverResolver`, `Matcher` | OpenAI-style chat on the captioner's `ModelServer` and entry; their prompts and versions are in Go, the answer's schema built per request (an enum of the candidates and "none"; a boolean per tag), so the model can only choose |
| `LlamaServer` | `ModelServer` | The app runs `llama-server` on `127.0.0.1` with a free port: `Start` starts it with the model's files and waits until `/health` answers; `Stop` ends it (it is killed: `llama-server` has no request to end it, and keeps nothing but the model it read). When it goes away by itself it is started once again; the second time it stays down until `Stop`. It is locked down: `--no-webui`, `--cors-origins localhost --no-cors-credentials` (a page in a browser cannot call it), and a random API key made at each start, given in its environment (`LLAMA_API_KEY`, never on its command line or in the log) and sent by the app's requests as `Authorization: Bearer`; only `/health` answers without it. Every model gets `--parallel 1 --cache-ram 0`, a captioner `--reasoning off` too (the flags as b12774 has them, tried on the real program) |
| `OwnServer` | `ModelServer` | An address the owner gives, and an API key if the server asks for one (the setting `models.serverKey`, never sent back to the UI or logged); the app never starts or stops it: `Start` only checks it, `Stop` does nothing, `Health` asks its `/models` |

Locality comes from the address, never from a setting ([0016](0016-privacy-local-and-remote-producers.md)): a loopback address is local, anything else is remote. Until the rules for a remote producer are built (0016), `OwnServer` takes a loopback address only; any other is refused.

**The programs are started in `internal/worker`** (`worker.StartProcess`), beside the worker, so the linter's rule that only `internal/platform`, `internal/worker` and the shell start programs holds; their output goes to the log a line at a time with their name and process ID.

**Everything particular to a model is in its catalogue entry**: its files, family, roles (`captioner:image` and `embedder:text` join `tagger:image` and `embedder:image`), the prompt and its version, the output's schema or grammar, the image's long edge, the token limit, temperature 0 and a fixed seed, and the calibration (section 3). A model `llama-server` runs says `"runs_in": "llama-server"` and has a `server` part: the GGUF file and the projector's (both among its files), the context, the layers on the card, the pooling of an embedder and its `query_prefix` (the instruction put before a sentence searched, never before a description, for a model trained with one: Qwen3-Embedding; only a text embedder's), and for a captioner the prompt, `prompt_version`, `schema` (a JSON schema of an object with a `description`), `image_edge`, `max_tokens` and `seed`; temperature is always 0, so it is not in the entry. Like every entry it has its `about`, `homepage`, `manual` and each licence's `licence_url` ([0047](0047-phase-4-fast-models.md) §11), and `docs/models.md` lists it under Describing pictures. An entry is validated whole: a captioner without its projector, prompt, version, edge or limit, or a text embedder without its `dim` and `text_length`, is left out; a whole one is offered (`Supported`). The catalogue offers Qwen3.5-2B (Q8_0, the default `captioner:image`, about 3.4 GB of the card) and MiniCPM-V 4.6 (Q8_0, about 2.5 GB), each with a context of 2,048, all layers on the card, a long edge of 768, 384 tokens at most, seed 42, prompt version 1 and a schema without `pattern` (b12774's grammar does not take it), and Qwen3-Embedding-0.6B (Q8_0 GGUF, 1,024 numbers, last-token pooling, read to 2,048 tokens, about 1.3 GB, the owner's choice of 2026-12-03, [0008](0008-two-tier-image-description.md)) as the default `embedder:text`; the spike measured them.

**`llama-server` is a runtime of its own** in the catalogue (`llama-server-b12774`, role `runtime:llama-server`), downloaded, taken out of its zip and checked by size and SHA-256 like the GPU pack, into `llama-server\<version>\` in the models folder; the release carries no licence text of llama.cpp's, so its MIT text and nlohmann/json's are fetched from GitHub at the build's commit and kept with it. It is offered in the same question as the first model it runs. It uses the GPU pack's cuBLAS (the pack's folder first on its `PATH`), so it is used only with the pack ready; its files are checked by size before each start, and one changed fails its download.

**The install's check of a model the server runs goes through the server**, not the worker: once the GPU pack, llama-server and (for a captioner) the worker are ready, the app starts a server of the model for the check (or uses the owner's), and a captioner must describe each known image with an answer the schema reads, a text embedder give a vector of `dim` numbers that is not empty for each known phrase; then the server is stopped. Its answers are not compared with references (a sanity check); a server that does not start fails the model (`load:server`) with Download again.

**A captioner's request** is a chat with the prompt and the image as a JPEG data address, shrunk to the entry's long edge by the worker's thumbnail (the worker reads the owner's file, as for every model), with `response_format` set to the entry's schema. **A text embedder's** is `/embeddings` with one text; the vector is normalised in Go. Each input is one request, one at a time. A server that cannot be reached or says it is not ready fails the batch; any other refusal, and an answer that cannot be read or was cut at the token limit, fails only its input. `TextFits` counts the tokens with the model's tokenizer when the app has it, else asks the server's `/tokenize`.

**The governor holds a server like the taggers** ([0008](0008-two-tier-image-description.md)): when heavy work becomes held, `models.HoldServer` stops it, which frees the card; the next batch's `Start` starts it again. The owner's server is left alone; its requests wait while heavy work is held, as every model's do.

**The app's servers** (`app.ModelServers`, board 84): one `llama-server` process per model, made when the registry takes the model into its role and forgotten (stopped) when it leaves. The program is `llama-server\<version>\llama-server.exe` in the models folder; before it starts, the app checks that it is there (else `no_program`) and asks the governor whether the card has the entry's `vram_mb` free (else `gpu_memory`). It stops when the describe work is done and it has not been asked to start for a minute, when heavy work becomes held, and at the app's end. **The owner's server** is one address on this computer, the setting `models.serverAddress`; set, every model a server runs uses it and the app starts none. `EndpointAPI` reads the block (who runs the server, each model's state, its restarts and the code of its failure), sets the address (`not_loopback`, `server_address`), asks the owner's server its `/models` (`no_answer`, `no_model`), keeps the owner's key, starts a server that ended twice again, and stops or starts the app's servers now. Each model's line has its live state (stopped, starting, running, failed), and while it runs its port, process ID, memory on the card (the system's per-process counter, `GPU Process Memory`) and since when; stopped, why (the work done, held, by the owner) and when. `server.changed` carries the block each time a server starts, gets ready, ends or is stopped; the block reads it again every five seconds while one runs, for its memory. The Models tab's cards count the servers' memory.

**The descriptions job describes what the owner asks for** (board 97). An ask is the pictures picked ("Describe now"), a library folder ("Describe this folder…", its subfolders by default, and with "Describe new pictures added to it later" kept open so the folder's new pictures join it as the scans find them), or a tag ("Describe its pictures…": the pictures it is on by the owner or confirmed, its suggestions only when ticked). Pictures the model in use described already are left out unless "Describe again those already described" is ticked. Over 100 picked pictures, a folder and a tag ask first, with how many, how many are described already and the time at today's pace (`DescribeAPI.Plan`); fewer picked pictures go at once. The picked pictures go first, at the selection's priority; folders and tags follow at `PriorityAsked`, one ask fed to the line at a time, in the order asked. Each ask keeps its pictures not described yet, and the open asks are kept in `library.db`'s settings (`describe.asks`) across a restart; a done ask stays in the Queue's "Asked for" table until the app closes. Cancel (Stop on a followed folder) deletes the ask's pending jobs that no other open ask holds (`Library.CancelJobs`), never a running one, and keeps what is described. **The whole library is described only while the owner's switch is on** (Settings › Background work › Descriptions, `describe.library`, off at first, also for a library that was described before: what is described stays): then the describe backlog's filler ([0047](0047-phase-4-fast-models.md) §17) takes the captioner too, newest first, after what is asked, and new files are described as they arrive. With it off nothing is described on its own, the line is idle with "Nothing asked" (`JobNotAsked`), and the viewer says "Not described" with Describe now and Describe this folder…. Either way a batch is four images at the rank after the taggers, paused and held with the other models. A batch the server fails as a whole (`server_down`, `no_program`, `gpu_memory`, `ended_twice`) costs no attempt: the jobs wait 15 seconds and the line says why, until "Start again"; the line waits with `server_starts` while the app's server loads. An answer cut at the token limit (`cut`), one that does not read (`unreadable`) and an image the server refuses (`refused`) fail that image alone. While asks are open the line says what it describes (`asked`: the first ask's folder or tag, how many asks, Done of Total their pictures). While a full-screen program or the battery holds the models, an ask of picked pictures answers `Ask` with the hold, and asked again with `pastHolds` it runs the models past those holds until the picked pictures are described.

**A description is caption evidence** in `library.db` ([0012](0012-evidence-model.md)): producer `captioner`, the model's ID, the text, the fields and the prompt's version in the payload; it is the only copy of the text. **The owner may put their own words in its place** (board 96): evidence of the owner (producer `manual`, kind `owner_caption`, model `own`), written by `DescriptionsAPI.Edit` and taken away by `Remove`. The owner's words are shown in the viewer and the Descriptions tab and are what the search index's `caption` column and the text model read; the model's description is kept under them as Earlier, and a new one the model writes ("Describe again", which asks first over the owner's words) goes there too. The search index's `caption` column reads the description shown and its fields (field `described`), so plain words find a picture by it. The viewer's `FileDetail.Description` is the owner's words when there are some (`Edited`, the model's under `Earlier`), else the newest description of the model in use, else an earlier model's marked not current, with the state of the file's job (pending, working, held, paused, waiting for the server, failed with its code, done, not asked while the switch is off, or no model).

**The Descriptions tab** (board 96) lists every described picture with its description on one line and the chosen one's whole at the side, with Open, Edit and Describe again. It searches the words of the descriptions by default (the search index's `caption` column alone, FTS5's column filter, the words marked) or a sentence by its meaning (the descriptions' source alone, `textvectors.db`, sorted by its estimate; greyed without the text model), filtered by the model (or "Edited by you"), when, folder and state (described, by an earlier model, could not be described, not described yet), sorted by best match, newest or name (`DescriptionsAPI.List`, `Library.Descriptions`, an index on `evidence (kind, producer, created_at)`; `CountDescriptions` for the heading and the menus).

**A captioner's output** is English, two to four sentences, with the fields subject, setting, style, text in the picture and number of people, as the entry's schema asks. Its evidence is keyed by the model and the prompt's version, so a new prompt is new evidence beside the old, as a new model is.

**Every implementation passes a conformance suite** in `internal/models/modeltest`, as `RunTagger` and `RunEmbedder` do: `RunCaptioner`, `RunResolver`, `RunMatcher` and `RunModelServer` join them, on one generic core (the server runners share `runServer`, generic over the input), run against fakes, against a scripted local HTTP server (`FakeServer`) and the test binary started as a fake `llama-server`, and against the real thing when the owner's models are given.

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
| The descriptions' source | 5 | The `embedder:text` model and the description vectors in `textvectors.db`, held in memory as find similar holds the images' (`meaning.Descriptions`); the sentence is embedded with the entry's `query_prefix` before it; the estimate is the model's calibration when its entry has one, else the cosine kept to 0 to 1 |

**The descriptions' vectors are kept in `textvectors.db`**, a fourth file of the data folder ([0027](0027-embeddings-in-their-own-file.md)), with the schema and store of `vectors.db` (`sqlitevec`): at 1,024 numbers a description they take about 300 MB for 150,000 images; they are made again from the descriptions in `library.db`, so the file is not backed up; it is cleared when the text model changes (the clean-up deletes a model's vectors once it holds no role); and the look-alike work and find similar on `vectors.db` never wait on its writes. The text model's job is the describe backlog's, a line of its own ("Descriptions for search by meaning", board 85), failing apart from the descriptions': a file is due once it has a description, the text it reads is the description shown and its fields, and a description written again is read again. Each file of vectors has its own repair at start and its own clean-up, each of the models whose vectors it holds (a model in the role `embedder:text` is the text file's). The search line joins the two sources whenever both are there; either alone searches a sentence, and the badge is the better of the two estimates.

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
- Phase 5 adds `Captioner`, rewrites `ModelServer` and adds the server implementations and their conformance tests (built against fakes before the spike), then the descriptions' source; search by a sentence changes nowhere else.
- The spike settled what the fakes could not ([phase5-spike.md](../phase5-spike.md)): the `llama-server` release (b12774) and its flags, that it honours `response_format` with a schema without `pattern`, the seed's effect, the context a captioner needs, the load time, and how a text past the embedder's context is cut.
- A model that embeds text in its image space and gives a calibration works for search by a sentence with only its catalogue entry.
