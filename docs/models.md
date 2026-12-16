# The models

<!-- Written by cmd/modeldocs from internal/models/catalogue.json; do not edit. Run `wails3 task models:docs`. -->

What the app can download, by what it is for: the catalogue built into the app, format 2, version 9 ([ADR 0047](adr/0047-phase-4-fast-models.md) §11, §16). Every file is pinned by its size and SHA-256; the app checks both. The GPU memory is the catalogue's estimate of what a model holds on the card while it runs.

## Getting the files by hand

On a machine without the internet, download each file from its address below on another one, and copy it to the place the table names, under the models folder: Settings › Models shows it (by default `models` beside `smidja-explorer.exe`), and each model's **Where the files come from** names its folder and its files, opens the folder with **Show in Explorer** and copies the addresses with their SHA-256 with **Copy the addresses**. Keep the folders in the names.

Settings › Models looks at the files by their size when it opens and after **Check for new models**: a model whose files are all in place says **Files in place** and offers **Accept**, one with some says how many, and one whose name is taken by a file of another size says a file is in the way. **Accept** shows the licence and installs without the network: each file is hashed and, with the right size and SHA-256, taken as it is; a file of the pack's taken out of its archive is checked the same way. With some files in place, **Accept and download** fetches only what is missing, and a partial file kept as `<name>.part` is resumed. Then, as after any download, the app writes the licence texts it holds, reads a tagger's labels and runs the known-answer check.

A file of other bytes under the name stops the download as a file in the way; the app does not replace it. Models need the GPU pack and a supported NVIDIA card, as when downloading.

## Finding pictures: image similarity

### SigLIP 2 so400m/16, 384 px

Google's SigLIP 2 image and text encoder in its so400m size, reading a picture at 384 by 384 pixels, trained on WebLI, a large set of web images with their text. It places pictures and short phrases in one space, which find similar, look-alike groups and tags from examples use. The more accurate of the two SigLIP 2 choices, and the slower.

