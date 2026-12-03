# The models

<!-- Written by cmd/modeldocs from internal/models/catalogue.json; do not edit. Run `wails3 task models:docs`. -->

What the app can download, by what it is for: the catalogue built into the app, format 2, version 3 ([ADR 0047](adr/0047-phase-4-fast-models.md) §11, §16). Every file is pinned by its size and SHA-256; the app checks both. The GPU memory is the catalogue's estimate of what a model holds on the card while it runs.

## Getting the files by hand

On a machine without the internet, download each file from its address below on another one, and copy it to the place the table names, under the models folder: Settings › Models shows it (by default `models` beside `reflib.exe`), and each model's **Get the files by hand** names its folder and its files, opens the folder with **Show in Explorer** and copies the addresses with their SHA-256 with **Copy the addresses**. Keep the folders in the names.

The Models tab looks at the files by their size when it opens and after **Check for new models**: a model whose files are all in place says **Files in place** and offers **Accept**, one with some says how many, and one whose name is taken by a file of another size says a file is in the way. **Accept** shows the licence and installs without the network: each file is hashed and, with the right size and SHA-256, taken as it is; a file of the pack's taken out of its archive is checked the same way. With some files in place, **Accept and download** fetches only what is missing, and a partial file kept as `<name>.part` is resumed. Then, as after any download, the app writes the licence texts it holds, reads a tagger's labels and runs the known-answer check.

A file of other bytes under the name stops the download as a file in the way; the app does not replace it. Models need the GPU pack and a supported NVIDIA card, as when downloading.

## Finding pictures: image similarity

### SigLIP 2 so400m/16, 384 px

Google's SigLIP 2 image and text encoder in its so400m size, reading a picture at 384 by 384 pixels, trained on WebLI, a large set of web images with their text. It places pictures and short phrases in one space, which find similar, look-alike groups and tags from examples use. The more accurate of the two SigLIP 2 choices, and the slower.

