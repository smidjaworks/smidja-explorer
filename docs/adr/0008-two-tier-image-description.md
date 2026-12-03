# 0008: Two tiers of image description

Status: Accepted in principle. The owner chose the captioning models on 2026-12-01; the contracts and how the server runs are in [0059](0059-model-contracts-and-search-by-meaning.md); the owner chose the text embedding model on 2026-12-03; the UI (boards 83 to 87) is agreed and built on 2026-12-03.

## Context

The owner wants images described automatically, and the descriptions searchable by meaning later. A vision-language model takes a fraction of a second to a few seconds per image, so describing 150,000 images is many hours of GPU time; embedding and tagging take milliseconds.

## Decision

**Tier 1, every image:**

- Embedding (SigLIP 2): find similar, search by a sentence ([0055](0055-find-similar-from-anywhere.md)), the classifier.
- Taggers (PixAI, WD, JoyTag): tags from a fixed vocabulary, including known characters and series.
- Perceptual hash: exact and near-duplicate detection.

**Tier 2, descriptions:** a vision-language model writes a description of each image, as a resumable, pausable, newest-first background job, and on demand for a selection.

- **The models, chosen by the owner:**

  | Model | Size | Licence | Role |
  |---|---|---|---|
  | MiniCPM-V 4.6 (OpenBMB, May 2026) | 1.3B | Apache 2.0 | The default: the best balance of size and quality; built on SigLIP 2 and Qwen3.5-0.8B; official GGUF |
  | Qwen3.5-2B | 2B | Apache 2.0 (official card) | The baseline beside it; GGUF from Unsloth |

  Each is a catalogue entry like the other models ([0047](0047-phase-4-fast-models.md) §15), its licence shown before download and checked on its model card when the entry is written.
- **They run in llama.cpp's `llama-server`** (MIT), not in the worker: GGUF vision models with their projector file are what llama.cpp runs, and the worker stays ONNX Runtime only. The app downloads `llama-server` for CUDA as it downloads the GPU pack, starts it on a loopback address with the chosen model, and stops it when the work is held or done. A server the owner runs, reached by an OpenAI-style address, stays possible as a setting. Both are a `ModelServer` (`LlamaServer`, `OwnServer`), and the description model a `Captioner` answered over it; the contracts and their implementations are in [0059](0059-model-contracts-and-search-by-meaning.md). A server on this machine is local ([0016](0016-privacy-local-and-remote-producers.md)): nothing is sent.
- **The image sent** is downscaled (512 to 768 pixels on the long side), with a fixed prompt per model in its catalogue entry; the output is English, two to four sentences, with subject, setting, style, text in the picture and number of people, its evidence keyed by the model and the prompt's version ([0059](0059-model-contracts-and-search-by-meaning.md) §2).
- **The governor holds it** like the taggers: on a game, on battery, in set hours. It runs while the taggers are idle, since both need the card.

**Descriptions are searchable:**

- The text goes into `library.db` and the `caption` column of the search index ([0045](0045-phase-3-merge-review-and-search.md)), so words in it are found by search.
- A text embedding model (role `embedder:text`) turns each description into a vector in `textvectors.db` ([0027](0027-embeddings-in-their-own-file.md)). A search by a sentence ranks the image vectors and the description vectors, each a meaning source, and joins the two rankings by reciprocal rank fusion ([0059](0059-model-contracts-and-search-by-meaning.md) §4). The model, chosen by the owner on 2026-12-03: **Qwen3-Embedding-0.6B** (Apache 2.0), its Q8_0 GGUF run in `llama-server` beside the description model, 1,024 numbers a vector, last-token pooling, a sentence searched given the model's instruction while a description is embedded as it is. EmbeddingGemma 2 (Apache 2.0) may come later as a second entry.

All model output is stored as evidence with its origin (model name and version) and scores, separate from manual tags, and turned into tags by the merge step ([0012](0012-evidence-and-merge-pipeline.md)). A better model later replaces that model's output without touching manual work.

A tag can carry a description; on the owner's request images are matched to it, first by comparing the description's vector with the image vectors, then by asking the description model to choose from the plausible tags ([0036](0036-tags-with-a-description-matched-on-demand.md)).

## Alternatives considered

The description model in the worker through ONNX Runtime (vision-language models are exported for llama.cpp, not ONNX, and generation is harder to drive); only the owner's own server (more setup for one user); larger models such as JoyCaption 8B (made for anime, but the licence of its Llama-based weights is unclear, and it takes 5 to 8 GB of the card); a cloud vision API (cost, uploads a private collection).

## Consequences

- The collection is searchable by meaning after the embeddings, long before descriptions finish.
- `llama-server` and the GGUF files join the downloads, the licences page and `THIRD-PARTY-NOTICES.md`.
- A spike measures seconds per image for both models on the owner's card, and compares their descriptions on a sample of synthetic and, when the owner allows, real images.
