# 0014: Models are downloaded and selected, not bundled

Status: Accepted

## Context

Model files are large, carry their own licences and improve often. The app does not bundle them: it offers downloads and lets the user choose.

## Decision

**Roles.** A model fills one role, and every role is optional:

| Role                                                                                                              | Runs in                                                  | Source                                              |
|-------------------------------------------------------------------------------------------------------------------|----------------------------------------------------------|-----------------------------------------------------|
| Image embedding (`embedder:image`)                                                                                | Worker, ONNX Runtime                                     | ONNX files from Hugging Face                        |
| Tagger (`tagger:image`, and `tagger:image:photo` for the files its condition names)                               | Worker, ONNX Runtime                                     | ONNX file plus tag list from Hugging Face           |
| Face detection and recognition (`detector:face`, `recogniser:face`, [0065](0065-recognising-a-person-by-face.md)) | Worker, ONNX Runtime                                     | ONNX files                                          |
| Description model (`captioner:image`)                                                                             | `llama-server`, started by the app on a loopback address | GGUF files from Hugging Face, through the catalogue |
| Resolver (merge leftovers; no role of its own, the description model answers)                                     | The same `llama-server`                                  | The description model's files                       |
| Text embedding (`embedder:text`, [0008](0008-two-tier-image-description.md))                                      | The same `llama-server`                                  | GGUF files from Hugging Face, through the catalogue |

**Catalogue.** A manifest lists known models: an ID including the version, role, family, files with URL, size and SHA-256, approximate VRAM, licence, and the pre-processing values. A new model of a supported family is a manifest entry, not a code change. The catalogue is built into the app and updates without a release from the project's repository for now, and later from a separate repository or service; until the repository is published its address is empty and updates are off. A fetched catalogue adds or updates models only, never the runtime pack; an installed model keeps its manifest as installed ([0047](0047-phase-4-fast-models.md) §16).

**Downloader.** Resumable, checksum-verified, with progress, into the models folder: `models` next to the app by default, shown and changeable in Settings; the runtime pack goes into the same folder. Moving it, a missing or full drive, and how old copies leave (only through the recycle bin, [0033](0033-deleting-is-an-option-with-guards.md)) are in [0047](0047-phase-4-fast-models.md) §4. Each model's licence is shown and accepted before its download and kept with its files (0047 §11). After the download, a known-answer check on a few fixed images must pass before the model can take a role; a model's state (downloading, checking, ready, failed check, failed, disabled after crashes) and its progress are kept in its row (0047 §10, §16).

**The description model in a local server** ([0008](0008-two-tier-image-description.md)). The app downloads `llama-server` for CUDA as it downloads the runtime pack, starts it on a loopback address with the chosen model and stops it when the work is held or done, and talks to it over its OpenAI-compatible API. The address of a server the owner runs is a setting instead.

**Runtime pack.** ONNX Runtime with its CUDA provider, plus the CUDA and cuDNN libraries, is a separate download fetched on first use of a model feature, offered only to an NVIDIA card and driver that CUDA 13 supports; there is no CPU fallback (0047 §16). It is ONNX Runtime 1.32.0 from NuGet, and cuBLAS and cuDNN fetched from NVIDIA onto the owner's machine after their licences are shown, never mirrored by us; the VC++ runtime it needs is checked for, not shipped; every file's hash is checked before the worker loads it ([0047](0047-phase-4-fast-models.md), the runtime pack). Its version must match the one the worker was built against; the app refuses one that does not. Sources and licence questions are in [0018](0018-build-and-dependencies.md).

**Switching:**

- **Embedding model.** Vectors of different models are not comparable: each records its model and searches never mix them. A newly selected model is *pending*: a re-embed runs in the background while the *active* model answers searches, and the switch happens when it is done. Character examples and category boundaries are then recomputed; confirmed tags are unaffected.
- **Tagger.** Raw output is stored per model, so a new tagger adds evidence beside the old.
- **Description model.** Freely swappable; old descriptions stay, labelled with their model.

## Alternatives considered

Bundling a default set (gigabyte installer, mixed licences), one hard-coded model per role (every upgrade a release), arbitrary ONNX files (silent pre-processing mismatches; maybe later with a manifest editor).

## Consequences

- The app works with no models: browsing, sources and manual tagging need none.
- "Any model" is true for the description model, within what `llama-server` runs; for embeddings and taggers it means any model of a supported family.
- The default catalogue lists only ungated models, so no Hugging Face token is needed.
- Download URLs can rot; the catalogue updates without an app release (0047 §16).
- Models and the runtime pack can exceed ten gigabytes, so the owner chooses where they go.
