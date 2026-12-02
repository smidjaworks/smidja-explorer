# 0007: ML through ONNX Runtime (CUDA) and an HTTP model server, no Python

Status: Accepted

## Context

The app needs image embeddings, tag prediction and captions from a vision-language model. Most model code is Python; the owner wants no Python in a desktop app, and CUDA on every platform. AMD GPUs are out of scope.

## Decision

- **Small, fast models** (SigLIP or CLIP embeddings, WD tagger) run in the worker through the ONNX Runtime C API with the CUDA provider, via a small C shim ([0005](0005-worker-process.md)).
- **Descriptions** (phase 5: MiniCPM-V 4.6 or Qwen3.5-2B) come from llama.cpp's `llama-server`, which the app downloads, starts on a loopback address and stops, and calls over HTTP ([0008](0008-two-tier-image-description.md)); the address of a server of the owner's own is a setting.
- **Pre-processing** (resize, crop, normalise) is libvips in the worker, driven by the model manifest ([0014](0014-model-management.md)).
- **CUDA only, no CPU fallback.** Loading on CUDA without CUDA is an error, and the app does not load the model on the CPU instead. ONNX Runtime's own `disable_cpu_ep_fallback` cannot enforce this (it refuses every phase 4 model, whose shape arithmetic it places on the CPU on purpose), so the rule is that appending the CUDA provider must succeed, or the load fails ([0047](0047-phase-4-fast-models.md) §13, [the spike](../phase4-spike.md) §3). Without an NVIDIA card of compute capability 7.5 or more and driver R580 or newer (CUDA 13), model features are off and say why ([0047](0047-phase-4-fast-models.md) §16). The worker can run a model on the CPU only for its own tests, with a tiny model.
- **Nothing is bundled.** Models, ONNX Runtime and the CUDA libraries are downloaded on demand ([0014](0014-model-management.md)).
- **The text tokenizer is Go.** The app tokenizes and `embed` takes token numbers as a `tokens` input. For SigLIP 2 it is `go-sentencepiece`, held to golden token IDs made with the reference processor ([0047](0047-phase-4-fast-models.md) §2). Category phrases and tag descriptions are embedded through it; nothing is shipped precomputed.

## Alternatives considered

A Python sidecar (still possible as an external describer, [0015](0015-extractors-and-describers.md)), DirectML (one backend across Windows and Linux instead), the caption model in ONNX Runtime (model servers handle it better), the tokenizer in the worker (against the Go-first rule).

## Consequences

- Each model's input (size, normalisation, channel order) must match exactly, or results degrade silently: a known-answer check per model, run by the app after each download and in the tests ([0047](0047-phase-4-fast-models.md) §1, §16). The WD taggers, for example, expect transparent pixels on white, padding to a square, BGR order and unnormalised values; the input size is read from the model file.
- CUDA and cuDNN must match the ONNX Runtime release exactly; the GPU pack pins all three (currently CUDA 13 with cuDNN 9).
- An NVIDIA GPU is needed for every model feature; without one, the app is a file explorer and library with manual tagging.
- GPU memory is shared with the description model and other GPU work, so describing must be pausable ([0008](0008-two-tier-image-description.md)).
