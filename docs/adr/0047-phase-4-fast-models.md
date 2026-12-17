# 0047: Phase 4: the models, the tagger interface, the tokenizer, find similar, look-alike groups, the classifier's numbers, the pause rules and licences

Status: Accepted (the owner, 2026-11-30), with every point under "Questions for the owner" as answered there, and corrected after an independent review before any of it was built (work package 1, [plan](../plan.md#done)). The design note phase 4 asks for ([phases](../phases.md)). The owner decided three points before it: the embedding model is SigLIP 2, downloaded models go into a models folder (section 4), and taggers are generic, behind one Go interface (section 15). Text search by description is not in phase 4 (section 9).

## Context

What phase 4 builds on, decided and not decided again here:

- **The worker** ([0005](0005-worker-process.md)) runs models through ONNX Runtime with CUDA, without Python ([0007](0007-ml-runtime-without-python.md)); the protocol names `load_runtime`, `load_model`, `unload_model`, `embed` and `tag`, with golden transcripts ([0006](0006-worker-protocol.md), [protocol.md](../design/protocol.md); version 2, section 13). The worker answers only `hello` and `thumbnail`, and the model methods with `runtime_missing`; the supervisor restarts it, gives up after three quick exits, and does not replay models.
- **Two tiers** ([0008](0008-two-tier-image-description.md)): every image gets an embedding and tags; captions are phase 5.
- **Evidence and the merge** ([0012](0012-evidence-and-merge-pipeline.md), [0045](0045-phase-3-merge-review-and-search.md)): the tagger is rank 4 (cap 0.8), the classifier rank 5 (cap 0.75); confidence is trust × score, noisy-OR per rank; a suggestion from 0.6, unsure from 0.3. Unknown names go to review as New names. Tags set by hand stay outside the merge.
- **Categories** ([0013](0013-categorisation.md)) and **tags with a description** ([0036](0036-tags-with-a-description-matched-on-demand.md)) start zero-shot from text embeddings.
- **The classifier** ([0044](0044-the-classifier-learns-rules-not-models.md)) learns a small rule per tag in Go; the embedding model is frozen.
- **Models** are downloaded, not bundled ([0014](0014-model-management.md)); `models` and `model_roles` exist in `library.db` without store methods, and without a model's state, licence acceptance or download progress (section 10 adds them).
- **Vectors** live in `vectors.db` at half precision ([0027](0027-embeddings-in-their-own-file.md), [0031](0031-stores-for-thumbnails-and-vectors.md)); `internal/vectors` has `ToHalf`, `FromHalf`, `Encode`, `Decode` and the store's in-memory form. The app does not open `vectors.db` yet. Its page size was left to this note.
- **The governor** ([0021](0021-activity-aware-background-work.md)) holds the backlog for a full-screen program and on battery, as one hold for all background work; the GPU readings, the program list, set hours and "run now" were left to phase 4.
- **Duplicates** ([0043](0043-sources-batches-and-file-identity.md), `internal/dupes`): exact by size and MD5, near by the 64-bit perceptual hash within 6 bits.
- **Deleting** is a trip to the recycle bin only, behind the switch ([0033](0033-deleting-is-an-option-with-guards.md)). **Performance** is measured only when the owner asks ([0039](0039-measuring-performance-on-request.md)): every speed below is an estimate, not a measurement.

The machine: an RTX 3080 Ti with 12 GB, about 150,000 images, mostly from anime and illustration sites (pixiv, zerochan, fanbox, civitai, danbooru), some from reddit. The owner's Qwen server shares the card in phase 5.

## Decision

### 1. The embedding model: SigLIP 2 So400m, patch 16, at 384 pixels

The family is decided by the owner. The size and resolution are this note's recommendation.

**The candidates**, from the SigLIP 2 paper's table 1 (zero-shot ImageNet-1k top-1, COCO retrieval recall at 1) and the published configs. Speeds and memory are estimates from the compute per image (about 2 × parameters × patches), not measured:

| Model              | Dim       | ImageNet       | COCO text→image | Compute per image | Images per second, estimated | GPU memory in use, estimated | `vectors.db`, 150k |
|--------------------|-----------|----------------|-----------------|-------------------|------------------------------|------------------------------|--------------------|
| base/16, 224       | 768       | 78.2           | 52.1            | 0.03 TFLOP        | Decoding is the limit        | 0.5 GB                       | 246 MB             |
| base/16, 384       | 768       | 80.6           | 54.6            | 0.1 TFLOP         | 200 to 300                   | 0.7 GB                       | 246 MB             |
| base/16, 512       | 768       | 81.2           | 55.2            | 0.18 TFLOP        | 150                          | 0.9 GB                       | 246 MB             |
| large/16, 384      | 1,024     | 83.1           | 55.3            | 0.35 TFLOP        | 80 to 120                    | 1.3 GB                       | 328 MB             |
| **so400m/16, 384** | **1,152** | **84.1**       | **56.0**        | **0.5 TFLOP**     | **50 to 80**                 | **1.8 GB**                   | **378 MB**         |
| so400m/16, 512     | 1,152     | 84.3           | 56.0            | 0.9 TFLOP         | 30 to 40                     | 2.3 GB                       | 378 MB             |
| so400m/16, NaFlex  | 1,152     | not in table 1 |                 | varies by shape   |                              |                              | 378 MB             |

(`vectors.db` sizes are with 32 KB pages, section 6.)

**Recommended: `google/siglip2-so400m-patch16-384`.**

- It is the best of the family at a cost the card can carry: 3.5 points over base at the same resolution, and the classifier of 0044 separates characters only as well as the embedding does. 512 pixels adds 0.2 points for nearly twice the compute.
- 150,000 images take about 30 to 50 minutes of GPU time for the embeddings alone (estimate).
- 1,152 numbers at half precision are 2,304 bytes a vector: 346 MB in memory for 150,000, 378 MB on disk.
- **Not NaFlex.** NaFlex keeps the aspect ratio, which suits tall pixiv pages, but its input has a variable number of patches with a mask: batching needs padding by shape, the worker's pre-processing grows, and only the base NaFlex has an ONNX export (`onnx-community/siglip2-base-patch16-naflex-ONNX`). A later manifest entry can add it once the square model is working.
- **Base/16 at 384** stays in the catalogue as the light choice: a fifth of the compute and 230 MB of memory, for a slower machine or a busy card.

**The files.** The ONNX export of the onnx-community organisation, as a pinned revision: `onnx-community/siglip2-so400m-patch16-384-ONNX` at commit `29f74e673c298fd07482d8e20138179282001eb7`:

| File                                                       | Size    | Used for                        |
|------------------------------------------------------------|---------|---------------------------------|
| `onnx/vision_model_fp16.onnx`                              | 857 MB  | `embed` of an image             |
| `onnx/text_model_fp16.onnx`                                | 1.42 GB | `embed` of tokens               |
| `tokenizer.model` from `google/siglip2-so400m-patch16-384` | 4.2 MB  | The tokenizer in Go (section 2) |

- The repository has no licence of its own; it is a conversion of Google's weights, which are Apache-2.0, and the manifest names both.
- Half precision halves the download and the GPU memory. If the known-answer check (below) fails on fp16, the manifest switches to `vision_model.onnx` and `text_model.onnx` (fp32, 1.71 GB and 2.83 GB with its data file).
- **Our own export** (Optimum, run once by hand outside the product, published nowhere, pinned by SHA-256 in the manifest) is the fallback only if the onnx-community files fail the known-answer check. The manifest never points at a file we host.

**Pre-processing**, from `preprocessor_config.json`: the image squashed to 384 by 384 (no crop, no padding), bilinear, RGB, values scaled by 1/255, then mean 0.5 and standard deviation 0.5 per channel (so −1 to 1), channels first. Transparent pixels on white, as for the tagger. The output `pooler_output` is the embedding; the worker normalises it (L2).

**The text side**: the text as written (the reference processor does not lower-case, whatever its config says), the Gemma tokenizer, EOS (ID 1) appended and no BOS, padded with `<pad>` (ID 0) or cut to exactly 64 tokens with EOS kept last, no attention mask (section 2). The model's `logit_scale` (4.699161529541016, so a scale of 109.85502) and `logit_bias` (−15.932409286499023), read from the checkpoint by the phase 4 spike, go into the manifest: they turn a cosine into SigLIP's own probability for a description's rule, and its scale into the softmax across the medium phrases (section 8). The text half is a session of its own, opened on the first text input and closed after 5 minutes without one (section 13): 1.42 GB of GPU memory are not held for the few texts phase 4 embeds.

**The known-answer check** per model ([0007](0007-ml-runtime-without-python.md)), in the product and in the tests, both from the same data (section 16):

- **The images**: eight, made by Go code in `internal/app/feature/modelmanager` (`check.go`) from fixed numbers, the same bytes every run: a flat mid-grey, an RGB gradient, a checkerboard of 8-pixel squares, a red disc on blue, a transparent PNG with a half-transparent circle (to test the background colour), a 448 by 1344 tall strip and a 1344 by 448 wide one (to test squash against pad), and a 64 by 64 small one (to test enlarging). For text, four sentences and an empty string, through the tokenizer of section 2.
- **The expected outputs**, made once by hand with the reference implementation outside the product and stored in the catalogue entry (`check`): per image, the embedding at half precision in base64 (2.3 KB each for so400m); for a tagger, the 10 best labels by index with their scores.
- **Passing**: each cosine to the reference 0.999 or more (0.995 for an fp16 file, whose rounding in the network alone moves it by about 0.002, estimated); a tagger's best 10 the same set with each score within 0.02.
- **In the product**: after a download, before the model can be made active, the app writes the images into the model's own folder (`check/`, about 2 MB, kept with the model's files and leaving with them, so nothing is removed on its own), runs them through the worker, and compares (section 16). A failure is the model's state `failed_check`, with the worst cosine or the first label that differs; the model is never used.
- **In the tests**: the same comparison with the model files, only with `REFLIB_TEST_MODELS` set to a folder holding them, as `REFLIB_TEST_TRASH` does; the worker's own path runs without them on a tiny model on the CPU (section 15, Testing).

### 2. The tokenizer in Go: `go-sentencepiece`, held to golden token IDs

SigLIP 2 uses the Gemma tokenizer: SentencePiece BPE with 256,000 pieces and byte fallback, configured by the protobuf `tokenizer.model`. Go tokenizes; `embed` takes the IDs as a `tokens` input ([0007](0007-ml-runtime-without-python.md)).

**The options:**

| Option                                                                             | Licence                                                       | Fit                                                                                                                                |
|------------------------------------------------------------------------------------|---------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------|
| [`github.com/eliben/go-sentencepiece`](https://github.com/eliben/go-sentencepiece) | Apache-2.0; needs `google.golang.org/protobuf` (BSD-3-Clause) | Pure Go, written to reproduce Gemma's tokenization, tested by its author against the SentencePiece Python bindings; active in 2026 |
| `gomlx/go-huggingface` and `gomlx/tokenizers`                                      | Apache-2.0                                                    | For Gemma they point to `go-sentencepiece`                                                                                         |
| `sunhailin-Leo/go-sentencepiece-encoder`                                           |                                                               | Its own README reports results that differ from the Python library                                                                 |
| Our own reader of `tokenizer.model`                                                | MIT, ours                                                     | `protowire` from the protobuf module to read the pieces and scores, then BPE merges by score with byte fallback: about 300 lines   |
| `tokenizer.json` (Hugging Face's form, 34 MB)                                      |                                                               | A second format to parse for the same thing                                                                                        |

**Recommended: `go-sentencepiece` v0.7.0, pinned, behind a small package of ours** (`internal/tokenize`) that adds what SigLIP 2 needs around it: no lower-casing, EOS appended and no BOS, pad with ID 0 or cut to 64 with EOS last. The phase 4 spike: it matches 297 of the 301 golden lines; the other four are the control strings `<pad>`, `<eos>`, `<bos>` and `<unk>` typed as text, which the reference processor reads as the tokens themselves. **We spell them out as text** (what `go-sentencepiece` and SentencePiece's own library do): a description that says `<eos>` means those characters, and a typed string must never end or pad a sequence. The four lines carry `"control": true`; the test checks that they are spelled out, not that they match.

**The risk** is a silent mismatch: a different ID for a rare character, the space marker, a lower-casing difference between Python and Go (`İ`, `ẞ`), or a special token. A mismatch gives a vector that is a little wrong, which no error shows.

**The test**: a golden file, `internal/tokenize/testdata/siglip2-gemma.jsonl` (LF), with about 300 lines of `{"text": ..., "ids": [...]}`, made once by hand with the reference processor (`padding="max_length"`, `max_length=64`) outside the product. It holds English phrases and tag descriptions, Japanese and Chinese names, mixed scripts, emoji, accented and full-width letters, runs of spaces and tabs, an empty string, and text longer than 64 tokens. The Go test compares every ID. If the library fails a line we cannot fix around it, we write our own reader against the same goldens; the goldens are the contract, not the library.

**Licence**: Apache-2.0 asks us to ship its licence text and keep its notices; `internal/notices` picks it up from the Go modules like any other, and it gets a row in `THIRD-PARTY-NOTICES.md` and `docs/build.md` in the change that adds it. `tokenizer.model` itself is a download, part of the model's files (section 11).

### 3. The tagger: PixAI v0.9 by default, WD EVA02-Large v3 also in the catalogue

**The candidates**, checked on each model card and its files (numbers of tags counted from the shipped tag lists):

| Model                                                          | Licence                                                                         | Tags                                                                                                                         | Characters, series                                                                                       | ONNX                                                                                                                                                  | Input                                                                                              | Size, memory, speed (estimated)                                                                                                                                                                                                   |
|----------------------------------------------------------------|---------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **PixAI tagger v0.9** (`pixai-labs/pixai-tagger-v0.9`)         | Apache-2.0 (weights); the card notes that Danbooru content has its own licences | 13,461: 9,741 general, 3,720 character; Danbooru up to January 2025                                                          | Characters as tags; no copyright namespace: series only through a character-to-series map (`ips` column) | Not official (a PyTorch `.pth`, behind an automatic access gate). The DeepGHS export `deepghs/pixai-tagger-v0.9-onnx`, Apache-2.0, not gated, 1.27 GB | 448, squash, bilinear, RGB, mean 0.5, std 0.5                                                      | 318M parameters, 0.62 TFLOP an image; about 2.5 to 3 GB in use; 20 to 35 images a second in fp32                                                                                                                                  |
| **WD EVA02-Large v3** (`SmilingWolf/wd-eva02-large-tagger-v3`) | Apache-2.0                                                                      | 10,861: 8,106 general, 2,751 character, 4 rating; Danbooru to early 2024                                                     | Characters; no series and no artists                                                                     | Official, 1.26 GB                                                                                                                                     | 448, pad to a square on white, bicubic, BGR, 0 to 255                                              | The same encoder as PixAI: the same cost                                                                                                                                                                                          |
| WD ViT-Large v3                                                | Apache-2.0                                                                      | As EVA02                                                                                                                     | As EVA02                                                                                                 | Official, 1.26 GB                                                                                                                                     | 448                                                                                                | As EVA02, a little lower in its card's scores                                                                                                                                                                                     |
| WD SwinV2 v3, ViT v3, ConvNeXt v3                              | Apache-2.0                                                                      | As EVA02                                                                                                                     | As EVA02                                                                                                 | Official, 0.4 to 0.47 GB                                                                                                                              | 448                                                                                                | 3 to 4 times faster; weaker on characters (PixAI's card: character F1 0.61 for SwinV2 against 0.87 for PixAI)                                                                                                                     |
| Camie tagger v2                                                | **GPL-3.0**                                                                     | 70,527, with 26,968 characters, 7,007 artists, 5,364 series                                                                  | Yes, the widest                                                                                          | Yes, 0.79 GB                                                                                                                                          | 512                                                                                                | 143M parameters                                                                                                                                                                                                                   |
| **JoyTag** (`fancyfeast/joytag`)                               | Apache-2.0 (weights and code)                                                   | 5,813 Danbooru names in one list, with no namespaces; a few hundred known characters and media (`photo_(medium)`) among them | Not marked as such                                                                                       | Official, `model.onnx`, 0.37 GB                                                                                                                       | 448, pad to a square on white, bicubic, RGB, scaled to 0 to 1, CLIP's mean and std; outputs logits | ViT-B/16 with a CNN stem, 91.5M parameters, about 0.15 to 0.2 TFLOP an image; under 1 GB in use; 100 to 150 images a second (estimated). Trained on Danbooru 2021 and a hand-tagged set of photographs; F1 0.578 at 0.4 over both |
| RAM++ (Recognize Anything)                                     | Apache-2.0                                                                      | About 4,600 common English labels, open-set                                                                                  | None                                                                                                     | No official export; ours would be needed                                                                                                              | 384                                                                                                | Swin-L, about 3 GB of weights; strong on photos and scenes                                                                                                                                                                        |
| DeepDanbooru                                                   | MIT (code); the releases' weights carry no separate terms                       | Several thousand, 2021 data                                                                                                  | Some                                                                                                     | Community exports only                                                                                                                                | 512                                                                                                | ResNet, TensorFlow; the old baseline, behind every model above                                                                                                                                                                    |
| Z3D E621 ConvNeXt                                              | **"other", with no terms written anywhere**                                     | 9,525 e621 tags, with species                                                                                                | e621 characters                                                                                          | Yes, 0.39 GB                                                                                                                                          |                                                                                                    | Out of the owner's domain (furry art)                                                                                                                                                                                             |
| Florence-2 (base, large)                                       | MIT                                                                             | No fixed list: it writes captions and finds objects                                                                          | No                                                                                                       | Community exports in parts (encoder, decoder)                                                                                                         | 768                                                                                                | 0.23B and 0.77B; needs a text generation loop in the worker; a captioner, not a tagger                                                                                                                                            |

**Agreed: PixAI v0.9 as the default tagger, WD EVA02-Large v3 also in the catalogue, and JoyTag as a second tagger for photos.**

- **Licence**: Apache-2.0 on both the weights and the DeepGHS export. The official repository asks for an automatic sign-in to Hugging Face; the DeepGHS export does not, so the catalogue stays ungated ([0014](0014-model-management.md)).
- **Why PixAI**: it is WD EVA02-Large v3's encoder, frozen, with the head trained again on Danbooru to January 2025. It knows a third more characters, including newer ones the owner's pixiv and zerochan files are full of, and reports character F1 0.87 at its threshold. Its series map gives a character's series, which 0010 asks for and WD lacks. Its general tags lean to recall (precision 0.36 against WD's 0.52 at the card's thresholds), which our thresholds below correct.
- **Why WD stays**: higher precision on general tags, an official ONNX file, and it is what PixAI was built from, so the comparison is fair. A second tagger in the catalogue is a manifest entry, not code: both are the family `danbooru-tagger`, run by the same worker runner (section 15), and differ only in their entries.
- **Which stays the default** is settled by a **read-only comparison on the owner's confirmed and rejected tags, only when the owner starts it** (board 47). A kind (character, series, general) is compared once at least 200 files carry an answer of it; `CountAnswered` counts them per tag type, and board 47 shows "37 of 200 answered" until then. `TagService.CompareTaggers(candidate)` starts it, with the active tagger of `tagger:image` and an installed, `ready` tagger as the candidate (any tagger; only one whose entry has the role can then be made the default). **The sample**: up to 2,000 files with an answer (`FilesAnswered` per kind), taken from the kinds with enough answers in turn, each kind's files in an order fixed by a hash of a seed, so the same answers give the same sample (`internal/tagcompare`). **The run** (`app.Comparison`): the active tagger reads the whole sample, then the candidate, through the worker runner in batches of 16, held between batches by the owner's pause and the governor's hold of heavy work like any GPU work, cancellable (`CancelComparison`), with `compare.progress`; when it ends, the candidate is unloaded from the worker unless a role runs it. **Read-only**: nothing is written to the library; each tagger's answers become evidence rows in memory and go through the same merge alone, at that tagger's own floors and trust and the merge's thresholds, as if the owner had answered nothing, so its suggestions (60 % or more) are what it would have suggested. **The score**, per kind and for all of them, for each tagger: *right*, its suggestions the owner confirmed, out of those the owner answered (precision); *wrong*, those the owner rejected; *found*, the confirmed tags it suggested, out of all confirmed (recall); a kind its labels give nothing of is "Not given"; the confirmed tags neither tagger's labels name are counted apart. Per kind, the files where one found a confirmed tag the other did not, or gave a rejected one the other did not, are the groups that open as a view of their files under the group's name (the first 1,000 of each). **The report** is `tagger-comparison.json` in the data folder, replaced by the next run that ends (`ComparisonReport`); "Keep" changes nothing, and "Make the default" is the switch of Models (`Select`), a setting, not a step of undo. Until the owner chooses, PixAI.
- **The ONNX file**: the DeepGHS export at commit `d8cf666911a2c3d10d586d7823259192313c7eb7`, with `model.onnx`, `selected_tags.csv` (with the series map) and `preprocess.json`, pinned by SHA-256. Its output `prediction` is already the sigmoid (`activation: none`); `selected_tags.csv` has category 0 (general) and 4 (character) only, so its entry's namespaces are `general` and `character`, and each character label carries its `ips` series in `Label.Series`, which the merge votes for as series tags at 0.9 of the character's score; a character may have several. Its known answer (DeepGHS's `sample.webp`) matches the published scores to 1.4e-6 (the phase 4 spike). DeepGHS publishes the `imgutils` library that serves these files and is the usual source of tagger exports. If its export fails the known-answer test, we export the official weights once by hand and pin that file by SHA-256 in the manifest.
- **Not in the catalogue**: Camie (GPL-3.0, section 11), Z3D (no terms), DeepDanbooru (superseded), Florence-2 (a captioner; the descriptions of phase 5 come from MiniCPM-V 4.6 or Qwen3.5-2B in a local `llama-server`, [0008](0008-two-tier-image-description.md)), RAM++ (no ONNX export, photo labels outside the Danbooru vocabulary).

**JoyTag for photos (the owner's answer).** About a fifth of the library is photographs (reddit, cosplay, references), which PixAI and WD tag poorly: Danbooru is 0.3 % photographs. JoyTag uses the same Danbooru names, so its tags meet PixAI's in the merge, and was trained on photographs as well.

- **Files**: `fancyfeast/joytag` at commit `6b7f16331a6ccf0fdce37d5a9564715f6e772b22`: `model.onnx` (366 MB) and `top_tags.txt` (5,813 names, one a line), pinned by SHA-256. Apache-2.0, not gated.
- **Its entry**: the family `danbooru-tagger`, run by the same worker runner; pre-processing as in the table (pad to a square on white, bicubic to 448, CLIP's mean `[0.48145466, 0.4578275, 0.40821073]` and std `[0.26862954, 0.26130258, 0.27577711]`; its own code drops alpha without compositing, so on transparent images only, our white composite differs from it, the phase 4 spike); output `output`, `output.activation` `sigmoid`, since this file gives logits where PixAI's and WD's give probabilities (a field the worker applies, named in the entry); no namespaces, so every name is a bare name, looked up as `general` is (the one tag of its name in any kind, else an other name: `cosplay`, `photo_(medium)` and a known character's name still find their tags); a floor of 0.3 and trust 0.8, below PixAI's 0.9, as its card's F1 is lower.
- **Cost**: on 30,000 photos, about 5 minutes of GPU time (estimated).
- **It runs only on photos**, decided by a condition in its role, not by code (below).

**Which files a tagger runs on: a condition in the role.** A role may carry `when`, a condition on the file that the scheduler checks before handing it over. The catalogue entry gives the default (`"when": {"tag": {"type": "medium", "name": "photo"}, "min": 0.5}` for JoyTag); the role keeps it.

- **The check**, in this order: the file has the named tag confirmed: it matches; rejected: it does not; otherwise its score for the tag in `condition_scores` (section 10): no row means **not scored yet**, and the file waits, neither due nor passed over; a row at `min` or more matches; a row below does not. The classifier writes that row for every file it scores against a tag some role's `when` names, high or low (section 8), so "unscored" and "low" are told apart. For photo against drawing the score is the medium's softmax across the medium phrases (section 8), which every embedded image gets, so the check costs nothing more. The medium tags exist from the start: a migration seeds them (section 8).
- **The owner overrides per file** by confirming or rejecting the medium `photo` on it, which also teaches the classifier (0044), **and per folder** with a rule in the folder's menu ("Photo tagger: as found, always, never"), inherited by the folders below. The rule is stored by role, not by model, in a new table `role_rules` (section 10), so a later tagger in the same role keeps it.
- **When the answer changes** (a confirm or reject of `photo`, a new score across 0.5, a folder rule), the file is due for the role again; a file that no longer matches loses that model's evidence, and the merge drops its suggestions, as with a change of content (0012). The classifier tells the scheduler the files whose condition scores it wrote (a confirm or reject refits the rule and writes them all): the scheduler looks again at once rather than at its minute's poll, and deletes the role's evidence on those of them that hold it (`FilesWithEvidence`) and no longer match, before its next batch, not only when a job of the file comes up again, which a file already tagged never has.
- **Generic**: `when` names a tag by type and name and a score, nothing about photos or JoyTag. A tagger for screenshots, or for sketches, is an entry with another `when`. The registry evaluates it through one store query (`FilesMatching`), and the `Tagger` interface does not change (section 15).

**Thresholds the worker applies** (the floor of what becomes evidence; the merge decides the rest):

| Kind        | Stored from | PixAI's card | Why lower                                                                 |
|-------------|-------------|--------------|---------------------------------------------------------------------------|
| General     | 0.25        | 0.30         | So the merge's unsure band (0.3 × trust) has something to show            |
| Character   | 0.5         | 0.75 to 0.85 | A score of 0.5 to 0.75 becomes "unsure", never a suggestion alone (below) |
| Rating (WD) | not stored  |              | Not a tag of this library                                                 |

**How their names reach the library's tags**, through the existing merge (0045 §3) without new rules. Each tagger's namespaces, thresholds and trust below are in its catalogue entry (section 15), not in code:

- **A tagger's answer for a view is one evidence row** of producer `tagger`, the model's ID as `model`, kind `label_scores`: `{"i": [label indexes], "s": [scores in thousandths]}` (`contracts.LabelScores`), indexes into the model's labels in output order. The labels are stored with the model's row when it is installed (`models.labels`, section 10: name, namespace, and for a character its series from the map), so the evidence stays readable while the model is installed, and goes with it. The merge reads each label as a raw tag `{name, ns, score}`, and a character's series as a second one with `ns` `copyright` and the character's score × 0.9. A tagger that has no labels file (a model server's, later) writes `raw_tags` as before.
- **The key** is `tagkey.Alias` (`_` as a space, NFKC, lower case), looked up by kind family ([0049](0049-tag-identity-aliases-and-relations.md) §8) where the entry maps `ns` to a kind: `character` finds a character by name, then by an other name of a character, nothing else; `copyright` a series the same way (WD; PixAI gives series through `Label.Series` instead). A namespace the entry does not map, `general` among them, is a bare name: the one tag of its name in any kind, else an other name, and a name two kinds have gives each, held at Not sure. A match through an other name is the canonical tag, so an owner's "Raiden Shogun" with the other name `raiden_shogun` gets the tagger's votes; a new name a mapped namespace states is a New name of that kind, and a bare one's kind is guessed, a tagger's label kind among the rules ([0049](0049-tag-identity-aliases-and-relations.md) §5).
- **Trust per model**, from its catalogue entry (`ModelInfo.Trust`): 0.9 for PixAI and WD, 0.8 for JoyTag (cap 0.8 for rank 4, 0045). At 0.9, a character at 0.85 gives 0.77, a suggestion; at 0.6 it gives 0.54, unsure. A general tag at 0.3 gives 0.27 and is dropped, at 0.5 unsure. Two taggers count as two producers of rank 4, noisy-OR within the rank's cap (section 8, "Trust in the merge").
- **Agreement with a sidecar** adds up across ranks: a `.txt` sidecar's `hatsune_miku` (0.8) and the tagger at 0.9 (0.8, capped) make 0.96.
- **Housekeeping names** (0045's built-in list) are dropped as before.
- **Unknown names**: a character or series name the library does not know is a New name in review at once, grouped by key, with every known series its labels name proposed when the character's tag is made. **An unknown general name waits until it is on 20 library files** at a confidence of 0.5 or more before review lists it, so 9,741 general names do not flood New names. The owner's bulk "Create as their kinds" settles many at once.
- **The 20-file gate comes before review items are written**, not after: a review item is a row per file (`review_items`, 0045), and writing one for every unknown general name on every file would be millions of rows. The count is a table per key, `name_census` (section 10), made by a background job, the census: it streams the taggers' evidence one file at a time, takes the union of the keys each file has at 0.5 or more (score × trust), and counts files per key. The merge writes a New-name item for an unknown general name only when its key's count is 20 or more. The census runs again when the taggers have written evidence for 5,000 more files, when the describe jobs run out with any file tagged since its last run (so a small library, or the last files of a large one, does not wait for 5,000 more), or when a tagger's role changes; a key that reaches 20 has its files marked for the merge, found in the same stream. The store holds the gate where the merge's results are written: `SaveMerges` and `ReplaceSuggestions` leave out a new name of the general kind that only taggers support (`contracts.CensusGated`) while its key's count is under `contracts.CensusMin`, so no code path writes those rows. Memory: one counter per key (about 14,000 for PixAI). The same run is also the **name census** of [0049](0049-tag-identity-aliases-and-relations.md) §11: per key, on how many library files a source states each kind (namespaced sidecar tags, the artists and people sources claim, creators, persons shown, the taggers' mapped namespaces), into `name_kinds`, from which a bare new name's kind is guessed and other names are put under suspicion.
- **The size of the evidence** at 150,000 files (calculated from the floors of the table above; the number of tags a file has is an estimate until measured): about 50 labels a file from PixAI at its floors, so 300 bytes of indexes and 200 of scores, with the row and its unique key about 650 bytes: about 100 MB; JoyTag on 30,000 photos at about 30 labels, about 10 MB; the embedding's marker rows, about 120 bytes each, 18 MB. **About 130 MB in all.** As `raw_tags` JSON it would be about 2.6 KB a file, 400 MB. Should the measured count be twice the estimate, the general floor rises from 0.25 to 0.3 (the card's own), a catalogue change.
- **AI prompts as support** (0045 §5): an A1111 prompt's words, split as 0045 says, are raw tags of producer `embedded_metadata`, kind `prompt`, trust 0.4, known tags only, and counted only for a candidate another producer also gives. A prompt alone never makes a suggestion.

### 4. Downloaded models go into a folder next to the app, which the owner can change (the owner's decision)

- **The default is `models` in the program folder**, beside `smidja-explorer.exe`, as the portable layout keeps everything of the app together ([build.md](../build.md): `<program folder>` holds `smidja-explorer.exe`, `smidja-worker.exe` and the libvips DLL). Settings › Models shows the folder, its drive's free space and "Change"; the model manager shows it above the catalogue. The setting `models.folder` in `library.db` is empty until the owner changes it, and empty means the default, so a program folder copied elsewhere takes its models with it.
- **A program folder that cannot be written** (a read-only drive or share, a folder of Windows' such as Program Files under an installer later, a drive that refuses the test file the app makes there and closes with delete-on-close): there is no default, and the first download asks the owner to choose a folder, suggesting the fixed local drive with the most free space. The manager says why.
- **The runtime pack goes in the same folder**: `<folder>\runtime\<pack version>\` beside `<folder>\models\<model ID>\`. One choice for all the gigabytes, one place to free. Each model's folder holds its files, its manifest as installed, and its licence texts (section 11).
- **A download** writes `<name>.part`, resumes from it, checks the size and SHA-256 from the manifest, and renames the file when whole (as the export does, 0046). The part is the models' own part file (`internal/models/fetch/part.go`), with `openPart` to resume an existing part; **a part whose size or SHA-256 is wrong is abandoned by its `Abandon`**, which removes only that part. It is the app's own file in the models folder, outside the gateway of [0050](0050-one-gateway-for-file-operations.md) §6; the owner's files are written through `Files.CreateNew`. The download then starts once more from nothing; a second wrong hash is the model's state `failed`, with both hashes in the log. Its progress is stored in the model's row every 2 seconds (section 10), so the manager shows it after a restart and the download resumes. Downloads use the system's proxy: `Platform.Proxy(url)`, WinHTTP's settings for the current user (a fixed proxy, or the automatic script) on Windows, the environment elsewhere, handed to Go's HTTP client. It checks the free space first: the files' sizes plus 10 %; too little is an error naming both numbers, before a byte is written, with "Change folder" beside it. A disk that fills during the download keeps the part file and stops the download with the same error; it resumes once there is room. A drive that turns read-only meanwhile stops it the same way. A file name may hold folders (`onnx/vision_model_fp16.onnx`), made before its part; a part that cannot be made or written stops the download as paused with the folder as the reason, not the network. A server that sends nothing for a minute, before its answer or within the body, stops the download as paused for the network, keeping the part to resume.
- **A missing folder** (a drive unplugged, renamed, a letter changed): the model features say "The models folder is not there" with the path, the backlog's model jobs are held without counting an attempt, browsing and everything without models works. The owner reconnects the drive, picks another folder, or downloads again. Nothing is downloaded again by itself.
- **Changing the folder:**
  - **Where it may go**: not the folder in use or one inside it, not one holding models already, and not one inside a library folder or above one (`move_in_library`, `move_holds_library`, board 160), as a library folder is refused in or above the models folder ([0025](0025-library-folder-rules-and-exclusions.md)). The check runs when the folder is chosen, before the move is asked about (`ModelService.CheckMove`), and again by the move. The models folder inside the data folder stays allowed.
  - **The worker stops first.** ONNX Runtime keeps the model files and the pack's DLLs open, and Windows refuses to rename or move an open file. So before any rename or move of the folder, a model's folder or the pack, the app unloads the models and closes the worker; thumbnails wait (a second or two, with the reason in the status pill), and the worker starts again with the new paths once the files are in place, or with the old ones when the move failed.
  - **On the same drive**, the folder is moved by a rename: one step, nothing copied, nothing deleted.
  - **To another drive**, the files are copied while the worker still runs from the old folder, each checked against its SHA-256; then the worker stops, the setting changes, the worker starts with the new paths, and only then the old copies are dealt with: **sent to the recycle bin through `Files.Trash`, only while "Allow deleting files" is on** ([0033](0033-deleting-is-an-option-with-guards.md)). With the switch off, they stay where they were, and the screen lists the old folder with "Show in Explorer". The guards of 0033 hold, with one change for files that have no library row: instead of a row's size and time, Go checks each file's size and SHA-256 against the installed manifest, so only our own downloads are ever sent.
  - **A copy that fails** (no room, a read error) leaves the old folder in use and in place, removes nothing, and says which file failed.
- **Removing a model** from the manager is the same: the model is unloaded first, then its files go to the recycle bin only with the switch on; otherwise the row is removed and the files listed to remove by hand.
- **`wails3 task portable`** writes its own files into `bin/portable/smidja-explorer` over the last ones and removes nothing, so a models folder made there survives a rebuild; the zip holds only the files the task wrote. It never removes a folder (the task used to empty `bin/portable` first).

0014 is edited in place to say this.

### 5. Find similar: a plain scan in Go, no index

**The cost at 150,000 vectors of 1,152 numbers** (estimates; nothing run):

- 173 million products per query. A half is turned into a float by a table of 65,536 floats (256 KB, held in the CPU's cache), then a multiply-add: about 1 ns a number on one core, so about 170 ms on one core.
- Split across 8 goroutines over slices of the vectors, about 25 to 40 ms. Reading 346 MB from memory takes about 12 to 20 ms at the machine's bandwidth: the floor.
- The best 200 kept in a heap per goroutine and merged. "Find images like these" scans once with the normalised mean of the selection's vectors (0044). "Find images for this tag" adds one `embed` of the description's tokens, about 10 to 30 ms on the GPU.
- So under 200 ms with room, and no index to build, update or trust.

**An index** (HNSW or cells) was weighed: a graph of 150,000 nodes is 20 to 40 MB and minutes to build in Go, inserts are fine, deletes are awkward, and recall is below 100 %. Not needed below about a million vectors; the scan is exact. Int8 vectors in memory (half the room and faster) are the next step if the scan is too slow, not an index.

**Vectors in memory are loaded on first use and let go when idle**, as 0027 now says: 346 MB held from start would break the plan's 500 MB for browsing without models. The first find similar, classifier score, description match or group build after a rest loads them with `EachVector` (about 1 to 1.5 s, shown as "Loading the image index"); they are let go after the window has been hidden 5 minutes, as the webview is ([0040](0040-the-app-keeps-running-in-the-tray.md)). The background jobs that score every vector stream from `vectors.db` when nothing is loaded. **The vectors held follow the writes**: `Loader.Watch` wraps `vectors.db`, so a vector written after the load is added to the held ones, and one replaced or deleted stops being found; a file embedded after the first find similar is found by the next, and the classifier and the groups see it too.

**The scan is tested, not timed.** `TestTheScanGivesTheSameTop200AsAFloat64Reference` in `internal/vectors` checks the scan's top 200 against a float64 reference on seeded vectors, in `wails3 task test`. A benchmark (`BenchmarkSimilar150k`: 150,000 seeded random unit vectors of 1,152 numbers at half precision, the query timed with 1, 4 and 8 goroutines) is written and run only when the owner asks for a measurement ([0039](0039-measuring-performance-on-request.md)), so it is not part of the code until then. It is a Go benchmark, not `cmd/measure`, and does not touch the owner's folders.

**What the owner sees**: "Find similar" in a file's context menu and the viewer, "Find images like these" for a selection, each opening a tab with the results in order and their similarity, and the folder scope of search (0045 §8) as a filter.

### 6. `vectors.db`: 32 KB pages

A row of 1,152 halves is about 2,350 bytes with its key. At 4 KB pages only one fits a page (two would need 4,700 bytes): 614 MB for 150,000. At 32 KB, 13 fit: 378 MB (calculated). 64 KB gives 364 MB for twice the read per lookup. **Agreed: 32 KB.**

**How it is set.** SQLite fixes a file's page size once it is in WAL mode, and `internal/sqlitedb` opens every file in WAL mode, so a migration cannot set it. It is an option of the schema instead, `sqlitedb.Schema.PageSize` (built in work package 1), with `IncrementalVacuum` beside it. `sqlitedb.Open` reads `PRAGMA page_size` and `PRAGMA auto_vacuum` before the first migration; when either differs, it takes the one connection open, switches it to `journal_mode = DELETE`, sets `page_size = 32768` and `auto_vacuum = INCREMENTAL`, runs `VACUUM`, and switches back to WAL, also after a failure. A new file costs nothing; a file made at 4 KB is rebuilt once. `sqlitevec.Schema` sets both; a test reads `PRAGMA page_size` from a new file and from a rebuilt one with rows.

**Room after a re-embed.** When a new embedding model is promoted (0014), `DeleteModelData(old)` deletes the old model's rows in steps of 5,000 files, and the sweep of 0031 gives the free pages back with `sqlitedb.Shrink` (16 MB a step, `PRAGMA incremental_vacuum`), as for `thumbs.db`: 378 MB come back in about 25 short steps, no full `VACUUM` and no second copy's room.

### 7. Look-alike groups

**What they are, against duplicates:**

|            | Duplicates (`internal/dupes`)                                                 | Look-alike groups                                                                                                                                             |
|------------|-------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Finds      | The same picture: the same bytes, or the same picture resized or recompressed | Different pictures alike in content: one character, one set, one scene, one style                                                                             |
| By         | Size and MD5; the perceptual hash within 6 bits                               | The embedding's cosine similarity                                                                                                                             |
| Action     | Keep one, send the others to the bin (0033)                                   | Look at them together, tag all at once ("name a cluster once", [0010](0010-typed-tags-and-character-identification.md)), select them, compare; never a delete |
| Depends on | No model                                                                      | The active embedding model                                                                                                                                    |

A duplicates group counts as one member when the groups are made (its kept copy), so the same picture twice does not make a group by itself. The other copies of a member's duplicates group are stored with its group (each copy in one group only), so a group's size counts files and "Tag all" reaches every copy. When a group is opened, the copies of one picture among its files show as one tile: the copy Duplicates suggests keeping (the largest, then one with tags or a note, then the oldest), badged "N copies" with the copy itself counted, its tooltip naming the others, and "Show the copies" in its menu opens their duplicates group (board 64, round C). `LookalikeGroupFiles` marks each member: the copy shown lists the others (`Copies`), each of them names it (`CopyOf`).

**The method: cells, nearest neighbours, then mutual pairs.**

1. **Cells.** k-means in Go on the active model's vectors, about √n cells (400 at 150,000), 20 rounds, seeded so the same vectors give the same cells. About 1.4 × 10¹² products: 3 to 5 minutes of CPU at below-normal priority (estimate).
2. **Neighbours.** For each file, its 10 nearest among the files of its own cell and the 2 cells nearest to it (about 1,100 vectors, not 150,000): about 2 × 10¹¹ products, under a minute. Approximate, which is enough for groups; find similar stays exact.
3. **Groups.** Two files are joined when each is among the other's 10 nearest and their cosine is at least τ. A group is a connected set of joined files, of 3 or more. A set larger than 300, or whose mean similarity falls below τ − 0.05, is split by raising τ inside it by 0.02 steps, so a chain of "each a little like the next" does not make one giant group.
4. **τ** starts at 0.85 (a guess for SigLIP 2 images; there is no honest way to get it from generated data). The groups screen has "Tighter" and "Looser", which move τ by 0.03 and make the groups again from the neighbour lists. Checked on the owner's library only when the owner asks.

**Tighter, Looser and the owner's answers never wait on a build.** The job keeps in memory the grouping the stored groups were made of (`lookalike.Grouping`): the neighbour lists, and the connected sets at τ of 3 files or more, each with the groups settled from it. A change starts from it, under a lock of its own, not the lock of the build of cells and lists; the groups stored stay readable all along and are replaced by the new ones in one write, after which τ is kept and the screen reads them.

- **Tighter** only splits: the connected sets at a higher τ lie inside those at the lower one, so only the sets kept are parted, from their own files' lists. Files in no set are not looked at.
- **"Not alike" and "Take out"** (and their undo) change the answers of one group's files, and a set's groups heed only the answers of its own files, so only the set holding that group is settled again; every other group stays as it was.
- **Looser** joins sets, so it groups every list again, from the lists in memory, without reading `vectors.db`.

Each gives the same groups as grouping the same lists anew with the same τ and answers; tests in `internal/lookalike` check it over random runs of the three. The lists in memory are those of the job's last run; until the job has run since the app started, the first change reads them from `vectors.db`.

**Incremental as files arrive.** A new vector finds its cell (400 products), its 10 neighbours in that cell and the 2 next (about 1,100), and the neighbours whose own 10th is less similar than the new file take it in; the groups are then made again from the lists, which the job holds in memory from then on. Under 5 ms a file. A removed file leaves its groups and its neighbours' lists. The cells are made again when the library has grown by a fifth since they were made, or the model changes, as one heavy background job (0021). The job runs beside the classifier, after the embedder wrote vectors and a minute without more, and waits while the owner paused the work or the governor holds heavy work.

**Stored in `vectors.db`** (they are made again from the vectors, like the vectors, and are tied to a model); **the owner's answers in `library.db`** (section 10). Each group keeps how alike it is (its files' mean cosine to the medoid) and the τ it was made at: the owner's, or higher when it was split from a larger set.

**Why a file is in a group** is worked out when the group is opened, for that group only, from the stored vectors and the neighbour lists of its files (`NeighboursOf`): exact and cheap, with no table of its own. The list names each group's embedding model (its name in the catalogue) and the τ it was made at. Each file of an opened group has its cosine to the medoid, whether it and the medoid are each among the other's 10 nearest at the group's τ or more (mutual; a file that is not is joined through others of the group), and a reason code the UI words (0030):

- `named`: the medoid, the file the group is named by;
- `split`: taken from a larger group that was split, the group's τ being above the owner's;
- `mutual`: joined by mutual pairs at τ, directly or through others.

**Not decided by the groups**: tags. "Tag all" puts tags on every file of the group by hand (0034): one tag or several (`TagAPI.AddMany`), one step of undo (0046) either way.

### 8. The classifier's starting numbers, and where its rules live

0044 decides the mechanism; these are the starting values, chosen on generated data and checked on the owner's tags only when the owner allows (read only, as section 3's comparison).

**The generated data** (`internal/classify/classtest`, seeded): tags as clusters of unit vectors of 1,152 numbers around a centre, with spreads from tight (mean cosine to the centre 0.8, like one character in one style) to scattered (0.55, one character in many styles), pairs of near clusters (centres at cosine 0.9, like look-alike characters), 5 % wrong labels, and 150,000 background vectors. The test reports precision and recall at each minimum and threshold, so the values below are the smallest at which a tight cluster reaches precision 0.9 at the threshold.

**Starting values:**

| Rule               | Starts at                                                  | Score written as evidence                                                                    |
|--------------------|------------------------------------------------------------|----------------------------------------------------------------------------------------------|
| Phrase (zero-shot) | A description, or a category's phrases                     | SigLIP's own sigmoid of the cosine (`logit_scale`, `logit_bias` from the manifest); from 0.3 |
| Centroid           | 5 positives                                                | Calibrated probability from 0.5                                                              |
| Linear             | 5 negatives, and at least a fifth as many as the positives | Calibrated probability from 0.5                                                              |

- **Calibration without negatives**: the centroid's cosine is mapped to a probability by Platt scaling, with the positives' leave-one-out cosines as one class and 2,000 random library vectors not confirmed for the tag as the other, weighted by half (most are true negatives). With rejections, they join the negatives at full weight. A medium's background is split by its phrase instead (below).
- **The linear rule**: L2-regularised logistic regression (penalty 0.003, the classes weighted to the same total) fitted by Nesterov's accelerated gradient descent in Go, the same background vectors as weak negatives, calibrated by Platt scaling on 5-fold cross-validated margins once there are 20 examples, on its own margins before.
- **The evidence**: one row per file and rule kind, of kind `tag_scores`: the tags by ID with their probabilities in thousandths, so a renamed tag keeps its scores. A refit rewrites only the files whose hits changed (a tag gained or lost, or a probability moved by 0.02 or more).
- **Trust in the merge, one model for every producer**: the merge asks one function for a piece's trust, `Trust(producer, model)`. A model's evidence takes the trust of its catalogue entry (`ModelInfo.Trust`, section 15); the classifier's takes the trust of its rule's kind, 0.9 for an example rule (centroid or linear) and 0.55 for a phrase rule (rank 5, cap 0.75), its evidence's `model` being `<rule kind>:<embedding model ID>` (`phrase:siglip2-so400m-16-384-v1`); the other producers keep 0045's table. A phrase rule alone gives at most 0.55: unsure, never a suggestion. An example rule at 0.67 or more is a suggestion alone.
- **A producer is a model.** `merge.combine` keeps each producer's strongest piece; it keys that by producer and model, not producer alone, so PixAI and JoyTag on one photo count as two producers of rank 4, noisy-OR within the rank's cap of 0.8, and a phrase rule and an example rule of the classifier as two of rank 5. **Only the evidence of a model that holds a role now counts** (active, or pending during a switch; for the classifier, its embedding model): switching the tagger keeps the old model's evidence stored, so switching back costs nothing, but it stops counting, so two versions of one tagger never vote twice. A model no longer installed has no evidence (section 10).
- **`merge.Version` follows the trust.** `Rules.Version()` (`internal/merge/rules.go`) gains a short hash of the counted models with their trust, sorted by producer and model: a catalogue update that changes a trust, or a role that changes model, changes the version, and every file is merged again in the background, as a change of thresholds already does.
- **Medium competes, by a softmax.** The medium tags (one per file, 0013) are scored together: a file's probability for each medium is its share of one softmax over the media's logits. A phrase rule's logit is the model's own, `logit_scale` × the cosine to the medium's phrase + `logit_bias` (the bias, the same for every phrase, cancels among phrases). The probabilities add up to 1, so "photo 0.5 or more" means more likely than all the others together; a single sigmoid per medium would say 0.5 for several at once, or for none. A medium alone in the set has its own sigmoid. The softmax is written as evidence only for the medium it ranks first, at its probability; the merge's conflict rule does the rest (0044).
- **A taught medium stays in the softmax, its phrase adjusted by its examples.** Once a medium has an example rule, its logit is its phrase's logit plus the examples' (`Examples.Rivals`, `internal/classify/rivals.go`), so teaching adds to what the phrase says and never takes it away, and the share comes from the same softmax as every other medium's. The examples' part is fitted in that softmax: in the linear rule's training and in Platt scaling, each sample's logit is offset by the log-sum-exp of the other media's phrase logits less its own phrase logit, so Platt fits the medium's share against the others, on the phrases' scale, not its probability alone. And the background is not weak negatives for a medium: a broad medium is a large part of the library, and its own images as negatives pulled its calibration far down (photos taught by 20 confirms were given 0.13 to 0.2 and lost to sketch and pixel art; AI-generated taught by 20 confirms and 10 rejected illustrations was given 0.16 to 0.19 and lost to illustration at about 1). A background vector counts as a positive by the phrases' share of the medium on it and as a negative by the rest, together at the background's weight, so the fit starts from the phrase and keeps the library's share of the medium. **The phrase's weight is learned, a third Platt parameter.** A noisy description (one that says only part of what the medium is) would otherwise hold back what the owner's examples teach. Platt scaling fits A and B at each phrase weight W of 0.25, 0.5, 0.75, 1, 1.25, 1.5 and 2, the logit being A × score + B + W × the phrase's logit − the rivals' log-sum-exp, and the background's shares taken at W; it keeps the W whose fit best predicts the owner's examples (the positives, and the rejections with the background as weak negatives, each side weighing a half), 1 unless another does better. W is not fitted in the same likelihood as A and B: the background's shares come from the phrase, so they agree with it at any weight, and only the examples can tell what it is worth (fitting it jointly kept W within 0.12 of 1, helped little and lowered some recalls by 0.005; fitting the shares again at each new W drove it down, AI-generated taught by 20 and 10 falling to recall 0.825 from 0.995). Below a quarter the phrase no longer splits the background and the rule loses the library's share of the medium (photo with a noisy phrase fell to precision 0.64 at W = 0). The phrase is then folded into the rule (`weights = A × examples' weights + W × logit_scale × phrase`), one linear function stored and scored as any rule; a medium without a description has no phrase to fold or to split the background by, and is calibrated against the other media's phrases alone. The rivals are always the other media's phrases, also when they are taught: every taught medium is put on the phrases' scale, so taught media compare with each other as with phrase-ruled ones. The job embeds the media's descriptions in one call when it fits a taught medium.
- **The medium tags are seeded.** Migrations of `library.db` put the medium tags of 0013, each with a description that serves as its phrase, where no tag of kind medium has that name yet: `photo` ("a photograph"), `illustration` ("a digital illustration or painting"), `sketch` ("a rough pencil or ink sketch"), `3D render` ("a 3D rendered image"), `screenshot` ("a screenshot of a computer screen, an app or a game"), `pixel art` ("pixel art") and, in a migration of its own so that an existing library gets it, `AI-generated` ("an AI-generated image"). They are tags like any other: the owner renames, describes or deletes them, and a deleted one is not put back (each migration runs once). A seeded medium is due for the classifier at once.
- **A new medium shifts the others' shares.** A medium's phrase rule has no constants of its own: its scale and bias are the model's, and the softmax divides by whatever media there are. A medium added (seeded, or made by the owner with a description), or a medium's description changed, is due, and a medium due makes every medium scored again (they compete), so the shares are made again across all of them and the photo tagger's condition scores with them. A taught medium's rule is fitted against the media's phrases of the moment, so it is fitted again when it is due itself; a new rival's phrase reaches it then. `classtest` holds AI-generated as a look-alike of illustration (centres at 0.9) and the other media at their accuracy, and holds the taught media: photo by 5 or 20 confirms and AI-generated by 20 confirms and 10 rejected illustrations keep precision and recall 0.9 with every other medium at 0.9, a taught medium's mean share on its own images never falls by more than Platt's pulled-in targets (0.01), and with a phrase that cannot tell AI-generated from illustration at all, 20 confirms and 10 rejections reach recall 0.9 and precision 0.8, 50 and 20 reach 0.9. With a noisy phrase (of a centre at cosine 0.3 to photo's), photo taught by 20 confirms reaches recall 0.905 at precision 1 (0.82 with the phrase at weight 1); every other lesson keeps W = 1 and its numbers. A phrase at cosine 0.3 or 0.5 for AI-generated, against illustration's, is still beyond 20 confirms and 10 rejections (recall 0.03), reported only.
- **The scored mark**: for a tag a role's `when` names (`photo`), the classifier writes the file's score to `condition_scores` (section 10) for every file it scores, high or low, in the same pass; the routing of section 3 reads it. Other tags keep evidence only from 0.5.
- **Re-scoring**: a confirm or reject marks the tag due; the classifier refits it within a few seconds in the background, scores every vector, writes evidence for the files whose score crossed 0.5 either way, marking them for the merge, and updates the condition scores.
- **Writing in batches**: the classifier reads and writes the evidence of 256 files at a time, one transaction each (`EvidenceOf`, `RewriteEvidence`), and the describe backlog writes a batch's evidence in one transaction. The classifier holds its rules in memory and reads them again only when a rule was written since: its writes mark the area `rules` (0051 §1), and it compares the library's `LastMarked(rules)` with the one it read them at. A deleted tag takes its rule with it without that mark, so the rules held are used only for the tags that exist.

**Where the rules live**: two new tables in `library.db` (section 10): `classifier_rules` and `classifier_due`.

**Tags with a description, against 0036.** A tag's description gives it a phrase rule here, scored in the background as producer `classifier`. 0036's two steps are kept apart from it: in phase 4, **"Find images for this tag"** is step 1 only, a ranked list in a tab (find similar from the description's vector, section 5, each file shown with the model's own estimate, the sigmoid of scale × cosine + bias, as a sentence of board 73 is; or by the tag's rule once it has one), written nowhere; a medium is ranked by its share of the media's softmax, the probability its evidence and condition score are written at, not by its rule's own probability, which gives a close medium's images nearly 1 too; **"Suggest tags"** on files or a folder puts them at the front of the classifier's scoring, so their suggestions are the classifier's phrase and example rules. The producer `matcher` is only step 2, Qwen's check, in phase 5. So a description never makes two kinds of evidence for the same thing.

### 9. Text search by description is not in phase 4

The owner's answer: searching the library by a sentence comes later, in phase 4d, locally through SigLIP 2's text half, with no model server ([0055](0055-find-similar-from-anywhere.md)); it is the key `like:` and the meaning sources of [0059](0059-model-contracts-and-search-by-meaning.md). Phase 4 builds no search syntax and no screen for it; the search line of [0045](0045-phase-3-merge-review-and-search.md) does not change.

SigLIP 2's text half is still built in phase 4: the classifier's rules from descriptions and category phrases (section 8) and "Find images for this tag" ([0036](0036-tags-with-a-description-matched-on-demand.md)) embed text, through the tokenizer of section 2.

### 10. The schema

**`library.db`**, new migrations (each an up and down pair; `memlib` and `libtest` in step):

```sql
CREATE TABLE classifier_rules (
    tag_id     INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    model_id   TEXT    NOT NULL,   -- the embedding model; no foreign key: rules outlive a removed model's row until dropped
    kind       TEXT    NOT NULL,   -- 'phrase', 'centroid' or 'linear'
    weights    BLOB    NOT NULL,   -- float32, little endian, dim long
    bias       REAL    NOT NULL DEFAULT 0,
    calib_a    REAL    NOT NULL DEFAULT 1,
    calib_b    REAL    NOT NULL DEFAULT 0,
    positives  INTEGER NOT NULL DEFAULT 0,
    negatives  INTEGER NOT NULL DEFAULT 0,
    version    INTEGER NOT NULL,   -- the fitting code's version; another makes every rule due
    fitted_at  INTEGER NOT NULL,
    PRIMARY KEY (tag_id, model_id)
) STRICT;

CREATE TABLE classifier_due (
    tag_id INTEGER PRIMARY KEY REFERENCES tags (id) ON DELETE CASCADE,
    seq    INTEGER NOT NULL        -- as merge_due: a mark made during a fit keeps the tag due
) STRICT;

CREATE TABLE role_rules (
    dir_id INTEGER NOT NULL REFERENCES dirs (id) ON DELETE CASCADE,
    role   TEXT    NOT NULL,   -- 'tagger:image:photo'
    mode   TEXT    NOT NULL,   -- 'always' or 'never'; no row: as the condition finds
    PRIMARY KEY (dir_id, role)
) STRICT;

CREATE TABLE lookalike_dismissed (
    file_id   INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    anchor_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    PRIMARY KEY (file_id, anchor_id)
) STRICT;

-- The classifier's score of a file for a tag a role's `when` names, high or
-- low: no row is "not scored yet" (section 3).
CREATE TABLE condition_scores (
    file_id  INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    tag_id   INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    model_id TEXT    NOT NULL,   -- the embedding model
    score    REAL    NOT NULL,
    PRIMARY KEY (file_id, tag_id, model_id)
) STRICT, WITHOUT ROWID;

-- How many files the taggers give a name's key at 0.5 or more: the 20-file
-- gate of New names, counted by the census (section 3).
CREATE TABLE name_census (
    key        TEXT    PRIMARY KEY, -- tagkey.Alias of the name
    files      INTEGER NOT NULL,
    counted_at INTEGER NOT NULL
) STRICT, WITHOUT ROWID;

-- A model's state, licence acceptance, download progress and labels.
ALTER TABLE models ADD COLUMN state TEXT NOT NULL DEFAULT 'ready';
    -- 'downloading', 'paused', 'checking', 'ready', 'failed_check', 'failed', 'disabled'
ALTER TABLE models ADD COLUMN state_detail     TEXT    NOT NULL DEFAULT ''; -- a code: the worst cosine, a hash that differs
ALTER TABLE models ADD COLUMN queued_at        INTEGER NOT NULL DEFAULT 0;  -- a queued download's place: Unix ms when queued, 0 first
ALTER TABLE models ADD COLUMN licence_sha256   TEXT    NOT NULL DEFAULT '';
ALTER TABLE models ADD COLUMN licence_accepted INTEGER NOT NULL DEFAULT 0;  -- when, Unix nanoseconds as every time here; 0 not accepted
ALTER TABLE models ADD COLUMN bytes_done       INTEGER NOT NULL DEFAULT 0;
ALTER TABLE models ADD COLUMN bytes_total      INTEGER NOT NULL DEFAULT 0;
ALTER TABLE models ADD COLUMN crashes          INTEGER NOT NULL DEFAULT 0;  -- worker exits during its load_model or its work
ALTER TABLE models ADD COLUMN labels           TEXT    NOT NULL DEFAULT '[]'; -- JSON: [[name, ns, [series...]], ...] in output order

-- A model's evidence, for its progress, its removal and the backlog's filler.
CREATE INDEX evidence_model ON evidence (model, producer, file_id);

-- The order of one file's jobs of a kind (section 17): the embedding 0, the taggers in role order.
ALTER TABLE jobs ADD COLUMN rank_in_file INTEGER NOT NULL DEFAULT 0;
-- jobs_order gains file_id DESC and rank_in_file after file_created, so a file's jobs are taken together.
```

A row is written when a download is accepted (`queued`), not when it ends: the row is what holds the queue's place, the progress and the acceptance. The runtime pack has a row of the same table with the role `runtime`, so its download, acceptance and state are the same code.

- Triggers on `file_tags` (a confirm or reject) and on `tags.description` mark `classifier_due`, as `search_due` is marked (0045).
- **The medium tags are seeded** by the schema's baseline (section 8): the first six and `AI-generated`.
- `role_rules`: a folder's rule for a conditional role (section 3), the nearest folder's rule counting. A role's `when` itself is in the installed manifest, not a column.
- `lookalike_dismissed`: "Not alike" on a group stores each member with the group's medoid as anchor; "Take out" stores one file. A rebuilt group whose medoid and most members were dismissed together stays hidden. File IDs, not vectors, so a model change keeps the answers.
- **Undo and the export** ([0046](0046-phase-3b-views-undo-export-and-update-path.md)) cover the owner's answers here, as they cover `duplicate_answers`: `role_rules` and `lookalike_dismissed` get the undo triggers, so a folder's rule, "Not alike" and "Take out" are each one step; the export writes a `roleRule` line (role, mode, the folder as a root and a path) and, in a file's line, its look-alike answers by the anchor's MD5, as duplicate answers are written; the store's `ExportIDs` counts each anchor an exported file's answer names, so the anchor has its line, the plan's count included. A reader ignores a line kind it does not know, so these lines raise no version; the export's version 2 is a character's series as a list ([0049](0049-tag-identity-aliases-and-relations.md) §11). Not covered, as they are made again from what is: `classifier_rules`, `classifier_due`, `condition_scores`, `name_census`, `name_kinds`, the models and their state.
- Settings rows: `models.folder`, the governor's values (section 12), the tagger's thresholds, the catalogue's version (section 16).

**`models` and `model_roles` store methods**, in `sqlitelib`, `memlib` and `libtest`: `PutModel` (the manifest as installed, with its labels), `Models`, `Model(id)`, `SetModelState(id, state, detail)`, `SetDownload(id, done, total)`, `AcceptLicence(id, sha256, at)`, `CountCrash(id)`, `DeleteModel` (the row and, in the same transaction, every evidence row of that model; its files are section 4's business), `Roles`, `SetActive(role, id)`, `SetPending(role, id)`, `PromotePending(role)` (the switch of 0014, one transaction). **A role carries the file kind it serves**, and a slot for a conditional tagger: `contracts.RoleEmbedderImage` (`embedder:image`), `RoleTaggerImage` (`tagger:image`) and `RoleTaggerImagePhoto` (`tagger:image:photo`) in phase 4, the only spelling, so a tagger for video or audio later is another row (section 15). `model_roles.role` is free text and holds nothing yet, so the roles need no schema change; the models' state does (above).

**Evidence store methods**: `DeleteEvidence(file, producer, model)` removes that model's evidence of a file, every view and kind, and marks the file for the merge: a file that no longer matches a role's condition loses that tagger's evidence through it (section 3); `FilesWithEvidence(producer, model, files)` says which of the files hold a model's evidence, so only those are looked at. `PutEvidence` marks the file for the merge for every row except an embedding's marker (`kind` `embedding`), which changes no tag; a batch of 16 embeddings then marks nothing.

**No column is needed for other kinds**: `evidence` and `vectors` are keyed by view (kind, index, time), producer and model already ([0015](0015-extractors-and-describers.md), [0031](0031-stores-for-thumbnails-and-vectors.md)), and a model's kinds, inputs, vocabulary and trust are in its manifest, the JSON of `models.manifest`. **Jobs are not keyed by view, and need not be**: a job is one model on one file (`UNIQUE (file_id, kind, producer, model, arg)`), and runs every view the extractor makes, in one batch or several; a file's views fail or succeed together, since they come from one read of one file. A video's frames later are one job, not one per frame.

**`vectors.db`**, new migrations (`sqlitevec`, `vectors.Memory` and `vectest` in step):

```sql
-- the page size and incremental vacuum: options of sqlitedb, not a migration (section 6)
CREATE TABLE cells (
    model_id TEXT    NOT NULL,
    cell     INTEGER NOT NULL,
    centre   BLOB    NOT NULL,     -- half precision
    PRIMARY KEY (model_id, cell)
) STRICT;

CREATE TABLE neighbours (
    model_id TEXT    NOT NULL,
    file_id  INTEGER NOT NULL,
    cell     INTEGER NOT NULL,
    list     BLOB    NOT NULL,     -- 10 × (file ID int64, similarity half)
    PRIMARY KEY (model_id, file_id)
) STRICT;

CREATE TABLE lookalike_groups (
    model_id TEXT    NOT NULL,
    file_id  INTEGER NOT NULL,
    group_id INTEGER NOT NULL,     -- the medoid's file ID: a group needs no table of its own
    alike    REAL    NOT NULL DEFAULT 0,  -- the group's mean cosine to its medoid, on each of its rows
    tau      REAL    NOT NULL DEFAULT 0,  -- the τ the group was made at, on each of its rows
    PRIMARY KEY (model_id, file_id)
) STRICT;
CREATE INDEX lookalike_groups_group ON lookalike_groups (model_id, group_id, file_id);  -- a group's members in order, from the index
```

New `VectorStore` methods: `GetVectors(model, files)` (a selection's mean, a rule's examples), `PutCells`, `Cells`, `PutNeighbours`, `EachNeighbours`, `NeighboursOf(model, files)` (the lists of one group), `ReplaceGroups`, `Groups` (paged, largest first, with size and medoid), `GroupOf(file)` (with its members), and `DeleteModelData(model)` (every table, 5,000 rows a step), which takes the place of `DeleteVectors`; `DeleteFileVectors` reaches the new tables. For the repair and the sweep: `Models`, `FilesOf(model, after, limit)`, and `FileIDs`, `Space` and `Compact` as `ThumbStore` has them. `vectors.Loader` holds the active model's vectors in memory as halves, read with `EachVector` on first use; the shell lets them go when it closes the hidden window's webview (section 5).

### 11. Licences shown in the app

**In the manifest**, for every model and for the runtime pack, per file group: the licence's SPDX ID (or `LicenseRef-<name>` for one without), a plain line on what it allows (a message key), the source (repository and commit), the address of the source's page (`card_url`), the licence's own page (`licence_url`: a standard licence's page at its steward or SPDX, `https://www.apache.org/licenses/LICENSE-2.0` for Apache-2.0; for a licence of the model's own, its file in the repository at the pinned commit), and the licence text: as a file downloaded beside the model with its SHA-256, or its address with its SHA-256 when the repository holds none.

**What each entry tells a person**, beside its licences (catalogue format 2):

- `about`: one to three plain English sentences, sentence case, on one line: what the model is and what it is good at (trained on anime and illustration or on photographs, its tag vocabulary with characters and series, similarity across pictures and phrases), and its rough speed class beside the other choices. Numbers the entry holds elsewhere (`vram_mb`, the sizes) are not repeated, and nothing is in it that the model's card or files do not state. The UI shows the message `models.about.<ID>` when its language has one, and this text otherwise, so a model a fetched catalogue adds is described before the app's texts know it; the English catalogue holds the built-in entries' texts as they are in `catalogue.json`, for a translation to follow.
- `homepage`: the model card's page (for the pack, ONNX Runtime's site). The licences' `card_url` stays the page of each part's source, as the pack's parts come from three places.
- `manual`: how its files are got by hand, in a sentence or two particular to the entry (whose export each file is, a folder to keep in the names). Where each file goes is not written in it: it follows from the entry (`CatalogueEntry.Place`): a model's file at `models/<ID>/<name>` in the models folder, an archive of the pack whole at `runtime/<version>/download/<name>`. Settings › Models shows it as the catalogue has it, in each model's "Where the files come from" (boards 87, 217), with each file's repository and commit or host, size and SHA-256 with Copy, the folder, Show in Explorer (the folder made first) and Copy the addresses (each file's address, SHA-256 and size as text).

**Files got by hand are noticed** (board 87): when the screen is read (the tab opens, a model changes, Check for new models ends) the manager looks at each entry not installed by the size of its files only, a stat each, and the API's model says which are in place (none, some, all) and names a file of another size in its place, in the way. All in place: the row says Files in place and offers Accept, which shows the licences and installs without the network: the download takes each file whole after hashing it, fetches nothing, and its state's detail (`in_place`) lets the row say so. Some: Accept and download fetches only the rest. A file in the way is never replaced: the row offers Show in Explorer. Nothing is hashed before Accept.

All four are required: an entry without them, built in or fetched, is left out (`describedValid`). `about` and `manual` end a sentence and stay under a length; the pages are `https` addresses on any host, as the app only shows them. **`docs/models.md`** is written from the built-in catalogue by `cmd/modeldocs` (`wails3 task models:docs`, run by the build): each model by purpose, with its description, roles, memory, download size, files with their places, addresses and SHA-256, licences with their plain lines (from the English texts), pages and sources, and how to get its files by hand; a test fails when the page differs.

**On Settings › Models** each model's row shows what it is (`about`), its licence's name and plain line, **Licence**, which opens `licence_url` in the browser, and **Model card**, which opens `homepage`; for the pack's parts, each part's `card_url`. Only `https` pages are opened, through the app's one way of opening a web address. **Before a download**, the accept dialog shows each licence part with its plain line, its source and "Read the licence" with the full text. **"Accept and download"** (or **"Accept"** for files in place) starts it; the owner's acceptance is stored with the installed manifest (the licence's SHA-256 and the time). A new version of a model with a different licence text asks again.

**The runtime pack** is shown and accepted the same way, with three parts:

| Part                                                                      | Licence                                                                                                                                                      | Where it comes from                                                                                             |
|---------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------|
| ONNX Runtime with its CUDA provider                                       | MIT, with its `ThirdPartyNotices.txt`                                                                                                                        | Microsoft's NuGet package `Microsoft.ML.OnnxRuntime.Gpu.Windows`, as [build.md](../build.md) plans (section 16) |
| CUDA runtime libraries (cudart, cuBLAS, cuFFT as ONNX Runtime needs them) | NVIDIA CUDA Toolkit EULA: proprietary; the files listed in its Attachment A may be shipped only in binary form with an application, with its terms passed on | NVIDIA's own redistributable archives, fetched by the owner's machine                                           |
| cuDNN 9                                                                   | NVIDIA cuDNN Software License Agreement: proprietary, with similar terms                                                                                     | The same                                                                                                        |

We do not host or ship NVIDIA's files: the app fetches them from NVIDIA onto the owner's machine, after the owner has read and accepted their licences. The texts are the ones inside the pinned archives: the app holds a copy of each (`internal/models/licences`), checked by SHA-256, and shows it before the download; the archive's own is kept in the pack's folder. NVIDIA's web pages carry the newest terms, which can differ from a pinned archive's.

Read on 2026-12-17: both licences let an application distribute these files (Attachment A of the CUDA EULA names `cublas.dll` and `cublasLt.dll`; the cuDNN supplement, the runtime `.dll` files), when the application does materially more than they do, only it uses them, and its terms agree with NVIDIA's. Neither says anything of an application that downloads them for its user. The app stays with the download: the files come from NVIDIA, the app is free, and its MIT licence does not cover them. They are read again when the pin moves.

**Afterwards, in About › Licences** (board 17), a new section **"Downloaded models and runtime"** under the existing ones, in the same rows: name, version, licence, a row that opens the full text. It lists what is installed, read from each model's folder and the pack's folder, so it shows offline; a line above it says these were downloaded by the owner and are not part of the app. `internal/notices` (the shipped components, generated at build time) does not change; the new section comes from the model manager. A folder that is missing shows its rows with "The models folder is not there".

**`THIRD-PARTY-NOTICES.md`** lists what a build ships. Downloads are not shipped, so it keeps one section, "Downloaded on the owner's request, not shipped", with ONNX Runtime, CUDA and cuDNN, and one row per catalogue model (licence, source), saying that the app shows each licence before download and in About. `go-sentencepiece` and `google.golang.org/protobuf` are shipped and get rows in its compiled-into-the-app table, and in `docs/build.md`, in the change that adds them.

**A licence that is non-commercial, copyleft or unclear:**

- **Not in the default catalogue.** The catalogue is what the app offers in one click; it lists only licences that let the owner use the model for anything, without terms passed on to what it produces: Apache-2.0, MIT, BSD, and the like. So Camie (GPL-3.0; whether the GPL reaches weights is unsettled, and the code that loads it would be ours), Z3D ("other" with no terms), and any CC-BY-NC model stay out.
- **If the owner adds one by hand later** (a manifest entry, [0014](0014-model-management.md)'s "maybe later"), the manager shows a note on it in the warning colour: "Non-commercial licence" or "Licence not clear", with the link, and asks for the acceptance as for any other.

New downloads for the notices:

| Download                                             | Licence           | Source                                                                    |
|------------------------------------------------------|-------------------|---------------------------------------------------------------------------|
| SigLIP 2 so400m/16-384, fp16 ONNX, `tokenizer.model` | Apache-2.0        | `google/siglip2-so400m-patch16-384`; ONNX by `onnx-community`             |
| SigLIP 2 base/16-384 (the light choice)              | Apache-2.0        | `google/siglip2-base-patch16-384`; `onnx-community`                       |
| PixAI tagger v0.9, ONNX                              | Apache-2.0        | `pixai-labs/pixai-tagger-v0.9`; ONNX by `deepghs`                         |
| WD EVA02-Large tagger v3                             | Apache-2.0        | `SmilingWolf/wd-eva02-large-tagger-v3`                                    |
| JoyTag, ONNX and its tag list                        | Apache-2.0        | `fancyfeast/joytag`; code `fpgaminer/joytag`                              |
| ONNX Runtime GPU                                     | MIT               | `Microsoft.ML.OnnxRuntime.Gpu.Windows` on NuGet (`microsoft/onnxruntime`) |
| CUDA runtime, cuDNN 9                                | NVIDIA's licences | NVIDIA's redistributable archives                                         |

NVML (section 12) is part of NVIDIA's driver, already on the machine; it is called, not shipped or downloaded.

### 12. The pause rules

**Per class of work, not one hold.** The governor of phase 1a holds all background work at once (`internal/app/feature/governor/governor.go`, one `hold` for the backlog). Phase 4 makes it answer per class, as 0021 already describes and `contracts.Governor.Allow(class)` already asks:

| Signal                                               | Light (thumbnail backlog, listing, origin) | Heavy (models: tag, embed, classify, groups) |
|------------------------------------------------------|--------------------------------------------|----------------------------------------------|
| A full-screen program, on battery (phase 1a)         | Held                                       | Held                                         |
| Others' GPU use, a listed program, outside set hours | Runs                                       | Held                                         |
| "Pause for an hour"                                  | Held                                       | Held                                         |
| "Run now"                                            | Runs                                       | Runs, unless full screen or battery          |

So a game that uses the card but is not full screen holds the models and leaves the thumbnails alone; what is on screen always runs (0021).

**One reading of the card.** `contracts.Activity` loses `GPUUtil` and `GPUMemFreeMB`, which nothing fills; `contracts.Platform` gains one method, `GPUUsage(own []int) (GPUUsage, error)`, in `internal/platform/windows`, with `internal/platform`'s `other.go` and the fake (`platformtest`) saying "not available". `GPUUsage` holds: `OthersPct` and `OthersEncPct` (use by every process not in `own`, or -1 when not known), `OthersMemMB` (others' dedicated memory, from the counters below, or -1), `WholePct` (the whole card), `MemFreeMB` and `MemTotalMB`, and `Source` (`nvml`, `counters` or `whole`: where the per-process numbers came from). It is read every 2 seconds, from these, in order:

| Source                                                                                                      | Calls                                                                                                                                                                                                                                             | Used for                                                                   |
|-------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------|
| NVML (`nvml.dll`, installed with the driver), loaded at run time with `golang.org/x/sys/windows` and no cgo | `nvmlDeviceGetProcessUtilization` (samples since the last read: `smUtil`, `encUtil`, `decUtil` per process; works on the GeForce card under WDDM, as the phase 4 spike found); `nvmlDeviceGetMemoryInfo`; `nvmlDeviceGetUtilizationRates` | Others' use per process; memory free before a `load_model`; the whole card |
| Windows' GPU counters, when NVML gives no per-process samples (common on consumer cards under WDDM)         | The performance counters `\GPU Engine(*)\Utilization Percentage` through PDH; each instance name holds `pid_<n>` and the engine type (`3D`, `Compute`, `VideoEncode`)                                                                             | Others' use per process, summed over engines per process                   |
| The whole card, when neither gives per-process numbers                                                      | `nvmlDeviceGetUtilizationRates`                                                                                                                                                                                                                   | Below                                                                      |

**Memory per process** is not given by NVML under WDDM ("not available" for every process, as the phase 4 spike found), so it comes from Windows' counters only: `\GPU Process Memory(*)\Dedicated Usage`, read in the same PDH query as the engines through `pdh.dll` (`PdhOpenQuery`, `PdhAddEnglishCounterW`, `PdhCollectQueryData`, `PdhGetFormattedCounterArrayW`), a `LazyDLL` in `internal/platform/windows` with no cgo, filling `OthersMemMB`. A sample made invalid by a process that ended between listing and reading is skipped. The engine counters also give the `cuda` engine apart from `3d`, which NVML does not; where both work, NVML's use and the counters' memory are read together.

**Our own processes** (`own`) are the app, the worker, and the app's WebView2 processes: the browser process and its children that WebView2 starts for the window (`msedgewebview2.exe`), found as descendants of the app's process through `Platform.ChildProcesses(pid)` once a minute. Without them the window's own drawing would count as another program's use and hold the work while the owner scrolls.

**The whole card while our worker is busy** cannot tell our use from others'. With only that source: while the worker runs model work, the reading is not used, and the governor keeps its last decision; every 2 minutes it holds model work for 10 seconds (between batches) and reads the whole card while the worker is idle; 15 % or more then is others' use. With NVML's or the counters' per-process numbers this gap is not needed.

**Starting thresholds**, to be measured on the owner's machine only when the owner asks ([0039](0039-measuring-performance-on-request.md)):

- **Hold heavy work** when others' GPU use averages 15 % or more over 10 seconds, or their encoder use 10 % or more.
- **Resume** after others' use stays under 5 % for 2 minutes (the quiet period of 0021).
- **A model loads** only when the free memory is at least its manifest's estimate plus 1 GB; otherwise its jobs wait and the pill says why.
- **The card is freed at once.** When heavy work is held for a full-screen program, others' GPU use, a listed program or the hours, the app does not wait: once the batch in flight has finished (a second or two), it unloads every model and restarts the worker without the runtime, which ends the CUDA context and its memory too (an `unload_model` alone leaves the context, about 300 to 500 MB). Thumbnails pause for about a second. When the hold ends, the models load again on the first heavy job, a few seconds each. This is what "without a dropped frame in a game" needs; holding the memory for 10 minutes would leave a game short of it.
- **A full-screen program and battery** stay as built in phase 1a, per class as above.

**The program list** starts empty: launchers such as Steam run all day in the tray, so a list with them would hold the work for ever. Settings › Background work has "Add a program", which offers the programs running now by name (`Platform.RunningPrograms`), and a field for a name, matched in any case with or without `.exe`. A listed program holds heavy work while it runs.

**Set hours**: off by default; when on, 01:00 to 07:00 to begin with, the owner's to change. They are the mode `scheduled` of the setting `backgroundRules` (`auto`, `scheduled`, `manual`: `api.BackgroundAuto`, `BackgroundScheduled` and `BackgroundManual`), which also holds the hours and the program list; `manual` is "Only when I say", heavy work only after "Run now". It is also **the models' one pause** (board 135): the Queue's "Pause the models" (and the same button in Images for a tag's strip) stores `manual` with the mode before it (`backgroundRules.before`), and "Resume the models" puts that one back, `auto` when there was none; the background state lists the models' kind (`describe`) as paused while the mode is `manual`, however it was set, so the Queue, the status pill and Settings say the same; a pause of `describe` kept in `background.ownerPause` by an earlier version becomes `manual` at the start. The other owner-set pause is Pause all, of all work, for an hour or until resumed ([0021](0021-activity-aware-background-work.md)); the other cards' pauses stay theirs. Outside them, heavy work waits; a full-screen program still holds it inside them.

**"Run now"** in the status pill ignores the GPU, the program list and the hours (not a full-screen program, not battery) until the queue is empty or for 2 hours, whichever is first. **"Pause for an hour"** holds all background work for an hour.

### 13. The worker's protocol, version 2

The methods are in [protocol.md](../design/protocol.md), with its JSON Schema and golden transcripts (work package 1). Renaming `embed_image` and `embed_text` to `embed`, and moving `tag`'s `path` into `input`, is a change an older peer would misread, so under protocol.md's own rule **the protocol is version 2**; `contracts.ProtocolVersion` and the worker's `protocol.version` are 2, and the goldens say so. No side had answered a model method, so nothing else breaks. The goldens hold `embed` with both input kinds and both encodings, `tag` with thresholds per namespace, an input kind and a tensor type the worker does not read, and the version 2 `load_model`; batches are invisible on the wire (one request, one item), so no transcript shows them.

- **The input carries its kind.** `tag` and one method **`embed`** take `input`: an object with `kind` and that kind's fields, `{"kind": "image", "path": ...}` or `{"kind": "tokens", "ids": [...]}` in phase 4. A later kind is a new `kind` value with its own fields (an audio clip: `path`, `start_ms`, `end_ms`; raw bytes: `path`, `offset`, `length`), which the worker answers with `unsupported` until it has that pre-processing. Video needs none: its frames are image inputs the extractor wrote. `load_model` takes `inputs`, the kinds the model reads, and `preprocess` is one object per input kind. The Go wire types are `contracts.EmbedParams`, `EmbedReply`, `TagParams`, `TagReply` and `InputParams`; `TagResult` and `EmbedResult` are the Go interfaces' results (section 15), not wire types.
- **`load_model`** takes `max_batch` (default 16; 1 runs one at a time) and `batch_wait_ms` (default 10): the inference thread runs a batch when it is full or the oldest request has waited that long. The family `danbooru-tagger` replaces `wd-tagger` (the old name stays accepted); `preprocess.image` gains `interp` (`bilinear` or `bicubic`), `pad_rgb` (the padding and transparency colour, white by default) and `scale`. `image_output` and `text_output` name the output tensors (`pooler_output` for SigLIP 2). `activation` (`none` by default, or `sigmoid`) is applied to a tagger's output, for a file that gives logits (JoyTag). `tokenizer_file` is gone: the worker never tokenizes.
- **The worker reads the model file**: each input's element type (`float` or `float16`; it writes the tensor in that type, so an fp16 export needs no flag) and whether the batch dimension can vary (a fixed 1 runs one at a time whatever `max_batch` says). A type it cannot write, or a fixed size other than 1 or the input's `size`, is `unsupported`, naming the input.
- **The text half loads apart from the image half.** `load_model` opens `image_file`; `text_file` is opened on the first `tokens` input and closed after 5 minutes without one. SigLIP 2's text model is 1.42 GB at fp16, and phase 4 embeds a few hundred texts (descriptions, phrases), so it is not held through a night of image work. A text input waits the 2 to 4 seconds of the first load.
- **`embed`** takes `encoding`: `"f32"` (the default, a JSON array) or `"f16"`, which returns `vector_f16`, base64 of the half-precision vector exactly as `vectors.db` stores it (`internal/vectors.Encode`): 3 KB a vector instead of about 12 KB of JSON, and no second rounding.
- **`tag`** takes `thresholds`, per `ns` (`{"general": 0.25, "character": 0.5}`), beside `threshold`, which stays the floor for any `ns` not named. Results carry `ns` as the labels file gives it.
- **One decode for several models, with a limit in bytes**: when the worker decodes an image for one model, it makes the resized input of every loaded image model at once (the 8-bit pixels after resizing and padding, before normalisation: 442 KB at 384, 602 KB at 448) and keeps them, keyed by path, size, modified time and the pre-processing, for 10 seconds and **at most 96 MB in all**, the oldest dropped first. A `tag` right after an `embed` of the same file reuses them; the app sends the two back to back. Decoded originals are never kept: a 6000 by 8000 photo is 144 MB alone.
- **In flight**: model requests get their own allowance of 32 (two batches of 16) beside the 8 of thumbnails, in `internal/worker`'s client, so the backlog can fill batches without slowing what is on screen.
- **A sticky CUDA error** (an illegal address, a launch failure: the CUDA context cannot be used again) fails its requests with `internal`, then the worker logs it and exits with code 3; the supervisor restarts it and replays. Without this, every later request would fail on a dead context while the worker looked alive.
- **Deadlines** stay: a batch wait is milliseconds inside the 60 seconds. A `tokens` input has `load_model`'s 5 minutes instead (`worker.Client.embedDeadline`): it may first open the text half, which under a card busy with the backlog took over a minute, and a slow open is never taken for a hang that restarts the worker. Search by a sentence and "Find images for this tag" both embed text through it.
- **Loading the pack** as the phase 4 spike found to work: `SetDefaultDllDirectories(LOAD_LIBRARY_SEARCH_DEFAULT_DIRS)`, `AddDllDirectory(<pack folder>)`, then `LoadLibraryExW(<pack folder>\onnxruntime.dll, LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR | LOAD_LIBRARY_SEARCH_DEFAULT_DIRS)` by full path (System32 has an `onnxruntime.dll` of Windows' own) and `GetProcAddress("OrtGetApiBase")`; nothing is linked at build time. Any other way loses cuDNN's sub-libraries. The search path is process-wide afterwards, and libvips is loaded before it. ONNX Runtime logs through `CreateEnvWithCustomLogger` into the worker's log.
- **Session options** for every model: the CUDA provider with `device_id`, `cudnn_conv_algo_search` `HEURISTIC`, `use_tf32` 0, `arena_extend_strategy` `kSameAsRequested` and `gpu_mem_limit` from `load_model`. TF32 moves JoyTag's scores by up to 0.078, across its 0.4 threshold, and PixAI's by 0.003; off, both are within 1e-4 of the CPU. The default arena reserves 6.4 GB for PixAI's 3.7 GB at batch 16; `kSameAsRequested` 4.0 GB ([measured](../measured-targets.md#models-on-the-card)). The cost of TF32 off is not measured (0039).
- **A warm-up in `load_model`**: one batch of 1 on a zero input before the reply, since cuDNN is loaded at the first run, not at session creation; a pack that is broken fails `load_model`, not the first file.
- **No silent fallback, checked by the provider**: ONNX Runtime's `disable_cpu_ep_fallback` refuses all three models, as it puts shape arithmetic on the CPU on purpose (3 to 512 nodes per model). So the rule is: appending the CUDA provider must succeed, or `load_model` fails with `runtime_missing` and nothing is retried on the CPU; the node placement is written to the worker's log once per model at verbose level.

**The supervisor** (`internal/worker/supervisor.go`; 0005). Today three exits within a minute stop the worker for good, thumbnails and all. Phase 4 counts exits by what caused them:

- **Replay after a restart**: the supervisor keeps the last successful `load_runtime` and every loaded model's `load_model` params, in order. After any start, a crash or the start after a rest (0040), it sends `hello`, `load_runtime`, then each `load_model`, before handing out model work; thumbnails flow as soon as `hello` has answered.
- **The first load at the app's start**: no `load_runtime` has come yet, so the supervisor asks the model manager for the pack installed and ready (`SetPackSource`, the manager's `RuntimeParams`), checks its files, and loads it before the first `load_model`; from then on it keeps it as above. Without a ready pack a model load answers `runtime_missing`.
- **An exit while a `load_model` is in flight** (first load or replay) counts against that model (`models.crashes`), not against the worker: after three, that model alone is `disabled`, not replayed, its jobs held, and the manager says so with "Try again". The other models and the thumbnails go on.
- **An exit while model requests are in flight** counts against the model of the batch, as the queue's culprit rule already does for files (0005): the batch's files re-run one at a time, and a model whose single-file requests keep killing the worker reaches three and is disabled alone.
- **Three other exits within a minute while the runtime is loaded** start the worker without the runtime: thumbnails go on and model work is held. The runtime may load again with the first model work after a rest of 15 minutes, doubled at each giving up to 4 hours, or at once when the owner chooses "Start again", which sets the rest back to 15 minutes. The worker's state says until when (`WorkerState.RuntimeUntil`, Unix ms) and how long the next rest would be (`RuntimeNext`); the status bar's image engine segment says "model work rests until 14:35" on every tab, the Queue a warn banner with Start again as its only button, the image engine's facts and each model of the engine, in the Queue and on Models, say Waiting with the time (board 184). Only three quick exits **without** the runtime stop the worker for good, as today, since then thumbnails themselves cannot run.
- **Exits the app asks for** (freeing the card, section 12; moving the models folder, section 4; a restart for a new pack) are not counted.
- **`IdleAfter`** (0040: the worker closed after a rest with nothing to do) does not close a worker that holds models. The governor unloads models when it holds heavy work (section 12) and when no model job has run for 5 minutes; only a worker with no model loaded is closed when idle, and the next request starts it again.

### 14. The screens the boards must draw

Existing boards to change and new ones (45 on), each from design-system components, agreed before UI code:

1. **Models** (board 9, redrawn): the catalogue per role (embedder, tagger), each model with its size, memory, licence line and "Read the licence"; "Accept and download" with progress, pause and resume; each state of section 16 (checking, failed check, failed, disabled after crashes, with "Try again"); active and pending, the re-embed's progress; remove. A non-commercial or unclear licence's note.
2. **The models folder**: Settings › Models with the folder (next to the app by default), its free space, "Change", the states "not there", "full" and "cannot be written" (with the choice of a folder), and the move's progress and outcome (old copies in the bin, or left and listed).
3. **The GPU pack**: what it is, its three licences to accept, the download, a version that does not match, and the states without it: no NVIDIA card, a card older than CUDA 13 supports, a driver older than R580, each with its reason and model features off (no CPU fallback, section 16).
4. **Find similar** (board 25, redrawn): the results tab from one file and from a selection, with similarity, scope and "Loading the image index".
5. **Look-alike groups** (board 11, redrawn): the groups as a tab like Duplicates, each with its count and preview, "Tighter" and "Looser", open, select all, tag all, "Not alike", "Take out"; the progress while cells are made.
6. **Pause settings** (board 7's Background work, and board 6's queue): the modes, the GPU reading live with where it comes from, the program list with "Add a program", set hours; "Run now" and "Pause for an hour" in the status pill and its reasons ("Another program is using the graphics card").
7. **Review's new suggestions** (board 4 and the viewer's panel, board 39): the producers tagger and classifier in "Found from" ("PixAI v0.9 read raiden_shogun", "Your examples: 12 confirmed, 3 rejected", "Description"); New names from the tagger with their series proposed; the 20-file gate's note. **A source has one number** (board 60, round C): the score the merge took from it, after the tagger's trust or the rule's calibration (`Evidence.score`), on its chip, in its Why line and in its tooltip; the model's own reading (`Evidence.raw`) shows only in Why, on a line "Model's own reading" of its own under that source. **A model has two names**: its catalogue entry's `name` and `short_name` ("SigLIP 2", "SigLIP 2 base", "PixAI v0.9", "WD EVA02", "JoyTag"), sent as `Model.shortName` (the name when the entry has none). The short name is used where a model says where something came from: the source chips, Found from's lines and button, the Why lines; the whole name where the model itself is the subject (Settings › Models, the Queue, Taggers on this file, Made with on the look-alikes) and in every tooltip. Both are the catalogue's data, not interface text.
8. **Tags with a description** (board 27): "Suggest tags" and "Find images for this tag" on embeddings alone, as 0036 places in phase 4.
9. **The tag manager** (board 38): per tag, how it is scored (not scored, from its description, from N examples) and "Find images for this tag".
10. **About › Licences** (board 17): the section "Downloaded models and runtime".
11. **The comparison of taggers**: when allowed, its progress and its report per kind.
12. **The photo tagger's rule**: in a folder's menu, "Photo tagger: as found, always, never"; in the viewer's panel, "Taggers on this file", a flush group of the Tags part: which taggers ran on the file and why one did not, a fold closed at first and kept as the owner last left it (`Panel.Taggers`). Without the photo tagger, no card in the panel (agreed with the owner on 2026-12-03, boards 48, 38 and 88): its row in the fold says "Not installed", and for a file it would read (the owner said it is a photo, its folder says always, or its score reaches the bar) that the photo has the main tagger's tags only. The notice is said once, as the photo tagger's row in a group Taggers of the tag manager's left column, after Needs attention, its whole sentence in the tooltip, whose press opens Models; Review does not say it.

### 15. Taggers and embedders: one Go interface each, described by their catalogue entry

Owner's decision: taggers are generic. PixAI and WD are swapped today; later a tagger may run in the worker, on a model server or in Go, and may read video, audio, documents or raw bytes. So a tagger is a **Go interface with one small API** and a **catalogue entry** that holds everything particular to a model. AGENTS.md allows an interface where implementations are swapped, and these are. This builds on [0015](0015-extractors-and-describers.md)'s extractors and views and does not repeat them.

**Only two things are kind-specific:**

- the **extractor** for a file kind ([0015](0015-extractors-and-describers.md)), which turns a file into views;
- the **pre-processing** of an input kind, in the worker (or on the server, or in the Go tagger).

The scheduler, the registry, `models` and `model_roles`, the evidence, the merge's trust, review and the model manager name no tagger and no kind.

#### The API in `internal/contracts` (standard library only)

Landed in work package 1, in `internal/contracts/taggers.go`. `contracts.Describer` (one call returning tags, a caption and an embedding) had no implementation; it is gone with `Description`, `DescriberInfo`, `ViewResult` and `Aggregator`, replaced by `Tagger` and `Embedder`. Phase 5's descriptions get their own in the same pattern, `Captioner`, with the model servers behind `ModelServer` ([0059](0059-model-contracts-and-search-by-meaning.md)); an aggregator over the views of a video or document comes back with video and documents (later, not designed), in terms of these results. `View`, `ViewRef` and `Extractor` stay as 0015 has them. Also gone, each with one implementation or none: `ModelManager` (the model manager is a struct in `internal/models`), `Tokenizer` (`internal/tokenize` is a package, and only the embedder calls it) and `ModelManifest.PhraseVectors` (Go tokenizes, so nothing is shipped precomputed).

```go
// ModelInfo is what a model's catalogue entry says, as installed.
type ModelInfo struct {
	ID         string      // catalogue ID with its version, "pixai-tagger-v0.9": the evidence's model
	Name       string      // shown in the manager and in review's "Found from"
	Producer   string      // ProducerTagger or ProducerEmbedder: the evidence's producer
	FileKinds  []MediaKind // the file kinds it reads
	Inputs     []ViewKind  // the views it reads: image; text too for an embedder
	Vocabulary Vocabulary  // taggers only
	Dim        int         // embedders only: the vector's length
	Trust      float64     // the merge's trust for its evidence, 0 to 1 (ADR 0045)
	Licence    Licence
}

func (m ModelInfo) Accepts(k MediaKind) bool // reads files of this kind
func (m ModelInfo) Reads(k ViewKind) bool    // reads views of this kind

// Vocabulary is how a tagger's raw names map onto the library's tags.
type Vocabulary struct {
	Labels     []Label            // the names in output order; LabelScores index them
	Namespaces map[string]TagType // "character": TagCharacter, "copyright": TagSeries; missing: any kind
	Ignored    []string           // namespaces never stored, such as "rating"
	Thresholds map[string]float32 // per namespace, the floor below which nothing is evidence
	Floor      float32            // the floor of a namespace not in Thresholds
}

type Label struct {
	Name, NS string
	Series   []string // a character's series from the labels file (PixAI's ips)
}

// Licence is a model's terms, as shown before download and in About.
type Licence struct {
	SPDX    string // "Apache-2.0", or "LicenseRef-..." for one without an ID
	Summary string // the message key of the catalogue's plain line
	CardURL string
	Text    string // the path of the text kept with the model's files
	SHA256  string // of the text: an acceptance holds for this text only
}

// Input is one view of one file, as an extractor made it.
type Input struct {
	File FileID // 0 for text of no file: a tag's description, a category's phrase
	View View   // its Ref.Kind says which payload is set
}

// TagResult is a tagger's answer for one input, in the order given.
type TagResult struct {
	File FileID
	Ref  ViewRef
	Tags []RawTag // name, namespace and score, highest first
	Err  error    // this input only: a missing or corrupt file; the others stand
}

// Tagger gives raw tags for views.
type Tagger interface {
	Info() ModelInfo
	// Tag answers a batch, one result per input in order. Its error is for
	// the whole batch (no runtime, ctx cancelled); one bad input sets only
	// its own Err.
	Tag(ctx context.Context, in []Input) ([]TagResult, error)
}

// EmbedResult is an embedder's answer for one input, L2-normalised.
type EmbedResult struct {
	File   FileID
	Ref    ViewRef
	Vector []float32
	Err    error
}

// Embedder gives vectors for views; a text view lands in the same space
// as the images of the same model. The embedder tokenizes text itself.
type Embedder interface {
	Info() ModelInfo
	Embed(ctx context.Context, in []Input) ([]EmbedResult, error)
}
```

Beside them in `internal/contracts`: the roles `RoleEmbedderImage`, `RoleTaggerImage` and `RoleTaggerImagePhoto` (section 10); `EvidenceLabelScores` and `LabelScores` (section 3); `Preprocess` with `Interp`, `PadRGB` and `Scale`; and the wire types of section 13.

- **`View` gains nothing in phase 4**: `ImagePath` and `Text` cover an image and a text. A later kind adds one payload field (an audio clip's path and range, a byte range) and a `ViewKind` constant.
- **One `Embed` for images and text**, since SigLIP 2 does both in one space and the classifier's description rules need both. A text input has `File` 0 and `View.Text`; the embedder tokenizes it in Go (section 2). `EmbedImage` and `EmbedText` apart would double the interface for one model.
- **A tag's kind comes from its namespace through `Vocabulary`**, not from the tagger: the merge learns from WD's entry that `character` is a character and `copyright` a series, and from PixAI's labels which series a character belongs to (section 3). A tagger with other namespaces is an entry, not code.
- **Batches are the scheduler's unit**: up to 16 inputs, one `Tag` call, the results written, the governor asked before the next. A pause or a quit cancels `ctx` between batches; a batch in flight finishes ([0021](0021-activity-aware-background-work.md)). A batch that fails while heavy work is held (the card freed under it, so the worker answers `runtime_missing`) goes back to the queue as it was and costs its jobs no attempt.

#### The registry and the scheduler

`models.Registry` is a struct in a new package `internal/models`, not an interface: there is one. It is built from the installed catalogue entries and `model_roles`, and built again when a role changes:

```go
func (r *Registry) Taggers(k MediaKind) []Role             // the active tagger roles that accept k, each a Tagger and its When
func (r *Registry) Embedder(k MediaKind) (Embedder, bool)   // the active embedder for k
func (r *Registry) Info(id string) (ModelInfo, bool)        // any installed model: its name, labels and trust
func (r *Registry) Counted(producer, model string) bool     // whether the merge counts this evidence: its model holds a role
```

- **A role's condition** is data: `Role{Name ModelRole; Tagger Tagger; When *When}`, with `When{TagType TagType; TagName string; Min float64}` in `internal/models`. The scheduler asks the library once per batch which files match (`FilesMatching(files, when, role)`, in `memlib`, `sqlitelib` and `libtest`), with three answers per file: matches, does not, not decided yet (section 3: a confirmed or rejected tag, then the nearest folder's `role_rules`, then `condition_scores`; the owner's answer on a file beats a folder's rule, board 48). No tagger knows it has a condition.
- **A file is due** for a model when the model accepts its kind, the worker decodes its format (the extensions of the thumbnails, `DescribeScan.Exts`; libvips reads a camera raw as its small preview or not at all, and that reading would be stored as the file's evidence), its role's condition holds, and the file has no evidence of that producer and model ID. The job is `describe` with the producer and model ID, one per file and model, its views inside it (section 10); the jobs are made lazily (section 17).
- **The scheduler** runs the extractor for the file's kind, hands the views to each accepting model in batches, and writes each result as evidence: producer `Info().Producer`, model `Info().ID`, kind `label_scores` (or `raw_tags` for a tagger without labels), keyed by the view (kind, index, time). An embedding goes to `vectors.db` under the model ID and view, then its marker row (0027), which does not mark the file for the merge (section 10).
- **The merge** takes trust per model from `Info(id).Trust`, counts a model's evidence only while `Counted` says so, and keys each producer's best piece by producer and model (section 8).
- **Review and the manager** show `Info(id).Name` and the licence, with no code per tagger.
- **Roles carry the kind**: `tagger:image` and `embedder:image` (section 10). A video tagger later is the role `tagger:video`: a row, not a migration.
- **The model manager** is a struct, the feature `internal/app/feature/modelmanager` above `internal/models` ([0071](0071-internal-models-divided.md)) (downloads, the check, states, the folder, the catalogue), not an interface: there is one, and its tests run it against a local HTTP server.

#### The implementations

| Implementation                                                           | When               | How it answers                                                                                                                                                                                                    |
|--------------------------------------------------------------------------|--------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **The worker runner**, `models.WorkerTagger` and `models.WorkerEmbedder` | Phase 4            | One `tag` or `embed` request per input, the whole batch at once (the worker batches them for the GPU), with `load_model`'s params from the entry. One type serves PixAI and WD: they differ only in their entries |
| A model-server tagger                                                    | When one is wanted | Posts the view to the server's address with the HTTP client of [0008](0008-two-tier-image-description.md) and reads tags back                                                                                     |
| `ServerEmbedder`, `ServerCaptioner`                                      | Phase 5            | OpenAI-style `/embeddings` and chat on a `ModelServer`, `llama-server` the app runs or the owner's own ([0059](0059-model-contracts-and-search-by-meaning.md) §2)                                                 |
| A Go tagger                                                              | When one is wanted | Reads the view in Go: keywords from a document's text, a format's own tags from its bytes                                                                                                                         |

A runner is one type per place a model runs (`runs_in`), never one per model.

**The catalogue entry** gains, beside 0014's fields (files, sizes, SHA-256, memory, licence): `system` on a runtime, the system it is built for (a model's files are the same on every system and name none; the app offers a runtime on its own system only), `runs_in` (`worker`, `server`, `go`), `file_kinds`, `inputs`, `preprocess` per input kind (opaque to Go, handed to the worker), `output` (`tags` with its labels file and columns, or `vector` with `dim`), `vocabulary` and `trust`. Phase 4 accepts `runs_in: worker`, `file_kinds: [image]` and the inputs `image` and `text`; any other entry shows in the manager as "Needs a newer version of the app" and is not offered.

**What a future kind adds**, and nothing more:

1. an `Extractor` for its file kind, and, unless its views are images or text, a `ViewKind` with its payload field (a video's frames are image views, so video needs no new input kind);
2. the pre-processing of that input kind in the worker (an audio clip to a spectrogram), or none;
3. catalogue entries for its models.

No migration of existing data: evidence and vectors are keyed by view kind already (0015, 0031), jobs by file and model with their views inside, roles by kind, and the manifest is JSON.

#### Testing

- **Fakes** in `internal/models/modeltest`: `FakeTagger` and `FakeEmbedder`, made from a `ModelInfo`, give tags and vectors from a hash of the view's path or text (the same every run), with errors per input and a delay that can be set, and record each batch.
- **Conformance tests**, `modeltest.RunTagger(t, func() Tagger)` and `RunEmbedder`: one result per input, in order; a bad input fails alone; a cancelled `ctx` stops before the next batch; `Info` is valid (an ID, kinds, trust from 0 to 1, a licence). They run against the fakes, against the worker runners over a scripted fake worker (as `internal/worker`'s tests already do), and against the real worker with `REFLIB_TEST_MODELS` set.
- **App tests** with fakes in the registry: the backlog writes evidence under each tagger's ID and view; a conditional role runs only on the files that match, waits on an unscored file, a folder rule and a rejection override it, and a file that stops matching loses that tagger's evidence; a second tagger of the same kind writes beside the first and both count; a pause stops between batches and unloads the models; the merge uses each model's trust and stops counting a model that left its role, and the merge's version changes with a trust; the 20-file gate writes no review item below 20.
- **The worker's model path without a GPU**, in `wails3 task test`: the CPU build of ONNX Runtime, fetched like libvips by `cmd/fetchdeps` as a test dependency (pinned in `deps.lock.json`, MIT), and a tiny ONNX model in `worker/testdata`, generated once by a Go program in `cmd/` that writes the ONNX protobuf by hand (a 16 by 16 RGB input, one fixed linear layer to 8 outputs, a sigmoid head for the tagger form and an L2-normalised output for the embedder form, one file with a float input and one with float16, one with a fixed batch of 1), with its labels file and its expected outputs. The worker's tests and the Go client's run `load_runtime`, `load_model` with `device: cpu`, `embed`, `tag`, batching, both encodings and the input-type checks against it; nothing needs the owner's card. The known-answer check itself runs on the CPU against it too, so the product's check code is tested without models.
- **The known-answer images** are tested themselves: the eight images' bytes have a SHA-256 in the test, so a change to the code that makes them shows at once (the expected outputs in the catalogue would silently stop matching).

### 16. Model states, the install check and the runtime pack

**A model's states**, in `models.state` (section 10), shown on board 9:

| State                   | Means                                                                                                                                                                                                                                                                               | Next                                                                                    |
|-------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------|
| `queued`                | Accepted, waiting for the download before it: **one download runs at a time**, the runtime pack before any model, then in the order asked; `queued_at` holds when it was queued (Unix milliseconds), so the queue outlives a restart, and a download that was running goes on first | `downloading` when the one before it ends, however it ends; `paused` on Cancel          |
| `downloading`, `paused` | Its files are coming, with the bytes so far                                                                                                                                                                                                                                         | `checking` when every file is whole and its hash right; `failed` on a second wrong hash |
| `checking`              | The known-answer check runs (section 1)                                                                                                                                                                                                                                             | `ready` when it passes, `failed_check` when not                                         |
| `ready`                 | Installed and checked; it can take a role                                                                                                                                                                                                                                           | `disabled` after three crashes (section 13)                                             |
| `failed_check`          | Its outputs differ from the expected ones: a wrong file, a wrong pre-processing, a pack that computes differently                                                                                                                                                                   | Never used. "Download again" or "Remove"                                                |
| `failed`                | A download or a load that cannot succeed as things are (a hash that stays wrong, a file the runtime refuses)                                                                                                                                                                        | "Try again"                                                                             |
| `disabled`              | It crashed the worker three times                                                                                                                                                                                                                                                   | "Try again" resets the count                                                            |

The check runs again after a new runtime pack is installed, since another ONNX Runtime or CUDA could compute differently; a model that fails it then is `failed_check` until the owner downloads again or goes back to the old pack.

**The runtime pack:**

- **What it is** (the phase 4 spike, 2026-11-30): ONNX Runtime 1.32.0 from NuGet (`Microsoft.ML.OnnxRuntime.Gpu.Windows`, the `.nupkg`, pinned by size and SHA-256; GitHub's release is gone); cuBLAS 13.1.1.3 and cuDNN 9.28.1.4 for CUDA 13.0 from NVIDIA's redistributable archives, pinned from NVIDIA's manifests. The pack folder holds the three ONNX Runtime DLLs, `cublas64_13.dll`, `cublasLt64_13.dll` and all ten cuDNN DLLs, about 1.35 GB on disk for a 1.86 GB download; not `cudart64_13.dll` (linked into the provider) nor cuFFT (no model of the catalogue needs it; an entry that does adds it). Each archive's `LICENSE` and ONNX Runtime's notices stay in the folder.
- **NVIDIA's files come only from NVIDIA**: the app fetches the archives from `developer.download.nvidia.com` onto the owner's machine after showing their licences, and keeps only the DLLs it needs. There is no mirror of ours and nothing of NVIDIA's in the build: the EULA's grants cover files shipped with an application, not a separate download we host.
- **The VC++ runtime** (`MSVCP140.dll`, `MSVCP140_1.dll`, `VCRUNTIME140.dll`, `VCRUNTIME140_1.dll`, which `onnxruntime.dll` imports) is not in the pack. `Platform.GPUInfo` reports whether all four are in System32; when one is missing, board 3 says to install Microsoft's Visual C++ Redistributable (x64) with Microsoft's link, and the pack is not loaded. The app neither bundles nor downloads it: it is Microsoft's installer, run by the owner.
- **Checked before it is loaded.** A missing `cudnn_graph64_9.dll` ends the worker inside cuDNN (exit 127), so the files are not trusted blindly: after the download every file's size and SHA-256 is checked against the pack's entry and recorded with its size and modification time; before each `load_runtime` the app compares sizes and times, and hashes again any file that changed. A file wrong or missing makes the pack `failed` ("Download again"), and `load_runtime` is not sent. A worker exit during `load_runtime`, or during a `load_model` right after it, makes the app check the pack this way before it counts the exit against a model (section 13).
- **Offered only to a card that can run it.** CUDA 13 needs NVIDIA driver R580 or newer and a card of compute capability 7.5 or more (Turing, 2018, on). Before the pack is offered, the app reads both through NVML (`nvmlSystemGetDriverVersion`, `nvmlDeviceGetCudaComputeCapability`), behind `Platform.GPUUsage`'s neighbour `Platform.GPUInfo`. Too old a driver: "Update the NVIDIA driver to 580 or newer" with the version found. Too old a card, or no NVIDIA card, or no NVML: model features are off, with the reason.
- **No CPU fallback** (AGENTS.md: "CUDA only"; [0007](0007-ml-runtime-without-python.md) edited to say so). Without a supported card, the model manager, find similar, the classifier and look-alike groups say why they are off; browsing, sources, duplicates and manual tagging work as before. `load_model`'s `device: "cpu"` exists only for the worker's tests.
- **Its rows**: the pack is a row of `models` with the role `runtime` (section 10), so its acceptance of three licences, its download and its state are the model code's.

**The catalogue**: a JSON file built into the app (`internal/models/catalogue.json`, embedded, as `sites.json` is), so the app works offline and a release always has one. An installed model keeps its manifest as installed (0014): a new catalogue changes what is offered, not what is installed.

**Its updates (the owner's decision): from this project's repository for now; a separate repository or service later.** The address is `models.CatalogueURL`, a raw address of `catalogue.json` on a branch `catalogue` of the project's repository. The repository has no public address yet, so it is **empty, and empty is off**: nothing is contacted and the built-in catalogue is the only one. A build sets it with `-ldflags "-X reflib/internal/models.CatalogueURL=https://..."` once the repository is published ([build.md](../build.md#the-catalogues-address)); the owner's advanced setting `models.catalogueUrl` (`SetCatalogueAddress`, https only) overrides it. When a separate repository or service takes over, only the address changes.

- **When**: only when the owner opens the model manager (in the background, at most one try a day, whatever came of it) or presses "Check for new models" (`CheckForModels`: a fetch unless one worked within the day; status `off`, `done`, or `failed` with a reason code), never otherwise. A fetch sends `models.changed`. It is a plain GET through the system's proxy (section 4), with the app's name as its user agent (`reflib`, as every download of a model's file) and no cookie, ID or other data about the owner; at most 4 MB. Each fetch and each download request is listed in Privacy › Sent (board 131).
- **Kept**: the fetched file, with its address and fetch time, is `models-catalogue.json` in the data folder, so the manager works offline; it is used only while that address is the one in use.
- **Which wins**: the fetched catalogue counts only when its `version` is higher than the built-in one's and the app reads its `format`: a change of shape that every entry must follow (format 2 added the fields of section 11 an entry tells a person) raises the format, so an app reads only its own and keeps its built-in catalogue otherwise, never showing every fetched model as needing a newer version. Then each of its models is added, or replaces the built-in model with the same ID (a fixed address, a new trust); built-in entries it does not list stay. A release whose built-in catalogue is as new or newer wins whole.
- **Its rules**: the runtime pack comes only from the built-in catalogue; a fetched entry of kind `runtime`, or a model with the pack's ID, is left out. A fetched model's files are of a model's kinds only (`.onnx`, `.csv`, `.txt`, `.json`, `tokenizer.model`), not archives, with names inside the model's folder, each pinned by size and SHA-256 on `huggingface.co`, `api.nuget.org` or `developer.download.nvidia.com`; any other is left out. Each entry is read strictly: a field this app does not know (at any level), `runs_in` other than `worker`, a family the worker has no code for, or a licence whose text the app does not hold keeps it listed as "Needs a newer version of the app", never downloaded. Downloads stay SHA-256 checked.
- **The threat**: whoever controls the address or the connection could offer files to download and load. So a fetched catalogue can name only pinned data files for the worker's existing code on the allowed hosts, never a DLL or an executable; the code the app loads comes only with a release.

### 17. The backlog of model work

**Its order.** Model work is heavy (section 12). Within it, per file, the embedding first, since the classifier's scores (and so JoyTag's photo condition) need it, then the taggers in role order (the job's `Rank`, stored as `jobs.rank_in_file`, a file's jobs taken together); across files, what the owner asked for ("Suggest tags", a selection) first, then the files on screen, then new files, then the rest newest first, as the queue orders other jobs (`Priority`, `SetVisible`). An embedding and a tag of the same file are sent back to back, so the worker decodes once (section 13).

**The description model's backlog is the owner's choice** (board 97, [0059](0059-model-contracts-and-search-by-meaning.md) §5): its filler runs only while Settings › Models › "Describe the whole library in the background" (in the description model's card, board 162) is on (`describe.library`, off at first, also for a library already being described). With it off, the description model describes only what is asked: picked pictures at the selection's priority, folders and tags at `PriorityAsked` (between the selection's and new files') in the order asked, and the new pictures of a folder asked with "new pictures later". With it off, the description model's jobs below `PriorityAsked` that an earlier run made, before the switch or while it was on, are taken out of the line (`Library.CancelJobsBelow`) at the start and when the switch is turned off, and a turn ends any such job it takes without running it; a folder's rule of the role that changes makes none. The other models' backlogs, the text model's included (it reads every description written), do not change.

**Job rows are made lazily**, not 300,000 up front. A filler in the scheduler keeps at most 2,000 pending `describe` jobs per model: when fewer remain, it reads the next 1,000 files of an accepted kind that have no evidence of that model (by file ID, from a cursor per model in `settings`, `models.cursor.<model ID>`), and `Ensure`s their jobs. New files, files on screen and a selection get their jobs at once, at their priority, outside the cursor. A role's new model starts its cursor at 0; a model that leaves its role has its pending jobs deleted. So the queue stays a few thousand rows, and the queue screen's counts stay fast.

**When a switch ends** (0014): the pending model of a role describes the library beside the active one, and the switch is done when it has described every file it must cover: its filler has read to the end since the last kick, and none of its describe jobs is pending or running (a file whose job failed does not hold the switch; it stays due). The scheduler then has `ModelRoles.Promote` make it the active one, the registry is built again, the clean-up gives the old model's room back, and `models.changed` tells the screen. The UI never promotes.

**Its progress**, per model: files done is the count of files with that model's evidence (an index on `evidence (producer, model)`, or the embedding's markers), files to do is the count of files of its kinds, minus those its role's condition rules out; shown as "Tagged 41,200 of 148,210 files" in the status pill and on board 9, with the estimate from the last ten minutes' rate. A condition not yet decided (unscored for photo) counts as to do.

**Describe jobs wait for the new-file claim** ([0043](0043-sources-batches-and-file-identity.md)): a file the scanner just found may be a moved or renamed file whose evidence the claim carries over. Its describe jobs are made only once the claim has settled (the file matched an old row, and keeps its evidence, or it is new), so a moved folder is not tagged and embedded again. The store holds this: `Ensure` makes no describe job for a file still new or with an identity choice open, and `DescribeDue` (the filler's read) leaves such a file out; the scheduler ensures a file's jobs again once its claim settles.

**`vectors.db` in the app.** The shell opens it at start, after `library.db`, as one of the data folder's databases (`databasesOf` in `internal/shell/databases.go`): its updates run in the start-up window like the others', a file SQLite calls damaged is set aside and made again (0046), and the page size of section 6 is applied on opening. At start, in the background, **the repair** of 0027 compares the embedding's marker rows in `library.db` with the rows of `vectors.db`, a page of 5,000 files at a time: a marker without a vector is deleted (`DeleteEvidence`) and the file is due again; a vector without a marker gets its marker (`app.VectorRepair`). It reads the markers through `app.EmbeddingMarkers` (`MarkerModels`, `CountMarkers`, `MarkedFiles`, `DeleteEvidence`, `PutEvidence`), and the shell starts it once the library has those methods. The sweep of deleted files (0031) reaches `vectors.db`, its new tables included, in the same run as `thumbs.db`'s; it deletes the data of any model the embedding role no longer holds (active or pending: `app.KeepModels`, so the old model's vectors stay until a switch ends) and gives the room back (section 6). Whatever drops file rows deletes their vectors at once, as their thumbnails.

### Done when

As in phases: the whole library is tagged and embedded in the background without a dropped frame in a game (the card freed at once when a game holds the work, section 12), and find similar answers in under 200 ms. Before that, as automated tests: the tokenizer matches every golden line; the known-answer tests pass with the models present, and the check's own code on the tiny CPU model; the classifier reaches its precision on the generated data; the scan's top 200 match the float64 reference; the worker's new goldens pass on both sides; the tagger and embedder conformance tests pass on the fakes and the worker runners; a worker killed mid-batch comes back with its models loaded and the batch's jobs re-run.

## Questions for the owner

Each with the recommendation first, and the owner's answer of 2026-11-30.

1. *Agreed.* **SigLIP 2 so400m/16 at 384 pixels, fp16, from onnx-community**, with base/16-384 in the catalogue as the light choice. Recommended: the best of the family within the card's means (84.1 on ImageNet against 80.6 for base); 512 pixels doubles the cost for 0.2; NaFlex later, once the square model works.
2. *Agreed.* **PixAI v0.9 as the default tagger, WD EVA02-Large v3 also in the catalogue**, and a read-only comparison of the two on your confirmed and rejected tags, only when you allow it, to settle which stays the default. Recommended: both Apache-2.0; PixAI knows a third more characters, newer ones, and their series; WD is more precise on general tags. The DeepGHS export is ungated and pinned; if it fails our test, we export the official weights once ourselves.
3. *Answered by the owner:* about a fifth of the library is photos, so **JoyTag is a second tagger, for photos only**: it runs on the files whose medium `photo` is confirmed or scored 0.5 or more by SigLIP 2's zero-shot rule, which every embedded image already has; the owner overrides per file (confirm or reject `photo`) and per folder (always, never). The routing is a `when` condition on the role, from the catalogue entry, checked by the scheduler; no code per tagger (section 3). RAM++, Florence-2, Camie, Z3D and DeepDanbooru stay out.
4. *Agreed.* **The tagger's unknown general names reach review only once on 20 files; characters and series at once.** Recommended: 9,741 general names would bury New names; characters are what you want named.
5. *Answered by the owner:* **the default models folder is `models` next to the app**, in the program folder, shown and changeable in Settings, with the runtime pack in it. A program folder that cannot be written means no default and a choice at the first download; a full drive stops a download before it starts, with "Change folder".
6. *Agreed.* **Moving the folder: a rename on the same drive; on another drive, copy, check, then the old copies to the recycle bin only with "Allow deleting files" on**, otherwise left and listed. Recommended: nothing lost if the copy fails, and the rule of 0033 holds.
7. *Agreed.* **The tokenizer is `go-sentencepiece`** (Apache-2.0), held to about 300 golden lines made once outside the product; our own reader if it fails one. *Changed by the spike:* text is not lower-cased (the reference does not), and the four control strings typed as text are spelled out, not read as tokens (section 2). Recommended: written for Gemma and tested against the reference; the goldens make either choice safe.
8. *Agreed.* **Find similar is a plain scan, no index; the vectors are loaded on first use and let go after 5 minutes hidden** (0027 edited). Recommended: 25 to 40 ms estimated, exact; and browsing stays under 500 MB.
9. *Agreed.* **`vectors.db` gets 32 KB pages.** Recommended: 378 MB instead of 614 MB.
10. *Agreed.* **Look-alike groups by cells, 10 nearest neighbours and mutual pairs, τ from 0.85 with Tighter and Looser**, stored in `vectors.db`, your answers in `library.db`. Recommended: minutes of CPU once, milliseconds per new file, no chains of loosely alike images.
11. *Agreed.* **The classifier's starting values**: 5 positives, 5 negatives and a fifth as many, written from a probability of 0.5, trust 0.9 for example rules and 0.55 for description rules, library vectors as weak negatives. Recommended: chosen on generated data; checked on your tags only when you allow it.
12. *Agreed.* **The pause thresholds**: hold at 15 % of others' GPU use over 10 s (encoder 10 %), resume after 2 minutes under 5 %, a model loads only with its memory plus 1 GB free. Recommended: a starting point, measured on your machine only when you ask. *Changed by the review:* models are unloaded, and the CUDA context ended, as soon as the work is held, not after 10 minutes held, which the done-when (no dropped frame in a game) needs (section 12).
13. *Agreed:* set hours and "Run now" are set in Settings. **The program list starts empty; set hours off, 01:00 to 07:00 when turned on; "Run now" for up to 2 hours.** Recommended: launchers in the list would hold the work all day.
14. *Agreed.* **Licences are shown and accepted before every download, and listed in About › Licences under "Downloaded models and runtime"; the default catalogue holds only permissive licences**; a model added by hand with a non-commercial or unclear licence gets a note. Recommended: you see the terms before the bytes, offline afterwards, and one click never fetches something with strings attached.
15. *Answered by the owner:* **text search by description is not in phase 4.** It comes later as search by a sentence, in phase 4d, locally ([0055](0055-find-similar-from-anywhere.md)). SigLIP 2 still embeds text in phase 4 for the classifier's description rules and "Find images for this tag"; no search syntax or screen is built for it (section 9).
16. *Agreed.* **Half-precision vectors over the pipe and batches of 16.** Recommended: a quarter of the bytes and no double rounding. *Changed by the review:* `embed` in place of `embed_image` and `embed_text` renames a method, which protocol.md's own rule makes version 2 (section 13).
17. *Agreed.* **Taggers and embedders behind two small Go interfaces in `internal/contracts`**: `Tagger` (`Info() ModelInfo`, `Tag(ctx, []Input) ([]TagResult, error)`) and `Embedder` (`Info`, `Embed` over a batch, images and text alike), each model described by its catalogue entry; one worker runner serving PixAI and WD; a registry built from the catalogue and the roles; the extractor and the pre-processing the only per-kind code; `Describer` replaced; roles keyed by kind (`tagger:image`); `tag` and `embed` in the protocol take an input with a kind. Recommended: a new tagger is an entry, and one on a server or in Go a runner, with no change to the scheduler, the merge, review or the manager; a new kind of file is an extractor, a pre-processing step and entries, with no migration; phase 4 still builds only images.
18. *Answered by the owner:* **merging several tags into one in the tag manager, as one step of undo, is wanted, and built in phase 4d** ([plan](../plan.md#done)). Board 74: tags of one kind picked with Ctrl and a click or Ctrl+Space; the panel lists them, the name kept (the tag on most files at first, or another name, which keeps the old one as an other name as board 49 does) and what the merge does; `TagAPI.MergeMany` checks everything first, then merges each tag, the next on most files first, as the merge of two does, and the rename last, in one step; no dialog, a toast with Undo. Mapping a tagger's names onto the owner's tags already works through the merge of two tags of one kind and other names: "Another name for…" on a tagger's name adds the other name when the kinds fit (0045 §4, [0049](0049-tag-identity-aliases-and-relations.md) §3).

## Alternatives considered

- **CLIP or an anime-specific embedding**: the owner chose SigLIP 2. An anime model may separate characters better (0010, 0044); it can be a second catalogue entry later.
- **The tokenizer in the worker, or through Python**: against 0005 and 0007.
- **Camie as the tagger**: the widest vocabulary, with artists and series, but GPL-3.0.
- **An anime tagger and RAM++ on every image**: twice the GPU time, labels outside the vocabulary.
- **HNSW for find similar**: not needed at this size; approximate; deletes are awkward.
- **HDBSCAN or plain k-means for groups**: HDBSCAN is quadratic and not incremental; k-means needs the number of groups and cuts real groups in two.
- **Groups as connected parts above a threshold, without mutual neighbours**: chains join unrelated images.
- **The models folder in the data folder by default**: the data folder may be on a small system drive; gigabytes should go where the owner chose.
- **A generic data shape without a Go interface**: every place a model runs would be a switch in the scheduler. **`EmbedImage` and `EmbedText` apart, or an interface per model**: more surface for the same thing.
- **Keeping `Describer`** (tags, caption and embedding from one call): a model rarely gives all three, and every caller would check which are set.
- **A Python-made tokenizer table shipped with the app**: covers only fixed phrases; descriptions are any text the owner writes.

## Consequences

- New dependencies: `github.com/eliben/go-sentencepiece` and `google.golang.org/protobuf`, with rows in `THIRD-PARTY-NOTICES.md` and `docs/build.md` when added.
- New migrations in `library.db` (`classifier_rules`, `classifier_due`, `lookalike_dismissed`, triggers) and in `vectors.db` (page size, `cells`, `neighbours`, `lookalike_groups`), with their store methods in both forms and shared tests.
- `internal/contracts` gains `ModelInfo`, `Vocabulary`, `Label`, `Licence`, `Input`, `TagResult`, `Tagger`, `EmbedResult`, `Embedder`, `LabelScores` and the phase 4 roles, the wire types `EmbedParams`, `EmbedReply`, `TagParams`, `TagReply` and `InputParams`, and loses the unused `Describer`, `Description`, `DescriberInfo`, `ViewResult`, `Aggregator`, `ModelManager`, `Tokenizer`, `EmbedImageParams`, `EmbedTextParams` and `ModelManifest.PhraseVectors` (work package 1); a new `internal/models` holds the registry, the model manager, the worker runners and `modeltest`.
- `contracts.Platform` gains `GPUUsage`, `GPUInfo`, `ChildProcesses` and `Proxy`, and `Activity` loses `GPUUtil` and `GPUMemFreeMB`; `Trash`'s caller gains the manifest check for model files.
- `internal/sqlitedb` gains the page size and incremental vacuum options (work package 1); `internal/exchange` gains `OpenPart`.
- `protocol.md`, its JSON Schema and the golden files are version 2 (section 13, work package 1).
- `wails3 task portable` no longer empties `bin/portable` (section 4, work package 1).
- [0014](0014-model-management.md) says where models go, the states and the catalogue's updates; [0027](0027-embeddings-in-their-own-file.md) that vectors are loaded on first use; [0005](0005-worker-process.md) the supervisor's counts; [0007](0007-ml-runtime-without-python.md) no CPU fallback; [0013](0013-categorisation.md) the seeded media and their softmax; [0015](0015-extractors-and-describers.md) taggers and embedders in place of describers; [0021](0021-activity-aware-background-work.md) holds per class and the card freed at once; [0031](0031-stores-for-thumbnails-and-vectors.md) the page size and compaction; [0036](0036-tags-with-a-description-matched-on-demand.md) the producer `matcher` in phase 5 only; and `docs/plan.md` and `docs/phases.md` hold phase 4 as decided here, with its work packages.
- The design system may need a licence block (name, plain line, text) and a warning note on a list row; it is added there first.
- Every speed here is an estimate. The owner's measurement, when asked, confirms them.

## Sources

- SigLIP 2: [paper](https://arxiv.org/abs/2502.14786) (table 1); [google/siglip2-so400m-patch16-384](https://huggingface.co/google/siglip2-so400m-patch16-384) (Apache-2.0, config, `preprocessor_config.json`, `tokenizer_config.json`); [onnx-community/siglip2-so400m-patch16-384-ONNX](https://huggingface.co/onnx-community/siglip2-so400m-patch16-384-ONNX); [onnx-community/siglip2-base-patch16-384-ONNX](https://huggingface.co/onnx-community/siglip2-base-patch16-384-ONNX).
- Taggers: [pixai-labs/pixai-tagger-v0.9](https://huggingface.co/pixai-labs/pixai-tagger-v0.9); [deepghs/pixai-tagger-v0.9-onnx](https://huggingface.co/deepghs/pixai-tagger-v0.9-onnx); [SmilingWolf/wd-eva02-large-tagger-v3](https://huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3) and its `selected_tags.csv`; [Camais03/camie-tagger-v2](https://huggingface.co/Camais03/camie-tagger-v2); [fancyfeast/joytag](https://huggingface.co/fancyfeast/joytag) and [fpgaminer/joytag](https://github.com/fpgaminer/joytag); [xinyu1205/recognize-anything-plus-model](https://huggingface.co/xinyu1205/recognize-anything-plus-model); [KichangKim/DeepDanbooru](https://github.com/KichangKim/DeepDanbooru); [toynya/Z3D-E621-Convnext](https://huggingface.co/toynya/Z3D-E621-Convnext); [microsoft/Florence-2-large](https://huggingface.co/microsoft/Florence-2-large).
- Tokenizer: [eliben/go-sentencepiece](https://github.com/eliben/go-sentencepiece) and [its write-up](https://eli.thegreenplace.net/2024/sentencepiece-bpe-tokenizer-in-go/).
- NVIDIA: [CUDA Toolkit EULA](https://docs.nvidia.com/cuda/eula/index.html); [cuDNN Software License Agreement](https://docs.nvidia.com/deeplearning/cudnn/sla/).
