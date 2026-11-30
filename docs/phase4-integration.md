# Phase 4 integration

The functional part of [plan.md](plan.md) phase 4 WP12: the real pack and the three real models, through the real worker, on the RTX 3080 Ti, on generated data only. **Nothing here is a measurement** ([ADR 0039](adr/0039-measuring-performance-on-request.md)): no timings, no memory figures, no dropped-frame test. Those, and the done-when, wait for the owner.

## How it was run

There is no model UI yet (WP11 waits for its boards), so `cmd/modelrig` drives the Go services directly:

| Command | Does |
|---|---|
| `modelrig images -out <folder>` | 24 generated photo-like landscapes (`photo_NN.jpg`), each with a smaller re-encoded copy (`_small`) and a cropped one (`_crop`) |
| `modelrig install -data -lib -models -from [-hold]` | Marks `-lib` as a library folder, sets the models folder, puts `-hold` on the governor's program list, links the pack's archive and the model files in from a folder that holds them already (nothing is downloaded), installs each through `models.Manager` with its licence accepted, so the known-answer checks run, and sets the roles |
| `modelrig teach -data -names -state` | Confirms or rejects `photo` on files, as review does, while the app runs |
| `modelrig report -data` | Reads back what the app wrote and prints a verdict per check (the app stopped) |
| `modelrig badpack -data -out` | Copies the data folder and the pack, damages one byte of one DLL in the copy, and asks a real worker for the runtime |

The library: `cmd/synthlib` with 600 files (seed 7), the 72 images above, and six small real-looking images (an anime face, a WebP illustration, a text page, a checkerboard, a landscape, a circle), all under `%TEMP%\reflib-wp12`. The pack and the models are the spike's files. Then `bin/reflib.exe` with `REFLIB_DATA` on a scratch data folder and `REFLIB_PLACES` on the library.

Roles: SigLIP 2 so400m as `embedder:image`, PixAI v0.9 as `tagger:image`, JoyTag as `tagger:image:photo` (condition: medium `photo` at 0.5).

## Results

| Check | Result |
|---|---|
| Install | The pack and the three models pass their known-answer checks and reach `ready` |
| Embeddings | Every readable image (687 of 688) has its marker and its vector; the one left is a synthlib file the worker cannot decode, never probed |
| PixAI | `label_scores` on every readable image, no other kind |
| Condition scores | The classifier wrote `photo` scores for every embedded image |
| JoyTag | Ran only on files the condition matches. Zero-shot ("a photograph") classed none of the generated images as photos; after `teach` confirmed `photo` on six of them, the centroid rule matched those, their JoyTag jobs were made at once and ran, and JoyTag evidence is on them alone |
| Merge | Suggestions and review items (unsure, unresolved, conflicts) written; the WebP illustration's are the expected names (`1girl`, `hu tao (genshin impact)`, `hat`, `flower`) |
| Census | Runs at the end of the backlog; names under 20 files are held back and none is listed under the gate |
| Find similar | For each of the 24 photo-like images, its two near copies come first |
| Look-alike groups | Groups form at tau 0.85; each photo-like image is in one group with its copies (a copy the duplicates screen holds counts as its original) |
| Worker killed mid-batch | A new worker started, `load_runtime` and both models were replayed, and the backlog finished with no failed job |
| Damaged pack | `cudnn64_9.dll` with one byte changed: `VerifyPack` refused it, the pack's row turned `failed` `pack_file:cudnn64_9.dll`, and the worker never loaded ONNX Runtime |
| Governor's hold | With the held program running, heavy work was held and the worker restarted without the runtime; ten files added then got jobs that waited. When the program ended, work resumed: the runtime and the models were loaded again and the ten files were embedded and tagged |

## Bugs found and fixed

- **The app never loaded the runtime.** Nothing sent `load_runtime` at start, so every model load answered `runtime_missing` and every batch failed. The supervisor now asks for the installed pack (`SetPackSource`, the manager's `RuntimeParams`) before the first `load_model`, checks it, loads it and keeps it for the replay (ADR 0047 §13). Tests in `internal/worker/models_test.go`.
- **The census did not run on a small library**, nor on the last files of a large one: it waited for 5,000 more files tagged. It now runs also when the describe jobs run out with anything tagged since its last run (ADR 0047 §3). Test in `internal/app/describecond_test.go`.

## Loose ends closed

- **A file that stops being a photo loses JoyTag's evidence at once.** The classifier hands the scheduler the files whose condition scores it wrote; the scheduler deletes the conditional roles' evidence on those that hold it (`FilesWithEvidence`, new in `EvidenceStore`, SQLite, memory and `libtest`) and no longer match, marking them for the merge, with no job. Seen live: rejecting `photo` on one file removed its JoyTag rows within seconds.
- **The classifier kicks the scheduler** when it writes condition scores, so a file that now matches gets its job without waiting for the minute's poll.
- **`ExportIDs` counts the anchors** that exported files' look-alike answers name; the export's own workaround is gone (`libtest`: `AnchorsOfLookalikeAnswersExported`).

## Observed, not measured

- After a model's first load, and for a batch size not seen before, there can be a pause before batches complete, likely cuDNN choosing its kernels; the backlog then went on steadily. Worth a look in the owner's measurement.

## What still needs the owner

- The done-when: the whole library in the background without a dropped frame in a game, find similar under 200 ms, the card's memory beside other programs (ADR 0039).
- The tagger comparison: PixAI against WD on the owner's tags, which sets the default and the trust values.
- The photo condition on real photos: the zero-shot phrase found no photo among generated images, which is right for synthetic art but says nothing about real ones.
- WP11's screens, from the owner's boards.
