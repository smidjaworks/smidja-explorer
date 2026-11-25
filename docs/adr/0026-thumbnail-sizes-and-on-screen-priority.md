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

## Amended 2026-11-25 (the settings, the refill and the preview cache, as built)

- **The settings.** Settings › Data and thumbnails (board 7) offers three sizes, 256, 384 and 512 pixels (default 384), and three qualities, Smaller, Balanced and Sharper: WebP quality 70, 80 and 90 (default 80). They are stored in `library.db` as one setting and checked in Go: a value not offered is refused with the reason `thumb_setting`, before anything else of the call is stored; a value of zero keeps the one in use.
- **The version follows them.** Both are in every thumbnail's version (`…-384q80`), so a change makes every stored thumbnail a miss and every URL new. The screen does not wait for the refill: the route makes what is shown at once, as for any miss.
- **The refill.** After a change every image of the library folders, read or not, gets a thumbnail job at the new priority "refill", below the backlog of new and unread files. A job makes the normal size, and the large size only for a file that has a large row of another version (`ThumbStore.StoredVersion`). A row is replaced in place, one per file and size, so the old thumbnails go as the new ones are made; a file outside the library folders gets its new thumbnail when it is next shown. The owner's pause holds the refill like the rest of the backlog. While it runs, `JobStatus.Refill` is set: the pill counts it with the other thumbnail jobs, and the settings section shows a bar, "Remaking thumbnails · 1,204 of 150,000". A refill not finished when the app closes is recorded (`thumbRefill`) and shown again after the start; its jobs are in the queue anyway.
- **The grid's choice.** A tile asks for the large size when its picture height times `devicePixelRatio` is above the normal size (`wantsLarge` in `tilesize.ts`). A miss on the large size is made on the request, like the normal one, rather than answered with the normal one: the route is the on-screen lane already, and the event that would swap the picture afterwards does not exist yet.
- **The preview cache.** The viewer's picture of an image the webview cannot draw (a JPEG of 2,560 pixels at quality 90) was made at every request. It is now kept in `thumbs.db`, in a table of its own ([0031](0031-stores-for-thumbnails-and-vectors.md), amended the same day), one per file, under a version of the file and the preview's own size and quality, so a change of the thumbnail settings keeps it. The table holds at most 512 MB, about 250 to 1,000 previews; after each new one the least recently used go until it fits, and the one used last always stays. A use counter, not a clock, orders them.
- **The preview lane.** The worker holds eight requests at once (`worker.MaxInFlight`; four until the amendment below). The thumbnails, screen and backlog together, take seven turns, newest first; the previews take the eighth, a lane of their own, so opening an image in the viewer never waits behind a scrolling grid or the backlog. Before, the thumbnails had half the cores' turns, more than the worker holds, and the requests over four waited in the order they came, which also undid the newest-first order.

### Alternatives considered for the preview cache

- **A third size in the `thumbs` table**: one table, but the cap and the eviction would have to leave the thumbnails alone, and its version follows other settings.
- **A file of its own**: a fourth database to open, migrate and move with the data folder, for a few hundred rows.
- **In memory only**: lost at every start, and 0.5 to 2 MB a picture held in the app's memory.

## Amended 2026-11-25 (no placeholder answer; the "thumbnail ready" event)

- **No placeholder answer.** [0004](0004-thumbnail-cache-and-asset-handler.md) had the route answer a miss at once with an uncacheable placeholder, queue the file's job, and the grid reload the image when the event came. As built, the route makes the thumbnail on the request in the on-screen lane and answers with it, so the request is the wait: the tile shows the ground of the loading tile ("Being made", board 8) until its picture is drawn. A placeholder answer would add a second request per tile and an event per thumbnail on screen for nothing, so there is none.
- **The event.** `thumbs.ready` names each file whose thumbnail was stored, by the route, the backlog or the refill, gathered and sent at most ten times a second ([0019](0019-ui-to-app-communication.md), amended the same day). It is for the tiles the route could not serve: a request that failed or timed out (the worker busy, restarting or stopped) leaves the tile showing the file's type, and a file failed for good shows its mark. Only those tiles load their picture again, and only those rows are read again; a tile already showing its picture is not touched.

## Amendment 2026-11-25: eight requests, five for the backlog

The measured targets ([measured-targets.md](../measured-targets.md)) found the backlog at 54 files a second against 100: it ran two jobs at a time while the worker decodes on 20 threads. The worker now holds eight requests (`worker.MaxInFlight`) and the backlog sends five at once (`backlogPlaces`). The screen's thumbnails share the seven thumbnail turns, newest first, so an on-screen file still goes before the backlog; the preview keeps its own lane. A crash now has up to eight jobs in flight; they are re-run one at a time as before ([0005](0005-worker-process.md)).
