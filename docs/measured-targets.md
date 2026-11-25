# Measured targets

Date: 2026-11-25. Status: the script is built; on the synthetic library every target it measures is met since the run of 2026-11-25 at 12:28 (below).

The phase 0 targets of the [plan](plan.md#phase-0-prove-the-risky-parts) measured by a script that can be run again at any time: `cmd/synthlib` writes the synthetic library, `cmd/measure` runs the app's own core on it without a window and prints target, measured and verdict.

## How to run it

Only when the owner asks for a run ([ADR 0039](adr/0039-measuring-performance-on-request.md)); it is never part of a check. The synthetic library and the runs live in the folder named by `REFLIB_PERF`, outside the repository (`lib150k/` and `runs/`).

```
wails3 build
wails3 task synthlib CLI_ARGS="-out $REFLIB_PERF/lib150k -n 150000"   only when lib150k is missing
wails3 task perf
```

`wails3 task measure CLI_ARGS="-lib <folder> -data <folder>"` runs it on any other library. A run leaves a data folder of about 400 MB in `runs/`; the tools never remove one.

(`wails3 task` v3.1.0 does not pass arguments after `--`; give them as `CLI_ARGS`.)

- **`synthlib`** writes `-n` files (default 150,000) under `-out`: small JPEG images and posterised PNG images, 256 to 1600 pixels on the long side, with modified times over ten years, in a few hundred folders of which a few hold thousands of files (489 folders at 150,000, the largest with 12,576 images). About one file in a thousand is a broken JPEG on purpose. The same `-seed` and `-n` give the same bytes; a file already there is skipped, so a stopped run goes on. 150,000 files are 2.5 GB and take 6 minutes on the machine below.
- **`measure`** builds what `shell.go` builds (the stores, the worker host with `bin/rlworker.exe`, the core, the thumbnails, the backlog, the services and the byte routes) on a new data folder `run-<date>-<n>` under `-data`, which it never reuses or removes. The governor is left out, so a game or the battery cannot hold the backlog. It only reads the library folder. It writes `measure.json` and `measure.log` (the app's and the worker's log) into that folder and exits with 2 when a target failed. It is not part of `wails3 task test`.

Flags of `measure`: `-kills 2` (how often the worker is killed), `-screen 60` (tiles on a first screen), `-samples 20` (single thumbnails timed), `-timeout 90m` (the longest the backlog may take), `-out` (another place for the JSON), `-worker` (another worker).

What it does, in order:

1. Opens the library folder and marks it as a library folder through `NavService`, as the settings do, and times the walk until its images are queued.
2. With the backlog paused: single thumbnails through the `/thumb/` route, one at a time, then a first screen of the largest folder with every thumbnail asked for at once.
3. Lets the backlog go. At a tenth of it, times single thumbnails again under load. At each third (with `-kills 2`) it kills `rlworker.exe` from outside, as a crash would, and waits for the supervisor's next worker.
4. When the queue is empty: every image must have its normal thumbnail of the current version or a recorded failure, no job may be pending or running, and the failed jobs must be the failures found.
5. Opens the largest and a typical folder ten times each, times the ordered ID list of a folder and of the whole library by each sort key, and the library's newest first screen with stored thumbnails.
6. Reads the working sets of the app and the worker (`Platform.ProcessMemory`), and the sizes of the database files.

## Results

Synthetic library of 150,000 images (seed 1), Core i7-12700K (20 threads), 128 GB, data folder and library on the same SSD.

### Current: 2026-11-25, after the fixes

Eight requests with the worker and five for the backlog ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), amended); a stored library folder opens from its rows, only reading, and is listed again in the background when its listing is over a minute old ([ADR 0020](adr/0020-explorer-navigation.md)). The backlog took 17.8 minutes.

| Measure | Target | Measured | Verdict |
|---|---|---|---|
| Listing the library | 150,000 entries in 10 s | 3.3 s | Pass |
| Thumbnail for an on-screen file that has none | 300 ms | p50 32 ms, p95 57 ms (worker idle); p50 31 ms, p95 41 ms with the backlog running | Pass |
| First screen of 60 new thumbnails at once | (none) | all 60 in 388 ms; each p50 217 ms, p95 359 ms | Info |
| Thumbnail backlog | 100 files a second on 8 cores | 141 files a second (150,000 in 17.8 min, two kills included) | Pass |
| Killing the worker mid-backlog | no job lost | killed twice; after: 149,841 thumbnails and 159 failures (all `decode_failed`, the broken files), 0 without either, 0 pending | Pass |
| Opening a stored folder, 12,576 images | 100 ms to first rows | p50 17 ms, p95 23 ms | Pass |
| Opening a stored folder, 191 images | 100 ms to first rows | p50 3.0 ms, p95 3.6 ms | Pass |
| ID list of a folder of 12,576, each sort | (none) | at most 20 ms | Info |
| ID list of the whole library of 150,000, each sort | (none) | at most 195 ms | Info |
| Newest images of the library on screen, thumbnails stored | 2 s | p50 180 ms, p95 184 ms | Pass |
| Memory, browsing with no models loaded | under 500 MB, app and worker | 199 MB; at most 241 MB during the backlog | Pass |
| Window visible after launch | 1 s | not measured: needs the window | — |
| Scrolling the grid | no frame over 33 ms | not measured: needs the window | — |
| Database sizes | thumbnails 1.5 to 2 GB at 150,000 (estimate) | `library.db` 53 MB, `thumbs.db` 389 MB (normal size only) | Info |

On the way there, a run with the background listing started at every opening had the large folder at p95 474 ms and the small one at 184 ms: an opening wrote its visit, and that write waited for the listing's. The visit is now written in the background too.

### First run: 2026-11-25, before the fixes

The whole run took 47 minutes, of which the backlog 46.6. Failed: the backlog at **54 files a second** (two jobs at a time with the worker, which decodes on 20 threads), and opening the folder of 12,576 images at **p50 342 ms, p95 408 ms** (it was read from disk again at every opening; its ID list took 15 to 22 ms). Everything else passed with numbers close to the ones above; memory 202 MB, at most 225 MB during the backlog; the ID list of the whole library 258 to 299 ms.

Notes that still hold:

- The single thumbnail with the backlog running was faster than idle: the worker's decoders were warm, and the route does not wait behind the backlog.
- The synthetic images are simpler than photographs, so `thumbs.db` (2.6 KB a thumbnail) is smaller than the 1.5 to 2 GB estimate of [plan.md](plan.md#sizing-at-150k-images) would give for real images. That estimate is still to be checked on the real folder.

Still to do for the phase 1a "Done when": the same run on the real 150k folder (not done here: the owner's folders are not touched by agents), and the two targets that need the window.