| | |
|---|---|
| ID | `siglip2-so400m-16-384-v1` |
| Roles | image similarity (the default) |
| GPU memory | about 1,800 MB, estimated |
| Download | 2.28 GB (2,277,472,528 bytes) in 3 files |
| Folder | `models/siglip2-so400m-16-384-v1` in the models folder |
| Model card | [huggingface.co/google/siglip2-so400m-patch16-384](https://huggingface.co/google/siglip2-so400m-patch16-384) |
| Sizes and hashes | Hashed from a download, and equal to the host's records |

| Put it at | Size | SHA-256 | Address |
|---|---|---|---|
| `models/siglip2-so400m-16-384-v1/onnx/vision_model_fp16.onnx` | 857.1 MB (857,096,382 bytes) | `7a8059233d8076973f8f754b8bf588674baa3ac4982bd605bd1f25986e85096a` | [huggingface.co/…/vision_model_fp16.onnx](https://huggingface.co/onnx-community/siglip2-so400m-patch16-384-ONNX/resolve/29f74e673c298fd07482d8e20138179282001eb7/onnx/vision_model_fp16.onnx) |
| `models/siglip2-so400m-16-384-v1/onnx/text_model_fp16.onnx` | 1.42 GB (1,416,135,143 bytes) | `6aed8a7f6fbfbbc1464e57ac7dc3582557bd9da8d7abe761163e2eaf7ad66994` | [huggingface.co/…/text_model_fp16.onnx](https://huggingface.co/onnx-community/siglip2-so400m-patch16-384-ONNX/resolve/29f74e673c298fd07482d8e20138179282001eb7/onnx/text_model_fp16.onnx) |
| `models/siglip2-so400m-16-384-v1/tokenizer.model` | 4.2 MB (4,241,003 bytes) | `61a7b147390c64585d6c3543dd6fc636906c9af3865a5548f27f31aee1d4c8e2` | [huggingface.co/…/tokenizer.model](https://huggingface.co/google/siglip2-so400m-patch16-384/resolve/dd658faac399427308559e2c3ac1e99cbe43845d/tokenizer.model) |

| Part | Licence | What it allows | Licence | Source |
|---|---|---|---|---|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/google/siglip2-so400m-patch16-384](https://huggingface.co/google/siglip2-so400m-patch16-384): google/siglip2-so400m-patch16-384 at dd658faac399427308559e2c3ac1e99cbe43845d; ONNX by onnx-community/siglip2-so400m-patch16-384-ONNX at 29f74e673c298fd07482d8e20138179282001eb7 |

**By hand.** The two ONNX files are onnx-community's half-precision export and tokenizer.model is Google's own; keep the onnx folder in their names.

### SigLIP 2 base/16, 384 px

Google's SigLIP 2 image and text encoder in its base size, reading a picture at 384 by 384 pixels, trained on WebLI, a large set of web images with their text. It does the work of SigLIP 2 so400m with about a fifth of the compute, a little less accurately: the light choice for a slower card or one busy with other work.

| | |
|---|---|
| ID | `siglip2-base-16-384-v1` |
| Roles | image similarity |
| GPU memory | about 700 MB, estimated |
| Download | 755.7 MB (755,726,429 bytes) in 3 files |
| Folder | `models/siglip2-base-16-384-v1` in the models folder |
| Model card | [huggingface.co/google/siglip2-base-patch16-384](https://huggingface.co/google/siglip2-base-patch16-384) |
| Sizes and hashes | From the host's records. Sizes and SHA-256 from Hugging Face's LFS records, not downloaded. The outputs' names and the pre-processing were not read from its files (the logit scale and bias were, from model.safetensors at the source revision); no known answers. |

| Put it at | Size | SHA-256 | Address |
|---|---|---|---|
| `models/siglip2-base-16-384-v1/onnx/vision_model_fp16.onnx` | 186.6 MB (186,623,196 bytes) | `8ee87a1e594525050f45b5c82a56ef7bdfe328d421dc696b8d28583171954d0c` | [huggingface.co/…/vision_model_fp16.onnx](https://huggingface.co/onnx-community/siglip2-base-patch16-384-ONNX/resolve/99f5d40afb5331b81eecee4bb02c360fbb9cdf8a/onnx/vision_model_fp16.onnx) |
| `models/siglip2-base-16-384-v1/onnx/text_model_fp16.onnx` | 564.9 MB (564,862,230 bytes) | `70fc4406fb2972672aacfc9e32855ff676fda25c031b9c99429746d53a438cfa` | [huggingface.co/…/text_model_fp16.onnx](https://huggingface.co/onnx-community/siglip2-base-patch16-384-ONNX/resolve/99f5d40afb5331b81eecee4bb02c360fbb9cdf8a/onnx/text_model_fp16.onnx) |
| `models/siglip2-base-16-384-v1/tokenizer.model` | 4.2 MB (4,241,003 bytes) | `61a7b147390c64585d6c3543dd6fc636906c9af3865a5548f27f31aee1d4c8e2` | [huggingface.co/…/tokenizer.model](https://huggingface.co/onnx-community/siglip2-base-patch16-384-ONNX/resolve/99f5d40afb5331b81eecee4bb02c360fbb9cdf8a/tokenizer.model) |

| Part | Licence | What it allows | Licence | Source |
|---|---|---|---|---|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/google/siglip2-base-patch16-384](https://huggingface.co/google/siglip2-base-patch16-384): google/siglip2-base-patch16-384 at f775b65a79762255128c981547af89addcfe0f88; ONNX by onnx-community/siglip2-base-patch16-384-ONNX at 99f5d40afb5331b81eecee4bb02c360fbb9cdf8a |

**By hand.** All three files are onnx-community's export, the ONNX files at half precision; keep the onnx folder in their names.

## Tagging: art tagger

### PixAI tagger v0.9

PixAI's Danbooru-style tagger for anime images and illustrations: WD EVA02-Large v3's encoder with its head trained again on Danbooru images up to January 2025. Its 13,461 tags are 9,741 general tags and 3,720 characters, nearly all with their series. Its card says it does less well on pictures that are not anime.

| | |
|---|---|
| ID | `pixai-tagger-v0.9` |
| Roles | art tagger (the default) |
| GPU memory | about 4,000 MB, estimated |
| Download | 1.27 GB (1,271,963,279 bytes) in 3 files |
| Folder | `models/pixai-tagger-v0.9` in the models folder |
| Model card | [huggingface.co/pixai-labs/pixai-tagger-v0.9](https://huggingface.co/pixai-labs/pixai-tagger-v0.9) |
| Sizes and hashes | Hashed from a download, and equal to the host's records |

| Put it at | Size | SHA-256 | Address |
|---|---|---|---|
| `models/pixai-tagger-v0.9/model.onnx` | 1.27 GB (1,271,365,854 bytes) | `a8d479098b5e23f253543c93df42391736abbb77c21c2efd3a513b9cda7b3657` | [huggingface.co/…/model.onnx](https://huggingface.co/deepghs/pixai-tagger-v0.9-onnx/resolve/d8cf666911a2c3d10d586d7823259192313c7eb7/model.onnx) |
| `models/pixai-tagger-v0.9/selected_tags.csv` | 596,868 bytes | `76b5dd39354a7a4d9baefb94d63b44a09a4934ee15303b7eb86c38f2128eb68a` | [huggingface.co/…/selected_tags.csv](https://huggingface.co/deepghs/pixai-tagger-v0.9-onnx/resolve/d8cf666911a2c3d10d586d7823259192313c7eb7/selected_tags.csv) |
| `models/pixai-tagger-v0.9/preprocess.json` | 557 bytes | `5f8303626704053724fa7ac19cd269f57f5f843b6cca314276c8c4d48d335975` | [huggingface.co/…/preprocess.json](https://huggingface.co/deepghs/pixai-tagger-v0.9-onnx/resolve/d8cf666911a2c3d10d586d7823259192313c7eb7/preprocess.json) |

| Part | Licence | What it allows | Licence | Source |
|---|---|---|---|---|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/pixai-labs/pixai-tagger-v0.9](https://huggingface.co/pixai-labs/pixai-tagger-v0.9): pixai-labs/pixai-tagger-v0.9; ONNX by deepghs/pixai-tagger-v0.9-onnx at d8cf666911a2c3d10d586d7823259192313c7eb7 |

**By hand.** The files are DeepGHS's ONNX export of the weights, which needs no sign-in, unlike PixAI's own repository.

### WD EVA02-Large tagger v3

SmilingWolf's Danbooru tagger for anime images and illustrations, an EVA02-Large model trained on Danbooru images with their tags as of February 2024. Its 10,861 tags are 8,106 general tags, 2,751 characters and 4 ratings, and no series. PixAI v0.9 was built from it.

| | |
|---|---|
| ID | `wd-eva02-large-tagger-v3` |
| Roles | art tagger |
| GPU memory | about 4,000 MB, estimated |
| Download | 1.26 GB (1,260,744,467 bytes) in 2 files |
| Folder | `models/wd-eva02-large-tagger-v3` in the models folder |
| Model card | [huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3](https://huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3) |
| Sizes and hashes | From the host's records. model.onnx's size and SHA-256 from Hugging Face's LFS record, not downloaded; selected_tags.csv downloaded and hashed. The output's name and the input layout (BGR, channels last, 0 to 255) are from the model card's usage, not read from the file; no known answers. |

| Put it at | Size | SHA-256 | Address |
|---|---|---|---|
| `models/wd-eva02-large-tagger-v3/model.onnx` | 1.26 GB (1,260,435,999 bytes) | `9e768793060c7939b277ccb382783e8670e8a042d29d77aa736be0c8cc898bfc` | [huggingface.co/…/model.onnx](https://huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3/resolve/b25b82a03f7282e41aa2f257a52c7583b710bd1c/model.onnx) |
| `models/wd-eva02-large-tagger-v3/selected_tags.csv` | 308,468 bytes | `298633d94d0031d2081c0893f29c82eab7f0df00b08483ba8f29d1e979441217` | [huggingface.co/…/selected_tags.csv](https://huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3/resolve/b25b82a03f7282e41aa2f257a52c7583b710bd1c/selected_tags.csv) |

| Part | Licence | What it allows | Licence | Source |
|---|---|---|---|---|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3](https://huggingface.co/SmilingWolf/wd-eva02-large-tagger-v3): SmilingWolf/wd-eva02-large-tagger-v3 at b25b82a03f7282e41aa2f257a52c7583b710bd1c |

**By hand.** Both files are from SmilingWolf's own repository.

## Tagging: photo tagger

### JoyTag

JoyTag, a tagger for pictures of every style from hand-drawn to photographic, trained on Danbooru 2021 and a set of its own. It gives 5,813 Danbooru tag names in one list, without kinds, and its card reports an F1 of 0.578 at a threshold of 0.4. A smaller model than the anime taggers; the app runs it on photos, where those do poorly.

| | |
|---|---|
| ID | `joytag-v1` |
| Roles | photo tagger (the default) |
| GPU memory | about 2,200 MB, estimated |
| Download | 366.2 MB (366,192,906 bytes) in 2 files |
| Folder | `models/joytag-v1` in the models folder |
| Model card | [github.com/fpgaminer/joytag](https://github.com/fpgaminer/joytag) |
| Sizes and hashes | Hashed from a download, and equal to the host's records |

| Put it at | Size | SHA-256 | Address |
|---|---|---|---|
| `models/joytag-v1/model.onnx` | 366.1 MB (366,116,154 bytes) | `f85b7130e6e549b5b0822537007b7482e8c4c8e754c8d9a5bee08e27050e1097` | [huggingface.co/…/model.onnx](https://huggingface.co/fancyfeast/joytag/resolve/6b7f16331a6ccf0fdce37d5a9564715f6e772b22/model.onnx) |
| `models/joytag-v1/top_tags.txt` | 76,752 bytes | `32b1963a234af848643b2bbf47d8eff1f1c7889406810c57b980f41b2b9e01d0` | [huggingface.co/…/top_tags.txt](https://huggingface.co/fancyfeast/joytag/resolve/6b7f16331a6ccf0fdce37d5a9564715f6e772b22/top_tags.txt) |

| Part | Licence | What it allows | Licence | Source |
|---|---|---|---|---|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/fancyfeast/joytag](https://huggingface.co/fancyfeast/joytag): fancyfeast/joytag at 6b7f16331a6ccf0fdce37d5a9564715f6e772b22; code fpgaminer/joytag |

**By hand.** Both files are from fancyfeast's repository on Hugging Face; the model card is the README of fpgaminer/joytag on GitHub.

## Describing pictures

### Qwen3 Embedding 0.6B, Q8_0

Alibaba's Qwen3 Embedding in its 0.6B size, a text encoder that places a sentence and a passage in one space, read from its 8-bit GGUF file. It turns each picture's description into a vector, so a sentence searched finds pictures by what their descriptions say, beside what the image similarity model sees. Small and fast; it runs in llama-server beside the description model.

| | |
|---|---|
| ID | `qwen3-embedding-0.6b-q8-v1` |
| Roles | text embedder (the default) |
| GPU memory | about 1,200 MB, estimated |
| Download | 639.2 MB (639,150,592 bytes) in 1 files |
| Folder | `models/qwen3-embedding-0.6b-q8-v1` in the models folder |
| Model card | [huggingface.co/Qwen/Qwen3-Embedding-0.6B](https://huggingface.co/Qwen/Qwen3-Embedding-0.6B) |
| Sizes and hashes | From the host's records. Size and SHA-256 from Hugging Face's LFS records, not downloaded; no known answers. The licence is stated in the model card (Apache-2.0); the repository holds no licence file. |

| Put it at | Size | SHA-256 | Address |
|---|---|---|---|
| `models/qwen3-embedding-0.6b-q8-v1/Qwen3-Embedding-0.6B-Q8_0.gguf` | 639.2 MB (639,150,592 bytes) | `06507c7b42688469c4e7298b0a1e16deff06caf291cf0a5b278c308249c3e439` | [huggingface.co/…/Qwen3-Embedding-0.6B-Q8_0.gguf](https://huggingface.co/Qwen/Qwen3-Embedding-0.6B-GGUF/resolve/370f27d7550e0def9b39c1f16d3fbaa13aa67728/Qwen3-Embedding-0.6B-Q8_0.gguf) |

| Part | Licence | What it allows | Licence | Source |
|---|---|---|---|---|
| model | `Apache-2.0` | Use, change and share it for anything, keeping its notices. | [www.apache.org/licenses/LICENSE-2.0](https://www.apache.org/licenses/LICENSE-2.0) | [huggingface.co/Qwen/Qwen3-Embedding-0.6B](https://huggingface.co/Qwen/Qwen3-Embedding-0.6B): Qwen/Qwen3-Embedding-0.6B-GGUF at 370f27d7550e0def9b39c1f16d3fbaa13aa67728 |

**By hand.** The GGUF file is Qwen's own Q8_0 file; put it in the model's folder under its name.

## Runtime: GPU pack

### GPU runtime pack: ONNX Runtime 1.32.0, cuBLAS 13.1, cuDNN 9.28

Microsoft's ONNX Runtime 1.32.0 with its CUDA provider, and NVIDIA's cuBLAS 13.1 and cuDNN 9.28 for CUDA 13: what every model above runs on. It needs an NVIDIA card of compute capability 7.5 (Turing) or newer and driver 580 or newer.

| | |
|---|---|
| ID | `gpu-pack-1.32.0` |
| Roles | runtime (the default) |
| Download | 1.86 GB (1,858,251,529 bytes) in 3 files |
| Folder | `runtime/1.32.0` in the models folder |
| Home page | [onnxruntime.ai](https://onnxruntime.ai/) |
| Sizes and hashes | Hashed from a download, and equal to the host's records |

| Put it at | Size | SHA-256 | Address |
|---|---|---|---|
| `runtime/1.32.0/download/microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg` | 155.2 MB (155,209,053 bytes) | `485c1af4e5719d7336c2f1cdf6d3342a3fcec88d3bad9621e33a283fff77c4c7` | [api.nuget.org/…/microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg](https://api.nuget.org/v3-flatcontainer/microsoft.ml.onnxruntime.gpu.windows/1.32.0/microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg) |
| `runtime/1.32.0/download/libcublas-windows-x86_64-13.1.1.3-archive.zip` | 403.7 MB (403,660,026 bytes) | `d6dfb0f7ad09730bafa1fd948bc65472e28c8a6dc30b4a2b32191f2380f9282b` | [developer.download.nvidia.com/…/libcublas-windows-x86_64-13.1.1.3-archive.zip](https://developer.download.nvidia.com/compute/cuda/redist/libcublas/windows-x86_64/libcublas-windows-x86_64-13.1.1.3-archive.zip) |
| `runtime/1.32.0/download/cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 1.30 GB (1,299,382,450 bytes) | `5963a8776803a2c3772a5b71ecbb27cba81977321612f5d794c0468af4e5e66b` | [developer.download.nvidia.com/…/cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip](https://developer.download.nvidia.com/compute/cudnn/redist/cudnn/windows-x86_64/cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip) |

The app takes these out of the archives, into `runtime/1.32.0`:

| File | From | Size | SHA-256 |
|---|---|---|---|
| `onnxruntime.dll` | `runtimes/win-x64/native/onnxruntime.dll` in `microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg` | 21.0 MB (21,034,296 bytes) | `482ef0ced4d3dd035e61066e8672bae02b32ab835dc49a2ffc154809c94149c6` |
| `onnxruntime_providers_shared.dll` | `runtimes/win-x64/native/onnxruntime_providers_shared.dll` in `microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg` | 21,816 bytes | `c65bec36d453ae3439c6eeac993d6c989c1328a0ae11e079c9cdd9f7fbc6eec9` |
| `onnxruntime_providers_cuda.dll` | `runtimes/win-x64/native/onnxruntime_providers_cuda.dll` in `microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg` | 195.5 MB (195,548,512 bytes) | `a101b256c0dc39280542b517d911e006bde3719aaf5b3e7ad8b5af74642b967f` |
| `licences/onnxruntime-LICENSE.txt` | `LICENSE` in `microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg` | 1,094 bytes | `c250d6278f0b47a6439fb7592b08b58a55eb9f535aa49a1db63211c3f982b674` |
| `licences/onnxruntime-ThirdPartyNotices.txt` | `ThirdPartyNotices.txt` in `microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg` | 341,120 bytes | `bf8073fd6a112ac2a656bb60799652127e881689e51d37ad20df446cd5188b2d` |
| `cublas64_13.dll` | `libcublas-windows-x86_64-13.1.1.3-archive/bin/x64/cublas64_13.dll` in `libcublas-windows-x86_64-13.1.1.3-archive.zip` | 51.6 MB (51,561,584 bytes) | `b787fada026a2cfe3eb07fe6f15b73b7a2aec6083a3cbc9584eb006737b980d6` |
| `cublasLt64_13.dll` | `libcublas-windows-x86_64-13.1.1.3-archive/bin/x64/cublasLt64_13.dll` in `libcublas-windows-x86_64-13.1.1.3-archive.zip` | 480.4 MB (480,399,472 bytes) | `5d9ef9e66b68713f2b2a9cd6f0219f20f458e5d36e893fe34fe483bbcd68a744` |
| `licences/cuda-LICENSE.txt` | `libcublas-windows-x86_64-13.1.1.3-archive/LICENSE` in `libcublas-windows-x86_64-13.1.1.3-archive.zip` | 67,875 bytes | `f176e5fd245a4ff1d7aee743e345e14b29c4b724f150e4858c4c6a313966d1fb` |
| `cudnn64_9.dll` | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 272,496 bytes | `4a9e4377b8dd01bbbfacfef70fc5ce0bcedac0c4a6467b08be64ee9b3a21d012` |
| `cudnn_graph64_9.dll` | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_graph64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 125.9 MB (125,943,920 bytes) | `6413db6e0b4bb57750797084d0b88ed7bf1e90d714f48b6d5795eae06049cc84` |
| `cudnn_ops64_9.dll` | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_ops64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 33.1 MB (33,099,376 bytes) | `cca7dd430d34a3a95808d119537776e0d469e147a8adab25b304ec9a81897f3c` |
| `cudnn_heuristic64_9.dll` | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_heuristic64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 94.8 MB (94,795,376 bytes) | `0946e0391135f4a813eae28f727fbff8dfa208ad31ffb450007f43336946fe3c` |
| `cudnn_engines_precompiled64_9.dll` | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_engines_precompiled64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 219.4 MB (219,385,456 bytes) | `6def0d87bef6e51c0615e04089b621ef02a5e4a5edbf1525960d33817b79ad4d` |
| `cudnn_engines_runtime_compiled64_9.dll` | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_engines_runtime_compiled64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 38.4 MB (38,390,896 bytes) | `01e81f1a691174e5b259d24323f483a10dfa8a34313bf2eba2a2f1d86eae12e4` |
| `cudnn_engines_tensor_ir64_9.dll` | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_engines_tensor_ir64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 156,784 bytes | `2acad24ea4bdf289476b15d16bb2fe5ffea0e8b1f4aa76c65a06eb2b8d2e815f` |
| `cudnn_cnn64_9.dll` | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_cnn64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 1.5 MB (1,462,384 bytes) | `557cc789dd5151ba9d512f831f3b50cbbf94a1919b6577d4d19227445324434b` |
| `cudnn_adv64_9.dll` | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_adv64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 89.2 MB (89,196,656 bytes) | `9e8e03ccf577409c779c29307133ebff855d8cba24e2bf3557cd669c753d66e2` |
| `cudnn_ext64_9.dll` | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/bin/x64/cudnn_ext64_9.dll` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 130,160 bytes | `51b2efd1d94140b400de39e635da5bfcfdf1d058100c75a482b426e14bcb231d` |
| `licences/cudnn-LICENSE.txt` | `cudnn-windows-x86_64-9.28.1.4_cuda13-archive/LICENSE` in `cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip` | 29,574 bytes | `295a1b7118d3417f5d6a943e5f87b59e2a0631fb277129c3b15dee6248adc7cf` |

| Part | Licence | What it allows | Licence | Source |
|---|---|---|---|---|
| onnxruntime | `MIT` | Use, change and share it for anything, keeping its notices. Its third-party notices come with it. | [spdx.org/licenses/MIT.html](https://spdx.org/licenses/MIT.html) | [www.nuget.org/…/1.32.0](https://www.nuget.org/packages/Microsoft.ML.OnnxRuntime.Gpu.Windows/1.32.0): Microsoft.ML.OnnxRuntime.Gpu.Windows 1.32.0 on NuGet, built from microsoft/onnxruntime rel-1.32.0 at fab30a46491a40f5e4c968b80e8a59acbbb91b53 |
| cuda | `LicenseRef-NVIDIA-CUDA-EULA` | Proprietary. NVIDIA lets these files run on this computer with an NVIDIA graphics card. They are not to be shared further or changed. | [docs.nvidia.com/cuda/eula/index.html](https://docs.nvidia.com/cuda/eula/index.html) | [docs.nvidia.com/cuda/eula/index.html](https://docs.nvidia.com/cuda/eula/index.html): NVIDIA's redistributable archive of cuBLAS 13.1.1.3 for CUDA 13 |
| cudnn | `LicenseRef-NVIDIA-cuDNN-SLA` | Proprietary, with terms like CUDA's: for use on this computer with an NVIDIA graphics card, not to be shared further. | [docs.nvidia.com/deeplearning/cudnn/sla](https://docs.nvidia.com/deeplearning/cudnn/sla/) | [docs.nvidia.com/deeplearning/cudnn/sla](https://docs.nvidia.com/deeplearning/cudnn/sla/): NVIDIA's redistributable archive of cuDNN 9.28.1.4 for CUDA 13 |

**By hand.** Put the three archives whole in the pack's download folder: the app takes the DLLs and the licence texts out of them and leaves the archives there. NVIDIA's archives come only from NVIDIA.
