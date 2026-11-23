# 0014: Models are downloaded and selected, not bundled

Status: Accepted (2026-11-22)

## Context

Model files are large, carry their own licences, and improve often. The owner decided the app will not bundle them: it offers downloads and lets the user choose which model to use.

## Decision

**Roles.** A model fills one role, and every role is optional:

| Role | Runs in | Source |
|---|---|---|
| Image embedding | Worker, ONNX Runtime | ONNX files from Hugging Face |
| Tagger | Worker, ONNX Runtime | ONNX file plus tag list from Hugging Face |
| Captioner | Local model server | Through the server (for Ollama, its pull API) |
| Resolver (text model for merge leftovers) | Local model server | Through the server; can be the same model as the captioner |
| Text embedding (later) | Worker, ONNX Runtime | ONNX files from Hugging Face |

**Catalogue.** A manifest file lists known models. Each entry has an ID that includes the version, role, family, files with URL, size and SHA-256, approximate VRAM need, licence, and the pre-processing values the model expects. A new model of a supported family is a manifest entry, not a code change.

**Downloader.** Resumable, checksum-verified, with progress, into a models folder the user can relocate.

**Captioner as an endpoint.** The app talks to any OpenAI-compatible local server by URL and model name, sending images as base64. With Ollama it can list installed models and trigger a pull. Qwen vision models are available there under the `qwen3-vl` and `qwen2.5vl` names in several sizes.

**Runtime pack.** ONNX Runtime with its CUDA provider, plus the CUDA and cuDNN libraries it needs, is a separate download fetched on first use of a model feature. Its version must match the one the worker was built against, and the app refuses a pack that does not. gallery-dl is fetched the same way ([0009](0009-source-capture.md)). Sources and open licence questions are in [0018](0018-build-and-dependencies.md).

**Switching:**

- **Embedding model.** Vectors from different models are not comparable. Each vector records its model and searches never mix them. Selecting a new embedding model makes it *pending*: a re-embed runs in the background while the *active* model keeps answering searches, and the switch happens when the re-embed is done. Character examples and category boundaries are recomputed afterwards; confirmed tags are unaffected.
- **Tagger.** Raw output is stored per model, so a new tagger adds evidence beside the old.
- **Captioner.** Freely swappable; old captions stay, labelled with their model.

## Alternatives considered

- **Bundle a default set**: works out of the box, but makes the installer gigabytes and redistributes weights under mixed licences.
- **Hard-code one model per role**: less UI, but every model upgrade is an app release.
- **Let the user point at arbitrary ONNX files**: flexible, but pre-processing mismatches fail silently. Possible later as an advanced option with a manifest editor.

## Consequences

- The app works with no models: browsing, sources and manual tagging need none.
- "Any model" is true for the captioner. For embeddings and taggers it means any model of a family the worker supports.
- The default catalogue lists only ungated models, so no Hugging Face token is needed.
- Download URLs can rot; the catalogue itself should be updatable without an app release.
- Model files and the runtime pack together can exceed ten gigabytes, so the models folder location matters.

## Amended 2026-11-23

The owner runs Qwen and exposes it through an API ([0008](0008-description-pipeline.md)). The app is only a client: it stores an address and a model name, tests the connection and may list the models the server offers. It never starts the server and never pulls a model into it; the Ollama pull described above is dropped.
