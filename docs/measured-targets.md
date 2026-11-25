# Measured targets

Date: 2026-11-25. Status: the script is built; the first run on the synthetic library is below.

The phase 0 targets of the [plan](plan.md#phase-0-prove-the-risky-parts) measured by a script that can be run again at any time: `cmd/synthlib` writes the synthetic library, `cmd/measure` runs the app's own core on it without a window and prints target, measured and verdict.

## How to run it

```
wails3 build
wails3 task synthlib CLI_ARGS="-out <folder>/lib150k -n 150000"
wails3 task measure CLI_ARGS="-lib <folder>/lib150k -data <folder>/data"
```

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

Synthetic library of 150,000 images (seed 1), Core i7-12700K (20 threads), 128 GB, data folder and library on the same SSD. The whole run took 47 minutes, of which the backlog 46.6.

| Measure | Target | Measured | Verdict |
|---|---|---|---|
| Listing the library | 150,000 entries in 10 s | 4.4 s for 150,000 entries and 489 folders, with the database writes; queueing the 150,000 thumbnail jobs 3.5 s more | Pass |
| Thumbnail for an on-screen file that has none | 300 ms | p50 36 ms, p95 77 ms (worker idle); p50 31 ms, p95 43 ms with the backlog running | Pass |
| First screen of 60 new thumbnails at once | (none) | all 60 in 1.14 s; each p50 429 ms, p95 765 ms | Info |
| Thumbnail backlog | 100 files a second on 8 cores | **54 files a second** (150,000 in 46.6 min, two kills included) | **Fail** |
| Killing the worker mid-backlog | no job lost | killed twice (at 50,000 and 100,002 jobs); 150,000 jobs before, after: 149,841 thumbnails and 159 failures (all `decode_failed`, the broken files), 0 without either, 0 pending. A new worker answered 1.0 to 1.1 s after each kill (the supervisor's restart delay; timed on a 5,000 run, since the 150,000 run's timing of the first restart was wrong and has been fixed) | Pass |
| Opening a stored folder, 12,576 images | 100 ms to first rows | **p50 342 ms, p95 408 ms** | **Fail** |
| Opening a stored folder, 191 images | 100 ms to first rows | p50 14 ms, p95 45 ms | Pass |
| ID list of a folder of 12,576, each sort | (none) | 15 to 22 ms | Info |
| ID list of the whole library of 150,000, each sort | (none) | 258 to 299 ms | Info |
| Newest images of the library on screen, thumbnails stored | 2 s | p50 301 ms, p95 325 ms (ID list, rows, 60 stored thumbnails) | Pass |
| Memory, browsing with no models loaded | under 500 MB, app and worker | 202 MB; at most 225 MB during the backlog | Pass |
| Window visible after launch | 1 s | not measured: needs the window | — |
| Scrolling the grid | no frame over 33 ms | not measured: needs the window | — |
| Database sizes | thumbnails 1.5 to 2 GB at 150,000 (estimate) | `library.db` 53 MB, `thumbs.db` 389 MB (normal size only) | Info |

What the failures and the numbers say:

- **The backlog is held at two jobs at a time.** `NewBacklog` sets two places, while the worker reports 20 decode threads and the thumbnails have three places with it. Each job takes about 37 ms of the worker's time, so two at once give about 54 a second; the target needs four or more at once. The worker could take more at once; the app and the worker together stayed under 230 MB.
- **Opening a large folder is slow because it is listed again.** The ID list of that folder takes 15 to 22 ms; the rest of the 342 ms is `NavService.OpenDir` reading the folder's 12,576 entries from disk again (`ScanDir`) and the tiles of its subfolders. A folder of a few hundred files opens in 14 ms.
- **The ID list of the whole library takes 260 to 300 ms** at 150,000, and is the larger part of the 301 ms to the newest first screen. It is well within the 2 s target.
- The single thumbnail with the backlog running was faster than idle: the worker's decoders were warm, and the route does not wait behind the backlog.
- The synthetic images are simpler than photographs, so `thumbs.db` (2.6 KB a thumbnail) is smaller than the 1.5 to 2 GB estimate of [plan.md](plan.md#sizing-at-150k-images) would give for real images. That estimate is still to be checked on the real folder.

A run on 5,000 images (`-n 5000`, 30 folders) takes 2 minutes, for trying the script: the backlog fails the same way (56 files a second), no job is lost, and its largest folder (1,299 images) opens in 42 ms.

Still to do for the phase 1a "Done when": the same run on the real 150k folder (not done here: the owner's folders are not touched by agents), the two failures above, and the two targets that need the window.