|                  |                                                                                                              |
|------------------|--------------------------------------------------------------------------------------------------------------|
| ID               | `siglip2-so400m-16-384-v1`                                                                                   |
| Roles            | image similarity (the default)                                                                               |
| GPU memory       | about 1,800 MB, estimated                                                                                    |
| Download         | 2.28 GB (2,277,472,528 bytes) in 3 files                                                                     |
| Folder           | `models/siglip2-so400m-16-384-v1` in the models folder                                                       |
| Model card       | [huggingface.co/google/siglip2-so400m-patch16-384](https://huggingface.co/google/siglip2-so400m-patch16-384) |
| Sizes and hashes | Hashed from a download, and equal to the host's records                                                      |

| Put it at                                                     | Size                          | SHA-256                                                            | Address                                                                                                                                                                                       |
|---------------------------------------------------------------|-------------------------------|--------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `models/siglip2-so400m-16-384-v1/onnx/vision_model_fp16.onnx` | 857.1 MB (857,096,382 bytes)  | `7a8059233d8076973f8f754b8bf588674baa3ac4982bd605bd1f25986e85096a` | [huggingface.co/…/vision_model_fp16.onnx](https://huggingface.co/onnx-community/siglip2-so400m-patch16-384-ONNX/resolve/29f74e673c298fd07482d8e20138179282001eb7/onnx/vision_model_fp16.onnx) |
| `models/siglip2-so400m-16-384-v1/onnx/text_model_fp16.onnx`   | 1.42 GB (1,416,135,143 bytes) | `6aed8a7f6fbfbbc1464e57ac7dc3582557bd9da8d7abe761163e2eaf7ad66994` | [huggingface.co/…/text_model_fp16.onnx](https://huggingface.co/onnx-community/siglip2-so400m-patch16-384-ONNX/resolve/29f74e673c298fd07482d8e20138179282001eb7/onnx/text_model_fp16.onnx)     |
| `models/siglip2-so400m-16-384-v1/tokenizer.model`             | 4.2 MB (4,241,003 bytes)      | `61a7b147390c64585d6c3543dd6fc636906c9af3865a5548f27f31aee1d4c8e2` | [huggingface.co/…/tokenizer.model](https://huggingface.co/google/siglip2-so400m-patch16-384/resolve/dd658faac399427308559e2c3ac1e99cbe43845d/tokenizer.model)                                 |

| Part  | Licence      | What it allows                                              | Licence                                                                            | Source                                                                                                                                                                                                                                                                                          |
|-------|--------------|-------------------------------------------------------------|------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/google/siglip2-so400m-patch16-384](https://huggingface.co/google/siglip2-so400m-patch16-384): google/siglip2-so400m-patch16-384 at dd658faac399427308559e2c3ac1e99cbe43845d; ONNX by onnx-community/siglip2-so400m-patch16-384-ONNX at 29f74e673c298fd07482d8e20138179282001eb7 |

**By hand.** The two ONNX files are onnx-community's half-precision export and tokenizer.model is Google's own; keep the onnx folder in their names.

### SigLIP 2 base/16, 384 px

Google's SigLIP 2 image and text encoder in its base size, reading a picture at 384 by 384 pixels, trained on WebLI, a large set of web images with their text. It does the work of SigLIP 2 so400m with about a fifth of the compute, a little less accurately: the light choice for a slower card or one busy with other work.

|                  |                                                                                                                                                                                                                                                                      |
|------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| ID               | `siglip2-base-16-384-v1`                                                                                                                                                                                                                                             |
| Roles            | image similarity                                                                                                                                                                                                                                                     |
| GPU memory       | about 700 MB, estimated                                                                                                                                                                                                                                              |
| Download         | 755.7 MB (755,726,429 bytes) in 3 files                                                                                                                                                                                                                              |
| Folder           | `models/siglip2-base-16-384-v1` in the models folder                                                                                                                                                                                                                 |
| Model card       | [huggingface.co/google/siglip2-base-patch16-384](https://huggingface.co/google/siglip2-base-patch16-384)                                                                                                                                                             |
| Sizes and hashes | From the host's records. Sizes and SHA-256 from Hugging Face's LFS records, not downloaded. The outputs' names and the pre-processing were not read from its files (the logit scale and bias were, from model.safetensors at the source revision); no known answers. |

| Put it at                                                   | Size                         | SHA-256                                                            | Address                                                                                                                                                                                     |
|-------------------------------------------------------------|------------------------------|--------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `models/siglip2-base-16-384-v1/onnx/vision_model_fp16.onnx` | 186.6 MB (186,623,196 bytes) | `8ee87a1e594525050f45b5c82a56ef7bdfe328d421dc696b8d28583171954d0c` | [huggingface.co/…/vision_model_fp16.onnx](https://huggingface.co/onnx-community/siglip2-base-patch16-384-ONNX/resolve/99f5d40afb5331b81eecee4bb02c360fbb9cdf8a/onnx/vision_model_fp16.onnx) |
| `models/siglip2-base-16-384-v1/onnx/text_model_fp16.onnx`   | 564.9 MB (564,862,230 bytes) | `70fc4406fb2972672aacfc9e32855ff676fda25c031b9c99429746d53a438cfa` | [huggingface.co/…/text_model_fp16.onnx](https://huggingface.co/onnx-community/siglip2-base-patch16-384-ONNX/resolve/99f5d40afb5331b81eecee4bb02c360fbb9cdf8a/onnx/text_model_fp16.onnx)     |
| `models/siglip2-base-16-384-v1/tokenizer.model`             | 4.2 MB (4,241,003 bytes)     | `61a7b147390c64585d6c3543dd6fc636906c9af3865a5548f27f31aee1d4c8e2` | [huggingface.co/…/tokenizer.model](https://huggingface.co/onnx-community/siglip2-base-patch16-384-ONNX/resolve/99f5d40afb5331b81eecee4bb02c360fbb9cdf8a/tokenizer.model)                    |

| Part  | Licence      | What it allows                                              | Licence                                                                            | Source                                                                                                                                                                                                                                                                                  |
|-------|--------------|-------------------------------------------------------------|------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/google/siglip2-base-patch16-384](https://huggingface.co/google/siglip2-base-patch16-384): google/siglip2-base-patch16-384 at f775b65a79762255128c981547af89addcfe0f88; ONNX by onnx-community/siglip2-base-patch16-384-ONNX at 99f5d40afb5331b81eecee4bb02c360fbb9cdf8a |

**By hand.** All three files are onnx-community's export, the ONNX files at half precision; keep the onnx folder in their names.

## Tagging: art tagger

### PixAI tagger v0.9

PixAI's Danbooru-style tagger for anime images and illustrations: WD EVA02-Large v3's encoder with its head trained again on Danbooru images up to January 2025. Its 13,461 tags are 9,741 general tags and 3,720 characters, nearly all with their series. Its card says it does less well on pictures that are not anime.

|                  |                                                                                                    |
|------------------|----------------------------------------------------------------------------------------------------|
| ID               | `pixai-tagger-v0.9`                                                                                |
| Roles            | art tagger (the default)                                                                           |
| GPU memory       | about 4,000 MB, estimated                                                                          |
| Download         | 1.27 GB (1,271,963,279 bytes) in 3 files                                                           |
| Folder           | `models/pixai-tagger-v0.9` in the models folder                                                    |
| Model card       | [huggingface.co/pixai-labs/pixai-tagger-v0.9](https://huggingface.co/pixai-labs/pixai-tagger-v0.9) |
| Sizes and hashes | Hashed from a download, and equal to the host's records                                            |

| Put it at                                    | Size                          | SHA-256                                                            | Address                                                                                                                                                        |
|----------------------------------------------|-------------------------------|--------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `models/pixai-tagger-v0.9/model.onnx`        | 1.27 GB (1,271,365,854 bytes) | `a8d479098b5e23f253543c93df42391736abbb77c21c2efd3a513b9cda7b3657` | [huggingface.co/…/model.onnx](https://huggingface.co/deepghs/pixai-tagger-v0.9-onnx/resolve/d8cf666911a2c3d10d586d7823259192313c7eb7/model.onnx)               |
| `models/pixai-tagger-v0.9/selected_tags.csv` | 596,868 bytes                 | `76b5dd39354a7a4d9baefb94d63b44a09a4934ee15303b7eb86c38f2128eb68a` | [huggingface.co/…/selected_tags.csv](https://huggingface.co/deepghs/pixai-tagger-v0.9-onnx/resolve/d8cf666911a2c3d10d586d7823259192313c7eb7/selected_tags.csv) |
| `models/pixai-tagger-v0.9/preprocess.json`   | 557 bytes                     | `5f8303626704053724fa7ac19cd269f57f5f843b6cca314276c8c4d48d335975` | [huggingface.co/…/preprocess.json](https://huggingface.co/deepghs/pixai-tagger-v0.9-onnx/resolve/d8cf666911a2c3d10d586d7823259192313c7eb7/preprocess.json)     |

| Part  | Licence      | What it allows                                              | Licence                                                                            | Source                                                                                                                                                                                                               |
|-------|--------------|-------------------------------------------------------------|------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/pixai-labs/pixai-tagger-v0.9](https://huggingface.co/pixai-labs/pixai-tagger-v0.9): pixai-labs/pixai-tagger-v0.9; ONNX by deepghs/pixai-tagger-v0.9-onnx at d8cf666911a2c3d10d586d7823259192313c7eb7 |

**By hand.** The files are DeepGHS's ONNX export of the weights, which needs no sign-in, unlike PixAI's own repository.

### WD EVA02-Large tagger v3

SmilingWolf's Danbooru tagger for anime images and illustrations, an EVA02-Large model trained on Danbooru images with their tags as of February 2024. Its 10,861 tags are 8,106 general tags, 2,751 characters and 4 ratings, and no series. PixAI v0.9 was built from it.

|                  |                                                                                                                                                                                                                                                                                                  |
|------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| ID               | `wd-eva02-large-tagger-v3`                                                                                                                                                                                                                                                                       |
| Roles            | art tagger                                                                                                                                                                                                                                                                                       |
| GPU memory       | about 4,000 MB, estimated                                                                                                                                                                                                                                                                        |
| Download         | 1.26 GB (1,260,744,467 bytes) in 2 files                                                                                                                                                                                                                                                         |
| Folder           | `models/wd-eva02-large-tagger-v3` in the models folder                                                                                                                                                                                                                                           |
| Model card       | [huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3](https://huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3)                                                                                                                                                                               |
| Sizes and hashes | From the host's records. model.onnx's size and SHA-256 from Hugging Face's LFS record, not downloaded; selected_tags.csv downloaded and hashed. The output's name and the input layout (BGR, channels last, 0 to 255) are from the model card's usage, not read from the file; no known answers. |

| Put it at                                           | Size                          | SHA-256                                                            | Address                                                                                                                                                              |
|-----------------------------------------------------|-------------------------------|--------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `models/wd-eva02-large-tagger-v3/model.onnx`        | 1.26 GB (1,260,435,999 bytes) | `9e768793060c7939b277ccb382783e8670e8a042d29d77aa736be0c8cc898bfc` | [huggingface.co/…/model.onnx](https://huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3/resolve/b25b82a03f7282e41aa2f257a52c7583b710bd1c/model.onnx)               |
| `models/wd-eva02-large-tagger-v3/selected_tags.csv` | 308,468 bytes                 | `298633d94d0031d2081c0893f29c82eab7f0df00b08483ba8f29d1e979441217` | [huggingface.co/…/selected_tags.csv](https://huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3/resolve/b25b82a03f7282e41aa2f257a52c7583b710bd1c/selected_tags.csv) |

| Part  | Licence      | What it allows                                              | Licence                                                                            | Source                                                                                                                                                                                               |
|-------|--------------|-------------------------------------------------------------|------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3](https://huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3): SmilingWolf/wd-eva02-large-tagger-v3 at b25b82a03f7282e41aa2f257a52c7583b710bd1c |

**By hand.** Both files are from SmilingWolf's own repository.

## Tagging: photo tagger

### JoyTag

JoyTag, a tagger for pictures of every style from hand-drawn to photographic, trained on Danbooru 2021 and a set of its own. It gives 5,813 Danbooru tag names in one list, without kinds, and its card reports an F1 of 0.578 at a threshold of 0.4. A smaller model than the anime taggers; the app runs it on photos, where those do poorly.

|                  |                                                                    |
|------------------|--------------------------------------------------------------------|
| ID               | `joytag-v1`                                                        |
| Roles            | photo tagger (the default)                                         |
| GPU memory       | about 2,200 MB, estimated                                          |
| Download         | 366.2 MB (366,192,906 bytes) in 2 files                            |
| Folder           | `models/joytag-v1` in the models folder                            |
| Model card       | [github.com/fpgaminer/joytag](https://github.com/fpgaminer/joytag) |
| Sizes and hashes | Hashed from a download, and equal to the host's records            |

| Put it at                       | Size                         | SHA-256                                                            | Address                                                                                                                                 |
|---------------------------------|------------------------------|--------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------|
| `models/joytag-v1/model.onnx`   | 366.1 MB (366,116,154 bytes) | `f85b7130e6e549b5b0822537007b7482e8c4c8e754c8d9a5bee08e27050e1097` | [huggingface.co/…/model.onnx](https://huggingface.co/fancyfeast/joytag/resolve/6b7f16331a6ccf0fdce37d5a9564715f6e772b22/model.onnx)     |
| `models/joytag-v1/top_tags.txt` | 76,752 bytes                 | `32b1963a234af848643b2bbf47d8eff1f1c7889406810c57b980f41b2b9e01d0` | [huggingface.co/…/top_tags.txt](https://huggingface.co/fancyfeast/joytag/resolve/6b7f16331a6ccf0fdce37d5a9564715f6e772b22/top_tags.txt) |

| Part  | Licence      | What it allows                                              | Licence                                                                            | Source                                                                                                                                                             |
|-------|--------------|-------------------------------------------------------------|------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/fancyfeast/joytag](https://huggingface.co/fancyfeast/joytag): fancyfeast/joytag at 6b7f16331a6ccf0fdce37d5a9564715f6e772b22; code fpgaminer/joytag |

**By hand.** Both files are from fancyfeast's repository on Hugging Face; the model card is the README of fpgaminer/joytag on GitHub.

## Describing pictures

### Qwen3.5-2B, Q8_0

Alibaba's Qwen3.5 vision and language model in its 2B size, read from Unsloth's 8-bit GGUF conversion with its vision projector. It writes two to four sentences and five fields for each picture: the subject, the setting, the style, the text in it and the people. It reads text in pictures well, counts people, and names what a search would type; about 0.6 seconds a picture and 3.4 GB of the card's memory. It runs in llama-server.

|                  |                                                                          |
|------------------|--------------------------------------------------------------------------|
| ID               | `qwen3.5-2b-q8-v1`                                                       |
| Roles            | description (the default)                                                |
| GPU memory       | about 3,400 MB, estimated                                                |
| Download         | 2.68 GB (2,680,240,064 bytes) in 2 files                                 |
| Folder           | `models/qwen3.5-2b-q8-v1` in the models folder                           |
| Model card       | [huggingface.co/Qwen/Qwen3.5-2B](https://huggingface.co/Qwen/Qwen3.5-2B) |
| Sizes and hashes | Hashed from a download, and equal to the host's records                  |

| Put it at                                      | Size                          | SHA-256                                                            | Address                                                                                                                                                       |
|------------------------------------------------|-------------------------------|--------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `models/qwen3.5-2b-q8-v1/Qwen3.5-2B-Q8_0.gguf` | 2.01 GB (2,012,012,800 bytes) | `1b04acba824817554f4ce23639bc8495ff70453b8fcb047900c731521021f2c1` | [huggingface.co/…/Qwen3.5-2B-Q8_0.gguf](https://huggingface.co/unsloth/Qwen3.5-2B-GGUF/resolve/f6d5376be1edb4d416d56da11e5397a961aca8ae/Qwen3.5-2B-Q8_0.gguf) |
| `models/qwen3.5-2b-q8-v1/mmproj-F16.gguf`      | 668.2 MB (668,227,264 bytes)  | `7035e9cb8d7c6a9681d07eef9a364783e86ea4cd73faab2eabb4f43a101830c7` | [huggingface.co/…/mmproj-F16.gguf](https://huggingface.co/unsloth/Qwen3.5-2B-GGUF/resolve/f6d5376be1edb4d416d56da11e5397a961aca8ae/mmproj-F16.gguf)           |

| Part  | Licence      | What it allows                                              | Licence                                                                            | Source                                                                                                                                                                                                             |
|-------|--------------|-------------------------------------------------------------|------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/Qwen/Qwen3.5-2B](https://huggingface.co/Qwen/Qwen3.5-2B): Qwen/Qwen3.5-2B at 15852e8c16360a2fea060d615a32b45270f8a8fc; GGUF by unsloth/Qwen3.5-2B-GGUF at f6d5376be1edb4d416d56da11e5397a961aca8ae |

**By hand.** Qwen publishes no GGUF of this model: both files are Unsloth's conversion of Qwen's weights, the model at 8 bits and its vision projector at 16.

### MiniCPM-V 4.6, Q8_0

OpenBMB's MiniCPM-V 4.6, a small vision and language model built on SigLIP 2 and Qwen3.5-0.8B, read from OpenBMB's own 8-bit GGUF file with its vision projector. It writes the same description and fields as the default with about 1 GB less of the card's memory (2.5 GB), at about 0.7 seconds a picture, but less precisely: more general words, and now and then a sentence that contradicts its fields. The choice for a card short of memory. It runs in llama-server.

|                  |                                                                                      |
|------------------|--------------------------------------------------------------------------------------|
| ID               | `minicpm-v-4.6-q8-v1`                                                                |
| Roles            | description                                                                          |
| GPU memory       | about 2,500 MB, estimated                                                            |
| Download         | 1.92 GB (1,920,338,560 bytes) in 2 files                                             |
| Folder           | `models/minicpm-v-4.6-q8-v1` in the models folder                                    |
| Model card       | [huggingface.co/openbmb/MiniCPM-V-4.6](https://huggingface.co/openbmb/MiniCPM-V-4.6) |
| Sizes and hashes | Hashed from a download, and equal to the host's records                              |

| Put it at                                            | Size                          | SHA-256                                                            | Address                                                                                                                                                                |
|------------------------------------------------------|-------------------------------|--------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `models/minicpm-v-4.6-q8-v1/MiniCPM-V-4_6-Q8_0.gguf` | 811.6 MB (811,591,616 bytes)  | `5cc8be0b5fb0c5bd3ad4e017000a9055a4e7dd09ca41a068dfb245e43d7422e4` | [huggingface.co/…/MiniCPM-V-4_6-Q8_0.gguf](https://huggingface.co/openbmb/MiniCPM-V-4.6-gguf/resolve/ac0c3e0252360919973176bf63a2dbffdc67d6bd/MiniCPM-V-4_6-Q8_0.gguf) |
| `models/minicpm-v-4.6-q8-v1/mmproj-model-f16.gguf`   | 1.11 GB (1,108,746,944 bytes) | `ca931d861d0801d9003e50697cd764721a334107c0e0415a51168ee1938462de` | [huggingface.co/…/mmproj-model-f16.gguf](https://huggingface.co/openbmb/MiniCPM-V-4.6-gguf/resolve/ac0c3e0252360919973176bf63a2dbffdc67d6bd/mmproj-model-f16.gguf)     |

| Part  | Licence      | What it allows                                              | Licence                                                                            | Source                                                                                                                                                                                                                                  |
|-------|--------------|-------------------------------------------------------------|------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/openbmb/MiniCPM-V-4.6](https://huggingface.co/openbmb/MiniCPM-V-4.6): openbmb/MiniCPM-V-4.6 at 97328f3c2d70c4645b6a35594807eb6932068635; GGUF by openbmb/MiniCPM-V-4.6-gguf at ac0c3e0252360919973176bf63a2dbffdc67d6bd |

**By hand.** Both files are from OpenBMB's own GGUF repository: the model at 8 bits and its vision projector at 16.

## Search by meaning: text model

### Qwen3 Embedding 0.6B, Q8_0

Alibaba's Qwen3 Embedding in its 0.6B size, a text encoder that places a sentence and a passage in one space, read from its 8-bit GGUF file. It turns each picture's description into a vector, so a sentence searched finds pictures by what their descriptions say, beside what the image similarity model sees. Small and fast; it runs in llama-server beside the description model.

|                  |                                                                                              |
|------------------|----------------------------------------------------------------------------------------------|
| ID               | `qwen3-embedding-0.6b-q8-v1`                                                                 |
| Roles            | text embedder (the default)                                                                  |
| GPU memory       | about 1,300 MB, estimated                                                                    |
| Download         | 639.2 MB (639,150,592 bytes) in 1 files                                                      |
| Folder           | `models/qwen3-embedding-0.6b-q8-v1` in the models folder                                     |
| Model card       | [huggingface.co/Qwen/Qwen3-Embedding-0.6B](https://huggingface.co/Qwen/Qwen3-Embedding-0.6B) |
| Sizes and hashes | Hashed from a download, and equal to the host's records                                      |

| Put it at                                                          | Size                         | SHA-256                                                            | Address                                                                                                                                                                                  |
|--------------------------------------------------------------------|------------------------------|--------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `models/qwen3-embedding-0.6b-q8-v1/Qwen3-Embedding-0.6B-Q8_0.gguf` | 639.2 MB (639,150,592 bytes) | `06507c7b42688469c4e7298b0a1e16deff06caf291cf0a5b278c308249c3e439` | [huggingface.co/…/Qwen3-Embedding-0.6B-Q8_0.gguf](https://huggingface.co/Qwen/Qwen3-Embedding-0.6B-GGUF/resolve/370f27d7550e0def9b39c1f16d3fbaa13aa67728/Qwen3-Embedding-0.6B-Q8_0.gguf) |

| Part  | Licence      | What it allows                                              | Licence                                                                            | Source                                                                                                                                                                   |
|-------|--------------|-------------------------------------------------------------|------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/Qwen/Qwen3-Embedding-0.6B](https://huggingface.co/Qwen/Qwen3-Embedding-0.6B): Qwen/Qwen3-Embedding-0.6B-GGUF at 370f27d7550e0def9b39c1f16d3fbaa13aa67728 |

**By hand.** The GGUF file is Qwen's own Q8_0 file; put it in the model's folder under its name.

## Faces: finding faces

### YuNet 2023mar

YuNet, a small and fast face detector from OpenCV's model zoo, trained on photos of real people. It finds faces turned to the camera, of about 10 to 300 pixels in a picture read at 640 pixels, and five points on each: the eyes, the nose and the corners of the mouth. It misses faces that are small, hidden or turned away; the app runs it on photos only.

|                  |                                                                                                                 |
|------------------|-----------------------------------------------------------------------------------------------------------------|
| ID               | `yunet-2023mar`                                                                                                 |
| Roles            | face detector (the default)                                                                                     |
| GPU memory       | about 300 MB, estimated                                                                                         |
| Download         | 232,589 bytes in 1 files                                                                                        |
| Folder           | `models/yunet-2023mar` in the models folder                                                                     |
| Face steps       | `whole/1+tiles/1(6,0.25,16)`, then `score/1(0.7)` ([ADR 0074](adr/0074-the-face-pipeline.md))                   |
| Model card       | [github.com/…/face_detection_yunet](https://github.com/opencv/opencv_zoo/tree/main/models/face_detection_yunet) |
| Sizes and hashes | Hashed from a download, and equal to the host's records                                                         |

| Put it at                                                | Size          | SHA-256                                                            | Address                                                                                                                                                                                     |
|----------------------------------------------------------|---------------|--------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `models/yunet-2023mar/face_detection_yunet_2023mar.onnx` | 232,589 bytes | `8f2383e4dd3cfbb4553ea8718107fc0423210dc964f9f4280604804ed2552fa4` | [huggingface.co/…/face_detection_yunet_2023mar.onnx](https://huggingface.co/opencv/face_detection_yunet/resolve/3cc26e7f1014a5ee5d74a42acee58bafc9d0a310/face_detection_yunet_2023mar.onnx) |

| Part  | Licence | What it allows                                                       | Licence                                                                                                                              | Source                                                                                                                                                                                                                                                                      |
|-------|---------|----------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| model | `MIT`   | Use, change and share it for anything, keeping its copyright notice. | [huggingface.co/…/LICENSE](https://huggingface.co/opencv/face_detection_yunet/blob/3cc26e7f1014a5ee5d74a42acee58bafc9d0a310/LICENSE) | [huggingface.co/opencv/face_detection_yunet](https://huggingface.co/opencv/face_detection_yunet): opencv/face_detection_yunet at 3cc26e7f1014a5ee5d74a42acee58bafc9d0a310, its LICENSE read on 2026-12-05; the same model in opencv/opencv_zoo, models/face_detection_yunet |

**By hand.** The file is from OpenCV's repository on Hugging Face; opencv_zoo on GitHub holds the same file.

## Faces: recognising faces

### SFace 2021dec

SFace, a face recognition model from OpenCV's model zoo, trained on photos of real people. It turns a face set straight into 128 numbers that lie close for one person and apart for two. The smaller of the two choices: in the app's test on public photos it told people apart about as well as the larger one.

|                  |                                                                                                                     |
|------------------|---------------------------------------------------------------------------------------------------------------------|
| ID               | `sface-2021dec`                                                                                                     |
| Roles            | face recogniser (the default)                                                                                       |
| GPU memory       | about 400 MB, estimated                                                                                             |
| Download         | 38.7 MB (38,696,353 bytes) in 1 files                                                                               |
| Folder           | `models/sface-2021dec` in the models folder                                                                         |
| Face steps       | `aligned/1` ([ADR 0074](adr/0074-the-face-pipeline.md))                                                             |
| Model card       | [github.com/…/face_recognition_sface](https://github.com/opencv/opencv_zoo/tree/main/models/face_recognition_sface) |
| Sizes and hashes | Hashed from a download, and equal to the host's records                                                             |

| Put it at                                                  | Size                       | SHA-256                                                            | Address                                                                                                                                                                                           |
|------------------------------------------------------------|----------------------------|--------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `models/sface-2021dec/face_recognition_sface_2021dec.onnx` | 38.7 MB (38,696,353 bytes) | `0ba9fbfa01b5270c96627c4ef784da859931e02f04419c829e83484087c34e79` | [huggingface.co/…/face_recognition_sface_2021dec.onnx](https://huggingface.co/opencv/face_recognition_sface/resolve/3d7082438a6e4551e840c9b2bb60b71e8da4b524/face_recognition_sface_2021dec.onnx) |

| Part  | Licence      | What it allows                                              | Licence                                                                            | Source                                                                                                                                                                                                                                                                                                                                                                            |
|-------|--------------|-------------------------------------------------------------|------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/opencv/face_recognition_sface](https://huggingface.co/opencv/face_recognition_sface): opencv/face_recognition_sface at 3d7082438a6e4551e840c9b2bb60b71e8da4b524, its LICENSE (SHA-256 cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30, Apache 2.0's text) read on 2026-12-05; the same model in opencv/opencv_zoo, models/face_recognition_sface |

**By hand.** The file is from OpenCV's repository on Hugging Face; opencv_zoo on GitHub holds the same file.

### AuraFace v1

AuraFace, fal's open face recognition model, a ResNet-100 trained on photos of real people. It turns a face set straight into 512 numbers that lie close for one person and apart for two. The larger and slower choice, for about the same result as SFace in the app's test on public photos.

|                  |                                                                          |
|------------------|--------------------------------------------------------------------------|
| ID               | `auraface-v1`                                                            |
| Roles            | face recogniser                                                          |
| GPU memory       | about 1,200 MB, estimated                                                |
| Download         | 260.7 MB (260,694,151 bytes) in 1 files                                  |
| Folder           | `models/auraface-v1` in the models folder                                |
| Face steps       | `aligned/1` ([ADR 0074](adr/0074-the-face-pipeline.md))                  |
| Model card       | [huggingface.co/fal/AuraFace-v1](https://huggingface.co/fal/AuraFace-v1) |
| Sizes and hashes | Hashed from a download, and equal to the host's records                  |

| Put it at                           | Size                         | SHA-256                                                            | Address                                                                                                                                   |
|-------------------------------------|------------------------------|--------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------|
| `models/auraface-v1/glintr100.onnx` | 260.7 MB (260,694,151 bytes) | `a7933ea5330113b01c9b60351d8f4c33003f145d8470ac5f0e52ee2effe25c60` | [huggingface.co/…/glintr100.onnx](https://huggingface.co/fal/AuraFace-v1/resolve/af6d057c9b0ec4071d4c49c80e3539258798b609/glintr100.onnx) |

| Part  | Licence      | What it allows                                              | Licence                                                                            | Source                                                                                                                                                                                                                                                                                                           |
|-------|--------------|-------------------------------------------------------------|------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/fal/AuraFace-v1](https://huggingface.co/fal/AuraFace-v1): fal/AuraFace-v1 at af6d057c9b0ec4071d4c49c80e3539258798b609, its LICENSE.md (SHA-256 609e2cb599f84aaa41d8ef29d8fdb04d164fab22e8d9292ca34a599d0f56a338, Apache 2.0's text under a page header) read on 2026-12-05; glintr100.onnx alone |

**By hand.** Only glintr100.onnx is used. The repository also holds a face detector and other models under other terms, which the app does not download.

## Runtime: GPU pack

### GPU runtime pack: ONNX Runtime 1.32.0, cuBLAS 13.1, cuDNN 9.28

Microsoft's ONNX Runtime 1.32.0 with its CUDA provider, and NVIDIA's cuBLAS 13.1 and cuDNN 9.28 for CUDA 13: what every model above runs on. It needs an NVIDIA card of compute capability 7.5 (Turing) or newer and driver 580 or newer.

|                  |                                                         |
|------------------|---------------------------------------------------------|
| ID               | `gpu-pack-1.32.0`                                       |
| Roles            | runtime (the default)                                   |
| Download         | 1.86 GB (1,858,251,529 bytes) in 3 files                |
| Folder           | `runtime/1.32.0` in the models folder                   |
| Home page        | [onnxruntime.ai](https://onnxruntime.ai/)               |
| Sizes and hashes | Hashed from a download, and equal to the host's records |

| Put it at                                                                   | Size                          | SHA-256                                                            | Address                                                                                                                                                                                                              |
|-----------------------------------------------------------------------------|-------------------------------|--------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `runtime/1.32.0/download/microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg` | 155.2 MB (155,209,053 bytes)  | `485c1af4e5719d7336c2f1cdf6d3342a3fcec88d3bad9621e33a283fff77c4c7` | [api.nuget.org/…/microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg](https://api.nuget.org/v3-flatcontainer/microsoft.ml.onnxruntime.gpu.windows/1.32.0/microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg)            |
| `runtime/1.32.0/download/libcublas-windows-x86_64-13.1.1.3-archive.zip`     | 403.7 MB (403,660,026 bytes)  | `d6dfb0f7ad09730bafa1fd948bc65472e28c8a6dc30b4a2b32191f2380f9282b` | [developer.download.nvidia.com/…/libcublas-windows-x86_64-13.1.1.3-archive.zip](https://developer.download.nvidia.com/compute/cuda/redist/libcublas/windows-x86_64/libcublas-windows-x86_64-13.1.1.3-archive.zip)    |
| `runtime/1.32.0/download/cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip`  | 1.30 GB (1,299,382,450 bytes) | `5963a8776803a2c3772a5b71ecbb27cba81977321612f5d794c0468af4e5e66b` | [developer.download.nvidia.com/…/cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip](https://developer.download.nvidia.com/compute/cudnn/redist/cudnn/windows-x86_64/cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip) |

The app takes these out of the archives, into `runtime/1.32.0`:

| File                                         | From                                                                                                                                                | Size                         | SHA-256                                                            |
|----------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------|--------------------------------------------------------------------|
| `onnxruntime.dll`                            | `runtimes/win-x64/native/onnxruntime.dll` in `microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg`                                                    | 21.0 MB (21,034,296 bytes)   | `482ef0ced4d3dd035e61066e8672bae02b32ab835dc49a2ffc154809c94149c6` |
| `onnxruntime_providers_shared.dll`           | `runtimes/win-x64/native/onnxruntime_providers_shared.dll` in `microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg`                                   | 21,816 bytes                 | `c65bec36d453ae3439c6eeac993d6c989c1328a0ae11e079c9cdd9f7fbc6eec9` |
| `onnxruntime_providers_cuda.dll`             | `runtimes/win-x64/native/onnxruntime_providers_cuda.dll` in `microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg`                                     | 195.5 MB (195,548,512 bytes) | `a101b256c0dc39280542b517d911e006bde3719aaf5b3e7ad8b5af74642b967f` |
| `licences/onnxruntime-LICENSE.txt`           | `LICENSE` in `microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg`                                                                                    | 1,094 bytes                  | `c250d6278f0b47a6439fb7592b08b58a55eb9f535aa49a1db63211c3f982b674` |
| `licences/onnxruntime-ThirdPartyNotices.txt` | `ThirdPartyNotices.txt` in `microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg`                                                                      | 341,120 bytes                | `bf8073fd6a112ac2a656bb60799652127e881689e51d37ad20df446cd5188b2d` |
| `cublas64_13.dll`                            | `libcublas-windows-x86_64-13.1.1.3-archive/bin/x64/cublas64_13.dll` in `libcublas-windows-x86_64-13.1.1.3-archive.zip`                              | 51.6 MB (51,561,584 bytes)   | `b787fada026a2cfe3eb07fe6f15b73b7a2aec6083a3cbc9584eb006737b980d6` |
| `cublasLt64_13.dll`                          | `libcublas-windows-x86_64-13.1.1.3-archive/bin/x64/cublasLt64_13.dll` in `libcublas-windows-x86_64-13.1.1.3-archive.zip`                            | 480.4 MB (480,399,472 bytes) | `5d9ef9e66b68713f2b2a9cd6f0219f20f458e5d36e893fe34fe483bbcd68a744` |
| `licences/cuda-LICENSE.txt`                  | `libcublas-windows-x86_64-13.1.1.3-archive/LICENSE` in `libcublas-windows-x86_64-13.1.1.3-archive.zip`                                              | 67,875 bytes                 | `f176e5fd245a4ff1d7aee743e345e14b29c4b724f150e4858c4c6a313966d1fb` |
| `cudnn64_9.dll`                              | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip`                          | 272,496 bytes                | `4a9e4377b8dd01bbbfacfef70fc5ce0bcedac0c4a6467b08be64ee9b3a21d012` |
| `cudnn_graph64_9.dll`                        | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_graph64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip`                    | 125.9 MB (125,943,920 bytes) | `6413db6e0b4bb57750797084d0b88ed7bf1e90d714f48b6d5795eae06049cc84` |
| `cudnn_ops64_9.dll`                          | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_ops64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip`                      | 33.1 MB (33,099,376 bytes)   | `cca7dd430d34a3a95808d119537776e0d469e147a8adab25b304ec9a81897f3c` |
| `cudnn_heuristic64_9.dll`                    | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_heuristic64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip`                | 94.8 MB (94,795,376 bytes)   | `0946e0391135f4a813eae28f727fbff8dfa208ad31ffb450007f43336946fe3c` |
| `cudnn_engines_precompiled64_9.dll`          | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_engines_precompiled64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip`      | 219.4 MB (219,385,456 bytes) | `6def0d87bef6e51c0615e04089b621ef02a5e4a5edbf1525960d33817b79ad4d` |
| `cudnn_engines_runtime_compiled64_9.dll`     | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_engines_runtime_compiled64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 38.4 MB (38,390,896 bytes)   | `01e81f1a691174e5b259d24323f483a10dfa8a34313bf2eba2a2f1d86eae12e4` |
| `cudnn_engines_tensor_ir64_9.dll`            | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_engines_tensor_ir64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip`        | 156,784 bytes                | `2acad24ea4bdf289476b15d16bb2fe5ffea0e8b1f4aa76c65a06eb2b8d2e815f` |
| `cudnn_cnn64_9.dll`                          | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_cnn64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip`                      | 1.5 MB (1,462,384 bytes)     | `557cc789dd5151ba9d512f831f3b50cbbf94a1919b6577d4d19227445324434b` |
| `cudnn_adv64_9.dll`                          | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_adv64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip`                      | 89.2 MB (89,196,656 bytes)   | `9e8e03ccf577409c779c29307133ebff855d8cba24e2bf3557cd669c753d66e2` |
| `cudnn_ext64_9.dll`                          | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_ext64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip`                      | 130,160 bytes                | `51b2efd1d94140b400de39e635da5bfcfdf1d058100c75a482b426e14bcb231d` |
| `licences/cudnn-LICENSE.txt`                 | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/LICENSE` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip`                                        | 29,574 bytes                 | `295a1b7118d3417f5d6a943e5f87b59e2a0631fb277129c3b15dee6248adc7cf` |

| Part        | Licence                       | What it allows                                                                                                                        | Licence                                                                                   | Source                                                                                                                                                                                                                                              |
|-------------|-------------------------------|---------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| onnxruntime | `MIT`                         | Use, change and share it for anything, keeping its notices. Its third-party notices come with it.                                     | [spdx.org/licenses/MIT.html](https://spdx.org/licenses/MIT.html)                          | [www.nuget.org/…/1.32.0](https://www.nuget.org/packages/Microsoft.ML.OnnxRuntime.Gpu.Windows/1.32.0): Microsoft.ML.OnnxRuntime.Gpu.Windows 1.32.0 on NuGet, built from microsoft/onnxruntime rel-1.32.0 at fab30a46491a40f5e4c968b80e8a59acbbb91b53 |
| cuda        | `LicenseRef-NVIDIA-CUDA-EULA` | Proprietary. NVIDIA lets these files run on this computer with an NVIDIA graphics card. They are not to be shared further or changed. | [docs.nvidia.com/cuda/eula/index.html](https://docs.nvidia.com/cuda/eula/index.html)      | [docs.nvidia.com/cuda/eula/index.html](https://docs.nvidia.com/cuda/eula/index.html): NVIDIA's redistributable archive of cuBLAS 13.1.1.3 for CUDA 13                                                                                               |
| cudnn       | `LicenseRef-NVIDIA-cuDNN-SLA` | Proprietary, with terms like CUDA's: for use on this computer with an NVIDIA graphics card, not to be shared further.                 | [docs.nvidia.com/deeplearning/cudnn/sla](https://docs.nvidia.com/deeplearning/cudnn/sla/) | [docs.nvidia.com/deeplearning/cudnn/sla](https://docs.nvidia.com/deeplearning/cudnn/sla/): NVIDIA's redistributable archive of cuDNN 9.28.1.4 for CUDA 13                                                                                           |

**By hand.** Put the three archives whole in the pack's download folder: the app takes the DLLs and the licence texts out of them and leaves the archives there. NVIDIA's archives come only from NVIDIA.

## Runtime: llama-server

### llama-server b12774 for CUDA

llama.cpp's server, the program the description model and the text model run in, built for CUDA 13 on Windows: release b12774 (v1.1.0). The app runs it on this computer only, one process per model, started when there is work and stopped when it is done. It loads cuBLAS from the GPU pack, which it needs.

|                  |                                                                        |
|------------------|------------------------------------------------------------------------|
| ID               | `llama-server-b12774`                                                  |
| Roles            | model server (the default)                                             |
| Download         | 227.0 MB (226,957,332 bytes) in 3 files                                |
| Folder           | `llama-server/b12774` in the models folder                             |
| Home page        | [github.com/ggml-org/llama.cpp](https://github.com/ggml-org/llama.cpp) |
| Sizes and hashes | Hashed from a download, and equal to the host's records                |

| Put it at                                                             | Size                         | SHA-256                                                            | Address                                                                                                                                                               |
|-----------------------------------------------------------------------|------------------------------|--------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `llama-server/b12774/download/llama-b12774-bin-win-cuda-13.5-x64.zip` | 227.0 MB (226,955,179 bytes) | `28ebbb62c43039b54e3e0b6da9c2cf869c5747ddb5731070684a2c5ec106638f` | [github.com/…/llama-b12774-bin-win-cuda-13.5-x64.zip](https://github.com/ggml-org/llama.cpp/releases/download/b12774/llama-b12774-bin-win-cuda-13.5-x64.zip)          |
| `llama-server/b12774/download/licences/llama.cpp-LICENSE.txt`         | 1,078 bytes                  | `94f29bbed6a22c35b992c5c6ebf0e7c92f13b836b90f36f461c9cf2f0f1d010d` | [raw.githubusercontent.com/…/LICENSE](https://raw.githubusercontent.com/ggml-org/llama.cpp/171527522610996f5f0acf12334e185156ca8f44/LICENSE)                          |
| `llama-server/b12774/download/licences/llama.cpp-LICENSE-jsonhpp.txt` | 1,075 bytes                  | `c0d068392ea65358b798b8c165103560f06e9e3b38c4ab4e2d8810a7b931af86` | [raw.githubusercontent.com/…/LICENSE-jsonhpp](https://raw.githubusercontent.com/ggml-org/llama.cpp/171527522610996f5f0acf12334e185156ca8f44/licenses/LICENSE-jsonhpp) |

The app takes these out of the archives, into `llama-server/b12774`:

| File                               | From                                                                      | Size                         | SHA-256                                                            |
|------------------------------------|---------------------------------------------------------------------------|------------------------------|--------------------------------------------------------------------|
| `llama-server.exe`                 | `llama-server.exe` in `llama-b12774-bin-win-cuda-13.5-x64.zip`            | 10,240 bytes                 | `e5c47db6b4fe11fab4892da887d77afe358e1b3f90f0425307972d4711ab6da3` |
| `llama-server-impl.dll`            | `llama-server-impl.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`       | 9.9 MB (9,923,584 bytes)     | `db162747c9b0936f41a8d907e7ef6020b7431c5b0cff779754a0125f62719dd9` |
| `llama-common.dll`                 | `llama-common.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`            | 8.7 MB (8,748,032 bytes)     | `842187e84dd1dbf1c6c810b4f61807cd23c006dcc6fe2761b9059237cd841599` |
| `llama.dll`                        | `llama.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`                   | 4.3 MB (4,271,104 bytes)     | `99cce170a625d228983c3fa7fc3429ffc41779c3f8839883611a5d57d27531bb` |
| `mtmd.dll`                         | `mtmd.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`                    | 3.1 MB (3,052,032 bytes)     | `c03b6d1fc850d9a345cb4e554aaac2dc1b4cdc05ac1f819e07dac473a93aa70e` |
| `ggml.dll`                         | `ggml.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`                    | 78,848 bytes                 | `3def3e6741d886efd04c541f27549000517f43ea27e87bd6dba4618d8c094657` |
| `ggml-base.dll`                    | `ggml-base.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`               | 849,920 bytes                | `3a8cfdb34d404cb2ec844a184e857b60336de407ca018ec37b3c10882eb59a67` |
| `ggml-cuda.dll`                    | `ggml-cuda.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`               | 217.3 MB (217,337,856 bytes) | `366f698c7e754eee5785058e57f7dc77006def932cdba37de1e780e2b31b5bcf` |
| `libomp.dll`                       | `libomp.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`                  | 856,064 bytes                | `1e4222f195d84e7355109d778e751dfe3c085e42c947f7fe3d7853181329dd40` |
| `ggml-cpu-alderlake.dll`           | `ggml-cpu-alderlake.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`      | 1.5 MB (1,502,720 bytes)     | `2246b3d61947cc77fc8c053bcd0015dfff39d1ebb38b9c7a75c40caec666fb53` |
| `ggml-cpu-cannonlake.dll`          | `ggml-cpu-cannonlake.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`     | 1.7 MB (1,737,728 bytes)     | `ef40121189b72020aec77e67a2388fec76088a9068b2ff2de0ac3ea2c06f2661` |
| `ggml-cpu-cascadelake.dll`         | `ggml-cpu-cascadelake.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`    | 1.7 MB (1,706,496 bytes)     | `581897158c338521d2d685c37f2fd194c6074eb444fc50b20f1f6527b0045a5d` |
| `ggml-cpu-cooperlake.dll`          | `ggml-cpu-cooperlake.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`     | 1.7 MB (1,715,712 bytes)     | `4f7f463c14f1ca6d16e8c6a2b2f957809b9e4be37c005918b2d97a3fb196111d` |
| `ggml-cpu-haswell.dll`             | `ggml-cpu-haswell.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`        | 1.5 MB (1,508,352 bytes)     | `f06fd1895b6b0af11fc0112f4d690aa317826261202d6aa891f17c6720e61c8e` |
| `ggml-cpu-icelake.dll`             | `ggml-cpu-icelake.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`        | 1.7 MB (1,715,200 bytes)     | `b0ea1fb51cce3cdc3c370109ee23c485e256b77f8326c7b8d29fc6c51cb3871a` |
| `ggml-cpu-ivybridge.dll`           | `ggml-cpu-ivybridge.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`      | 1.4 MB (1,376,768 bytes)     | `a1b2e99f4ee0c4028d29c7ae9e08773f5a5402a064f03fc503a143f8e38ea8aa` |
| `ggml-cpu-piledriver.dll`          | `ggml-cpu-piledriver.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`     | 1.4 MB (1,371,136 bytes)     | `7a8191c82bd64fe1bcd0cc95675ba6af7094f07de07eb55192805515fedc5b0a` |
| `ggml-cpu-sandybridge.dll`         | `ggml-cpu-sandybridge.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`    | 1.3 MB (1,346,048 bytes)     | `a0fefbd9bb2ef138075bc012f5dd6c88fbe820898636b1fc14f1aca3bbe7ee03` |
| `ggml-cpu-sapphirerapids.dll`      | `ggml-cpu-sapphirerapids.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip` | 2.0 MB (1,994,752 bytes)     | `dd4947f2c500038444de4e2d202c3d54a9f10bbc3ca662351082cf910c3e4d19` |
| `ggml-cpu-skylakex.dll`            | `ggml-cpu-skylakex.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`       | 1.7 MB (1,729,024 bytes)     | `13d486e0a15fd3d7523914435809595b9f808f6e188456e612874e2f40b037fd` |
| `ggml-cpu-sse42.dll`               | `ggml-cpu-sse42.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`          | 968,704 bytes                | `fe3ac0798aa2ffa711fc2ef5b62f2fdd701cf0a53f76df58b61c2bd7abffd9ca` |
| `ggml-cpu-x64.dll`                 | `ggml-cpu-x64.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`            | 961,536 bytes                | `9f2c6a8b87f24f03bbde96a50cbe6587e91752614b171ca505d6c7f92c06aba3` |
| `ggml-cpu-zen4.dll`                | `ggml-cpu-zen4.dll` in `llama-b12774-bin-win-cuda-13.5-x64.zip`           | 1.7 MB (1,724,416 bytes)     | `85e8f1b7aff02fbfece3eea7cfa14ea076ff2862fd4805fee4eeb6b784a3f665` |
| `licences/LICENSE-LLVM-OpenMP.txt` | `LICENSE-LLVM-OpenMP` in `llama-b12774-bin-win-cuda-13.5-x64.zip`         | 19,741 bytes                 | `fdad1758a9e1f9d5a81e18879b3406772115edc92c24bfa36b70c654f325e8e4` |

| Part      | Licence                          | What it allows                                                                                    | Licence                                                                                | Source                                                                                                                                                                                                 |
|-----------|----------------------------------|---------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| llama.cpp | `MIT`                            | Use, change and share it for anything, keeping its notices. Its third-party notices come with it. | [spdx.org/licenses/MIT.html](https://spdx.org/licenses/MIT.html)                       | [github.com/ggml-org/llama.cpp/releases/tag/b12774](https://github.com/ggml-org/llama.cpp/releases/tag/b12774): ggml-org/llama.cpp release b12774 (v1.1.0) at 171527522610996f5f0acf12334e185156ca8f44 |
| json      | `MIT`                            | Use, change and share it for anything, keeping its notices. Its third-party notices come with it. | [spdx.org/licenses/MIT.html](https://spdx.org/licenses/MIT.html)                       | [github.com/nlohmann/json](https://github.com/nlohmann/json): nlohmann/json, built into llama-server; its text from ggml-org/llama.cpp at 171527522610996f5f0acf12334e185156ca8f44                     |
| openmp    | `Apache-2.0 WITH LLVM-exception` | Use, change and share it for anything, keeping its notices.                                       | [spdx.org/licenses/LLVM-exception.html](https://spdx.org/licenses/LLVM-exception.html) | [openmp.llvm.org](https://openmp.llvm.org/): LLVM's OpenMP runtime (libomp.dll), shipped in llama.cpp's release b12774                                                                                 |

**By hand.** Put the zip and the two licence texts in the download folder, the texts in its licences folder: the app takes llama-server and its libraries out of the zip and leaves the zip there. Only the CUDA 13.5 build for Windows is used; NVIDIA's cudart zip of the same release is not needed.

## Videos: ffmpeg

### ffmpeg 8.1.3 for videos

ffmpeg and ffprobe, the programs the app reads videos with: a frame for the thumbnail, the length, and the short preview on a tile. FFmpeg-Builds' LGPL build of the 8.1 release branch for Windows, with its libraries beside it, of 30 November 2026. It needs no graphics card, and an ffmpeg installed on the computer does as well.

|                  |                                                                                          |
|------------------|------------------------------------------------------------------------------------------|
| ID               | `ffmpeg-8.1.3`                                                                           |
| Roles            | videos (the default)                                                                     |
| Download         | 81.6 MB (81,589,449 bytes) in 1 files                                                    |
| Folder           | `ffmpeg/8.1.3-20261130` in the models folder                                             |
| Home page        | [github.com/FFmpeg-Builds/FFmpeg-Builds](https://github.com/FFmpeg-Builds/FFmpeg-Builds) |
| Sizes and hashes | Hashed from a download, and equal to the host's records                                  |

| Put it at                                                                                 | Size                       | SHA-256                                                            | Address                                                                                                                                                                                                                       |
|-------------------------------------------------------------------------------------------|----------------------------|--------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `ffmpeg/8.1.3-20261130/download/ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip` | 81.6 MB (81,589,449 bytes) | `ee25bbe9f737686b2184ff119cada3f3db3371e73d9a5839c63feaee84537d4e` | [github.com/…/ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip](https://github.com/FFmpeg-Builds/FFmpeg-Builds/releases/download/autobuild-2026-11-30-12-45/ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip) |

The app takes these out of the archives, into `ffmpeg/8.1.3-20261130`:

| File                          | From                                                                                                                                      | Size                       | SHA-256                                                            |
|-------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------|----------------------------|--------------------------------------------------------------------|
| `avcodec-62.dll`              | `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1/bin/avcodec-62.dll` in `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip`   | 93.9 MB (93,880,832 bytes) | `20c9273f71fd94bb9b55b6f57493101c1bf211a02a4b987e77e4707d9eef0da0` |
| `avdevice-62.dll`             | `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1/bin/avdevice-62.dll` in `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip`  | 5.0 MB (4,950,016 bytes)   | `8cf5d055fd305a9a201246463c7659a3619813b0faa2619d5e536a4cef1e3051` |
| `avfilter-11.dll`             | `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1/bin/avfilter-11.dll` in `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip`  | 32.1 MB (32,129,536 bytes) | `a9af0928a3b91d8d53f1ec230e3772bc2ba76a742da70af6d5ea2df974c99339` |
| `avformat-62.dll`             | `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1/bin/avformat-62.dll` in `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip`  | 19.9 MB (19,947,520 bytes) | `b8cd8fb5ed6cd12825b1c4bd2b5f62f04120a8214ee6a969b861f0f40cd56c04` |
| `avutil-60.dll`               | `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1/bin/avutil-60.dll` in `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip`    | 3.0 MB (3,026,432 bytes)   | `0b1870622b21d574c1a3a47e4d3f8cd60a01f699c2eefb8ed6a1798e641e107d` |
| `ffmpeg.exe`                  | `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1/bin/ffmpeg.exe` in `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip`       | 554,496 bytes              | `fba2d2584579a961c879d58491d572fc805ceb60c67c959c4c0d8405d1a65cb9` |
| `ffprobe.exe`                 | `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1/bin/ffprobe.exe` in `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip`      | 268,800 bytes              | `1fe13b4565ae136e4f37bc9d6e1f9bf1ffd8986655e95e6b7ae50283f36d9342` |
| `licences/ffmpeg-LICENSE.txt` | `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1/LICENSE.txt` in `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip`          | 7,651 bytes                | `da7eabb7bafdf7d3ae5e9f223aa5bdc1eece45ac569dc21b3b037520b4464768` |
| `swresample-6.dll`            | `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1/bin/swresample-6.dll` in `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip` | 749,568 bytes              | `a2678653b0111da64b1514a995265ce0f7b055c7b71aade6d293d1c8fd38fa16` |
| `swscale-9.dll`               | `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1/bin/swscale-9.dll` in `ffmpeg-n8.1.3-1018-g945159fc5b-win64-lgpl-shared-8.1.zip`    | 13.0 MB (12,972,032 bytes) | `97587940fa9003e2b245b8b5fea040c57c0dd1561cfa05b0cd0e93b29a4aad28` |

| Part   | Licence             | What it allows                                                       | Licence                                                                                      | Source                                                                                                                                                                                                                                                                  |
|--------|---------------------|----------------------------------------------------------------------|----------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| ffmpeg | `LGPL-3.0-or-later` | Use and share it for anything; a changed version keeps this licence. | [spdx.org/licenses/LGPL-3.0-or-later.html](https://spdx.org/licenses/LGPL-3.0-or-later.html) | [github.com/…/autobuild-2026-11-30-12-45](https://github.com/FFmpeg-Builds/FFmpeg-Builds/releases/tag/autobuild-2026-11-30-12-45): FFmpeg's release/8.1 branch at 945159fc5b, built by FFmpeg-Builds (BtbN) in autobuild-2026-11-30-12-45 without GPL and nonfree parts |

**By hand.** Put the zip whole in the download folder: the app takes ffmpeg, ffprobe, their libraries and the licence out of it and leaves the zip there.
