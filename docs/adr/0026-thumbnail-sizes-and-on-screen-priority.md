# 0026: Two thumbnail sizes, and what is on screen is never held back

Status: Accepted (2026-11-23), at the owner's decision. Amends [0004](0004-thumbnail-cache-and-asset-handler.md), [0017](0017-storage-layout-and-query-strategy.md) and [0021](0021-activity-aware-background-work.md).

## Context

0004 stored one thumbnail size. The toolbar has a size slider and the owner's screens are high-density, so one size is either blurry at large cells or wasteful at small ones. Separately, the owner asked that thumbnails appear at once when a folder is opened, whatever the pause rules say.

## Decision

### Two stored sizes

| Size | Longest side | Made |
|---|---|---|
| Normal | The thumbnail size setting (default 384 pixels) | For every file, in the first pass with the probe |
| Large | Twice the normal size | Only when a cell needs it: large cells, or a high-density screen |

- `thumbs.db` holds one row per file and size. The key is the file ID and the size.
- The route carries the size: `/thumb/<id>?v=<version>&s=n` or `&s=l`. The version still covers the file and the settings, so a URL never changes its content.
- A miss on the large size answers with the normal one, marked not cacheable, and queues the large one as interactive work.
- The grid asks for the large size only when the cell's size in device pixels is above the normal size.
- Changing the size or quality setting refills both, the large one only for files that had it.
- The perceptual hash, MD5 and metadata come from the first pass only; making the large size does not probe again.

### On-screen work is always done at once

- A thumbnail or preview for something on screen is interactive work. It is made immediately, for a library folder or any other folder, and no pause rule applies to it: not a game, not battery, not the pause button.
- The pause rules govern only the backlog: files nobody is looking at.
- Phase 1a has the simple controls: automatic pause for a full-screen game and on battery, and one pause and resume button. Set hours, the program list and GPU use by other programs arrive with the full governor in phase 4.

## Alternatives considered

- **One size, larger**: simple, but every scroll then decodes four times the pixels, and the store is four times the size for all 150,000 files.
- **Three or more sizes**: little gain over two for a grid whose cells range over about a factor of three.
- **Make the large size for everything in the background**: fills the disk for cells nobody enlarges.

## Consequences

- Sizing: 1.5 to 2 GB at the normal size; the large size adds up to about four times that, but only for files viewed large.
- `ThumbStore` and the thumbnail route take a size. The worker does not change: it already takes the size as a parameter.
- Phase 0 measures the real sizes of both on the collection.

## Amended 2026-11-24 (the backlog, as built in phase 1a)

- **Two lanes.** What is on screen is made by the thumbnail route at once, as before. Everything else in the library folders is the backlog: a thumbnail job for each image the worker can draw and has not read, queued after every walk of a library folder (priority "backlog") and after every change the watcher lists (priority "new", so a file that just arrived goes first). The on-screen set of the job queue (`SetVisible`) is not used: the route is already that lane.
- **One read per file.** The first normal thumbnail of a file that was never read is made with the probe, whichever lane makes it: the MD5, the format, the size and the grey image the perceptual hash is computed from ([worker.md](../worker.md#5-perceptual-hash-in-the-go-app)). A backlog job for a file the screen got to first finds both stored and ends at once.
- **How the backlog runs.** It takes 16 jobs at a time and keeps two with the worker, taking its turns with the screen's requests, which are served newest first. A file the worker cannot draw fails at once with the worker's code; a passing error waits a minute and counts an attempt; a worker that goes away leaves no job failed: the jobs it had are treated as a crash ([0005](0005-worker-process.md)), and the backlog waits until the worker answers again.
- **The pause.** The owner's one pause holds the backlog and nothing else. Its pill says "Thumbnails 380 of 412" while there is a backlog and "Paused by you" while paused. Until the tab strip exists, the pill sits at the right end of the status line, at the owner's decision of 2026-11-24. The automatic pauses (a game, the battery) come with the governor.
- **The queue's order has an index.** A job carries the creation time of its file (migration `20261124000002_jobs_file_created`), so taking the next 16 of 150,000 jobs costs about a millisecond instead of a sort of the whole queue (270 ms).
