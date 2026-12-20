# Measured targets

The phase 0 targets ([plan](plan.md#done)) measured by a script that can be run again at any time: `cmd/synthlib` writes the synthetic library, `cmd/measure` runs the app's own core on it without a window and prints target, measured and verdict. On the synthetic library every target it measures is met. The last section keeps what the model spikes of phases 4 and 5 found on the owner's card.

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
- **`measure`** builds what `internal/shell/shell.go` builds (the stores, the worker host with `bin/smidja-worker.exe`, the core, the thumbnails, the backlog, the services and the byte routes) on a new data folder `run-<date>-<n>` under `-data`, which it never reuses or removes. The governor is left out, so a game or the battery cannot hold the backlog. It only reads the library folder. It writes `measure.json` and `measure.log` (the app's and the worker's log) into that folder and exits with 2 when a target failed. It is not part of `wails3 task test`.

Flags of `measure`: `-kills 2` (how often the worker is killed), `-screen 60` (tiles on a first screen), `-samples 20` (single thumbnails timed), `-timeout 90m` (the longest the backlog may take), `-out` (another place for the JSON), `-worker` (another worker).

What it does, in order:

1. Opens the library folder and marks it as a library folder through `NavService`, as the settings do, and times the walk until its images are queued.
2. With the backlog paused: single thumbnails through the `/thumb/` route, one at a time, then a first screen of the largest folder with every thumbnail asked for at once.
3. Lets the backlog go. At a tenth of it, times single thumbnails again under load. At each third (with `-kills 2`) it kills `smidja-worker.exe` from outside, as a crash would, and waits for the supervisor's next worker.
4. When the queue is empty: every image must have its normal thumbnail of the current version or a recorded failure, no job may be pending or running, and the failed jobs must be the failures found.
5. Opens the largest and a typical folder ten times each, times the ordered ID list of a folder and of the whole library by each sort key, and the library's newest first screen with stored thumbnails.
6. Reads the working sets of the app and the worker (`Platform.ProcessMemory`), and the sizes of the database files.

## Results

Synthetic library of 150,000 images (seed 1), Core i7-12700K (20 threads), 128 GB, data folder and library on the same SSD.

When measured, eight requests with the worker and five for the backlog ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)); a stored library folder opens from its rows and is listed again in the background when its listing is over a minute old ([ADR 0020](adr/0020-explorer-navigation.md)).

| Measure                                                   | Target                                       | Measured                                                                                                                      | Verdict |
|-----------------------------------------------------------|----------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------|---------|
| Listing the library                                       | 150,000 entries in 10 s                      | 3.3 s                                                                                                                         | Pass    |
| Thumbnail for an on-screen file that has none             | 300 ms                                       | p50 32 ms, p95 57 ms (worker idle); p50 31 ms, p95 41 ms with the backlog running                                             | Pass    |
| First screen of 60 new thumbnails at once                 | (none)                                       | all 60 in 388 ms; each p50 217 ms, p95 359 ms                                                                                 | Info    |
| Thumbnail backlog                                         | 100 files a second on 8 cores                | 141 files a second (150,000 in 17.8 min, two kills included)                                                                  | Pass    |
| Killing the worker mid-backlog                            | no job lost                                  | killed twice; after: 149,841 thumbnails and 159 failures (all `decode_failed`, the broken files), 0 without either, 0 pending | Pass    |
| Opening a stored folder, 12,576 images                    | 100 ms to first rows                         | p50 17 ms, p95 23 ms                                                                                                          | Pass    |
| Opening a stored folder, 191 images                       | 100 ms to first rows                         | p50 3.0 ms, p95 3.6 ms                                                                                                        | Pass    |
| ID list of a folder of 12,576, each sort                  | (none)                                       | at most 20 ms                                                                                                                 | Info    |
| ID list of the whole library of 150,000, each sort        | (none)                                       | at most 195 ms                                                                                                                | Info    |
| Newest images of the library on screen, thumbnails stored | 2 s                                          | p50 180 ms, p95 184 ms                                                                                                        | Pass    |
| Memory, browsing with no models loaded                    | under 500 MB, app and worker                 | 199 MB; at most 241 MB during the backlog                                                                                     | Pass    |
| Window visible after launch                               | 1 s                                          | not measured: needs the window                                                                                                | —       |
| Scrolling the grid                                        | no frame over 33 ms                          | not measured: needs the window                                                                                                | —       |
| Database sizes                                            | thumbnails 1.5 to 2 GB at 150,000 (estimate) | `library.db` 53 MB, `thumbs.db` 389 MB (normal size only)                                                                     | Info    |

