# Phase 4 spike: the runtime pack, loading, the models, the tokenizer, NVML

Work package 0 of phase 4 ([ADR 0047](adr/0047-phase-4-fast-models.md)): the facts the worker code depends on, settled on this machine on 2026-11-30 before that code is written. Functional checks only: nothing here is a timing or a benchmark ([ADR 0039](adr/0039-measuring-performance-on-request.md)). Memory figures are what ONNX Runtime's own allocator reports for one session, not measurements beside other programs.

The spike code (a Zig main and a C file, like `vips_shim.c`) and the Python used to make the goldens and references stayed in a scratch folder and are not in git; section 10 says where.

## 1. The machine

|             |                                                                                                                                                                                              |
|-------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| GPU         | NVIDIA GeForce RTX 3080 Ti, 12,288 MiB, WDDM, Ampere (sm_86)                                                                                                                                 |
| Driver      | 621.01 (`nvidia-smi`; NVML 13.621.01; CUDA driver API 13.5)                                                                                                                                  |
| Requirement | CUDA 13.x libraries need an R580 driver or later (NVIDIA's CUDA 13.5 release notes: "Existing CUDA 13.x applications run on drivers >=580 under CUDA minor version compatibility"). **Met.** |
| OS          | Windows 11 Pro 10.0.26300; the VC++ 2015–2022 runtime (`MSVCP140.dll`, `VCRUNTIME140.dll`, `VCRUNTIME140_1.dll`) is in System32                                                              |

## 2. The runtime pack

### ONNX Runtime: 1.32.0 from NuGet

- **GitHub is still gone**: `github.com/microsoft/onnxruntime` and its API answer 404 (2026-11-30). The release zip is not available.
- **NuGet holds everything**: `Microsoft.ML.OnnxRuntime.Gpu.Windows` 1.32.0 (published 2026-11-13; built from `rel-1.32.0`, commit `fab30a46491a40f5e4c968b80e8a59acbbb91b53`) has the DLLs under `runtimes/win-x64/native/`, the C and C++ headers under `buildTransitive/native/include/`, `LICENSE` (MIT) and `ThirdPartyNotices.txt`. The package `Microsoft.ML.OnnxRuntime.Gpu` of the same version is only a wrapper with props files, no binaries.
- **Pick**: the NuGet `.nupkg` (a zip), fetched from `https://api.nuget.org/v3-flatcontainer/microsoft.ml.onnxruntime.gpu.windows/1.32.0/microsoft.ml.onnxruntime.gpu.windows.1.32.0.nupkg`, 155,209,053 bytes, SHA-256 `485c1af4e5719d7336c2f1cdf6d3342a3fcec88d3bad9621e33a283fff77c4c7`. It is the only Microsoft source with both the headers (for the build) and the DLLs (for the pack), it is signed (`.signature.p7s`), and `cmd/fetchdeps` can treat it like the libvips zip. The newest release, as the plan pins one.
- **CUDA 13.0, cuDNN 9.** ONNX Runtime's CUDA page: GPU packages since 1.27 are built with CUDA 13.0 and "require CUDA 13.0 or newer"; cuDNN 9.x. The import table of `onnxruntime_providers_cuda.dll` names `cublas64_13.dll` and `cublasLt64_13.dll`; cuDNN is loaded by name at the first cuDNN operation.
- **API version**: the header says `ORT_API_VERSION 32`; `OrtGetApiBase()->GetApi(32)` succeeds; `GetVersionString()` is `1.32.0`. Available providers: TensorRT, CUDA, CPU (TensorRT's DLL is not in the pack).

### CUDA and cuDNN: NVIDIA's redistributable archives

Pinned from NVIDIA's manifests (`https://developer.download.nvidia.com/compute/cuda/redist/redistrib_13.0.3.json` and `.../cudnn/redist/redistrib_9.28.1.json`), the CUDA 13.0 line to match ONNX Runtime's build. All download without a login; sizes and SHA-256 as the manifests give them, checked after download:

| Archive (under `https://developer.download.nvidia.com/compute/`)                        | Version                    | Bytes         | SHA-256                                                            |
|-----------------------------------------------------------------------------------------|----------------------------|---------------|--------------------------------------------------------------------|
| `cuda/redist/libcublas/windows-x86_64/libcublas-windows-x86_64-13.1.1.3-archive.zip`    | cuBLAS 13.1.1.3            | 403,660,026   | `d6dfb0f7ad09730bafa1fd948bc65472e28c8a6dc30b4a2b32191f2380f9282b` |
| `cudnn/redist/cudnn/windows-x86_64/cudnn-windows-x86_64-9.28.1.4_cuda13-archive.zip`    | cuDNN 9.28.1.4 for CUDA 13 | 1,299,382,450 | `5963a8776803a2c3772a5b71ecbb27cba81977321612f5d794c0468af4e5e66b` |
| `cuda/redist/cuda_cudart/windows-x86_64/cuda_cudart-windows-x86_64-13.0.96-archive.zip` | CUDA runtime 13.0.96       | 2,873,447     | `a2ed875f9997aa24904fb70cc9db3acd9308433cde99bc8e63ec1271c9da31b4` |
| `cuda/redist/libcufft/windows-x86_64/libcufft-windows-x86_64-12.0.0.61-archive.zip`     | cuFFT 12.0.0.61            | 212,026,245   | `4f2695ea50f895618316ee32636f5d0e5e0bc330e74b3e0876bff002af9e1eb3` |

### The DLL list

Every DLL put in one folder and the four models run at batch 16; the process's module list says which were loaded. "Needed" means loaded by these models; with the six marked "no" taken out, all four models still ran and gave bit-identical outputs.

| DLL                                      | Bytes       | SHA-256                                                            | From         | Needed                                            |
|------------------------------------------|-------------|--------------------------------------------------------------------|--------------|---------------------------------------------------|
| `onnxruntime.dll`                        | 21,034,296  | `482ef0ced4d3dd035e61066e8672bae02b32ab835dc49a2ffc154809c94149c6` | NuGet        | yes                                               |
| `onnxruntime_providers_shared.dll`       | 21,816      | `c65bec36d453ae3439c6eeac993d6c989c1328a0ae11e079c9cdd9f7fbc6eec9` | NuGet        | yes                                               |
| `onnxruntime_providers_cuda.dll`         | 195,548,512 | `a101b256c0dc39280542b517d911e006bde3719aaf5b3e7ad8b5af74642b967f` | NuGet        | yes                                               |
| `cublas64_13.dll`                        | 51,561,584  | `b787fada026a2cfe3eb07fe6f15b73b7a2aec6083a3cbc9584eb006737b980d6` | cuBLAS       | yes (imported)                                    |
| `cublasLt64_13.dll`                      | 480,399,472 | `5d9ef9e66b68713f2b2a9cd6f0219f20f458e5d36e893fe34fe483bbcd68a744` | cuBLAS       | yes (imported)                                    |
| `cudnn64_9.dll`                          | 272,496     | `4a9e4377b8dd01bbbfacfef70fc5ce0bcedac0c4a6467b08be64ee9b3a21d012` | cuDNN        | yes                                               |
| `cudnn_graph64_9.dll`                    | 125,943,920 | `6413db6e0b4bb57750797084d0b88ed7bf1e90d714f48b6d5795eae06049cc84` | cuDNN        | yes                                               |
| `cudnn_ops64_9.dll`                      | 33,099,376  | `cca7dd430d34a3a95808d119537776e0d469e147a8adab25b304ec9a81897f3c` | cuDNN        | yes                                               |
| `cudnn_heuristic64_9.dll`                | 94,795,376  | `0946e0391135f4a813eae28f727fbff8dfa208ad31ffb450007f43336946fe3c` | cuDNN        | yes                                               |
| `cudnn_engines_precompiled64_9.dll`      | 219,385,456 | `6def0d87bef6e51c0615e04089b621ef02a5e4a5edbf1525960d33817b79ad4d` | cuDNN        | yes                                               |
| `cudnn_engines_runtime_compiled64_9.dll` | 38,390,896  | `01e81f1a691174e5b259d24323f483a10dfa8a34313bf2eba2a2f1d86eae12e4` | cuDNN        | yes                                               |
| `cudnn_engines_tensor_ir64_9.dll`        | 156,784     | `2acad24ea4bdf289476b15d16bb2fe5ffea0e8b1f4aa76c65a06eb2b8d2e815f` | cuDNN        | yes                                               |
| `cudnn_cnn64_9.dll`                      | 1,462,384   | `557cc789dd5151ba9d512f831f3b50cbbf94a1919b6577d4d19227445324434b` | cuDNN        | no                                                |
| `cudnn_adv64_9.dll`                      | 89,196,656  | `9e8e03ccf577409c779c29307133ebff855d8cba24e2bf3557cd669c753d66e2` | cuDNN        | no                                                |
| `cudnn_ext64_9.dll`                      | 130,160     | `51b2efd1d94140b400de39e635da5bfcfdf1d058100c75a482b426e14bcb231d` | cuDNN        | no                                                |
| `cudart64_13.dll`                        | 470,640     | `769440f43991b2af0fbc7ee69d77f6f6d60f7468f585ae7cf1fb86451a51fcb1` | CUDA runtime | no                                                |
| `cufft64_12.dll`                         | 284,331,040 | `7b437a41a6e45803079aae38d794f5aa10012dcc2194884d9c29551bb369c768` | cuFFT        | no                                                |
| (not fetched) `nvrtc64_130_0.dll`        |             |                                                                    | NVRTC        | no; named in the provider's strings, never loaded |

From the driver, not the pack: `nvcuda.dll`, `nvcuda64.dll` and `nvcudart_hybrid64.dll` (DriverStore). The CUDA runtime is linked into the provider, so `cudart64_13.dll` is never loaded.

**Recommended pack**: the three ONNX Runtime DLLs, cuBLAS and cuBLASLt, and **all ten cuDNN DLLs** (a missing `cudnn_graph64_9.dll` ends the process, below; the three unused ones add 91 MB and keep cuDNN whole for later models). Leave out `cudart64_13.dll` and cuFFT (284 MB; only FFT operators use it, which none of the three models has); add cuFFT when a catalogue model needs it. Pack size on disk: about 1.35 GB. Download: about 1.86 GB (the cuDNN archive is 1.3 GB for 0.6 GB of DLLs; NVIDIA publishes no smaller piece). The VC++ runtime is a fourth dependency: `onnxruntime.dll` imports `MSVCP140.dll`, `MSVCP140_1.dll`, `VCRUNTIME140.dll` and `VCRUNTIME140_1.dll` from the system.

### Licences

| Part                                  | Licence                                                                                           | What it allows                                                                                                                                                                                                                                                                                                     |
|---------------------------------------|---------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| ONNX Runtime                          | MIT, with `ThirdPartyNotices.txt` (341 KB) in the package                                         | Ship or download; keep both texts with the pack                                                                                                                                                                                                                                                                    |
| cuBLAS, cuBLASLt, CUDA runtime, cuFFT | NVIDIA CUDA Toolkit EULA (each archive's `LICENSE`; online version "v13.5", updated 2026-01-26)   | Attachment A lists `cudart`, `cufft`, `cublas`, `cublasLt` (and NVRTC) as files that "may be distributed with applications developed by you", in object code, "incorporated" into an application with "material additional functionality", only accessed by that application, under terms consistent with the EULA |
| cuDNN                                 | NVIDIA cuDNN Software License Agreement (the archive's `LICENSE`; cuDNN supplement v. 2022-02-22) | The supplement: "the runtime files .so and .dll" are distributable under the same distribution requirements                                                                                                                                                                                                        |

Reading of the terms for this app (a planning reading, not legal advice):

- **We may not run a mirror.** Both grants cover distributing the files *with* and *incorporated in* an application. Hosting them as a separate download for anyone is not that; neither text has a grant for it.
- **The app may fetch them from NVIDIA onto the owner's machine**, as ADR 0047 §11 plans: the owner then receives NVIDIA's own archive from NVIDIA under NVIDIA's licence, which the app shows (the archive's `LICENSE`) and the owner accepts before the download. Nothing NVIDIA's is in our build or on our server. Shipping the DLLs inside the app (allowed by Attachment A) would make the portable zip 1.3 GB and is not needed.
- **The owner never has to install a CUDA Toolkit.** The fallback in build.md ("asking the user to install them") is not needed.
- Keep each archive's `LICENSE` in the pack folder. Read Attachment A again before a release, as `THIRD-PARTY-NOTICES.md` says.

## 3. Loading ONNX Runtime from Zig

A spike program: Zig loads the DLL and finds `OrtGetApiBase`, then hands that function pointer to a C file that is the only code including `onnxruntime_c_api.h`. Nothing is linked at build time (no import library; only the header).

### The calls that work

```zig
// Zig, once, before the first model:
SetDefaultDllDirectories(LOAD_LIBRARY_SEARCH_DEFAULT_DIRS);            // 0x1000, process-wide
const cookie = AddDllDirectory(L"<models>\\runtime\\gpu-pack-1.32.0");  // the pack folder
const lib = LoadLibraryExW(L"<models>\\runtime\\gpu-pack-1.32.0\\onnxruntime.dll", null,
    LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR | LOAD_LIBRARY_SEARCH_DEFAULT_DIRS); // 0x100 | 0x1000
const get_api_base = GetProcAddress(lib, "OrtGetApiBase");
```

```c
/* C shim */
const OrtApi *ort = get_api_base()->GetApi(ORT_API_VERSION);     /* NULL: DLL older than the header */
ort->CreateEnv(ORT_LOGGING_LEVEL_WARNING, "rlworker", &env);    /* product: CreateEnvWithCustomLogger */
ort->CreateSessionOptions(&so);
ort->CreateCUDAProviderOptions(&cuda);
ort->UpdateCUDAProviderOptions(cuda, {"device_id", "cudnn_conv_algo_search"}, {"0", "HEURISTIC"}, 2);
ort->SessionOptionsAppendExecutionProvider_CUDA_V2(so, cuda);  /* loads the provider and cuBLAS here */
ort->CreateSession(env, L"<full path>.onnx", so, &session);     /* wide path */
ort->CreateTensorWithDataAsOrtValue(cpu_info, data, bytes, shape, rank, ONNX_TENSOR_ELEMENT_DATA_TYPE_FLOAT, &in);
ort->Run(session, NULL, in_names, &in, 1, out_names, n_out, outs);
/* memory as ONNX Runtime sees it: */
ort->CreateMemoryInfo("Cuda", OrtArenaAllocator, 0, OrtMemTypeDefault, &mi);
ort->CreateAllocator(session, mi, &alloc);
ort->AllocatorGetStats(alloc, &kv);  /* InUse, MaxInUse, TotalAllocated, NumAllocs, ... */
```

The tiny test model (Conv, Relu, GlobalAveragePool, batch 2) matched the CPU result to 1.2e-7, and the four phase 4 models ran (section 5).

### What each way of loading does

| Way                                                                                                   | Provider and cuBLAS (imported) | cuDNN (loaded by name at the first cuDNN operator)                                                                                   |
|-------------------------------------------------------------------------------------------------------|--------------------------------|--------------------------------------------------------------------------------------------------------------------------------------|
| `SetDefaultDllDirectories` + `AddDllDirectory` + `LoadLibraryExW(path, DLL_LOAD_DIR \| DEFAULT_DIRS)` | Found                          | **Found: works**                                                                                                                     |
| `LoadLibraryExW(path, LOAD_WITH_ALTERED_SEARCH_PATH)`                                                 | Found                          | Not found: `Run` fails, "LoadLibrary failed for cudnn64_9.dll with error 2"                                                          |
| `LoadLibraryW(path)`                                                                                  | Found                          | Not found, as above                                                                                                                  |
| `AddDllDirectory` without `SetDefaultDllDirectories`                                                  | Found                          | `cudnn64_9.dll` found, its sub-libraries not: **the process exits with code 127** ("Invalid handle. Cannot load symbol cudnnCreate") |

What follows for the worker:

- **Use the first way.** `SetDefaultDllDirectories` is process-wide: from then on a plain `LoadLibrary` searches the program folder, System32 and the added folders, but not `PATH` or the current folder. The worker loads libvips at start through its import table, before this call, so libvips is not affected. An installed CUDA Toolkit on `PATH` is then never picked up, as the pack wants.
- **System32 has an `onnxruntime.dll` of its own** (10.7 MB, Windows' copy). Loading ours by full path is what keeps it out; the module list shows only the pack's copy loaded.
- **A missing cuDNN shows only at the first run, not at session creation.** `load_model` should run one warm-up batch so that a broken pack fails there, with an error, rather than on the first file.
- **A missing `cudnn_graph64_9.dll` kills the process** (exit 127 from inside cuDNN), whatever the search path. A missing `cudnn_ops64_9.dll` gives `CUDNN_STATUS_NOT_SUPPORTED_SUBLIBRARY_UNAVAILABLE`, an ordinary error. So the pack's files must be checked (size and SHA-256 from the manifest) before `load_runtime`, and the supervisor must treat a worker exit during `load_model` as "pack broken", not as a crash to retry forever.
- **A missing CUDA provider dependency** fails at `UpdateCUDAProviderOptions`/`SessionOptionsAppendExecutionProvider_CUDA_V2` with a clear message naming the DLL ("... depends on "cublasLt64_13.dll" which is missing"), before any session exists.
- **`session.disable_cpu_ep_fallback = 1` refuses all four models**: ONNX Runtime places shape arithmetic (int64 `Gather`, `Unsqueeze`, `Concat`, `Slice`, and in JoyTag `Div`, `Sqrt`, `Cast` on shapes) on the CPU on purpose. ADR 0007's "no silent fallback" cannot use that switch; it means "the CUDA provider was appended without error", and the placement can be logged once at verbose level ("Node(s) placed on [CUDAExecutionProvider]. Number of nodes: N"). Counts are in section 5.
- **ONNX Runtime's default log goes to stderr**, in colour; the worker should pass its own logger (`CreateEnvWithCustomLogger`) so lines reach the worker's log.
- **`translate-c`** (Zig 0.17.1) converts `onnxruntime_c_api.h` 1.32.0 without an error in ONNX Runtime's own declarations: `OrtApi` becomes an extern struct of optional function pointers. Its 90 `@compileError` lines are all MinGW libc macros. It was not used to call anything, so whether it replaces the shim stays open.

## 4. The tokenizer

`internal/tokenize/testdata/siglip2-gemma.jsonl` (301 lines, LF; its [README](../internal/tokenize/testdata/README.md) has the source and the command). Made with `transformers` 5.24.1's `AutoProcessor` from the pinned `tokenizer.model`, `padding="max_length"`, `max_length=64`, `truncation=True`.

- **`go-sentencepiece` v0.7.0 reproduces 297 of 301 lines** exactly, with EOS (ID 1) appended after at most 63 pieces and padding with 0 to 64. The four others are the control strings `<pad>`, `<eos>`, `<bos>` and `<unk>` written as plain text: the processor reads them as the tokens themselves; `go-sentencepiece` and SentencePiece's own Python library (0.2.3, which agrees with `go-sentencepiece` on all 301) spell them out. Those lines carry `"control": true`. Run as a scratch Go test, not committed.
- **The processor does not lower-case**, although `tokenizer_config.json` has `do_lower_case: true` (`A Photo of 2 Cats` and `a photo of 2 cats` give different IDs). ADR 0047 §1 and §2 plan to lower-case first; that stays our step, before these IDs, and the goldens hold text as written.
- **EOS is added** (`add_eos_token: true`), BOS is not (`add_bos_token: false`). A cut text keeps EOS as its 64th ID. No attention mask: the text model's only input is `input_ids`.

## 5. The three models

All three load on the CUDA provider and run batches of 1 and 16 (the text model 1, 8 and 16). Every batch dimension is free (`batch_size`), and outputs at batch 16 match batch 1 (cosine 0.999997 or more; tagger scores within 0.0012 for PixAI and 0.08 logits for JoyTag, the TF32 effect below). Files and SHA-256 match the Hugging Face LFS records at the pinned revisions.

### SigLIP 2 so400m/16-384 (`onnx-community/siglip2-so400m-patch16-384-ONNX` at `29f74e67…`)

| File                                         | Bytes                   | Input                                                              | Outputs                                                                                   | Nodes on CUDA / CPU |
|----------------------------------------------|-------------------------|--------------------------------------------------------------------|-------------------------------------------------------------------------------------------|---------------------|
| `onnx/vision_model_fp16.onnx`                | 857,096,382             | `pixel_values` float32 `[batch_size, num_channels, height, width]` | `last_hidden_state` float32 `[batch, 576, 1152]`, `pooler_output` float32 `[batch, 1152]` | 996 / 3             |
| `onnx/text_model_fp16.onnx`                  | 1,416,135,143           | `input_ids` int64 `[batch_size, sequence_length]`                  | `last_hidden_state` float32 `[batch, seq, 1152]`, `pooler_output` float32 `[batch, 1152]` | 980 / 137           |
| `onnx/vision_model.onnx` (fp32)              | 1,713,609,535           | as fp16                                                            | as fp16                                                                                   | 993 / 3             |
| `onnx/text_model.onnx` + `.onnx_data` (fp32) | 599,026 + 2,831,131,584 | as fp16                                                            | as fp16                                                                                   | 978 / 137           |

- **The fp16 files take and give float32**: the casts are inside the graph, so the worker never converts to half precision.
- Height and width are free in the graph, but the patch count is 576 (24 × 24): feed 384 × 384.
- **Pre-processing** (`preprocessor_config.json`): resize to 384 × 384 (`resample: 2`, bilinear; no crop), `rescale_factor` 1/255, mean `[0.5, 0.5, 0.5]`, std `[0.5, 0.5, 0.5]`, channels first. `do_convert_rgb` is null.
- **`logit_scale` and `logit_bias`**, read from `model.safetensors` of `google/siglip2-so400m-patch16-384` at `dd658faac399427308559e2c3ac1e99cbe43845d` (by HTTP range over its header, without downloading the file): `logit_scale` 4.699161529541016 (so `exp` = 109.85502), `logit_bias` −15.932409286499023. The probability is `sigmoid(109.85502 × cosine − 15.932409)`.
- **fp16 on CUDA against fp32 on CPU**: cosine 0.99998 or more for images, 0.99999 or more for text. The known-answer test passes on fp16, so the manifest keeps fp16.
- **Sanity** (generated images against eight phrases, fp16 on CUDA): four of the five images score highest on their own phrase (cosine 0.15 to 0.18, the rest −0.08 to 0.03), and SigLIP's probability for those pairs is 0.68 to 0.96. The fifth, rows of black blocks meant as a page of text, scores higher on "a black and white checkerboard" (0.075) than on "a scanned page of text" (0.042), which is fair for that drawing. PixAI's sample picture scores highest on "an anime girl with a hat and red eyes".

### PixAI tagger v0.9 (`deepghs/pixai-tagger-v0.9-onnx` at `d8cf6669…`)

| File         | Bytes         | Input                                       | Outputs                                                                                                       | Nodes on CUDA / CPU |
|--------------|---------------|---------------------------------------------|---------------------------------------------------------------------------------------------------------------|---------------------|
| `model.onnx` | 1,271,365,854 | `input` float32 `[batch_size, 3, 448, 448]` | `embedding` float32 `[batch, 1024]`, `logits` float32 `[batch, 13461]`, `prediction` float32 `[batch, 13461]` | 1,455 / 512         |

- `prediction` is the sigmoid of `logits`: use `prediction`, `activation: none`.
- **Pre-processing** (`preprocess.json`): resize to 448 × 448 bilinear (squash), `to_tensor` (÷255), mean and std 0.5. RGB, channels first.
- **Tags** (`selected_tags.csv`, 13,461 rows: `id,tag_id,name,category,count,ips`): category 0 general (9,741) and 4 character (3,720). There is **no copyright category**: series come only from the `ips` column (a list per character). Thresholds in `thresholds.csv`: general 0.3, character 0.85.
- **Known answer**: the repository's `sample.webp` with our Pillow pre-processing gives DeepGHS's published scores (48 tags in its README) to within 1.4e-6 with TF32 off and 9.3e-4 with it on, the same tags above 0.3, `hu_tao_(genshin_impact)` 1.00. This confirms the squash and the normalisation.
- **Sanity** on generated images: the red disc gives `simple_background`, `circle`, `round_image`, `red_theme`, `white_background`, `no_humans`; the landscape `no_humans`, `outdoors`, `lake`, `sky`, `mountain`, `scenery`, `tree`; the drawn face `blush_stickers`, `blue_eyes`, `smile`, `solo`, `looking_at_viewer`, `portrait`.

### JoyTag (`fancyfeast/joytag` at `6b7f1633…`)

| File         | Bytes       | Input                                       | Output                                                                         | Nodes on CUDA / CPU |
|--------------|-------------|---------------------------------------------|--------------------------------------------------------------------------------|---------------------|
| `model.onnx` | 366,116,154 | `input` float32 `[batch_size, 3, 448, 448]` | `output` float32 `[batch, 5813]`, **logits** (−15.3 to 6.5 on the test images) | 426 / 203           |

- **Pre-processing** (the `prepare_image` of `fpgaminer/joytag`'s README; `config.json` has `image_size: 448`): pad to a square on white, centred; resize to 448 bicubic; ÷255; CLIP mean `[0.48145466, 0.4578275, 0.40821073]`, std `[0.26862954, 0.26130258, 0.27577711]`. Its `paste` drops alpha without compositing, so a transparent pixel keeps its own RGB there; the worker's "transparent on white" differs from it on such images only. Its threshold is 0.4.
- **Tags**: `top_tags.txt`, 5,813 names, no trailing line feed, no categories. ONNX Runtime warns that 12 copy nodes are added between CPU and GPU.
- **Sanity**: the drawn face gives `solo`, `1girl`, `blue_eyes`, `smile`, `looking_at_viewer`; the landscape `no_humans`, `mountain`, `tree`, `water`, `sun`, `sky`, `lake`; the sample picture `hu_tao_(genshin_impact)` 1.00, `genshin_impact` 0.99.

### TF32 changes JoyTag's scores

ONNX Runtime's CUDA provider uses TF32 for float32 matrix products by default (`use_tf32` 1) on this Ampere card. Against fp32 on the CPU:

|                                  | TF32 on (default)                     | `use_tf32 = 0` |
|----------------------------------|---------------------------------------|----------------|
| JoyTag, largest score difference | 0.078 (logits 0.57)                   | 0.00008        |
| PixAI, largest score difference  | 0.0032                                | 0.000005       |
| SigLIP 2 fp16                    | not affected (half precision already) |                |

A 0.078 shift moves JoyTag tags across its 0.4 threshold. Either set `use_tf32 = 0` for the taggers (the cost is unmeasured, ADR 0039) or give the known-answer test that tolerance. A `load_model` parameter for it is a small addition.

### Memory ONNX Runtime reports (CUDA arena, one session alone)

| Session              | After load (`InUse`) | Batch 16, peak (`MaxInUse`) | Arena reserved at batch 16, default (`TotalAllocated`) | The same with `arena_extend_strategy = kSameAsRequested` |
|----------------------|----------------------|-----------------------------|--------------------------------------------------------|----------------------------------------------------------|
| SigLIP 2 vision fp16 | 0.88 GB              | 1.67 GB                     | 2.15 GB                                                | 1.65 GB                                                  |
| SigLIP 2 text fp16   | 1.42 GB              | 1.47 GB                     | 2.15 GB                                                | 1.47 GB                                                  |
| SigLIP 2 vision fp32 | 1.75 GB              | 3.38 GB                     | 4.29 GB                                                | not run                                                  |
| SigLIP 2 text fp32   | 2.84 GB              | 2.89 GB (batch 8)           | 4.30 GB                                                | not run                                                  |
| PixAI                | 1.28 GB              | 3.74 GB                     | **6.44 GB**                                            | 4.03 GB                                                  |
| JoyTag               | 0.38 GB              | 1.53 GB                     | 2.15 GB                                                | 2.18 GB                                                  |

The default arena grows by powers of two: PixAI at batch 16 reserves 6.4 GB for 3.7 GB used. The worker should set `arena_extend_strategy = kSameAsRequested` and a `gpu_mem_limit` per session (both CUDA provider options), and count the text model's 1.4 GB, which stays loaded for the classifier's phrases. These are ONNX Runtime's figures, not what the driver reports beside other programs; the CUDA context itself is extra.

## 6. Reference vectors

`internal/models/testdata/known-answer/` (312 KB): five generated PNGs (a red disc, a landscape, a drawn face, a checkerboard, a page of blocks) and `expected.json` with, per image, its SHA-256, the SigLIP 2 image embedding (L2-normalised), its cosine to eight phrases, and PixAI's and JoyTag's top 15 tags; per phrase its token IDs and text embedding; plus `logit_scale` and `logit_bias`. Made from the fp32 files on ONNX Runtime's CPU provider with Pillow pre-processing; its [README](../internal/models/testdata/known-answer/README.md) says how and gives the tolerances seen. The worker resizes with libvips, so the test compares by cosine and top tags.

## 7. NVML and Windows' counters

Read only, from `C:\Windows\System32\nvml.dll` (installed with the driver), with the desktop as the only load:

| Call                                                                        | Result on this GeForce card under WDDM                                                                                                                                                    |
|-----------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `nvmlInit_v2`, `nvmlDeviceGetHandleByIndex_v2`, `nvmlDeviceGetName`         | Work                                                                                                                                                                                      |
| `nvmlDeviceGetDriverModel_v2`                                               | 0 (WDDM)                                                                                                                                                                                  |
| `nvmlDeviceGetUtilizationRates`                                             | Works (whole card)                                                                                                                                                                        |
| `nvmlDeviceGetMemoryInfo`                                                   | Works: 12,288 MiB total, 9,393 MiB free at the time                                                                                                                                       |
| `nvmlDeviceGetComputeRunningProcesses_v3`, `...GraphicsRunningProcesses_v3` | Work and list 28 processes, but **memory per process is "not available" for all 28**, as ADR 0047 §12 expected                                                                            |
| `nvmlDeviceGetProcessUtilization`                                           | **Works**: one sample per process that used the GPU since the given time stamp, with `pid` and `smUtil` (the call with a null buffer gives the count, NVML_ERROR_INSUFFICIENT_SIZE style) |
| `nvmlDeviceGetProcessesUtilizationInfo` (the newer, versioned form)         | Works the same way                                                                                                                                                                        |

Windows' performance counters give more:

- `\GPU Engine(*)\Utilization Percentage` has one instance per process and engine, named `pid_<pid>_luid_..._phys_0_eng_<n>_engtype_<type>` with types `3d`, `cuda`, `compute_1`, `copy`, `videodecode`, `videoencode` and others: per-process use of the CUDA engine apart from 3D, which NVML does not separate.
- `\GPU Process Memory(*)\Dedicated Usage` gives memory per process, which NVML does not on WDDM.
- Reading them may report "the data in one of the performance counter samples is not valid" when a process ends between listing and reading; the reader must skip such samples. They are reached through `pdh.dll` (`PdhOpenQuery`, `PdhAddEnglishCounterW`, `PdhCollectQueryData`, `PdhGetFormattedCounterArrayW`), which `golang.org/x/sys/windows` does not wrap: a `LazyDLL` in `internal/platform`, no cgo.

So the plan of 0047 §12 holds with NVML alone (per-process use is given), and the counters are the better source for others' use of the compute engine and for per-process memory. The per-process figures with the worker under load were not read (no load generation in this package).

## 8. Risks that stay

The others found here are handled by the code of phase 4, as [ADR 0047](adr/0047-phase-4-fast-models.md) §13 and §16 describe: the pack's files checked before `load_runtime`, a warm-up batch in `load_model`, `use_tf32` 0, the `kSameAsRequested` arena with a `gpu_mem_limit`, no CPU fallback, the tokenizer held to golden IDs, the VC++ runtime checked for. These stay true and are lived with:

1. **The search path is process-wide** (`SetDefaultDllDirectories`). Any later plain `LoadLibrary` in the worker (a future libvips module, a plugin) no longer searches `PATH`.
2. **GitHub's ONNX Runtime repository is gone**; NuGet is the only Microsoft source. A NuGet package can be unlisted but not deleted, so a pinned version stays fetchable.
3. **CUDA 13 needs driver R580 or later** and drops GPUs older than Turing; this card is fine.
4. **JoyTag's alpha handling** differs from ours on transparent images (section 5); its known answers use opaque images.
5. **The cuDNN download is 1.3 GB** for 0.6 GB used; NVIDIA has no smaller archive.

## 9. Sources

- ONNX Runtime: [NuGet `Microsoft.ML.OnnxRuntime.Gpu.Windows` 1.32.0](https://www.nuget.org/packages/Microsoft.ML.OnnxRuntime.Gpu.Windows/1.32.0); [CUDA provider requirements](https://onnxruntime.ai/docs/execution-providers/CUDA-ExecutionProvider.html#requirements); the header `onnxruntime_c_api.h` and `onnxruntime_session_options_config_keys.h` in the package.
- NVIDIA: [CUDA redistributables](https://developer.download.nvidia.com/compute/cuda/redist/) (`redistrib_13.0.3.json`); [cuDNN redistributables](https://developer.download.nvidia.com/compute/cudnn/redist/) (`redistrib_9.28.1.json`); [CUDA Toolkit EULA](https://docs.nvidia.com/cuda/eula/index.html) (sections 1.1.1, 1.1.2, 2.2, Attachment A); [cuDNN SLA](https://docs.nvidia.com/deeplearning/cudnn/sla/); [CUDA release notes](https://docs.nvidia.com/cuda/cuda-toolkit-release-notes/index.html) (driver table).
- Models: [onnx-community/siglip2-so400m-patch16-384-ONNX](https://huggingface.co/onnx-community/siglip2-so400m-patch16-384-ONNX); [google/siglip2-so400m-patch16-384](https://huggingface.co/google/siglip2-so400m-patch16-384); [deepghs/pixai-tagger-v0.9-onnx](https://huggingface.co/deepghs/pixai-tagger-v0.9-onnx); [fancyfeast/joytag](https://huggingface.co/fancyfeast/joytag) and [fpgaminer/joytag](https://github.com/fpgaminer/joytag) (README, `prepare_image`).
- Tokenizer: [eliben/go-sentencepiece](https://github.com/eliben/go-sentencepiece) v0.7.0 (with `google.golang.org/protobuf` v1.34.2).
- NVML: the `nvml.h` reference for `nvmlDeviceGetProcessUtilization` and `nvmlDeviceGetProcessesUtilizationInfo`.

## 10. The scratch folder

Everything downloaded and made is in `%TEMP%\reflib-p4-spike` (`C:\Users\ppincak\AppData\Local\Temp\reflib-p4-spike`), about 17 GB, kept for later packages:

| Folder                                            | What                                                                                                                                         | Size                 |
|---------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------|----------------------|
| `models\runtime`                                  | The pack as tested: three ONNX Runtime DLLs, cuBLAS, all of cuDNN, `cudart64_13.dll`, `cufft64_12.dll`, ONNX Runtime's `LICENSE` and notices | 1.6 GB               |
| `models\siglip2`, `models\pixai`, `models\joytag` | The model files above (fp16 and fp32 for SigLIP 2) with their configs and tag lists                                                          | 6.4, 1.2, 0.35 GB    |
| `dl\nuget`, `dl\nvidia`                           | The `.nupkg` files, NVIDIA's four archives, their manifests and the unpacked archives (`x\`), the licence pages                              | 5.8 GB               |
| `ort-1.32.0`                                      | The unpacked NuGet package (headers in `buildTransitive\native\include`)                                                                     | 0.2 GB               |
| `spike`                                           | `main.zig`, `ort_spike.c`, `build.zig`; `zig build -Dort_include=<ort-1.32.0\buildTransitive\native\include>` gives `ortspike.exe`           | 74 MB with its cache |
| `scripts`                                         | The Python that made the images, tensors, references, goldens and testdata, and the NVML reader                                              | small                |
| `gotok`                                           | The scratch Go test of `go-sentencepiece` against the goldens                                                                                | small                |
| `venv`, `work`                                    | The throwaway Python 3.12 venv; inputs, outputs and logs                                                                                     | 0.25, 0.32 GB        |
