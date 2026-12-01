# Measured targets

The phase 0 targets of the [plan](plan.md#phase-0-prove-the-risky-parts) measured by a script that can be run again at any time: `cmd/synthlib` writes the synthetic library, `cmd/measure` runs the app's own core on it without a window and prints target, measured and verdict. On the synthetic library every target it measures is met.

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

Eight requests with the worker and five for the backlog ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)); a stored library folder opens from its rows and is listed again in the background when its listing is over a minute old ([ADR 0020](adr/0020-explorer-navigation.md)).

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

Notes:

- The single thumbnail with the backlog running was faster than idle: the worker's decoders were warm, and the route does not wait behind the backlog.
- The synthetic images are simpler than photographs, so `thumbs.db` (2.6 KB a thumbnail) is smaller than the 1.5 to 2 GB estimate of [plan.md](plan.md#sizing-at-150k-images) would give for real images. That estimate is still to be checked on the real folder.

Still to do for the phase 1a "Done when": the same run on the real 150k folder, by the owner only (agents do not touch the owner's folders), and the two targets that need the window.

## Library queries on a large library

2026-12-01, on the owner's request ("it is slow sometimes, we need proper indexes"; "loading per site is terribly slow"; "saving in reviews is slow"; "6k+ batches lag and crash"). Same machine; the data folder on an SSD.

### How to run it

`cmd/perfseed` writes a `library.db` of the synthetic library (150,000 files in 489 folders) through the store, the same for the same seed: the files as a scan records them, the top folder a library folder, a site for each file over 200 site IDs (Pixiv 29,467 files, Twitter/X 13,846, 12,008 with none known, a long tail) with 137,992 posts, 6,495 batches, 3,006 tags with 442,808 confirmed on files, 115,336 suggestions and 35,977 review items (10,538 unsure, 3,063 conflicts, 22,376 new names over 5,000 names), and the full-text index. It took 23 minutes, 9 of them reading the sites.

```
go run ./cmd/perfseed -tree $REFLIB_PERF/lib150k -data $REFLIB_PERF/runs/seed-2026-12-01
REFLIB_PERF_DB=$REFLIB_PERF/runs/seed-2026-12-01/library.db REFLIB_PERF_PLANS=1 go test -run TestPerf -v ./internal/library/sqlitelib
```

The test (`internal/library/sqlitelib/perf_test.go`) copies the file beside itself, times each path on the copy (a read five times, the median; a write once) and, with `REFLIB_PERF_PLANS`, prints the plan of every select before it runs. `REFLIB_PERF_ONLY` and `REFLIB_PERF_SKIP` pick the paths by name, `REFLIB_PERF_RUNS` sets the runs. Without `REFLIB_PERF_DB` it is skipped. In the app, `REFLIB_SLOW_QUERY_MS=<ms>` logs every query slower than that with its SQL.

### What was slow, and why

- **A site in the sidebar** (`Filter.Site`): the test of each file, `EXISTS (file_sources JOIN sources WHERE fs.file_id = f.id AND s.site_key = ?)`, was turned round by SQLite: for each of the 150,000 files it read every post of the site (`SEARCH s USING COVERING INDEX sources_site (site_key=?)`, then `file_sources (file_id=? AND source_id=?)`). 82 s for a site of 1,500 files; Pixiv was stopped after 6 minutes. Now the site's files are read once (`f.id IN (SELECT fs.file_id FROM sources JOIN file_sources ...)`, `sources_site` then `file_sources_source`); the files with no site known the same way from `source_reads_site`.
- **Reading a file's sources**: the look-up of a stored post, `post_url = ? AND media_url = ?`, could not use the partial index `sources_post` (`WHERE post_url <> ''`), so every read scanned every post: 20 ms a file at 140,000 posts and growing with them. The look-up now carries `post_url <> ''` (`samePost`) and uses the index (`SEARCH s USING COVERING INDEX sources_post (post_url=? AND media_url=?)`).
- **The batches in the sidebar**: a page grouped every batch's files before it sorted and cut (`SEARCH f USING INDEX files_dir_created`, `bf`, `b`, `TEMP B-TREE FOR GROUP BY`, `FOR ORDER BY`), so the newest six cost as much as all 6,495. A page now walks `batches_started` newest first and counts each batch it lists on its own (`batch_files_batch`), stopping at the limit. The sidebar lists the latest 8 and the total, and every batch is in the Batches tab, read 200 at a time (board 52); it no longer reads every page.
- **Saving an answer in the review screen**: the transaction itself took 190 ms for 1,713 files; its `COMMIT` took over a second, because the commit that fills the write-ahead log past a thousand pages copies it into the file and flushes the file. The stores now copy the log in the background every 5 s (`wal_autocheckpoint` 0, a passive checkpoint, `sqlitedb.Close` stops it).
- **The counts of the review screen and its groups**: driven from every file (`SEARCH f USING INDEX files_dir_created (dir_id=?)` then each file's tags), and with SQLite's own cache of 2 MB a connection read the pages of the 150 MB file again at each count. Now the suggestions have their own index (`file_tags_suggested`, partial, `state = 'suggested'`), the review items one with their file (`review_items_keyed (kind, key, file_id)`, in place of `review_items_group`), the review queries start from those rows (`CROSS JOIN files`), and the files are read through a memory map of up to 1 GiB shared by the connections.

`ANALYZE` was tried and changed no plan that mattered; it is not run.

### Before and after

| Path | Before | After |
|---|---|---|
| A site's files, Pixiv (29,467) | five runs not done after 6 min, stopped | 51 ms |
| A site's files, Civitai (about 1,500) | 82,015 ms | 4 ms |
| The tags in the view of a site, Civitai | 81,415 ms | 8 ms |
| The files with no site known (12,008) | 138 ms | 14 ms |
| Sidebar: the newest 6 batches | 415 ms | 11 ms |
| Sidebar: 500 batches | 390 ms | 16 ms |
| Sidebar: the site counts | 161 ms | 160 ms |
| Sidebar: the tag uses (tag list) | 300 ms | 231 ms |
| Sidebar and review: the counts of what waits | 1,404 ms | 245 ms |
| Review: groups of suggestions | 603 ms | 149 ms |
| Review: groups of new names | 422 ms | 73 ms |
| Review: groups of unsure items | 201 ms | 36 ms |
| Review: confirm a group of 1,713 files (store) | 1,570 ms | 204 ms |
| Review: merge inputs of those files | 12 ms | 7 ms |
| Review: those files indexed again | 120 ms | 82 ms |
| Reading one file's sources | 20 ms | 0.5 ms |
| Grid: the whole library newest first (150,000 IDs) | 150 ms | 142 ms |
| Grid: 200 rows with their tags | 1 ms | 1 ms |
| Search: one word | 279 ms | 206 ms |
| Search: a tag across the library | 122 ms | 99 ms |

An answer in the review screen is the store's write and then the counts it sends (`review.count`): about 3 s before, about 0.45 s after.

Still slow, and why: the site counts, the tag uses and a whole-library listing each read every library file (150,000 rows) at every call. They are 140 to 230 ms; making them cheaper needs counts kept up to date as files, tags and sources change, a change of its own.
