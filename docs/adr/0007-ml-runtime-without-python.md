# 0007: ML through ONNX Runtime (CUDA) and an HTTP model server, no Python

Status: Accepted (2026-11-22)

## Context

The app needs image embeddings, tag prediction and captions from a vision-language model. Most model code is published in Python. The owner does not want Python in a desktop app and wants CUDA on every platform; AMD GPUs are out of scope.

## Decision

- **Small, fast models** (SigLIP or CLIP embeddings, WD tagger) run inside the worker through the ONNX Runtime C API with the CUDA provider, loaded from ONNX files. The worker reaches that API through a small C shim ([0005](0005-worker-process.md)).
- **Captions** (Qwen VL or any other vision model) come from a separate local model server, Ollama or llama.cpp, called over HTTP by the app.
- **Pre-processing** (resize, crop, normalise) is done with libvips in the worker, driven by values in the model manifest ([0014](0014-model-management.md)).
- **CPU fallback, decided by the app.** The worker never falls back silently: loading a model on CUDA when CUDA is unavailable is an error. The app then loads the model again with the CPU as the device and shows that it did, so a driver problem slows the app down without stopping it.
- **Nothing is bundled.** Models, ONNX Runtime and the CUDA libraries are downloaded on demand ([0014](0014-model-management.md)).

**Text tokenizer. Direction since 2026-11-22: do it in Go.** The owner's rule is that only what Go cannot do goes into Zig, and tokenizing is plain computation. The app tokenizes and the worker's `embed_text` takes token numbers. Pure-Go tokenizer packages exist for the common schemes; which one fits the chosen model, and whether it matches the reference output, is a phase 4 check. The table below is kept as the record of what was considered; its options put the tokenizer in the worker and are no longer the plan.

**Earlier options.** Searching images by typed text needs the embedding model's tokenizer. Four options, to be decided in phase 4. The fourth, added on 2026-11-22 at the owner's suggestion, is the current favourite:

| Option | For | Against |
|---|---|---|
| Port the tokenizer to Zig | No extra dependency | Must be proven against reference outputs; one port per model family |
| Hugging Face `tokenizers` built as a C library | Reference implementation | Adds a Rust toolchain to the build |
| ONNX Runtime Extensions: tokenizer as an operator inside the ONNX graph | No tokenizer code of our own | Its repository was unreachable on 2026-11-22 and current releases have no Windows build; only an older NuGet package remains |
| SentencePiece, a C++ library, compiled by `zig build` behind a third small shim | The reference tokenizer for the SigLIP family; no Rust; same pattern as the other two shims | C++ in the build; covers only models that use SentencePiece (CLIP uses a different scheme that is short enough to write in Zig). From memory, not yet checked: the licence (believed Apache 2.0), that it builds cleanly with Zig, and which tokenizer the chosen model really uses |

Two features need it: searching by typed description, and zero-shot categories ([0013](0013-categorisation.md)). Categories can start without it, from phrase vectors precomputed for the default categories and shipped in the model manifest. So nothing else waits on this decision, but custom category names and text search do.

## Alternatives considered

- **Python sidecar (PyTorch, transformers)**: widest model choice and least glue code. Rejected on packaging and preference grounds. It remains possible as an external describer for a model that exists nowhere else ([0015](0015-extractors-and-describers.md)).
- **DirectML backend**: works on any GPU on Windows. Rejected in favour of one backend across Windows and Linux.
- **Running the caption model in ONNX Runtime**: possible in principle, but the model servers already handle quantised weights, batching and memory well.

## Consequences

- Each model's expected input (size, normalisation, channel order) must be matched exactly; mistakes degrade results silently. Each model family needs a known-answer test against reference outputs.
- CUDA and cuDNN versions must match the ONNX Runtime release exactly. The GPU pack pins all three together. Current ONNX Runtime GPU builds target CUDA 13 with cuDNN 9.
- Model inputs have details beyond size and normalisation. The WD taggers, for example, expect transparent pixels composited onto white, padding to a square, BGR order and unnormalised values, and the input size should be read from the model file.
- Requires an Nvidia GPU for acceptable speed.
- GPU memory is shared between the ONNX models, the caption model and other GPU work, so captioning must be pausable ([0008](0008-two-tier-image-description.md)).
- gallery-dl ([0009](0009-source-capture.md)) is written in Python but ships as a standalone executable, so no Python install is involved.