Notes:

- The single thumbnail with the backlog running was faster than idle: the worker's decoders were warm, and the route does not wait behind the backlog.
- The synthetic images are simpler than photographs, so `thumbs.db` (2.6 KB a thumbnail) is smaller than the 1.5 to 2 GB estimate of [build.md](build.md#sizes-at-150k-images) would give for real images. That estimate is still to be checked on the real folder.

Still to do for the phase 1a "Done when": the same run on the real 150k folder, by the owner only (agents do not touch the owner's folders), and the two targets that need the window.

## Library queries on a large library

2026-12-01, on the owner's request ("it is slow sometimes, we need proper indexes"; "loading per site is terribly slow"; "saving in reviews is slow"; "6k+ batches lag and crash"). Same machine; the data folder on an SSD.

### How to run it

`cmd/perfseed` writes a `library.db` of the synthetic library (150,000 files in 489 folders) through the store, the same for the same seed: the files as the app's scanner records them (`index.Scanner.ScanTree`, since 2026-12-02; the figures below were taken with a walk of its own, which dated each file by its modification time), the top folder a library folder, a site for each file over 200 site IDs (Pixiv 29,467 files, Twitter/X 13,846, 12,008 with none known, a long tail) with 137,992 posts, 6,495 batches, 3,006 tags with 442,808 confirmed on files, 115,336 suggestions and 35,977 review items (10,538 unsure, 3,063 conflicts, 22,376 new names over 5,000 names), and the full-text index. It took 23 minutes, 9 of them reading the sites.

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

| Path                                               | Before                                  | After  |
|----------------------------------------------------|-----------------------------------------|--------|
| A site's files, Pixiv (29,467)                     | five runs not done after 6 min, stopped | 51 ms  |
| A site's files, Civitai (about 1,500)              | 82,015 ms                               | 4 ms   |
| The tags in the view of a site, Civitai            | 81,415 ms                               | 8 ms   |
| The files with no site known (12,008)              | 138 ms                                  | 14 ms  |
| Sidebar: the newest 6 batches                      | 415 ms                                  | 11 ms  |
| Sidebar: 500 batches                               | 390 ms                                  | 16 ms  |
| Sidebar: the site counts                           | 161 ms                                  | 160 ms |
| Sidebar: the tag uses (tag list)                   | 300 ms                                  | 231 ms |
| Sidebar and review: the counts of what waits       | 1,404 ms                                | 245 ms |
| Review: groups of suggestions                      | 603 ms                                  | 149 ms |
| Review: groups of new names                        | 422 ms                                  | 73 ms  |
| Review: groups of unsure items                     | 201 ms                                  | 36 ms  |
| Review: confirm a group of 1,713 files (store)     | 1,570 ms                                | 204 ms |
| Review: merge inputs of those files                | 12 ms                                   | 7 ms   |
| Review: those files indexed again                  | 120 ms                                  | 82 ms  |
| Reading one file's sources                         | 20 ms                                   | 0.5 ms |
| Grid: the whole library newest first (150,000 IDs) | 150 ms                                  | 142 ms |
| Grid: 200 rows with their tags                     | 1 ms                                    | 1 ms   |
| Search: one word                                   | 279 ms                                  | 206 ms |
| Search: a tag across the library                   | 122 ms                                  | 99 ms  |

An answer in the review screen was the store's write and then the counts it sent (`review.count`): about 3 s before, about 0.45 s after. Since ADR 0051 the counts are held and counted in the background: see below.

### The review of the Go code (2026-12-01)

On a copy of the same seeded `library.db`, medians of five runs; the machine was busier on the second run, so paths not changed came out 10 to 30% slower in it.

| Path                                                | Before                   | After         |
|-----------------------------------------------------|--------------------------|---------------|
| Sidebar: the tag uses (tag list, every tag change)  | 266 ms                   | 72 ms         |
| Sidebar: tags in view of the whole library          | 664 ms                   | 217 ms        |
| Loading 20,000 vectors of 1,152 numbers (benchmark) | 122 ms, 378 MB allocated | 85 ms, 156 MB |

- **The tag counts over everything**: the tag list (`CountTagsIn` with no place) and "Tags in this view" of the whole library (`CountTagUsesIn`) read each file's tags, 558,000 rows looked up file by file. A query that keeps every file but for its state (`broad`) is now counted from the tag index alone, less the counts of the files it leaves out (`files EXCEPT` the query), in one statement. Both ways give the same counts for any query; a test with missing files and files outside the library checks it on both stores.
- **The merge's events**: a pass sent `tags.changed` after each chunk of 64 files, at most ten a second, and each one has the UI read the tag list and "Tags in this view" again, 0.3 to 0.9 s of queries, so they piled up while a pass ran. A pass now says which files changed, and sends the counts, when it starts, then at most once a second, and at its end.
- **Look-alikes**: the files of the duplicates groups were read one query a group at each build and each answer; they are read 5,000 at a time.
- **Loading the vectors**: the arrays were grown by appending, copying the 346 MB of halves about twice over; they are made as long as the store's count first.
- **The vector repair**: a marker without a vector was deleted in its own transaction (150,000 transactions after `vectors.db` was lost); they are deleted 5,000 at a time (`DeleteEvidenceOf`).

Tried and left: a covering index of the files' state, `(dir_id, deleted_at, missing, hidden, created_at)`, halves building the list of library files (96 to 50 ms) but leaves the whole-library listing and the site counts as they were, which are spent on sorting and on the other table; an index `jobs (kind, producer, model, state)` saves little, since a count still steps every job of its kind.

### Counts held, counted again in the background (ADR 0051, 2026-12-01)

On a copy of the same seeded `library.db` in a scratch folder, medians of five runs (nine for the comparison), on a machine busier than for the tables above: the same paths came out 30 to 80% slower, so compare within this table. The perf test gained `tag manager: suggested uses` and `counts: a round of a merge`.

| What the owner waits for                                                                                          | Before                                                                                                                                                                                                                                                    | After                                                                                                                                                                                                           |
|-------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| The review count after confirming a group of 1,713 files                                                          | the write and then the counts: 231 + 401 = about 630 ms, then the event                                                                                                                                                                                   | the write: 231 ms; the screen lowers its own count when the call returns, and Go's count follows in the background 200 ms later (401 ms of query, nobody waits)                                                 |
| The sidebar's counts read after an event (review counts, sites, tag list, Tags in this view of the whole library) | 401, 270, 72 and 288 ms, a read each                                                                                                                                                                                                                      | the value held, at once; counted again only when a write marked what it is read from                                                                                                                            |
| The queries a merge pass causes each second                                                                       | the review counts in the merge (401 ms), then the UI's reads on `tags.changed`: the tag list (72 ms) and Tags in this view (288 ms), plus the tag manager when shown (its list and the suggested uses, 131 ms); reads that came while others ran piled up | one round: the review counts, Tags in this view read last and the suggested uses, 656 ms, one round at a time; the merge marks suggestions and review only, so the tag list and the sites are not counted again |

The review counts now read in one read transaction (two statements more, `BEGIN` and `COMMIT`): on main 597 ms and on the branch 491 ms in the same nine runs, so no cost that shows above the machine's noise.

### Still slow, and what would make it cheaper

The review counts (about 300 ms, counted in the background once a second while the merge runs, ADR 0051), the site counts (160 to 200 ms), the groups of suggestions (210 ms) and the whole-library listing (140 to 180 ms) each step every library file or every suggestion: with the pure-Go SQLite a row costs 0.5 to 1 µs, and no index makes 150,000 rows cheaper than that. The proposal for a change of its own:

1. **Open, and stays open for now. Counts kept by triggers** in `library.db`: `review_totals (kind, n)` for suggestions and each kind of review item, `site_totals (site, n)` and `tag_totals (tag_id, state, n)`, each changed by triggers on `file_tags`, `review_items` and `source_reads` for the files that count (on disk, not deleted, in the library). A file's state or folder changing (missing, deleted, hidden, a folder joining or leaving the library) changes many rows at once, so those writes recount the totals in full, as the queries do now; the rest moves each total by one. The distinct counts (new names by key, waiting files) need a count per key or per file, kept the same way. Why it waits (checked 2026-12-02): it is a new migration with triggers on three tables, a full recount on every change of a file's state or folder, and counts that can drift from the queries without a test of every write against them; since ADR 0051 nobody waits for these counts, which are held and counted again in the background, so the gain is the background work's time only. It needs a decision of its own and a measurement, which runs only when the owner asks (ADR 0039).

Closed (git has how): reads shared while they run and the tag list spared on each merge pass, by the counts held of ADR 0051; a page of Duplicates read in one pass for all its groups (`SitesOf`); a stored vector's old one found in a map while the vectors are held; the search index's chunk written and its marks taken off in one statement each.

Also open, a change of its own:

- The name census reads all tagger evidence again every 5,000 files tagged (`censusEvery` in `internal/app/census.go`), and the name census in the same run reads the evidence of every producer that states a kind; tagging 150,000 files reads it about 30 times. It stays open: counting only the files tagged since needs what each file counted for before, so a file tagged again takes off its old keys, which is a table per file and key in `library.db` (a migration, both stores, a shared test), a change of its own; spacing the runs out as the library grows would make new names reach review later, against the 5,000 of ADR 0047 §3, which is the owner's call.

## Models on the card

What the spikes of phase 4 (2026-11-30) and phase 5 (2026-12-03) found on the owner's card, an NVIDIA GeForce RTX 3080 Ti (12,288 MiB, WDDM, Ampere, driver 621.01, CUDA driver API 13.5) on Windows 11 Pro. Phase 4's were functional checks, not timings; phase 5's timings the owner allowed for that spike only (ADR 0039). Every picture was generated: nothing of the owner's was read. What they settled is in [ADR 0047](adr/0047-phase-4-fast-models.md) (the pack, its loading, the session options, NVML), [ADR 0008](adr/0008-two-tier-image-description.md) and [ADR 0059](adr/0059-model-contracts-and-search-by-meaning.md) (the description models, `llama-server`), and the files with their sizes and SHA-256 in the catalogue ([models.md](models.md)). The spikes' programs stayed in scratch folders, not in git; the phase 4 one, `%TEMP%\reflib-p4-spike`, holds the pack and the model files that `internal/models/real_test.go` reads through `REFLIB_TEST_MODELS`.

### Phase 4: ONNX Runtime's memory and TF32

The CUDA arena as ONNX Runtime's allocator reports it, one session alone (not what the driver reports beside other programs; the CUDA context is extra):

| Session              | After load (`InUse`) | Batch 16, peak (`MaxInUse`) | Arena reserved at batch 16, default | With `arena_extend_strategy = kSameAsRequested` |
|----------------------|----------------------|-----------------------------|-------------------------------------|-------------------------------------------------|
| SigLIP 2 vision fp16 | 0.88 GB              | 1.67 GB                     | 2.15 GB                             | 1.65 GB                                         |
| SigLIP 2 text fp16   | 1.42 GB              | 1.47 GB                     | 2.15 GB                             | 1.47 GB                                         |
| SigLIP 2 vision fp32 | 1.75 GB              | 3.38 GB                     | 4.29 GB                             | not run                                         |
| SigLIP 2 text fp32   | 2.84 GB              | 2.89 GB (batch 8)           | 4.30 GB                             | not run                                         |
| PixAI                | 1.28 GB              | 3.74 GB                     | 6.44 GB                             | 4.03 GB                                         |
| JoyTag               | 0.38 GB              | 1.53 GB                     | 2.15 GB                             | 2.18 GB                                         |

TF32, on by default for float32 matrix products on Ampere, against fp32 on the CPU: JoyTag's largest score difference 0.078 (0.00008 with `use_tf32` 0), PixAI's 0.0032 (0.000005); SigLIP 2 fp16 is not affected. fp16 SigLIP 2 on CUDA against fp32 on the CPU: cosine 0.99998 or more for images, 0.99999 or more for text. Batch 16 against batch 1: cosine 0.999997 or more. The nodes ONNX Runtime places on the CPU on purpose (shape arithmetic): SigLIP 2 vision 3, text 137, PixAI 512, JoyTag 203.

### Phase 5: the description models and the text embedder in `llama-server`

`llama-server` b12774 (CUDA 13.5 build) with the GPU pack's cuBLAS 13.1, `--reasoning off --parallel 1 --cache-ram 0`, one request at a time, 32 generated pictures at a 768-pixel edge, temperature 0, seed 42. GPU memory is `nvidia-smi`'s total less what was in use before the server started; times are wall-clock from the client.

|                                     | MiniCPM-V 4.6 Q8_0               | Qwen3.5-2B Q8_0                                        | Qwen3-Embedding-0.6B Q8_0                                         |
|-------------------------------------|----------------------------------|--------------------------------------------------------|-------------------------------------------------------------------|
| Load to healthy                     | 2.9 to 3.9 s                     | 3.0 to 6.8 s                                           | 1.1 to 1.2 s                                                      |
| GPU memory, loaded                  | +2,222 MiB (context 4,096)       | +3,148 MiB (context 4,096); +3,131 MiB (context 2,048) | +1,119 MiB (context 2,048, 1 slot); +1,816 (8,192, 4 slots)       |
| GPU memory, peak while working      | +2,270 to +2,368 MiB             | +3,219 to +3,297 MiB                                   | as loaded                                                         |
| Seconds per picture, warm (median / mean / worst) | 0.70 / 0.73 / 1.06 | 0.62 / 0.62 / 0.83                                     | 16.5 ms per description (median), 28 ms worst                     |
| Tokens written per picture (most)   | 167                              | 144                                                    |                                                                   |
| Invalid JSON, refusals, cut         | 0, 0, 0; 2 of 32 with JSON inside the text | 0, 0, 0                                      | 0 errors; every vector 1,024 long                                 |

- **Both at once** (Qwen3.5-2B and the embedder, context 2,048 and one slot each): +4,249 MiB loaded, +4,301 MiB at the peak; 0.69 s a picture and 16.4 ms a description, alternating.
- **150,000 pictures** at 0.62 s: about 26 hours of GPU time with Qwen3.5-2B, about 30 with MiniCPM-V 4.6, the thumbnails not counted.
- **The catalogue's `vram_mb`** is the measured peak rounded up: 3,400, 2,500 and 1,300. Beside the taggers the card leaves about 9,900 MiB after the desktop: Qwen3.5-2B, the embedder and SigLIP 2 fit (6,500), with JoyTag too (8,700), with PixAI not (10,500); so the description server runs while the taggers are idle (ADR 0008).
- **Without the flags** `LlamaArgs` now passes, 16 of 32 MiniCPM answers and 29 of 32 Qwen answers were cut at 512 tokens (both models think first under `--reasoning auto`), the default 4 slots took more memory, and the default 8 GB prompt cache stalled two requests of about 100 by 11.8 and 18.6 s. A schema `pattern` broke the server's grammar (500 on every MiniCPM answer); `minLength`, `maxLength`, `minimum` and `maximum` work. A text past the embedder's context is refused (400), not cut.
- **Deterministic**: the same picture gave the same bytes 5 times of 5, and Qwen's 10 descriptions were byte-identical after a restart with another context size and cuBLAS build.
- **The descriptions compared** on the same pictures: Qwen3.5-2B named what a search would type, counted people and read text (code, Japanese, a receipt) more exactly, and its JSON was always clean; MiniCPM-V 4.6 stayed generic, contradicted its own `people` field, garbled the Japanese and leaked a brace into 2 answers of 32. Both called the photo-like synthetic scenes illustrations; real photographs were not tried.
- **The query prefix** of the text embedder, on 20 searches over Qwen's 32 descriptions: the right picture first 17 of 20 either way, mean reciprocal rank 0.887 without and 0.888 with, the margin over the next wider in 14 queries with it against 6 without.
