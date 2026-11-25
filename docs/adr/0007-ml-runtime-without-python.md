# 0007: ML through ONNX Runtime (CUDA) and an HTTP model server, no Python

Status: Accepted

## Context

The app needs image embeddings, tag prediction and captions from a vision-language model. Most model code is Python; the owner wants no Python in a desktop app, and CUDA on every platform. AMD GPUs are out of scope.

## Decision

- **Small, fast models** (SigLIP or CLIP embeddings, WD tagger) run in the worker through the ONNX Runtime C API with the CUDA provider, via a small C shim ([0005](0005-worker-process.md)).
- **Captions** (Qwen VL or another vision model) come from a separate local model server, Ollama or llama.cpp, called over HTTP by the app.
- **Pre-processing** (resize, crop, normalise) is libvips in the worker, driven by the model manifest ([0014](0014-model-management.md)).
- **CPU fallback, decided by the app.** The worker never falls back silently: loading on CUDA without CUDA is an error. The app then loads the model on the CPU and shows that it did.
- **Nothing is bundled.** Models, ONNX Runtime and the CUDA libraries are downloaded on demand ([0014](0014-model-management.md)).
- **The text tokenizer is Go.** The app tokenizes and `embed_text` takes token numbers. Which pure-Go tokenizer fits the chosen model, and that it matches the reference output, is a phase 4 check. Text search and custom category names need it; default categories start without it, from phrase vectors shipped in the model manifest ([0013](0013-categorisation.md)).

## Alternatives considered

A Python sidecar (still possible as an external describer, [0015](0015-extractors-and-describers.md)), DirectML (one backend across Windows and Linux instead), the caption model in ONNX Runtime (model servers handle it better), the tokenizer in the worker (against the Go-first rule).

## Consequences

- Each model's input (size, normalisation, channel order) must match exactly, or results degrade silently: a known-answer test per model family. The WD taggers, for example, expect transparent pixels on white, padding to a square, BGR order and unnormalised values; the input size is read from the model file.
- CUDA and cuDNN must match the ONNX Runtime release exactly; the GPU pack pins all three (currently CUDA 13 with cuDNN 9).
- An Nvidia GPU is needed for acceptable speed.
- GPU memory is shared with the caption model and other GPU work, so captioning must be pausable ([0008](0008-two-tier-image-description.md)).
- gallery-dl ([0009](0009-source-capture.md)) ships as a standalone executable; no Python install.
