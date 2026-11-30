# 0047: Phase 4: the models, the tagger interface, the tokenizer, find similar, look-alike groups, the classifier's numbers, the pause rules and licences

Status: Proposed. The design note phase 4 asks for ([phases](../phases.md#phase-4-fast-models)). The owner has answered most questions (2026-11-30): see "Questions for the owner", where two stay open. Three points are the owner's decisions already: the embedding model is SigLIP 2, downloaded models go into a folder the owner picks in Settings, and taggers are generic, behind one Go interface (section 15). Everything else is a recommendation, listed under "Questions for the owner". No code and no boards until the owner agrees.

## Context

What phase 4 builds on, decided and not decided again here:

- **The worker** ([0005](0005-worker-process.md)) runs models through ONNX Runtime with CUDA, without Python ([0007](0007-ml-runtime-without-python.md)); the protocol already names `load_runtime`, `load_model`, `unload_model`, `embed_image`, `embed_text` and `tag`, with golden transcripts ([0006](0006-worker-protocol.md), [protocol.md](../design/protocol.md)). Today the worker answers only `hello` and `thumbnail`; the supervisor restarts it but does not replay models.
- **Two tiers** ([0008](0008-two-tier-image-description.md)): every image gets an embedding and tags; captions are phase 5.
- **Evidence and the merge** ([0012](0012-evidence-and-merge-pipeline.md), [0045](0045-phase-3-merge-review-and-search.md)): the tagger is rank 4 (cap 0.8), the classifier rank 5 (cap 0.75); confidence is trust × score, noisy-OR per rank; a suggestion from 0.6, unsure from 0.3. Unknown names go to review as New names. Tags set by hand stay outside the merge.
- **Categories** ([0013](0013-categorisation.md)) and **tags with a description** ([0036](0036-tags-with-a-description-matched-on-demand.md)) start zero-shot from text embeddings.
- **The classifier** ([0044](0044-the-classifier-learns-rules-not-models.md)) learns a small rule per tag in Go; the embedding model is frozen.
- **Models** are downloaded, not bundled ([0014](0014-model-management.md)); `models` and `model_roles` exist in `library.db` without store methods.
- **Vectors** live in `vectors.db` at half precision ([0027](0027-embeddings-in-their-own-file.md), [0031](0031-stores-for-thumbnails-and-vectors.md)); `internal/vectors` has `ToHalf`, `FromHalf`, `Encode`, `Decode` and the store's in-memory form. The page size of `vectors.db` was left to this note.
- **The governor** ([0021](0021-activity-aware-background-work.md)) holds the backlog for a full-screen program and on battery; the GPU readings, the program list, set hours and "run now" were left to phase 4.
- **Duplicates** ([0043](0043-sources-batches-and-file-identity.md), `internal/dupes`): exact by size and MD5, near by the 64-bit perceptual hash within 6 bits.
- **Deleting** is a trip to the recycle bin only, behind the switch ([0033](0033-deleting-is-an-option-with-guards.md)). **Performance** is measured only when the owner asks ([0039](0039-measuring-performance-on-request.md)): every speed below is an estimate, not a measurement.

The machine: an RTX 3080 Ti with 12 GB, about 150,000 images, mostly from anime and illustration sites (pixiv, zerochan, fanbox, civitai, danbooru), some from reddit. The owner's Qwen server shares the card in phase 5.

## Decision

### 1. The embedding model: SigLIP 2 So400m, patch 16, at 384 pixels

The family is decided by the owner. The size and resolution are this note's recommendation.

**The candidates**, from the SigLIP 2 paper's table 1 (zero-shot ImageNet-1k top-1, COCO retrieval recall at 1) and the published configs. Speeds and memory are estimates from the compute per image (about 2 × parameters × patches), not measured:

| Model | Dim | ImageNet | COCO text→image | Compute per image | Images per second, estimated | GPU memory in use, estimated | `vectors.db`, 150k |
|---|---|---|---|---|---|---|---|
| base/16, 224 | 768 | 78.2 | 52.1 | 0.03 TFLOP | Decoding is the limit | 0.5 GB | 246 MB |
| base/16, 384 | 768 | 80.6 | 54.6 | 0.1 TFLOP | 200 to 300 | 0.7 GB | 246 MB |
| base/16, 512 | 768 | 81.2 | 55.2 | 0.18 TFLOP | 150 | 0.9 GB | 246 MB |
| large/16, 384 | 1,024 | 83.1 | 55.3 | 0.35 TFLOP | 80 to 120 | 1.3 GB | 328 MB |
| **so400m/16, 384** | **1,152** | **84.1** | **56.0** | **0.5 TFLOP** | **50 to 80** | **1.8 GB** | **378 MB** |
| so400m/16, 512 | 1,152 | 84.3 | 56.0 | 0.9 TFLOP | 30 to 40 | 2.3 GB | 378 MB |
| so400m/16, NaFlex | 1,152 | not in table 1 | | varies by shape | | | 378 MB |

(`vectors.db` sizes are with 32 KB pages, section 6.)

**Recommended: `google/siglip2-so400m-patch16-384`.**

- It is the best of the family at a cost the card can carry: 3.5 points over base at the same resolution, and the classifier of 0044 separates characters only as well as the embedding does. 512 pixels adds 0.2 points for nearly twice the compute.
- 150,000 images take about 30 to 50 minutes of GPU time for the embeddings alone (estimate).
- 1,152 numbers at half precision are 2,304 bytes a vector: 346 MB in memory for 150,000, 378 MB on disk.
- **Not NaFlex.** NaFlex keeps the aspect ratio, which suits tall pixiv pages, but its input has a variable number of patches with a mask: batching needs padding by shape, the worker's pre-processing grows, and only the base NaFlex has an ONNX export (`onnx-community/siglip2-base-patch16-naflex-ONNX`). A later manifest entry can add it once the square model is working.
- **Base/16 at 384** stays in the catalogue as the light choice: a fifth of the compute and 230 MB of memory, for a slower machine or a busy card.

**The files.** The ONNX export of the onnx-community organisation, as a pinned revision: `onnx-community/siglip2-so400m-patch16-384-ONNX` at commit `29f74e673c298fd07482d8e20138179282001eb7`:

| File | Size | Used for |
|---|---|---|
| `onnx/vision_model_fp16.onnx` | 857 MB | `embed` of an image |
| `onnx/text_model_fp16.onnx` | 1.42 GB | `embed` of tokens |
| `tokenizer.model` from `google/siglip2-so400m-patch16-384` | 4.2 MB | The tokenizer in Go (section 2) |

- The repository has no licence of its own; it is a conversion of Google's weights, which are Apache-2.0, and the manifest names both.
- Half precision halves the download and the GPU memory. If the known-answer test (below) fails on fp16, the manifest switches to `vision_model.onnx` and `text_model.onnx` (fp32, 1.71 GB and 2.83 GB with its data file).
- **Our own export** (Optimum, run once by hand outside the product, published nowhere, pinned by SHA-256 in the manifest) is the fallback only if the onnx-community files fail the known-answer test. The manifest never points at a file we host.

**Pre-processing**, from `preprocessor_config.json`: the image squashed to 384 by 384 (no crop, no padding), bilinear, RGB, values scaled by 1/255, then mean 0.5 and standard deviation 0.5 per channel (so −1 to 1), channels first. Transparent pixels on white, as for the tagger. The output `pooler_output` is the embedding; the worker normalises it (L2).

**The text side**: lower case, the Gemma tokenizer, padded with `<pad>` (ID 0) or cut to exactly 64 tokens, no attention mask (section 2). The model's `logit_scale` and `logit_bias`, read once from the checkpoint, go into the manifest: they turn a cosine into SigLIP's own probability for the zero-shot rules (section 8).

**The known-answer test** per model family ([0007](0007-ml-runtime-without-python.md)): eight images made by a Go test (shapes, colours, a transparent PNG, a tall and a wide one) and four sentences, with reference vectors made once by hand with the reference implementation outside the product and kept in `testdata`. The test passes when each cosine to the reference is 0.999 or more. It needs the model files, so it runs only with `REFLIB_TEST_MODELS` set to a folder holding them, as `REFLIB_TEST_TRASH` does.

### 2. The tokenizer in Go: `go-sentencepiece`, held to golden token IDs

SigLIP 2 uses the Gemma tokenizer: SentencePiece BPE with 256,000 pieces and byte fallback, configured by the protobuf `tokenizer.model`. Go tokenizes; `embed` takes the IDs as a `tokens` input ([0007](0007-ml-runtime-without-python.md)).

**The options:**

| Option | Licence | Fit |
|---|---|---|
| [`github.com/eliben/go-sentencepiece`](https://github.com/eliben/go-sentencepiece) | Apache-2.0; needs `google.golang.org/protobuf` (BSD-3-Clause) | Pure Go, written to reproduce Gemma's tokenization, tested by its author against the SentencePiece Python bindings; active in 2026 |
| `gomlx/go-huggingface` and `gomlx/tokenizers` | Apache-2.0 | For Gemma they point to `go-sentencepiece` |
| `sunhailin-Leo/go-sentencepiece-encoder` | | Its own README reports results that differ from the Python library |
| Our own reader of `tokenizer.model` | MIT, ours | `protowire` from the protobuf module to read the pieces and scores, then BPE merges by score with byte fallback: about 300 lines |
| `tokenizer.json` (Hugging Face's form, 34 MB) | | A second format to parse for the same thing |

**Recommended: `go-sentencepiece`, pinned, behind a small package of ours** (`internal/tokenize`) that adds what SigLIP 2 needs around it: lower case first (the processor's `do_lower_case`), no BOS or EOS unless the goldens show them, pad with ID 0 or cut to 64.

**The risk** is a silent mismatch: a different ID for a rare character, the space marker, a lower-casing difference between Python and Go (`İ`, `ẞ`), or a special token. A mismatch gives a vector that is a little wrong, which no error shows.

**The test**: a golden file, `internal/tokenize/testdata/siglip2-gemma.jsonl` (LF), with about 300 lines of `{"text": ..., "ids": [...]}`, made once by hand with the reference processor (`padding="max_length"`, `max_length=64`) outside the product. It holds English phrases and tag descriptions, Japanese and Chinese names, mixed scripts, emoji, accented and full-width letters, runs of spaces and tabs, an empty string, and text longer than 64 tokens. The Go test compares every ID. If the library fails a line we cannot fix around it, we write our own reader against the same goldens; the goldens are the contract, not the library.

**Licence**: Apache-2.0 asks us to ship its licence text and keep its notices; `internal/notices` picks it up from the Go modules like any other, and it gets a row in `THIRD-PARTY-NOTICES.md` and `docs/build.md` in the change that adds it. `tokenizer.model` itself is a download, part of the model's files (section 11).

### 3. The tagger: PixAI v0.9 by default, WD EVA02-Large v3 also in the catalogue

**The candidates**, checked on each model card and its files (numbers of tags counted from the shipped tag lists):

| Model | Licence | Tags | Characters, series | ONNX | Input | Size, memory, speed (estimated) |
|---|---|---|---|---|---|---|
| **PixAI tagger v0.9** (`pixai-labs/pixai-tagger-v0.9`) | Apache-2.0 (weights); the card notes that Danbooru content has its own licences | 13,461: 9,741 general, 3,720 character; Danbooru up to January 2025 | Characters as tags; series through a character-to-series map (`ips` column) | Not official (a PyTorch `.pth`, behind an automatic access gate). The DeepGHS export `deepghs/pixai-tagger-v0.9-onnx`, Apache-2.0, not gated, 1.27 GB | 448, squash, bilinear, RGB, mean 0.5, std 0.5 | 318M parameters, 0.62 TFLOP an image; about 2.5 to 3 GB in use; 20 to 35 images a second in fp32 |
| **WD EVA02-Large v3** (`SmilingWolf/wd-eva02-large-tagger-v3`) | Apache-2.0 | 10,861: 8,106 general, 2,751 character, 4 rating; Danbooru to early 2024 | Characters; no series and no artists | Official, 1.26 GB | 448, pad to a square on white, bicubic, BGR, 0 to 255 | The same encoder as PixAI: the same cost |
| WD ViT-Large v3 | Apache-2.0 | As EVA02 | As EVA02 | Official, 1.26 GB | 448 | As EVA02, a little lower in its card's scores |
| WD SwinV2 v3, ViT v3, ConvNeXt v3 | Apache-2.0 | As EVA02 | As EVA02 | Official, 0.4 to 0.47 GB | 448 | 3 to 4 times faster; weaker on characters (PixAI's card: character F1 0.61 for SwinV2 against 0.87 for PixAI) |
| Camie tagger v2 | **GPL-3.0** | 70,527, with 26,968 characters, 7,007 artists, 5,364 series | Yes, the widest | Yes, 0.79 GB | 512 | 143M parameters |
| **JoyTag** (`fancyfeast/joytag`) | Apache-2.0 (weights and code) | 5,813 Danbooru names in one list, with no namespaces; a few hundred known characters and media (`photo_(medium)`) among them | Not marked as such | Official, `model.onnx`, 0.37 GB | 448, pad to a square on white, bicubic, RGB, scaled to 0 to 1, CLIP's mean and std; outputs logits | ViT-B/16 with a CNN stem, 91.5M parameters, about 0.15 to 0.2 TFLOP an image; under 1 GB in use; 100 to 150 images a second (estimated). Trained on Danbooru 2021 and a hand-tagged set of photographs; F1 0.578 at 0.4 over both |
| RAM++ (Recognize Anything) | Apache-2.0 | About 4,600 common English labels, open-set | None | No official export; ours would be needed | 384 | Swin-L, about 3 GB of weights; strong on photos and scenes |
| DeepDanbooru | MIT (code); the releases' weights carry no separate terms | Several thousand, 2021 data | Some | Community exports only | 512 | ResNet, TensorFlow; the old baseline, behind every model above |
| Z3D E621 ConvNeXt | **"other", with no terms written anywhere** | 9,525 e621 tags, with species | e621 characters | Yes, 0.39 GB | | Out of the owner's domain (furry art) |
| Florence-2 (base, large) | MIT | No fixed list: it writes captions and finds objects | No | Community exports in parts (encoder, decoder) | 768 | 0.23B and 0.77B; needs a text generation loop in the worker; a captioner, not a tagger |

**Agreed: PixAI v0.9 as the default tagger, WD EVA02-Large v3 also in the catalogue, and JoyTag as a second tagger for photos.**

- **Licence**: Apache-2.0 on both the weights and the DeepGHS export. The official repository asks for an automatic sign-in to Hugging Face; the DeepGHS export does not, so the catalogue stays ungated ([0014](0014-model-management.md)).
- **Why PixAI**: it is WD EVA02-Large v3's encoder, frozen, with the head trained again on Danbooru to January 2025. It knows a third more characters, including newer ones the owner's pixiv and zerochan files are full of, and reports character F1 0.87 at its threshold. Its series map gives a character's series, which 0010 asks for and WD lacks. Its general tags lean to recall (precision 0.36 against WD's 0.52 at the card's thresholds), which our thresholds below correct.
- **Why WD stays**: higher precision on general tags, an official ONNX file, and it is what PixAI was built from, so the comparison is fair. A second tagger in the catalogue is a manifest entry, not code: both are the family `danbooru-tagger`, run by the same worker runner (section 15), and differ only in their entries.
- **Which stays the default** is settled by a **read-only comparison on the owner's confirmed and rejected tags, only when the owner allows it**: both taggers run over a sample of tagged files, nothing is written to the library, and the report gives precision and recall per kind (character, general) against the owner's answers. Until then, PixAI.
- **The ONNX file**: the DeepGHS export at commit `d8cf666911a2c3d10d586d7823259192313c7eb7`, with `model.onnx`, `selected_tags.csv` (with the series map) and `preprocess.json`, pinned by SHA-256. DeepGHS publishes the `imgutils` library that serves these files and is the usual source of tagger exports. If its export fails the known-answer test, we export the official weights once by hand and pin that file by SHA-256 in the manifest.
- **Not in the catalogue**: Camie (GPL-3.0, section 11), Z3D (no terms), DeepDanbooru (superseded), Florence-2 (a captioner; phase 5 has Qwen), RAM++ (no ONNX export, photo labels outside the Danbooru vocabulary).

**JoyTag for photos (the owner's answer).** About a fifth of the library is photographs (reddit, cosplay, references), which PixAI and WD tag poorly: Danbooru is 0.3 % photographs. JoyTag uses the same Danbooru names, so its tags meet PixAI's in the merge, and was trained on photographs as well.

- **Files**: `fancyfeast/joytag` at commit `6b7f16331a6ccf0fdce37d5a9564715f6e772b22`: `model.onnx` (366 MB) and `top_tags.txt` (5,813 names, one a line), pinned by SHA-256. Apache-2.0, not gated.
- **Its entry**: the family `danbooru-tagger`, run by the same worker runner; pre-processing as in the table; `output.activation` `sigmoid`, since this file gives logits where PixAI's and WD's give probabilities (a field the worker applies, named in the entry); no namespaces, so every name is looked up as `general` is (any kind with a single match: `cosplay`, `photo_(medium)` and a known character's name still find their tags); a floor of 0.3 and trust 0.8, below PixAI's 0.9, as its card's F1 is lower.
- **Cost**: on 30,000 photos, about 5 minutes of GPU time (estimated).
- **It runs only on photos**, decided by a condition in its role, not by code (below).

**Which files a tagger runs on: a condition in the role.** A role may carry `when`, a condition on the file that the scheduler checks before handing it over. The catalogue entry gives the default (`"when": {"tag": {"type": "medium", "name": "photo"}, "min": 0.5}` for JoyTag); the role keeps it.

- **The check**: the file has the named tag confirmed, or does not have it rejected and the classifier scores it at `min` or more. For photo against drawing the classifier's phrase rule for the medium `photo` (section 8) already scores every embedded image, so the check costs nothing more; a file is not due for JoyTag until it has that score.
- **The owner overrides per file** by confirming or rejecting the medium `photo` on it, which also teaches the classifier (0044), **and per folder** with a rule in the folder's menu ("Photo tagger: as found, always, never"), inherited by the folders below. The rule is stored by role, not by model, in a new table `role_rules` (section 10), so a later tagger in the same role keeps it.
- **When the answer changes** (a confirm or reject of `photo`, a new score across 0.5, a folder rule), the file is due for the role again; a file that no longer matches loses that model's evidence, and the merge drops its suggestions, as with a change of content (0012).
- **Generic**: `when` names a tag by type and name and a score, nothing about photos or JoyTag. A tagger for screenshots, or for sketches, is an entry with another `when`. The registry evaluates it through one store query (`FilesMatching`), and the `Tagger` interface does not change (section 15).

**Thresholds the worker applies** (the floor of what becomes evidence; the merge decides the rest):

| Kind | Stored from | PixAI's card | Why lower |
|---|---|---|---|
| General | 0.25 | 0.30 | So the merge's unsure band (0.3 × trust) has something to show |
| Character | 0.5 | 0.75 to 0.85 | A score of 0.5 to 0.75 becomes "unsure", never a suggestion alone (below) |
| Rating (WD) | not stored | | Not a tag of this library |

**How their names reach the library's tags**, through the existing merge (0045 §3) without new rules. Each tagger's namespaces, thresholds and trust below are in its catalogue entry (section 15), not in code:

- **Each raw tag is evidence** of producer `tagger`, the model's ID as `model`, kind `raw_tags`: `{name, ns, score}`. `ns` is `general` or `character`; a character's series from the map comes as a second raw tag with `ns` `copyright` and the character's score × 0.9.
- **The key** is `tagkey.Alias` (`_` as a space, NFKC, lower case), looked up by kind where `ns` gives one: `character` is a character, `copyright` a series, `general` any kind with a single match. A match through the alias table is the canonical tag, so an owner's "Raiden Shogun" with the alias `raiden_shogun` gets the tagger's votes.
- **Trust 0.9** for the tagger (cap 0.8 for rank 4, 0045): a character at 0.85 gives 0.77, a suggestion; at 0.6 it gives 0.54, unsure. A general tag at 0.3 gives 0.27 and is dropped, at 0.5 unsure.
- **Agreement with a sidecar** adds up across ranks: a `.txt` sidecar's `hatsune_miku` (0.8) and the tagger at 0.9 (0.8, capped) make 0.96.
- **Housekeeping names** (0045's built-in list) are dropped as before.
- **Unknown names**: a character or series name the library does not know is a New name in review at once, grouped by key, with its series proposed when the character's tag is made. **An unknown general name waits until it is on 20 library files** at 0.5 or more before review lists it, so 9,741 general names do not flood New names; the count comes from the existing index of New-name keys to files (0045). The owner's bulk "Create as their kinds" settles many at once.
- **AI prompts as support** (0045 §5): an A1111 prompt's words, split as 0045 says, are raw tags of producer `embedded_metadata`, kind `prompt`, trust 0.4, known tags only, and counted only for a candidate another producer also gives. A prompt alone never makes a suggestion.

### 4. Downloaded models go into a folder next to the app, which the owner can change (the owner's decision)

- **The default is `models` in the program folder**, beside `reflib.exe`, as the portable layout keeps everything of the app together ([build.md](../build.md): `<program folder>` holds `reflib.exe`, `rlworker.exe` and the libvips DLL). Settings › Models shows the folder, its drive's free space and "Change"; the model manager shows it above the catalogue. The setting `models.folder` in `library.db` is empty until the owner changes it, and empty means the default, so a program folder copied elsewhere takes its models with it.
- **A program folder that cannot be written** (a read-only drive or share, a folder of Windows' such as Program Files under an installer later, a drive that refuses the test file the app makes there and closes with delete-on-close): there is no default, and the first download asks the owner to choose a folder, suggesting the fixed local drive with the most free space. The manager says why.
- **The runtime pack goes in the same folder**: `<folder>\runtime\<pack version>\` beside `<folder>\models\<model ID>\`. One choice for all the gigabytes, one place to free. Each model's folder holds its files, its manifest as installed, and its licence texts (section 11).
- **A download** writes `<name>.part`, resumes from it, checks the size and SHA-256 from the manifest, and renames the file when whole (as the export does, 0046). It checks the free space first: the files' sizes plus 10 %; too little is an error naming both numbers, before a byte is written, with "Change folder" beside it. A disk that fills during the download keeps the part file and stops the download with the same error; it resumes once there is room. A drive that turns read-only meanwhile stops it the same way.
- **A missing folder** (a drive unplugged, renamed, a letter changed): the model features say "The models folder is not there" with the path, the backlog's model jobs are held without counting an attempt, browsing and everything without models works. The owner reconnects the drive, picks another folder, or downloads again. Nothing is downloaded again by itself.
- **Changing the folder:**
  - **On the same drive**, the folder is moved by a rename: one step, nothing copied, nothing deleted.
  - **To another drive**, the files are copied, each checked against its SHA-256, the setting changed, the worker restarted with the new paths, and only then the old copies dealt with: **sent to the recycle bin through `Platform.Trash`, only while "Allow deleting files" is on** ([0033](0033-deleting-is-an-option-with-guards.md)). With the switch off, they stay where they were, and the screen lists the old folder with "Show in Explorer". The guards of 0033 hold, with one change for files that have no library row: instead of a row's size and time, Go checks each file's size and SHA-256 against the installed manifest, so only our own downloads are ever sent.
  - **A copy that fails** (no room, a read error) leaves the old folder in use and in place, removes nothing, and says which file failed.
- **Removing a model** from the manager is the same: its files go to the recycle bin only with the switch on; otherwise the row is removed and the files listed to remove by hand.

0014 is edited in place to say this.

### 5. Find similar: a plain scan in Go, no index

**The cost at 150,000 vectors of 1,152 numbers** (estimates; nothing run):

- 173 million products per query. A half is turned into a float by a table of 65,536 floats (256 KB, held in the CPU's cache), then a multiply-add: about 1 ns a number on one core, so about 170 ms on one core.
- Split across 8 goroutines over slices of the vectors, about 25 to 40 ms. Reading 346 MB from memory takes about 12 to 20 ms at the machine's bandwidth: the floor.
- The best 200 kept in a heap per goroutine and merged. "Find images like these" scans once with the normalised mean of the selection's vectors (0044). A text search adds one `embed` of its tokens, about 10 to 30 ms on the GPU.
- So under 200 ms with room, and no index to build, update or trust.

**An index** (HNSW or cells) was weighed: a graph of 150,000 nodes is 20 to 40 MB and minutes to build in Go, inserts are fine, deletes are awkward, and recall is below 100 %. Not needed below about a million vectors; the scan is exact. Int8 vectors in memory (half the room and faster) are the next step if the scan is too slow, not an index.

**Vectors in memory are loaded on first use and let go when idle**, which changes 0027's "loaded at start" (edited in place once agreed): 346 MB held from start would break the plan's 500 MB for browsing without models. The first find similar, text search, classifier score or group build after a rest loads them with `EachVector` (about 1 to 1.5 s, shown as "Loading the image index"); they are let go after the window has been hidden 5 minutes, as the webview is ([0040](0040-the-app-keeps-running-in-the-tray.md)). The background jobs that score every vector stream from `vectors.db` when nothing is loaded.

**A unit benchmark for later**, written with the code and run only when the owner asks, never in `wails3 task test`: `BenchmarkSimilar150k` in `internal/vectors`, over 150,000 seeded random unit vectors of 1,152 numbers at half precision, the query timed with 1, 4 and 8 goroutines; a test beside it checks the scan's top 200 against a float64 reference. It is a Go benchmark, not `cmd/measure`, and does not touch the owner's folders.

**What the owner sees**: "Find similar" in a file's context menu and the viewer, "Find images like these" for a selection, each opening a tab with the results in order and their similarity, and the folder scope of search (0045 §8) as a filter. Text search by description is section 9.

### 6. `vectors.db`: 32 KB pages

A row of 1,152 halves is about 2,350 bytes with its key. At 4 KB pages only one fits a page (two would need 4,700 bytes): 614 MB for 150,000. At 32 KB, 13 fit: 378 MB (calculated). 64 KB gives 364 MB for twice the read per lookup. **Recommended: 32 KB**, set by a migration of `vectors.db` that runs outside a transaction (`PRAGMA page_size = 32768; VACUUM;`), as `thumbs.db`'s incremental vacuum does (0031). The file holds nothing yet, so the `VACUUM` costs nothing.

### 7. Look-alike groups

**What they are, against duplicates:**

| | Duplicates (`internal/dupes`) | Look-alike groups |
|---|---|---|
| Finds | The same picture: the same bytes, or the same picture resized or recompressed | Different pictures alike in content: one character, one set, one scene, one style |
| By | Size and MD5; the perceptual hash within 6 bits | The embedding's cosine similarity |
| Action | Keep one, send the others to the bin (0033) | Look at them together, tag all at once ("name a cluster once", [0010](0010-typed-tags-and-character-identification.md)), select them, compare; never a delete |
| Depends on | No model | The active embedding model |

A duplicates group counts as one member in a look-alike group (its kept copy), so the same picture twice does not make a group by itself.

**The method: cells, nearest neighbours, then mutual pairs.**

1. **Cells.** k-means in Go on the active model's vectors, about √n cells (400 at 150,000), 20 rounds, seeded so the same vectors give the same cells. About 1.4 × 10¹² products: 3 to 5 minutes of CPU at below-normal priority (estimate).
2. **Neighbours.** For each file, its 10 nearest among the files of its own cell and the 2 cells nearest to it (about 1,100 vectors, not 150,000): about 2 × 10¹¹ products, under a minute. Approximate, which is enough for groups; find similar stays exact.
3. **Groups.** Two files are joined when each is among the other's 10 nearest and their cosine is at least τ. A group is a connected set of joined files, of 3 or more. A set larger than 300, or whose mean similarity falls below τ − 0.05, is split by raising τ inside it by 0.02 steps, so a chain of "each a little like the next" does not make one giant group.
4. **τ** starts at 0.85 (a guess for SigLIP 2 images; there is no honest way to get it from generated data). The groups screen has "Tighter" and "Looser", which move τ by 0.03 and rebuild the groups from the stored neighbours in a second or two. Checked on the owner's library only when the owner asks.

**Incremental as files arrive.** A new vector finds its cell (400 products), its 10 neighbours in that cell and the 2 next (about 1,100), and the neighbours whose own 10th is less similar than the new file take it in. The groups touched are joined again. Under 5 ms a file. A removed file leaves its groups and its neighbours' lists. The cells are made again when the library has grown by a fifth since they were made, or the model changes, as one heavy background job (0021).

**Stored in `vectors.db`** (they are made again from the vectors, like the vectors, and are tied to a model); **the owner's answers in `library.db`** (section 10).

**Not decided by the groups**: tags. "Tag all" puts a tag on every file of the group by hand (0034), one step of undo (0046).

### 8. The classifier's starting numbers, and where its rules live

0044 decides the mechanism; these are the starting values, chosen on generated data and checked on the owner's tags only when the owner allows (read only, as section 3's comparison).

**The generated data** (`internal/classify/classtest`, seeded): tags as clusters of unit vectors of 1,152 numbers around a centre, with spreads from tight (mean cosine to the centre 0.8, like one character in one style) to scattered (0.55, one character in many styles), pairs of near clusters (centres at cosine 0.9, like look-alike characters), 5 % wrong labels, and 150,000 background vectors. The test reports precision and recall at each minimum and threshold, so the values below are the smallest at which a tight cluster reaches precision 0.9 at the threshold.

**Starting values:**

| Rule | Starts at | Score written as evidence |
|---|---|---|
| Phrase (zero-shot) | A description, or a category's phrases | SigLIP's own sigmoid of the cosine (`logit_scale`, `logit_bias` from the manifest); from 0.3 |
| Centroid | 5 positives | Calibrated probability from 0.5 |
| Linear | 5 negatives, and at least a fifth as many as the positives | Calibrated probability from 0.5 |

- **Calibration without negatives**: the centroid's cosine is mapped to a probability by Platt scaling, with the positives' leave-one-out cosines as one class and 2,000 random library vectors not confirmed for the tag as the other, weighted by half (most are true negatives). With rejections, they join the negatives at full weight.
- **The linear rule**: L2-regularised logistic regression fitted by gradient descent in Go (a few hundred examples, a few hundred rounds: milliseconds), the same background vectors as weak negatives, calibrated by 5-fold cross-validation once there are 20 examples.
- **Trust in the merge**: 0.9 for an example rule, 0.55 for a phrase rule (rank 5, cap 0.75). A phrase rule alone gives at most 0.55: unsure, never a suggestion. An example rule at 0.67 or more is a suggestion alone.
- **Medium** competes: the medium rules' probabilities are compared per file, the merge's conflict rule does the rest (0044).
- **Re-scoring**: a confirm or reject marks the tag due; the classifier refits it within a few seconds in the background, scores every vector, and writes evidence for the files whose score crossed 0.5 either way, marking them for the merge.

**Where the rules live**: two new tables in `library.db` (section 10): `classifier_rules` and `classifier_due`.

### 9. Text search by description

Open (question 15). Recommended: built last in phase 4, as syntax only, with the "Describe" button later. The search line (0045 §8) gains **`like:"a knight in golden armor at dusk"`**: the text is embedded once, the files of the scope are ranked by cosine, and the other terms filter as before. Later, "Describe" in the search strip types it for the owner. "Best match" is the order while it is present. Without an embedding model it is an error under the field, as an unknown tag is. The command line and the MCP server share the syntax ([0028](0028-command-line-and-mcp-server.md)).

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
```

- Triggers on `file_tags` (a confirm or reject) and on `tags.description` mark `classifier_due`, as `search_due` is marked (0045).
- `role_rules`: a folder's rule for a conditional role (section 3), the nearest folder's rule counting. A role's `when` itself is in the installed manifest, not a column.
- `lookalike_dismissed`: "Not alike" on a group stores each member with the group's medoid as anchor; "Take out" stores one file. A rebuilt group whose medoid and most members were dismissed together stays hidden. File IDs, not vectors, so a model change keeps the answers.
- Settings rows: `models.folder`, the governor's values (section 12), the tagger's thresholds.

**`models` and `model_roles` store methods**, in `sqlitelib`, `memlib` and `libtest`: `PutModel` (the manifest as installed), `Models`, `Model(id)`, `DeleteModel` (the row; its files are section 4's business), `Roles`, `SetActive(role, id)`, `SetPending(role, id)`, `PromotePending(role)` (the switch of 0014, one transaction). **A role carries the file kind it serves**, and a slot for a conditional tagger: `embedder:image`, `tagger:image` and `tagger:image:photo` in phase 4, so a tagger for video or audio later is another row (section 15). `model_roles.role` is free text and holds nothing yet, so this needs no schema change.

**No column is needed for other kinds**: `evidence`, `jobs` and `vectors` are keyed by view kind, producer and model already ([0015](0015-extractors-and-describers.md), [0031](0031-stores-for-thumbnails-and-vectors.md)), and a model's kinds, inputs, vocabulary and trust are in its manifest, the JSON of `models.manifest`.

**`vectors.db`**, new migrations (`sqlitevec`, `vectors.Memory` and `vectest` in step):

```sql
-- the page size: outside a transaction, as section 6 says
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
    group_id INTEGER NOT NULL,
    PRIMARY KEY (model_id, file_id)
) STRICT;
CREATE INDEX lookalike_groups_group ON lookalike_groups (model_id, group_id);
```

New `VectorStore` methods: `GetVectors(model, files)` (a selection's mean, a rule's examples), `PutCells`, `Cells`, `PutNeighbours`, `EachNeighbours`, `ReplaceGroups`, `Groups` (paged, with size and medoid), `GroupOf(file)`, and `DeleteModelData(model)` with the vectors' sweep of deleted files reaching the new tables.

### 11. Licences shown in the app

**In the manifest**, for every model and for the runtime pack, per file group: the licence's SPDX ID (or `LicenseRef-<name>` for one without), a plain line on what it allows, the source (repository and commit), the model card's address, and the licence text: as a file downloaded beside the model with its SHA-256, or its address with its SHA-256 when the repository holds none.

**Before a download**, the model manager shows on each model its licence's name, the plain line, a link to the model card and "Read the licence" with the full text. **"Accept and download"** starts it; the owner's acceptance is stored with the installed manifest (the licence's SHA-256 and the time). A new version of a model with a different licence text asks again.

**The runtime pack** is shown and accepted the same way, with three parts:

| Part | Licence | Where it comes from |
|---|---|---|
| ONNX Runtime with its CUDA provider | MIT, with its `ThirdPartyNotices.txt` | Microsoft's release on GitHub |
| CUDA runtime libraries (cudart, cuBLAS, cuFFT as ONNX Runtime needs them) | NVIDIA CUDA Toolkit EULA: proprietary; the files listed in its Attachment A may be shipped only in binary form with an application, with its terms passed on | NVIDIA's own redistributable archives, fetched by the owner's machine |
| cuDNN 9 | NVIDIA cuDNN Software License Agreement: proprietary, with similar terms | The same |

We do not host or ship NVIDIA's files: the app fetches them from NVIDIA onto the owner's machine, which is the use their licences allow. The texts come with the archives and are kept in the pack's folder. Attachment A of the CUDA 13 EULA is read again before any release, as `THIRD-PARTY-NOTICES.md` already says.

**Afterwards, in About › Licences** (board 17), a new section **"Downloaded models and runtime"** under the existing ones, in the same rows: name, version, licence, a row that opens the full text. It lists what is installed, read from each model's folder and the pack's folder, so it shows offline; a line above it says these were downloaded by the owner and are not part of the app. `internal/notices` (the shipped components, generated at build time) does not change; the new section comes from the model manager. A folder that is missing shows its rows with "The models folder is not there".

**`THIRD-PARTY-NOTICES.md`** lists what a build ships. Downloads are not shipped, so it keeps one section, "Downloaded on the owner's request, not shipped", with ONNX Runtime, CUDA and cuDNN, and one row per catalogue model (licence, source), saying that the app shows each licence before download and in About. `go-sentencepiece` and `google.golang.org/protobuf` are shipped and get rows in its compiled-into-the-app table, and in `docs/build.md`, in the change that adds them.

**A licence that is non-commercial, copyleft or unclear:**

- **Not in the default catalogue.** The catalogue is what the app offers in one click; it lists only licences that let the owner use the model for anything, without terms passed on to what it produces: Apache-2.0, MIT, BSD, and the like. So Camie (GPL-3.0; whether the GPL reaches weights is unsettled, and the code that loads it would be ours), Z3D ("other" with no terms), and any CC-BY-NC model stay out.
- **If the owner adds one by hand later** (a manifest entry, [0014](0014-model-management.md)'s "maybe later"), the manager shows a note on it in the warning colour: "Non-commercial licence" or "Licence not clear", with the link, and asks for the acceptance as for any other.

New downloads for the notices:

| Download | Licence | Source |
|---|---|---|
| SigLIP 2 so400m/16-384, fp16 ONNX, `tokenizer.model` | Apache-2.0 | `google/siglip2-so400m-patch16-384`; ONNX by `onnx-community` |
| SigLIP 2 base/16-384 (the light choice) | Apache-2.0 | `google/siglip2-base-patch16-384`; `onnx-community` |
| PixAI tagger v0.9, ONNX | Apache-2.0 | `pixai-labs/pixai-tagger-v0.9`; ONNX by `deepghs` |
| WD EVA02-Large tagger v3 | Apache-2.0 | `SmilingWolf/wd-eva02-large-tagger-v3` |
| JoyTag, ONNX and its tag list | Apache-2.0 | `fancyfeast/joytag`; code `fpgaminer/joytag` |
| ONNX Runtime GPU | MIT | `microsoft/onnxruntime` releases |
| CUDA runtime, cuDNN 9 | NVIDIA's licences | NVIDIA's redistributable archives |

NVML (section 12) is part of NVIDIA's driver, already on the machine; it is called, not shipped or downloaded.

### 12. The pause rules

**The readings**, every 2 seconds from NVIDIA's management library (`nvml.dll`, installed with the driver), loaded at run time with `golang.org/x/sys/windows` and no cgo, behind `contracts.Platform` (`GPUUsage`) in `internal/platform`, with `other.go` and `fake.go` saying "not available":

| Reading | NVML call | Used for |
|---|---|---|
| Use of the GPU by each process | `nvmlDeviceGetProcessUtilization` (samples since the last read) | Others' use: the sum of every process but the app and the worker |
| Use of the video encoder and decoder | The same, its `encUtil` and `decUtil` | Recording or streaming (NVENC) counts as use |
| Memory free and total | `nvmlDeviceGetMemoryInfo` | Whether a model fits before `load_model` |
| Memory per process | `nvmlDeviceGetComputeRunningProcesses_v3`, `...GraphicsRunningProcesses_v3` | Shown in Settings; often not given on consumer cards under WDDM, so never needed |
| Whole-card use | `nvmlDeviceGetUtilizationRates` | The fallback when per-process use is not given: counted only while the worker is idle |

**Starting thresholds**, to be measured on the owner's machine only when the owner asks ([0039](0039-measuring-performance-on-request.md)):

- **Hold heavy work** when others' GPU use averages 15 % or more over 10 seconds, or their encoder use 10 % or more.
- **Resume** after others' use stays under 5 % for 2 minutes (the quiet period of 0021).
- **A model loads** only when the free memory is at least its manifest's estimate plus 1 GB; otherwise its jobs wait and the pill says why.
- **Unload models** after 10 minutes held (0021).
- **A full-screen program and battery** stay as built in phase 1a.

**The program list** starts empty: launchers such as Steam run all day in the tray, so a list with them would hold the work for ever. Settings › Background work has "Add a program", which offers the programs running now by name, and a field for a name. A listed program holds heavy work while it runs.

**Set hours**: off by default; when on, 01:00 to 07:00 to begin with, the owner's to change. Outside them, heavy work waits; a full-screen program still holds it inside them.

**"Run now"** in the status pill ignores the GPU, the program list and the hours (not a full-screen program, not battery) until the queue is empty or for 2 hours, whichever is first. **"Pause for an hour"** holds all background work for an hour.

### 13. The worker's protocol additions

The methods are in [protocol.md](../design/protocol.md). No side speaks the model methods yet, so their shape is settled now; everything else is an optional field, and the protocol stays version 1. Golden transcripts gain lines in `inference.jsonl` and `lifecycle.jsonl` and a new `batching.jsonl` and `model-errors.jsonl`, LF like the rest.

- **The input carries its kind.** `tag` and one method **`embed`** (in place of `embed_image` and `embed_text`) take `input`: an object with `kind` and that kind's fields, `{"kind": "image", "path": ...}` or `{"kind": "tokens", "ids": [...]}` in phase 4. A later kind is a new `kind` value with its own fields (an audio clip: `path`, `start_ms`, `end_ms`; raw bytes: `path`, `offset`, `length`), which the worker answers with `unsupported` until it has that pre-processing. Video needs none: its frames are image inputs the extractor wrote. `load_model` gains `inputs`, the kinds the model reads, and `preprocess` becomes one object per input kind. The golden lines of `embed_image` and `embed_text` become `embed`, and the method names in `contracts/protocol.go` with them.
- **`load_model`** gains `max_batch` (default 16; 1 runs one at a time) and `batch_wait_ms` (default 10): the inference thread runs a batch when it is full or the oldest request has waited that long. The family `danbooru-tagger` replaces `wd-tagger` (the old name stays accepted); `preprocess` gains `interp` (`bilinear` or `bicubic`) and `pad_rgb` (the padding colour, white by default). `image_output` and `text_output` name the output tensors (`pooler_output` for SigLIP 2). `activation` (`none` by default, or `sigmoid`) is applied to a tagger's output, for a file that gives logits (JoyTag). The golden's `tokenizer_file` is dropped: the worker never tokenizes.
- **`embed`** takes `encoding`: `"f32"` (the default, the JSON array of today) or `"f16"`, which returns `vector_f16`, base64 of the half-precision vector exactly as `vectors.db` stores it (`internal/vectors.Encode`): 3 KB a vector instead of about 12 KB of JSON, and no second rounding.
- **`tag`** takes `thresholds`, per `ns` (`{"general": 0.25, "character": 0.5}`), beside `threshold`, which stays the floor for any `ns` not named. Results carry `ns` as the labels file gives it.
- **One decode for two models**: the worker keeps the last 32 decoded images, keyed by path, size and modified time, for 10 seconds, so a `tag` right after an `embed` of the same file decodes it once. The app sends the two back to back. Nothing in the protocol changes for it.
- **In flight**: model requests get their own allowance of 32 (two batches of 16) beside the 8 of thumbnails, so the backlog can fill batches without slowing what is on screen.
- **Replay after a restart** (0005), in `internal/worker/supervisor.go`: the supervisor keeps the last successful `load_runtime` and every loaded model's `load_model` params, in order. After any start, a crash or the start after a rest (0040), it sends `hello`, `load_runtime`, then each `load_model`, before handing out model work. A crash during a `load_model` counts against that model; after three, it is marked failed, not replayed, and the manager says so. An `out_of_memory` on replay holds that model's jobs and tells the governor.
- **Deadlines** stay: a batch wait is milliseconds inside the 60 seconds.

### 14. The screens the boards must draw

Existing boards to change and new ones (45 on), each from design-system components, agreed before UI code:

1. **Models** (board 9, redrawn): the catalogue per role (embedder, tagger), each model with its size, memory, licence line and "Read the licence"; "Accept and download" with progress, pause and resume; active and pending, the re-embed's progress; remove. A non-commercial or unclear licence's note. The known-answer test's failure as a state.
2. **The models folder**: Settings › Models with the folder (next to the app by default), its free space, "Change", the states "not there", "full" and "cannot be written" (with the choice of a folder), and the move's progress and outcome (old copies in the bin, or left and listed).
3. **The GPU pack**: what it is, its three licences to accept, the download, a version that does not match, and the CPU fallback's notice ([0007](0007-ml-runtime-without-python.md)).
4. **Find similar** (board 25, redrawn): the results tab from one file and from a selection, with similarity, scope and "Loading the image index".
5. **Text search**: `like:` in the search line and the error without a model; "Describe" in the strip later (question 15).
6. **Look-alike groups** (board 11, redrawn): the groups as a tab like Duplicates, each with its count and preview, "Tighter" and "Looser", open, select all, tag all, "Not alike", "Take out"; the progress while cells are made.
7. **Pause settings** (board 7's Background work, and board 6's queue): the modes, the GPU reading live, the program list with "Add a program", set hours; "Run now" and "Pause for an hour" in the status pill and its reasons ("Another program is using the graphics card").
8. **Review's new suggestions** (board 4 and the viewer's panel, board 39): the producers tagger and classifier in "Found from" ("PixAI tagger, 92 %", "Your examples: 12 confirmed, 3 rejected", "Description"); New names from the tagger with their series proposed; the 20-file gate's note.
9. **Tags with a description** (board 27): "Suggest tags" and "Find images for this tag" on embeddings alone, as 0036 places in phase 4.
10. **The tag manager** (board 38): per tag, how it is scored (not scored, from its description, from N examples) and "Find images for this tag".
11. **About › Licences** (board 17): the section "Downloaded models and runtime".
12. **The comparison of taggers**: when allowed, its progress and its report per kind.
13. **The photo tagger's rule**: in a folder's menu, "Photo tagger: as found, always, never"; in the viewer's panel, which taggers ran on the file and why one did not.

### 15. Taggers and embedders: one Go interface each, described by their catalogue entry

Owner's decision: taggers are generic. PixAI and WD are swapped today; later a tagger may run in the worker, on a model server or in Go, and may read video, audio, documents or raw bytes. So a tagger is a **Go interface with one small API** and a **catalogue entry** that holds everything particular to a model. AGENTS.md allows an interface where implementations are swapped, and these are. This builds on [0015](0015-extractors-and-describers.md)'s extractors and views and does not repeat them.

**Only two things are kind-specific:**

- the **extractor** for a file kind ([0015](0015-extractors-and-describers.md)), which turns a file into views;
- the **pre-processing** of an input kind, in the worker (or on the server, or in the Go tagger).

The scheduler, the registry, `models` and `model_roles`, the evidence, the merge's trust, review and the model manager name no tagger and no kind.

#### The API in `internal/contracts` (standard library only)

`contracts.Describer` (one call returning tags, a caption and an embedding) has no implementation yet. It is replaced by `Tagger` and `Embedder`; phase 5's captioner gets its own in the same pattern. `View`, `ViewRef`, `Extractor` and `Aggregator` stay as 0015 has them.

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
	Trust      float64     // the merge's trust for its evidence (0045)
	Licence    Licence
}

// Accepts reports whether the model reads files of this kind.
func (m ModelInfo) Accepts(k MediaKind) bool

// Vocabulary is how a tagger's raw names map onto the library's tags.
type Vocabulary struct {
	Size       int                // how many names it can give
	Namespaces map[string]TagType // "character": TagCharacter, "copyright": TagSeries; missing: any kind
	Ignored    []string           // namespaces never stored, such as "rating"
	Thresholds map[string]float32 // per namespace, the floor below which nothing is evidence
}

// Licence is a model's terms, as shown before download and in About.
type Licence struct {
	SPDX    string // "Apache-2.0", or "LicenseRef-..." for one without an ID
	Summary string // the message key of the catalogue's plain line
	CardURL string
	Text    string // the path of the text kept with the model's files
}

// Input is one view of one file, as an extractor made it.
type Input struct {
	File FileID // 0 for text of no file: a search, a tag's description
	View View   // its Ref.Kind says which payload is set
}

// TagResult is a tagger's answer for one input, in the order given.
type TagResult struct {
	File FileID
	Ref  ViewRef
	Tags []RawTag // name, namespace and score, as stored in evidence
	Err  error    // this input only: a missing or corrupt file; the others stand
}

// Tagger gives raw tags for views.
type Tagger interface {
	Info() ModelInfo
	// Tag answers a batch. Its error is for the whole batch (no runtime,
	// ctx cancelled); one bad input sets only its own Err.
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
// as the images of the same model.
type Embedder interface {
	Info() ModelInfo
	Embed(ctx context.Context, in []Input) ([]EmbedResult, error)
}
```

- **`View` gains nothing in phase 4**: `ImagePath` and `Text` cover an image and a text. A later kind adds one payload field (an audio clip's path and range, a byte range) and a `ViewKind` constant.
- **One `Embed` for images and text**, since SigLIP 2 does both in one space and the classifier and text search need both. A text input has `File` 0 and `View.Text`; the embedder tokenizes it in Go (section 2). `EmbedImage` and `EmbedText` apart would double the interface for one model.
- **A tag's kind comes from its namespace through `Vocabulary`**, not from the tagger: the merge learns from PixAI's entry that `character` is a character and `copyright` a series (section 3). A tagger with other namespaces is an entry, not code.
- **Batches are the scheduler's unit**: up to 16 inputs, one `Tag` call, the results written, the governor asked before the next. A pause or a quit cancels `ctx` between batches; a batch in flight finishes ([0021](0021-activity-aware-background-work.md)).

#### The registry and the scheduler

`models.Registry` is a struct in a new package `internal/models`, not an interface: there is one. It is built from the installed catalogue entries and `model_roles`, and built again when a role changes:

```go
func (r *Registry) Taggers(k MediaKind) []Role             // the active tagger roles that accept k, each a Tagger and its When
func (r *Registry) Embedder(k MediaKind) (Embedder, bool)   // the active embedder for k
func (r *Registry) Info(id string) (ModelInfo, bool)        // any installed model: name and trust for old evidence
```

- **A role's condition** is data: `Role{Name string; Tagger Tagger; When *When}`, with `When{TagType TagType; TagName string; Min float64}` in `internal/models`. The scheduler asks the library once per batch which files match (`FilesMatching(files, when, role)`, in `memlib`, `sqlitelib` and `libtest`: a confirmed tag, or no rejection and a classifier score at `Min`, with the nearest folder's `role_rules` first). No tagger knows it has a condition.
- **A file is due** for a model when the model accepts its kind, its role's condition holds, and the file has no evidence of that producer and model ID. The job is `describe` with the producer and model ID, as `jobs` is keyed already (0015).
- **The scheduler** runs the extractor for the file's kind, hands the views to each accepting model in batches, and writes each result as evidence: producer `Info().Producer`, model `Info().ID`, kind `raw_tags`, keyed by the view (kind, index, time). An embedding goes to `vectors.db` under the model ID and view, then its marker row (0027).
- **The merge** takes trust per model from `Info(id).Trust`, and 0045's trust for the producer when a model's entry is gone.
- **Review and the manager** show `Info(id).Name` and the licence, with no code per tagger.
- **Roles carry the kind**: `tagger:image` and `embedder:image` (section 10). A video tagger later is the role `tagger:video`: a row, not a migration.

#### The implementations

| Implementation | When | How it answers |
|---|---|---|
| **The worker runner**, `models.WorkerTagger` and `models.WorkerEmbedder` | Phase 4 | One `tag` or `embed` request per input, the whole batch at once (the worker batches them for the GPU), with `load_model`'s params from the entry. One type serves PixAI and WD: they differ only in their entries |
| A model-server tagger | When one is wanted | Posts the view to the server's address with the HTTP client of [0008](0008-two-tier-image-description.md) and reads tags back |
| A Go tagger | When one is wanted | Reads the view in Go: keywords from a document's text, a format's own tags from its bytes |

A runner is one type per place a model runs (`runs_in`), never one per model.

**The catalogue entry** gains, beside 0014's fields (files, sizes, SHA-256, memory, licence): `runs_in` (`worker`, `server`, `go`), `file_kinds`, `inputs`, `preprocess` per input kind (opaque to Go, handed to the worker), `output` (`tags` with its labels file and columns, or `vector` with `dim`), `vocabulary` and `trust`. Phase 4 accepts `runs_in: worker`, `file_kinds: [image]` and the inputs `image` and `text`; any other entry shows in the manager as "Needs a newer version of the app" and is not offered.

**What a future kind adds**, and nothing more:

1. an `Extractor` for its file kind, and, unless its views are images or text, a `ViewKind` with its payload field (a video's frames are image views, so video needs no new input kind);
2. the pre-processing of that input kind in the worker (an audio clip to a spectrogram), or none;
3. catalogue entries for its models.

No migration of existing data: evidence, jobs and vectors are keyed by view kind already (0015, 0031), roles by kind, and the manifest is JSON.

#### Testing

- **Fakes** in `internal/models/modeltest`: `FakeTagger` and `FakeEmbedder`, made from a `ModelInfo`, give tags and vectors from a hash of the view's path or text (the same every run), with errors per input and a delay that can be set, and record each batch.
- **Conformance tests**, `modeltest.RunTagger(t, func() Tagger)` and `RunEmbedder`: one result per input, in order; a bad input fails alone; a cancelled `ctx` stops before the next batch; `Info` is valid (an ID, kinds, trust from 0 to 1, a licence). They run against the fakes, against the worker runners over a scripted fake worker (as `internal/worker`'s tests already do), and against the real worker with `REFLIB_TEST_MODELS` set.
- **App tests** with fakes in the registry: the backlog writes evidence under each tagger's ID and view; a conditional role runs only on the files that match, a folder rule and a rejection override it, and a file that stops matching loses that tagger's evidence; a second tagger of the same kind writes beside the first; a pause stops between batches; the merge uses each model's trust; switching the active tagger keeps the old evidence and its trust.

### Done when

As in phases: the whole library is tagged and embedded in the background without a dropped frame in a game, and find similar answers in under 200 ms. Before that, as automated tests: the tokenizer matches every golden line; the known-answer tests pass with the models present; the classifier reaches its precision on the generated data; the scan's top 200 match the float64 reference; the worker's new goldens pass on both sides; the tagger and embedder conformance tests pass on the fakes and the worker runners; a worker killed mid-batch comes back with its models loaded and the batch's jobs re-run.

## Questions for the owner

Each with the recommendation first. The owner's answers of 2026-11-30 are given; 15 and 18 are open.

1. *Agreed.* **SigLIP 2 so400m/16 at 384 pixels, fp16, from onnx-community**, with base/16-384 in the catalogue as the light choice. Recommended: the best of the family within the card's means (84.1 on ImageNet against 80.6 for base); 512 pixels doubles the cost for 0.2; NaFlex later, once the square model works.
2. *Agreed.* **PixAI v0.9 as the default tagger, WD EVA02-Large v3 also in the catalogue**, and a read-only comparison of the two on your confirmed and rejected tags, only when you allow it, to settle which stays the default. Recommended: both Apache-2.0; PixAI knows a third more characters, newer ones, and their series; WD is more precise on general tags. The DeepGHS export is ungated and pinned; if it fails our test, we export the official weights once ourselves.
3. *Answered by the owner:* about a fifth of the library is photos, so **JoyTag is a second tagger, for photos only**: it runs on the files whose medium `photo` is confirmed or scored 0.5 or more by SigLIP 2's zero-shot rule, which every embedded image already has; the owner overrides per file (confirm or reject `photo`) and per folder (always, never). The routing is a `when` condition on the role, from the catalogue entry, checked by the scheduler; no code per tagger (section 3). RAM++, Florence-2, Camie, Z3D and DeepDanbooru stay out.
4. *Agreed.* **The tagger's unknown general names reach review only once on 20 files; characters and series at once.** Recommended: 9,741 general names would bury New names; characters are what you want named.
5. *Answered by the owner:* **the default models folder is `models` next to the app**, in the program folder, shown and changeable in Settings, with the runtime pack in it. A program folder that cannot be written means no default and a choice at the first download; a full drive stops a download before it starts, with "Change folder".
6. *Agreed.* **Moving the folder: a rename on the same drive; on another drive, copy, check, then the old copies to the recycle bin only with "Allow deleting files" on**, otherwise left and listed. Recommended: nothing lost if the copy fails, and the rule of 0033 holds.
7. *Agreed.* **The tokenizer is `go-sentencepiece`** (Apache-2.0), held to about 300 golden lines made once outside the product; our own reader if it fails one. Recommended: written for Gemma and tested against the reference; the goldens make either choice safe.
8. *Agreed.* **Find similar is a plain scan, no index; the vectors are loaded on first use and let go after 5 minutes hidden** (0027 edited). Recommended: 25 to 40 ms estimated, exact; and browsing stays under 500 MB.
9. *Agreed.* **`vectors.db` gets 32 KB pages.** Recommended: 378 MB instead of 614 MB.
10. *Agreed.* **Look-alike groups by cells, 10 nearest neighbours and mutual pairs, τ from 0.85 with Tighter and Looser**, stored in `vectors.db`, your answers in `library.db`. Recommended: minutes of CPU once, milliseconds per new file, no chains of loosely alike images.
11. *Agreed.* **The classifier's starting values**: 5 positives, 5 negatives and a fifth as many, written from a probability of 0.5, trust 0.9 for example rules and 0.55 for description rules, library vectors as weak negatives. Recommended: chosen on generated data; checked on your tags only when you allow it.
12. *Agreed.* **The pause thresholds**: hold at 15 % of others' GPU use over 10 s (encoder 10 %), resume after 2 minutes under 5 %, a model loads only with its memory plus 1 GB free, models unloaded after 10 minutes held. Recommended: a starting point, measured on your machine only when you ask.
13. *Agreed:* set hours and "Run now" are set in Settings. **The program list starts empty; set hours off, 01:00 to 07:00 when turned on; "Run now" for up to 2 hours.** Recommended: launchers in the list would hold the work all day.
14. *Agreed.* **Licences are shown and accepted before every download, and listed in About › Licences under "Downloaded models and runtime"; the default catalogue holds only permissive licences**; a model added by hand with a non-commercial or unclear licence gets a note. Recommended: you see the terms before the bytes, offline afterwards, and one click never fetches something with strings attached.
15. *Open.* **`like:"..."` for text search.** Recommended: build it last in phase 4, as syntax only in the search line (and so in the command line), and add the "Describe" button in the search strip later, once the owner has used it.
16. *Agreed.* **Half-precision vectors over the pipe and batches of 16**, as additions to protocol version 1. Recommended: a quarter of the bytes, no double rounding, and nothing breaks for an older side.
17. *Agreed.* **Taggers and embedders behind two small Go interfaces in `internal/contracts`**: `Tagger` (`Info() ModelInfo`, `Tag(ctx, []Input) ([]TagResult, error)`) and `Embedder` (`Info`, `Embed` over a batch, images and text alike), each model described by its catalogue entry; one worker runner serving PixAI and WD; a registry built from the catalogue and the roles; the extractor and the pre-processing the only per-kind code; `Describer` replaced; roles keyed by kind (`tagger:image`); `tag` and `embed` in the protocol take an input with a kind. Recommended: a new tagger is an entry, and one on a server or in Go a runner, with no change to the scheduler, the merge, review or the manager; a new kind of file is an extractor, a pre-processing step and entries, with no migration; phase 4 still builds only images.
18. *Open, drafted for the owner; not decided.* **Merging several tags at once, and mapping a tagger's names onto your tags.**
    - **Several tags merged in one action** in the tag manager: select tags, "Merge into…", one tag kept, the others' names becoming its aliases, one step of undo (0046). Today a merge takes two tags (0034).
    - **A tagger's names as aliases of your tags**: in review's New names, or the tag manager's "Names from sites", "Same as an existing tag" on a tagger's name (`raiden_shogun`) adds the alias, so every later suggestion of it arrives on your tag. This already works name by name (0045 §4); the question is whether to offer it in bulk, for example a list of the tagger's names that look like your tags (the possible-duplicates test of 0045 §9 run against the tagger's vocabulary), accepted together as one step of undo.
    - Possible answers: both in phase 4; the bulk merge now and the mapping later; or both later. No recommendation yet.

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
- **A Python-made tokenizer table shipped with the app**: covers only fixed phrases; text search needs any text.

## Consequences

- New dependencies: `github.com/eliben/go-sentencepiece` and `google.golang.org/protobuf`, with rows in `THIRD-PARTY-NOTICES.md` and `docs/build.md` when added.
- New migrations in `library.db` (`classifier_rules`, `classifier_due`, `lookalike_dismissed`, triggers) and in `vectors.db` (page size, `cells`, `neighbours`, `lookalike_groups`), with their store methods in both forms and shared tests.
- `internal/contracts` gains `ModelInfo`, `Vocabulary`, `Licence`, `Input`, `TagResult`, `Tagger`, `EmbedResult` and `Embedder`, and loses the unused `Describer` and `Description`; a new `internal/models` holds the registry, the worker runners and `modeltest`.
- `contracts.Platform` gains `GPUUsage`; `Trash`'s caller gains the manifest check for model files.
- `protocol.md`, its JSON Schema and the golden files gain the additions of section 13.
- [0014](0014-model-management.md) is edited for the models folder now (the owner's decision); [0027](0027-embeddings-in-their-own-file.md) for vectors loaded on first use, and `docs/plan.md` and `docs/phases.md`, once the owner agrees.
- The design system may need a licence block (name, plain line, text) and a warning note on a list row; it is added there first.
- Every speed here is an estimate. The owner's measurement, when asked, confirms them.

## Sources

- SigLIP 2: [paper](https://arxiv.org/abs/2502.14786) (table 1); [google/siglip2-so400m-patch16-384](https://huggingface.co/google/siglip2-so400m-patch16-384) (Apache-2.0, config, `preprocessor_config.json`, `tokenizer_config.json`); [onnx-community/siglip2-so400m-patch16-384-ONNX](https://huggingface.co/onnx-community/siglip2-so400m-patch16-384-ONNX); [onnx-community/siglip2-base-patch16-384-ONNX](https://huggingface.co/onnx-community/siglip2-base-patch16-384-ONNX).
- Taggers: [pixai-labs/pixai-tagger-v0.9](https://huggingface.co/pixai-labs/pixai-tagger-v0.9); [deepghs/pixai-tagger-v0.9-onnx](https://huggingface.co/deepghs/pixai-tagger-v0.9-onnx); [SmilingWolf/wd-eva02-large-tagger-v3](https://huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3) and its `selected_tags.csv`; [Camais03/camie-tagger-v2](https://huggingface.co/Camais03/camie-tagger-v2); [fancyfeast/joytag](https://huggingface.co/fancyfeast/joytag) and [fpgaminer/joytag](https://github.com/fpgaminer/joytag); [xinyu1205/recognize-anything-plus-model](https://huggingface.co/xinyu1205/recognize-anything-plus-model); [KichangKim/DeepDanbooru](https://github.com/KichangKim/DeepDanbooru); [toynya/Z3D-E621-Convnext](https://huggingface.co/toynya/Z3D-E621-Convnext); [microsoft/Florence-2-large](https://huggingface.co/microsoft/Florence-2-large).
- Tokenizer: [eliben/go-sentencepiece](https://github.com/eliben/go-sentencepiece) and [its write-up](https://eli.thegreenplace.net/2024/sentencepiece-bpe-tokenizer-in-go/).
- NVIDIA: [CUDA Toolkit EULA](https://docs.nvidia.com/cuda/eula/index.html); [cuDNN Software License Agreement](https://docs.nvidia.com/deeplearning/cudnn/sla/).
