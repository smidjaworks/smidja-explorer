# Phase 5 spike: the description models and the text embedder in llama-server

The spike of [ADR 0008](adr/0008-two-tier-image-description.md) and [ADR 0059](adr/0059-model-contracts-and-search-by-meaning.md), run on 2026-12-03 on the owner's card. It looks at:

- MiniCPM-V 4.6 and Qwen3.5-2B as description models in `llama-server`;
- Qwen3-Embedding-0.6B as the text embedder;
- the prompt and the output schema;
- what the app must pass to `llama-server` beyond what `LlamaArgs` builds today;
- the files, their checksums and their licences.

The owner allowed this spike's timings on 2026-12-03, as a request under [ADR 0039](adr/0039-measuring-performance-on-request.md), for this spike only. All the pictures are synthetic, generated for the spike: nothing of the owner's was read. The spike's programs (a Go bench and a Python picture generator) stayed in a scratch folder and are not in git; section 13 says where.

## 1. In short

| Question                                       | Answer                                                                                                                                                                                                 |
|------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Default description model                      | **Qwen3.5-2B** (Q8_0 GGUF, Unsloth's conversion; Apache-2.0). It is more accurate and more useful for search than MiniCPM-V 4.6, about as fast, and its JSON was always clean (section 7).             |
| Second description model                       | **MiniCPM-V 4.6** (Q8_0, OpenBMB's own GGUF; Apache-2.0): 1 GB less GPU memory, but less precise. Its answers sometimes contradict their own fields, and 2 of 32 leaked JSON into the text.            |
| Seconds per image (warm, 768 px, final prompt) | Qwen3.5-2B 0.62 s median (0.83 s worst); MiniCPM-V 4.6 0.70 s (1.06 s worst). About 26 and 30 hours of GPU time for 150,000 pictures.                                                                  |
| GPU memory                                     | Qwen3.5-2B +3.1 to +3.3 GB, MiniCPM-V 4.6 +2.2 to +2.4 GB, Qwen3-Embedding +1.1 GB (context 2,048). Qwen3.5-2B and the embedder together: +4.2 to +4.3 GB.                                             |
| Load time                                      | 3 to 7 s for a description model; 1.2 s for the embedder. `Start`'s two minutes are ample.                                                                                                             |
| Text embedder                                  | Qwen3-Embedding-0.6B confirmed: 1,024 numbers, 16.5 ms per description. The query prefix widens the margin of the right answer in 14 of 20 queries. A text past the context is refused (400), not cut. |
| Both at once                                   | Yes, as two `llama-server` processes. Recommended: context 2,048 and all layers on the card (`gpu_layers` 99) for each.                                                                                |
| `llama-server`                                 | b12774, the build behind release v1.1.0, Windows CUDA 13.5 x64. It runs with **the GPU pack's cuBLAS 13.1**, so the 426 MB cudart zip is not needed.                                                   |
| Must change in code                            | `--reasoning off` for a captioner; `--parallel 1 --cache-ram 0` for every model (section 5). Without them, 16 and 29 of 32 answers were cut.                                                           |
| Licence problems                               | None blocking. The llama.cpp zip carries no MIT text, and NVIDIA's cudart zip no licence at all. No official Qwen3.5-2B GGUF exists; Unsloth's is used, as ADR 0008 said (section 4).                  |

## 2. The machine and the release

|                           |                                                                                                                                                                                                                                                                           |
|---------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| GPU                       | NVIDIA GeForce RTX 3080 Ti, 12,288 MiB, WDDM                                                                                                                                                                                                                              |
| Driver                    | 621.01; CUDA driver API 13.5 (`nvidia-smi`)                                                                                                                                                                                                                               |
| Desktop's use of the card | 2,250 to 2,450 MiB through the spike (browsers and the shell)                                                                                                                                                                                                             |
| OS                        | Windows 11 Pro 10.0.26300                                                                                                                                                                                                                                                 |
| llama.cpp                 | **b12774** (`version: 1.1.0-dev (build 12774, commit 171527522)`, built with Clang 22.1.8). The latest stable release, **v1.1.0** (2026-11-26), carries only `nightly-tag.txt`, which names `b12774`; the b-numbered builds are GitHub prereleases and hold the binaries. |
| Build picked              | `llama-b12774-bin-win-cuda-13.5-x64.zip`. The driver supports CUDA 13.5. The CUDA 12.4 build would need cuBLAS 12, which the GPU pack does not have.                                                                                                                      |

`ggml-cuda.dll` imports only `cublas64_13.dll` and `cublasLt64_13.dll` (and the VC++ runtime); the CUDA runtime is linked in statically, so `cudart64_13.dll` is never loaded. A folder holding only the files of section 11 plus the GPU pack's `cublas64_13.dll` and `cublasLt64_13.dll` (13.1.1.3, the catalogue's SHA-256) ran both models and the embedder. Its 10 descriptions were byte-identical to the run with the cudart zip's cuBLAS.

## 3. The files

Every file was downloaded from the source named, and its SHA-256 computed after download. Each matched GitHub's asset digest or Hugging Face's LFS record.

| File                                                  | URL (pinned)                                                                                                                            | Bytes         | SHA-256                                                                                                          | Licence                                                      |
|-------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------|---------------|------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------|
| `llama-b12774-bin-win-cuda-13.5-x64.zip`              | `https://github.com/ggml-org/llama.cpp/releases/download/b12774/llama-b12774-bin-win-cuda-13.5-x64.zip`                                 | 226,955,179   | `28ebbb62c43039b54e3e0b6da9c2cf869c5747ddb5731070684a2c5ec106638f`                                               | MIT (llama.cpp); `libomp.dll` Apache-2.0 WITH LLVM-exception |
| `cudart-llama-bin-win-cuda-13.5-x64.zip` (not needed) | `https://github.com/ggml-org/llama.cpp/releases/download/b12774/cudart-llama-bin-win-cuda-13.5-x64.zip`                                 | 426,314,199   | `c2bf4cc202bfbaaa7a0b75f5082457c3811326947bb216059b72839d844e9cba`                                               | NVIDIA's DLLs, **no licence text in the zip**                |
| llama.cpp `LICENSE`                                   | `https://raw.githubusercontent.com/ggml-org/llama.cpp/171527522610996f5f0acf12334e185156ca8f44/LICENSE`                                 | 1,078         | `94f29bbed6a22c35b992c5c6ebf0e7c92f13b836b90f36f461c9cf2f0f1d010d`                                               | MIT                                                          |
| llama.cpp `licenses/LICENSE-jsonhpp`                  | `https://raw.githubusercontent.com/ggml-org/llama.cpp/171527522610996f5f0acf12334e185156ca8f44/licenses/LICENSE-jsonhpp`                | 1,075         | `c0d068392ea65358b798b8c165103560f06e9e3b38c4ab4e2d8810a7b931af86`                                               | MIT (nlohmann/json, built into `llama-server`)               |
| `Qwen3.5-2B-Q8_0.gguf`                                | `https://huggingface.co/unsloth/Qwen3.5-2B-GGUF/resolve/f6d5376be1edb4d416d56da11e5397a961aca8ae/Qwen3.5-2B-Q8_0.gguf`                  | 2,012,012,800 | `1b04acba824817554f4ce23639bc8495ff70453b8fcb047900c731521021f2c1`                                               | Apache-2.0                                                   |
| `mmproj-F16.gguf` (Qwen3.5-2B)                        | `https://huggingface.co/unsloth/Qwen3.5-2B-GGUF/resolve/f6d5376be1edb4d416d56da11e5397a961aca8ae/mmproj-F16.gguf`                       | 668,227,264   | `7035e9cb8d7c6a9681d07eef9a364783e86ea4cd73faab2eabb4f43a101830c7`                                               | Apache-2.0                                                   |
| `MiniCPM-V-4_6-Q8_0.gguf`                             | `https://huggingface.co/openbmb/MiniCPM-V-4.6-gguf/resolve/ac0c3e0252360919973176bf63a2dbffdc67d6bd/MiniCPM-V-4_6-Q8_0.gguf`            | 811,591,616   | `5cc8be0b5fb0c5bd3ad4e017000a9055a4e7dd09ca41a068dfb245e43d7422e4`                                               | Apache-2.0                                                   |
| `mmproj-model-f16.gguf` (MiniCPM-V 4.6)               | `https://huggingface.co/openbmb/MiniCPM-V-4.6-gguf/resolve/ac0c3e0252360919973176bf63a2dbffdc67d6bd/mmproj-model-f16.gguf`              | 1,108,746,944 | `ca931d861d0801d9003e50697cd764721a334107c0e0415a51168ee1938462de`                                               | Apache-2.0                                                   |
| `Qwen3-Embedding-0.6B-Q8_0.gguf`                      | `https://huggingface.co/Qwen/Qwen3-Embedding-0.6B-GGUF/resolve/370f27d7550e0def9b39c1f16d3fbaa13aa67728/Qwen3-Embedding-0.6B-Q8_0.gguf` | 639,150,592   | `06507c7b42688469c4e7298b0a1e16deff06caf291cf0a5b278c308249c3e439` (the catalogue's; now downloaded and checked) | Apache-2.0                                                   |

The two licence texts came from GitHub at the build's commit. Qwen3.5-2B's `LICENSE` (Apache-2.0, 11,544 bytes, SHA-256 `bbedc3fda3305820b977265f01b8619d87570a6739de3a5582c3464840f1e57a`) is in `Qwen/Qwen3.5-2B` at `15852e8c16360a2fea060d615a32b45270f8a8fc`.

## 4. Licences

Every model is open source and may be downloaded for the owner. None of the repositories is gated.

- **MiniCPM-V 4.6**: the card of `openbmb/MiniCPM-V-4.6` (at `97328f3c2d70c4645b6a35594807eb6932068635`) and of the GGUF repository say `license: apache-2.0`. Its License section says: "The MiniCPM-o/V model weights and code are open-sourced under the Apache-2.0 license", with a link to `https://github.com/OpenBMB/MiniCPM-V/blob/main/LICENSE`. Earlier MiniCPM models had a model licence of their own with registration for commercial use; this one has none. The card's "Statement" is a disclaimer, not a condition.
- **Qwen3.5-2B**: `Qwen/Qwen3.5-2B` says `license: apache-2.0` and holds the `LICENSE` file (Apache-2.0). **Qwen publishes no GGUF of Qwen3.5-2B**: its own GGUF repositories stop at Qwen3-VL and Qwen3-Next, and `Qwen/Qwen3.5-2B-GGUF` does not exist. `ggml-org/Qwen3.5-2B-GGUF` does not exist either. The GGUF is Unsloth's (`unsloth/Qwen3.5-2B-GGUF`, which ADR 0008 already names). Its card says `license: apache-2.0` with `license_link` to Qwen's LICENSE, and the repository has no licence file of its own. It is a conversion of Apache-2.0 weights; the entry's `source` should name both repositories, as SigLIP's names onnx-community.
- **Qwen3-Embedding-0.6B**: `license: apache-2.0` on the GGUF card; no licence file in the repository (as the catalogue already says).
- **llama.cpp**: MIT. **The Windows zip contains no copy of it**, only `LICENSE-LLVM-OpenMP` for `libomp.dll` (Apache-2.0 WITH LLVM-exception, 19,741 bytes, SHA-256 `fdad1758a9e1f9d5a81e18879b3406772115edc92c24bfa36b70c654f325e8e4`). The pack entry therefore fetches `LICENSE` and `licenses/LICENSE-jsonhpp` from the build's commit as two more files (section 11).
- **NVIDIA**: the `cudart-llama-…` zip holds `cublas64_13.dll`, `cublasLt64_13.dll` and `cudart64_13.dll` with no licence text. **Not to be used.** The GPU pack's cuBLAS 13.1, from NVIDIA's own archive with its EULA text (already in the catalogue), serves `llama-server` too (section 2).

## 5. What llama-server needs beyond `LlamaArgs`

`LlamaArgs` builds `--model --host --port --ctx-size --n-gpu-layers --mmproj --seed` (and `--embeddings --pooling` for an embedder). With those alone:

| Finding                                                                                                                                                                                                                                                                              | Effect                                                                                                                                                                                                                                                                              | Fix                                                                                                                                                                                                              |
|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Both description models think first.** `--reasoning` defaults to `auto` and turns thinking on from the chat template, even for Qwen3.5-2B, whose card says it does not think by default. The thinking goes to `reasoning_content`, and the schema's grammar applies only after it. | 16 of 32 MiniCPM answers and 29 of 32 Qwen answers cut at 512 tokens. Each took 2 to 2.6 s instead of 0.6 to 0.75 s.                                                                                                                                                                | `--reasoning off` for every captioner.                                                                                                                                                                           |
| `--parallel` defaults to auto: **4 slots** with a unified KV cache.                                                                                                                                                                                                                  | The context is shared four ways; more memory for the embedder (+1,816 MiB against +1,119 at context 2,048 with one slot).                                                                                                                                                           | `--parallel 1`: the app sends one request at a time.                                                                                                                                                             |
| `--cache-ram` defaults to **8,192 MiB** of host memory: the idle slot is saved to a prompt cache before each new task.                                                                                                                                                               | Two stalls of 11.8 s and 18.6 s in about 100 requests. Both fell between one request's end and the next one's start, outside the server's own timings. None in the 64 requests and the both-at-once run with `--cache-ram 0`. Every picture is different, so the cache never helps. | `--cache-ram 0`.                                                                                                                                                                                                 |
| A schema `pattern` (tried to stop MiniCPM's JSON leaks, section 8).                                                                                                                                                                                                                  | MiniCPM: all 32 answered 500 "The model produced output that does not match the expected peg-native format"; Qwen: 4 errors and 5 cut.                                                                                                                                              | **No `pattern`** in a schema. `minLength`, `maxLength`, `minimum` and `maximum` work.                                                                                                                            |
| The embedder with a text longer than its context.                                                                                                                                                                                                                                    | 400 `exceed_context_size_error`; **it is not cut**. A 1,401-token text at the default `-ub 512` embedded fine.                                                                                                                                                                      | The app cuts the text to `text_length` (`TextFits`), and `text_length` equals the context.                                                                                                                       |
| `llama-server` warns: "no API key is set and CORS allows all origins".                                                                                                                                                                                                               | Any web page in the owner's browser could post to the loopback port while it runs.                                                                                                                                                                                                  | Not tested: start with `--no-webui --cors-origins localhost` and a random `--api-key` per start (the `LLAMA_API_KEY` environment variable keeps it off the command line), sent as a bearer token by the runners. |

`response_format` with a `json_schema` and `strict` is honoured: every answer of the final runs parsed as the schema's object. The request's `seed` and `temperature` 0 make the output deterministic:
- the same image twice gave the same bytes, 5 of 5 per run;
- after a restart, with another context size, token limit and cuBLAS build, Qwen's 10 descriptions were byte-identical to the first run's.

The token count of the image comes from the model:
- MiniCPM-V 4.6: 505 prompt tokens whatever the edge (fixed visual tokens).
- Qwen3.5-2B: 659 at a 768-pixel edge, 419 at 512. That makes no measurable difference in speed (0.62 s median at both edges).

The 768-pixel edge keeps small text readable in real pictures. Both edges read this spike's large synthetic text equally.

## 6. Measurements

Warm, one request at a time, 32 generated pictures (10 photo-like scenes, 10 drawings and diagrams, 7 with text, 5 flat colours or noise), JPEG quality 90 at a 768-pixel long edge, temperature 0, seed 42. GPU memory is `nvidia-smi`'s total minus what was in use just before the server started. Times are wall-clock from the client: the request with the image to the answer.

|                                                   | MiniCPM-V 4.6 Q8_0                                         | Qwen3.5-2B Q8_0                                        | Qwen3-Embedding-0.6B Q8_0                                                           |
|---------------------------------------------------|------------------------------------------------------------|--------------------------------------------------------|-------------------------------------------------------------------------------------|
| Load to healthy                                   | 2.9 to 3.9 s                                               | 3.0 to 6.8 s                                           | 1.1 to 1.2 s                                                                        |
| GPU memory, loaded                                | +2,222 MiB (context 4,096)                                 | +3,148 MiB (context 4,096); +3,131 MiB (context 2,048) | +1,119 MiB (context 2,048, 1 slot); +1,839 (8,192, 1 slot); +1,816 (8,192, 4 slots) |
| GPU memory, peak while working                    | +2,270 to +2,368 MiB                                       | +3,219 to +3,297 MiB                                   | as loaded                                                                           |
| First request (cold)                              | 0.83 s                                                     | 1.0 s                                                  |                                                                                     |
| Seconds per picture, warm (median / mean / worst) | 0.70 / 0.73 / 1.06                                         | 0.62 / 0.62 / 0.83                                     | 16.5 ms per description (median), 28 ms worst                                       |
| Tokens written per picture (most)                 | 167                                                        | 144 (157 at 512 px)                                    |                                                                                     |
| Generation speed (median)                         | 226 tokens/s                                               | 212 tokens/s                                           |                                                                                     |
| Invalid JSON, refusals, cut (final prompt)        | 0, 0, 0; **2 of 32 with JSON inside the description text** | 0, 0, 0                                                | 0 errors; every vector 1,024 long                                                   |
| With `LlamaArgs` only (thinking on, 4 slots)      | 16 of 32 cut                                               | 29 of 32 cut                                           |                                                                                     |
| Same image again (bytes)                          | 5 of 5 identical                                           | 5 of 5 identical; 10 of 10 after a restart             |                                                                                     |

**Both at once** (Qwen3.5-2B at context 2,048 and the embedder at context 2,048, one slot each, from the minimal folder with the pack's cuBLAS): +4,249 MiB loaded, +4,301 MiB at the peak. Describing took 0.69 s per picture and embedding 16.4 ms per description, describe and embed alternating. With MiniCPM-V 4.6 instead: about +3.4 GB (+2,222 and +1,119, not run together).

**Beside the taggers** (the catalogue's `vram_mb`): the card leaves about 9,900 MiB after the desktop.

| Loaded together                                                                         | Total  | Fits?  |
|-----------------------------------------------------------------------------------------|--------|--------|
| Qwen3.5-2B (3,400) + text embedder (1,300) + SigLIP 2 so400m (1,800)                    | 6,500  | Yes    |
| … + PixAI (4,000)                                                                       | 10,500 | **No** |
| … + JoyTag (2,200)                                                                      | 8,700  | Yes    |
| MiniCPM-V 4.6 (2,500) + text embedder (1,300) + SigLIP 2 so400m (1,800) + PixAI (4,000) | 9,600  | Just   |

The description server cannot stay loaded beside every tagger. That is ADR 0008's design: it runs while the taggers are idle, and the governor asks for the entry's `vram_mb` before it starts.

**Throughput**: at 0.62 s, 150,000 pictures take about 26 hours of GPU time with Qwen3.5-2B (about 30 with MiniCPM-V 4.6), plus the worker's thumbnail per picture, which was not measured here.

## 7. The descriptions compared

Final prompt (section 8), both models, the same pictures. "Truth" is what the generator drew. Fields are shown as `subject / setting / style / text / people`.

| Picture (truth)                                                          | MiniCPM-V 4.6                                                                                                                                                                                                                                                                                                                                                                  | Qwen3.5-2B                                                                                                                                                                                                                                                                                                                             |
|--------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **01** Sunset over the sea, two silhouettes on the shore; 2 people       | Two silhouetted figures stand near a horizon with a large sun. The setting is a calm seascape with warm colors. The picture is a simple, stylized illustration. The style is flat and graphic, with dominant shades of orange, purple, and yellow. **There are no people visible.** — `silhouetted figures / a serene horizon with a sun / flat, graphic illustration / – / 2` | Two silhouetted figures stand on a dark foreground, gazing at a large, glowing yellow sun that is partially submerged in a horizontal line of light, creating a geometric reflection effect against a gradient sky transitioning from deep purple to orange. — `silhouetted figures / horizon / digital illustration / – / 2`          |
| **05** Red, green, blue balls left to right on a grey floor              | Three spherical objects in red, green, and blue are arranged horizontally against a neutral background. The style is a clean 3D render with soft shadows. … — `spheres / neutral background with shadows / 3D render / – / 0`                                                                                                                                                  | Three glossy spheres rest on a flat gray surface, casting soft shadows beneath them. … a red sphere on the left, a green sphere in the center, and a blue sphere on the right. … — `spheres / gray surface / 3D render / – / 0`                                                                                                        |
| **08** Snowman, top hat, carrot nose, buttons, falling snow              | A snowman is depicted standing in a snowy setting, with falling snowflakes visible. … metallic silver spheres and a black top hat. … — `snowman / snowy landscape / digital illustration / – / 0`                                                                                                                                                                              | A cartoon-style snowman stands in a snowy landscape, wearing a black top hat and an orange carrot nose. The snowman has three round bodies, black button eyes, and three black buttons on its torso. Snowflakes fall gently against a pale blue sky above a white ground. — `snowman / snowy landscape / cartoon illustration / – / 0` |
| **13** Three stick people, the middle one a child, "my family"; 3 people | Three simple stick figures are arranged, with one in the middle **appearing to be seated**. … The text below reads 'my family'. **There are no people visible.** — `stick figures / plain background / minimalist drawing / my family / 0`                                                                                                                                     | Three simple stick figures stand side-by-side against a plain white background. The figure in the center is shorter … Below them, the text 'my family' is written in lowercase letters. — `stick figures / white background / stick figure drawing / my family / 3`                                                                    |
| **14** Flowchart: Start, Load data, Train model, End                     | A flowchart showing a process with steps including Start, Load data, Train model, and End. … **}** (JSON leaked into the text) — `flowchart / no setting / simple, technical, diagram / Start, Load data, Train model, End / 0`                                                                                                                                                | A vertical flowchart diagram with four rounded rectangular boxes connected by downward arrows. The boxes contain the words 'Start', 'Load data', 'Train model', and 'End'. — `flowchart / – / diagram / Start⏎Load data⏎Train model⏎End / 0`                                                                                           |
| **23** Receipt from "CORNER CAFE", four items, TOTAL 11.90               | A small list of items from a cafe, including Latte, Croissant, Orange juice, and Muffin, with their prices. The total amount is shown as 11.90. … **It appears to be a screenshot.** … — text in full                                                                                                                                                                          | A white paper menu for a cafe named "Corner Cafe" is displayed against a dark gray background. The menu lists items such as Latte, Croissant, Orange juice, and Muffin with their prices, followed by a TOTAL of 11.90 and a "Thank you!" message. — text in full                                                                      |
| **24** Red 「こんにちは世界」 and "Hello World"                                   | The picture shows red and black text on a light background. The top line contains Japanese characters, and below it, the phrase (**cut off mid-sentence**) — `Hello World. / – / simple, minimalist, digital, / こんにち是世界 (wrong) / 0`                                                                                                                                           | The image displays a minimalist design featuring Japanese kanji text "こんにちは世界" in red, followed by the English translation "Hello World" in black. … — `text / – / minimalist typography / こんにちは世界 Hello World / 0`                                                                                                                    |
| **25** Python `fibonacci` code in a dark editor                          | A line of code defines a function to calculate the Fibonacci sequence. … — text: `def fibonacci (n):` only                                                                                                                                                                                                                                                                     | A dark-themed computer code editor displaying a Python function definition for the Fibonacci sequence, followed by a print statement that calculates the 10th number. — text: all seven lines exactly                                                                                                                                  |
| **27** Smiley meme, "WHEN THE BUILD" / "FINALLY PASSES"                  | A cheerful yellow smiley face is centered against a dark background … The text reads 'WHEN THE BUILD' and 'FINALLY PASSES'. **}** (JSON leaked)                                                                                                                                                                                                                                | A 3D rendered golden smiley face … bold white text at the top reading 'WHEN THE BUILD' and at the bottom reading 'FINALLY PASSES'.                                                                                                                                                                                                     |
| **21** "SUMMER SALE 50% OFF" in red on yellow                            | The picture shows bold text indicating a summer sale with a 50% off offer. … — text `SUMMER SALE 50% OFF`                                                                                                                                                                                                                                                                      | A bright yellow background features bold red text arranged in three lines: 'SUMMER SALE' at the top, **'SALE' in the middle**, and '50% OFF' at the bottom. — text `SUMMER SALE SALE 50% OFF` (SALE read twice)                                                                                                                        |

**Verdict: Qwen3.5-2B is more accurate and more useful for search.**

- **It names what a search would type.** Examples: the moon in the night city, the carrot nose, the palm tree "on the right", the side of each ball. MiniCPM stays generic ("a stylized forest", "spherical objects", "a simple scene").
- **It counts people consistently.** MiniCPM's sentence contradicts its own field ("There are no people visible" with `people` 2). It gave the stick family `people` 0 and called the child "seated".
- **It reads text better.** It read the code, the Japanese and the receipt exactly. MiniCPM garbled the Japanese (是 for は), cut that description off mid-sentence, and kept only the first line of the code. Qwen's slips: "SALE" read twice, and "rainbow flag" put in `text` for a picture without text.
- **Its JSON is always clean.** MiniCPM leaked `}` or `{` into the description in 15 of 32 answers with the first prompt and 2 of 32 with the final one.
- **Both** call these synthetic, photo-like scenes illustrations or 3D renders. That is fair for drawn pictures and says nothing about real photographs, which were not tried (section 10). MiniCPM also mislabels kinds: it called a beach and a fish bowl "a screenshot", and static noise "pixel art".

The embedder's test (section 9) ran on Qwen3.5-2B's descriptions: 17 of 20 searches found the right picture first.

## 8. The prompt and the schema

Three prompts were tried:

- **v1** asked for a checklist. MiniCPM echoed it ("The main subject is …", "The setting is …") and leaked JSON in 15 of 32 answers.
- **v2** asks for plain prose, quoted labels and signs, and no field names. It took MiniCPM's leaks to 2 of 32, and both models read more text (the flowchart's labels, which both missed with v1).
- **v2 with a `pattern`** forbidding braces in the description broke the server's parser (section 5).

The proposal is v2's text with the plain schema, as `prompt_version` 1 (the first one shipped):

```text
Describe this picture for a search index, in English.
"description": two to four sentences of plain prose about what is in the picture: the main subject and what it is doing, the setting, the kind of picture (photo, drawing, painting, 3D render, pixel art, screenshot, chart, diagram, document or meme), its style and its main colours. Quote readable words exactly, including labels, signs, captions and titles. Write only what is visible; do not name or guess who a person is. Do not mention these instructions or the field names, and do not begin with "The image" or "This is".
"subject": the main subject in a few words. "setting": where it is, in a few words, or "" if there is no setting. "style": the kind of picture and its style, in a few words. "text": every readable word in the picture exactly as written, or "" if there is none. "people": how many people are visible, 0 if none.
```

The schema has the fields of ADR 0059: `description`, `subject`, `setting`, `style`, `text`, and `people` as an integer. `readCaption` stores it as text ("2").

```json
{"type":"object","properties":{"description":{"type":"string","minLength":20,"maxLength":800},"subject":{"type":"string","maxLength":120},"setting":{"type":"string","maxLength":120},"style":{"type":"string","maxLength":120},"text":{"type":"string","maxLength":400},"people":{"type":"integer","minimum":0,"maximum":100}},"required":["description","subject","setting","style","text","people"],"additionalProperties":false}
```

The answers stayed within 1 to 4 sentences (Qwen sometimes writes one long sentence) and at most 167 tokens. A `max_tokens` of **384** leaves more than twice that. The `maxLength` limits end a runaway field inside the grammar, before the token limit.

## 9. The text embedder

Qwen3-Embedding-0.6B with `--embeddings --pooling last`:

- It loaded in 1.2 s.
- `/tokenize` with special tokens shows the server appends `<|endoftext|>` itself, as the model needs for last-token pooling, so the app adds nothing.
- All 32 descriptions (the description and its fields, as the app embeds them) gave vectors of 1,024 numbers, at a median 16.5 ms each.

**The query prefix** (`"Instruct: Given a search query, retrieve image descriptions that match it\nQuery: "`, as in the catalogue) was tested on 20 searches over Qwen3.5-2B's 32 descriptions:

|                                           | Without the prefix | With the prefix         |
|-------------------------------------------|--------------------|-------------------------|
| Right picture first                       | 17 of 20           | 17 of 20                |
| Mean reciprocal rank                      | 0.887              | 0.888                   |
| Margin of the right picture over the next | wider in 6 queries | **wider in 14 queries** |

Individual searches:
- "a screenshot of programming code" was second without the prefix (a black picture first) and first with it.
- "a plain red picture" was first without the prefix and second with it (the red car first).
- "a cat": margin +0.122 without the prefix, +0.275 with it.
- "a funny meme about software" and "retro video game graphics" fail either way. Qwen's descriptions say "smiley face" and "pixel art", not "meme" or "game". That is the image-space source's work in the joined search.

The prefix stays, as ADR 0008 says: on a sentence searched, never on a description.

**Context**: the descriptions and their fields are well under 400 tokens. Context 2,048 with one slot needs +1,119 MiB, against +1,839 at 8,192, with identical rankings. A text past the context is refused with 400, not cut. The entry's `text_length` should equal its context, **2,048**, so that `TextFits` and the app's cut match what the server takes.

## 10. Recommendation and the catalogue values

**Default description model: Qwen3.5-2B. Second: MiniCPM-V 4.6.** This reverses the order the owner chose on 2026-12-01 (MiniCPM-V 4.6 the default), so it needs the owner's agreement. MiniCPM-V 4.6 remains the choice for a card short of memory (1 GB less).

The entries below need the code changes of section 5 first:

- `LlamaArgs` adds `--parallel 1 --cache-ram 0` for every model, and `--reasoning off` for a captioner. These are the app's way of using the server, not particular to a model, so they belong in code, not in the entry.
- Optionally, `--no-webui --cors-origins localhost` and an API key (section 5).

**Qwen3.5-2B** (`captioner:image`, the default):

```json
{
  "id": "qwen3.5-2b-q8-v1",
  "roles": ["captioner:image"],
  "default": true,
  "runs_in": "llama-server",
  "file_kinds": ["image"],
  "inputs": ["image"],
  "vram_mb": 3400,
  "homepage": "https://huggingface.co/Qwen/Qwen3.5-2B",
  "files": [
    {"name": "Qwen3.5-2B-Q8_0.gguf", "url": "https://huggingface.co/unsloth/Qwen3.5-2B-GGUF/resolve/f6d5376be1edb4d416d56da11e5397a961aca8ae/Qwen3.5-2B-Q8_0.gguf", "size": 2012012800, "sha256": "1b04acba824817554f4ce23639bc8495ff70453b8fcb047900c731521021f2c1"},
    {"name": "mmproj-F16.gguf", "url": "https://huggingface.co/unsloth/Qwen3.5-2B-GGUF/resolve/f6d5376be1edb4d416d56da11e5397a961aca8ae/mmproj-F16.gguf", "size": 668227264, "sha256": "7035e9cb8d7c6a9681d07eef9a364783e86ea4cd73faab2eabb4f43a101830c7"}
  ],
  "licences": [{"part": "model", "spdx": "Apache-2.0", "summary": "models.licence.apache2", "card_url": "https://huggingface.co/Qwen/Qwen3.5-2B", "licence_url": "https://www.apache.org/licenses/LICENSE-2.0", "source": "Qwen/Qwen3.5-2B at 15852e8c16360a2fea060d615a32b45270f8a8fc; GGUF by unsloth/Qwen3.5-2B-GGUF at f6d5376be1edb4d416d56da11e5397a961aca8ae", "text": "licences/Apache-2.0.txt", "embedded": "Apache-2.0", "sha256": "c71d239df91726fc519c6eb72d318ec65820627232b2f796219e87dcf35d0ab4"}],
  "server": {
    "model": "Qwen3.5-2B-Q8_0.gguf", "mmproj": "mmproj-F16.gguf",
    "context": 2048, "gpu_layers": 99,
    "prompt": "<section 8's text>", "prompt_version": 1, "schema": <section 8's schema>,
    "image_edge": 768, "max_tokens": 384, "seed": 42
  },
  "verified": "downloaded"
}
```

**MiniCPM-V 4.6** (`captioner:image`, the second): the same apart from these values.

```json
{
  "id": "minicpm-v-4.6-q8-v1",
  "vram_mb": 2500,
  "homepage": "https://huggingface.co/openbmb/MiniCPM-V-4.6",
  "files": [
    {"name": "MiniCPM-V-4_6-Q8_0.gguf", "url": "https://huggingface.co/openbmb/MiniCPM-V-4.6-gguf/resolve/ac0c3e0252360919973176bf63a2dbffdc67d6bd/MiniCPM-V-4_6-Q8_0.gguf", "size": 811591616, "sha256": "5cc8be0b5fb0c5bd3ad4e017000a9055a4e7dd09ca41a068dfb245e43d7422e4"},
    {"name": "mmproj-model-f16.gguf", "url": "https://huggingface.co/openbmb/MiniCPM-V-4.6-gguf/resolve/ac0c3e0252360919973176bf63a2dbffdc67d6bd/mmproj-model-f16.gguf", "size": 1108746944, "sha256": "ca931d861d0801d9003e50697cd764721a334107c0e0415a51168ee1938462de"}
  ],
  "licences": [{"part": "model", "spdx": "Apache-2.0", "card_url": "https://huggingface.co/openbmb/MiniCPM-V-4.6", "licence_url": "https://www.apache.org/licenses/LICENSE-2.0", "source": "openbmb/MiniCPM-V-4.6 at 97328f3c2d70c4645b6a35594807eb6932068635; GGUF by openbmb/MiniCPM-V-4.6-gguf at ac0c3e0252360919973176bf63a2dbffdc67d6bd", "...": "as above"}],
  "server": {"model": "MiniCPM-V-4_6-Q8_0.gguf", "mmproj": "mmproj-model-f16.gguf", "context": 2048, "gpu_layers": 99, "prompt": "<the same>", "prompt_version": 1, "schema": <the same>, "image_edge": 768, "max_tokens": 384, "seed": 42}
}
```

MiniCPM-V 4.6 was measured at context 4,096. Its 505 prompt tokens and at most 167 written fit 2,048 as Qwen's 659 and 157 did.

**Qwen3-Embedding-0.6B** (existing entry, `qwen3-embedding-0.6b-q8-v1`): change `server.context` 8192 → **2048**, `text_length` 8192 → **2048**, and `vram_mb` 1200 → **1300** (measured +1,119 MiB). Keep `query_prefix`. Set `verified` to `downloaded` and drop `unverified`: the file was downloaded and its SHA-256 matches.

`vram_mb` values are the measured peak, rounded up with room for the desktop's swings: 3,297 → 3,400, 2,368 → 2,500, 1,119 → 1,300.

## 11. The llama-server pack entry

One runtime entry, like the GPU pack, its folder `llama-server\` in the models folder.

|          |                                                                                                                                                                                                                                                               |
|----------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| ID       | `llama-server-b12774`                                                                                                                                                                                                                                         |
| Version  | b12774 (release v1.1.0), commit `171527522610996f5f0acf12334e185156ca8f44`                                                                                                                                                                                    |
| Needs    | The GPU pack (`gpu-pack-1.32.0`) for `cublas64_13.dll` and `cublasLt64_13.dll`. Driver 580 or newer, as for the pack.                                                                                                                                         |
| Licences | `llama.cpp` MIT (`licences/llama.cpp-LICENSE.txt`); nlohmann/json MIT (`licences/llama.cpp-LICENSE-jsonhpp.txt`); LLVM OpenMP Apache-2.0 WITH LLVM-exception (`licences/LICENSE-LLVM-OpenMP.txt`); cuBLAS under the CUDA EULA already shipped by the GPU pack |

Files:

1. `llama-b12774-bin-win-cuda-13.5-x64.zip`, URL and checksum in section 3. Extract these 24 entries (all at the zip's root), and nothing else (the other programs and `ggml-rpc.dll` are not needed):

| From                          | To                                 | Bytes       | SHA-256                                                            |
|-------------------------------|------------------------------------|-------------|--------------------------------------------------------------------|
| `llama-server.exe`            | `llama-server.exe`                 | 10,240      | `e5c47db6b4fe11fab4892da887d77afe358e1b3f90f0425307972d4711ab6da3` |
| `llama-server-impl.dll`       | same                               | 9,923,584   | `db162747c9b0936f41a8d907e7ef6020b7431c5b0cff779754a0125f62719dd9` |
| `llama-common.dll`            | same                               | 8,748,032   | `842187e84dd1dbf1c6c810b4f61807cd23c006dcc6fe2761b9059237cd841599` |
| `llama.dll`                   | same                               | 4,271,104   | `99cce170a625d228983c3fa7fc3429ffc41779c3f8839883611a5d57d27531bb` |
| `mtmd.dll`                    | same                               | 3,052,032   | `c03b6d1fc850d9a345cb4e554aaac2dc1b4cdc05ac1f819e07dac473a93aa70e` |
| `ggml.dll`                    | same                               | 78,848      | `3def3e6741d886efd04c541f27549000517f43ea27e87bd6dba4618d8c094657` |
| `ggml-base.dll`               | same                               | 849,920     | `3a8cfdb34d404cb2ec844a184e857b60336de407ca018ec37b3c10882eb59a67` |
| `ggml-cuda.dll`               | same                               | 217,337,856 | `366f698c7e754eee5785058e57f7dc77006def932cdba37de1e780e2b31b5bcf` |
| `libomp.dll`                  | same                               | 856,064     | `1e4222f195d84e7355109d778e751dfe3c085e42c947f7fe3d7853181329dd40` |
| `ggml-cpu-alderlake.dll`      | same                               | 1,502,720   | `2246b3d61947cc77fc8c053bcd0015dfff39d1ebb38b9c7a75c40caec666fb53` |
| `ggml-cpu-cannonlake.dll`     | same                               | 1,737,728   | `ef40121189b72020aec77e67a2388fec76088a9068b2ff2de0ac3ea2c06f2661` |
| `ggml-cpu-cascadelake.dll`    | same                               | 1,706,496   | `581897158c338521d2d685c37f2fd194c6074eb444fc50b20f1f6527b0045a5d` |
| `ggml-cpu-cooperlake.dll`     | same                               | 1,715,712   | `4f7f463c14f1ca6d16e8c6a2b2f957809b9e4be37c005918b2d97a3fb196111d` |
| `ggml-cpu-haswell.dll`        | same                               | 1,508,352   | `f06fd1895b6b0af11fc0112f4d690aa317826261202d6aa891f17c6720e61c8e` |
| `ggml-cpu-icelake.dll`        | same                               | 1,715,200   | `b0ea1fb51cce3cdc3c370109ee23c485e256b77f8326c7b8d29fc6c51cb3871a` |
| `ggml-cpu-ivybridge.dll`      | same                               | 1,376,768   | `a1b2e99f4ee0c4028d29c7ae9e08773f5a5402a064f03fc503a143f8e38ea8aa` |
| `ggml-cpu-piledriver.dll`     | same                               | 1,371,136   | `7a8191c82bd64fe1bcd0cc95675ba6af7094f07de07eb55192805515fedc5b0a` |
| `ggml-cpu-sandybridge.dll`    | same                               | 1,346,048   | `a0fefbd9bb2ef138075bc012f5dd6c88fbe820898636b1fc14f1aca3bbe7ee03` |
| `ggml-cpu-sapphirerapids.dll` | same                               | 1,994,752   | `dd4947f2c500038444de4e2d202c3d54a9f10bbc3ca662351082cf910c3e4d19` |
| `ggml-cpu-skylakex.dll`       | same                               | 1,729,024   | `13d486e0a15fd3d7523914435809595b9f808f6e188456e612874e2f40b037fd` |
| `ggml-cpu-sse42.dll`          | same                               | 968,704     | `fe3ac0798aa2ffa711fc2ef5b62f2fdd701cf0a53f76df58b61c2bd7abffd9ca` |
| `ggml-cpu-x64.dll`            | same                               | 961,536     | `9f2c6a8b87f24f03bbde96a50cbe6587e91752614b171ca505d6c7f92c06aba3` |
| `ggml-cpu-zen4.dll`           | same                               | 1,724,416   | `85e8f1b7aff02fbfece3eea7cfa14ea076ff2862fd4805fee4eeb6b784a3f665` |
| `LICENSE-LLVM-OpenMP`         | `licences/LICENSE-LLVM-OpenMP.txt` | 19,741      | `fdad1758a9e1f9d5a81e18879b3406772115edc92c24bfa36b70c654f325e8e4` |

2. The MIT text: `LICENSE` from the commit (section 3) as `licences/llama.cpp-LICENSE.txt`, 1,078 bytes, `94f29bbed6a22c35b992c5c6ebf0e7c92f13b836b90f36f461c9cf2f0f1d010d`.
3. nlohmann/json's text: `licenses/LICENSE-jsonhpp` from the commit as `licences/llama.cpp-LICENSE-jsonhpp.txt`, 1,075 bytes, `c0d068392ea65358b798b8c165103560f06e9e3b38c4ab4e2d8810a7b931af86`.

The ggml CPU backends are loaded by name at run time (not imported), so all 14 stay. With every layer on the card they serve only the few operations ggml keeps on the CPU. The pack's two cuBLAS DLLs must be found by `llama-server.exe`; the tested way is a copy beside it. Putting the GPU pack's folder on the child's `PATH` would avoid the copy, but was not tested. The download is 227 MB (about 278 MB unpacked), instead of 653 MB with NVIDIA's zip from the llama.cpp release.

## 12. Not verified

- Real photographs and the owner's kind of pictures (anime art, references): every picture here was generated. Both models called the synthetic "photo-like" scenes illustrations, correctly for what they are; how they describe real photos and drawn art is the next comparison, on a sample the owner allows.
- Q4_K_M or other quantisations (Qwen3.5-2B Q4_K_M is 1.28 GB against 2.01 GB). OpenBMB's newer **MiniCPM-V 4.7-1B** (October 2026, `openbmb/MiniCPM-V-4.7-1B-gguf`) was not tried.
- `--no-webui`, `--cors-origins localhost`, `--api-key`, and the GPU pack's folder on the child's `PATH`.
- The worker's thumbnail as the image sent: the spike shrank the pictures with Pillow (Lanczos, JPEG quality 90), not libvips.
- A card other than the RTX 3080 Ti, and the governor's memory check with the taggers loaded.

## 13. The scratch folder

Everything is in the session's scratch folder, `C:\Users\ppincak\AppData\Local\Temp\claude\faee27281c87b8ca\8a8be16b-1836-4805-b365-6a495b5fe808\scratchpad\p5spike`, which a cleanup may remove:

| Folder                                    | What                                                                                                                                                                                                                            |
|-------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `dl`                                      | The downloads, each source in its own folder: `llama` (the two zips), `minicpm`, `qwen35`, `qwen3emb` (the GGUF files), `licences` (llama.cpp's MIT and JSON licence texts, Qwen3.5-2B's LICENSE)                               |
| `llama-cudart`, `llama-pack`, `llama-min` | The release unpacked with the cudart zip's cuBLAS, with the GPU pack's cuBLAS, and the minimal set of section 11 with the pack's cuBLAS                                                                                         |
| `scripts`                                 | `genimages.py` (the pictures), `bench` (the Go bench: `describe`, `embed`, `both`), `peimports` (a PE import lister), the prompts and schemas `prompt_v1.txt`, `prompt_v2.txt`, `schema_v1.json` to `schema_v3.json`, `side.py` |
| `images`                                  | The 32 pictures, `truth.json`, and the 768 and 512-pixel JPEGs sent                                                                                                                                                             |
| `out`                                     | Every run's answers (`*.json`), the server logs (`*.log`), the side-by-side files (`side-b.txt`, `side-v3.txt`) and the embedder's reports                                                                                      |
