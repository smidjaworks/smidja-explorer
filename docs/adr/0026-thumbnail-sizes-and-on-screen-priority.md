# 0026: Two thumbnail sizes, and what is on screen is never held back

Status: Accepted. Adds to [0004](0004-thumbnail-cache-and-asset-handler.md), [0017](0017-storage-layout-and-query-strategy.md) and [0021](0021-activity-aware-background-work.md).

## Context

With a size slider and high-density screens, one thumbnail size is blurry at large cells or wasteful at small ones. Thumbnails must also appear at once in an opened folder, whatever the pause rules say.

## Decision

### Two stored sizes

| Size   | Longest side                                    | Made                                             |
|--------|-------------------------------------------------|--------------------------------------------------|
| Normal | The thumbnail size setting (default 384 pixels) | For every file, in the first pass with the probe |
| Large  | Twice the normal size                           | Only when a cell needs it                        |

- `thumbs.db` holds one row per file and size, keyed by file ID and size.
- The route carries the size: `/thumb/<id>?v=<version>&s=n` or `&s=l`. The version covers the file and the settings, so a URL never changes its content.
- A tile asks for the large size when its picture's width, four thirds of its height, times the screen's device pixel ratio is above the normal size (`wantsLarge` in `tilesize.ts`), in every grid of pictures: the picture covers the tile, so a square or landscape one is drawn that wide (board 136). The ratio is followed as it changes, when the window moves to a monitor of another scaling (`ui/screenRatio.ts`). A miss on either size is made on the request.
- The tiles are 120, 168, 240, 320, 480 or 640 pixels high and four thirds of that wide, one size for every grid (board 66). With the 384 setting the large size is used from 320 at 100%, from 240 at 125% and 150%, and from 168 at 200%; where the picture is wider than it (640 from 100%, 480 from 125%, 320 at 200%) the large thumbnail is stretched, up to 2.2 times at 640 and 200%, a little soft. There is no third size.
- The rows of a grid are moved on the device's pixel grid (`onDevicePixels`), so at 125% or 150% a row is not drawn between pixels.
- The perceptual hash, MD5 and metadata come from the first pass only; the large size does not probe again.

### Settings

Settings › Thumbnails (board 7) offers sizes 256, 384 and 512 pixels (default 384) and qualities Smaller, Balanced and Sharper: WebP quality 70, 80 and 90 (default 80). Stored in `library.db` as one setting and checked in Go: a value not offered is refused with the reason `thumb_setting` before anything else of the call is stored; zero keeps the value in use. Both are in every thumbnail's version (`…-384q80`), so a change makes every stored thumbnail a miss; the screen does not wait, since the route makes what is shown.

### On-screen work is always done at once

A thumbnail or preview for something on screen is interactive work: made immediately, in any folder, and no pause rule applies (not a game, not battery, not the pause button). The pause rules govern only the backlog.

### The route is the on-screen lane

The route makes the thumbnail on the request and answers with it; there is no placeholder answer. The tile shows the ground of the loading tile ("Being made", board 8) until its picture is drawn.

`thumbs.ready` names each file whose thumbnail was stored (by the route, backlog or refill), sent at most ten times a second ([0019](0019-ui-to-app-communication.md)). Only tiles whose request failed or timed out (worker busy, restarting or stopped), which show the file's type, load their picture again; a file failed for good shows its mark.

### The backlog

- Everything else in the library folders is the backlog: a thumbnail job for each image the worker can draw and has not read, queued after every walk of a library folder (priority "backlog") and after every change the watcher lists (priority "new", so new files go first). The files the grid draws go first: the grid tells the queue which they are (`LibraryAPI.SetVisible`, sent by `frontend/src/onscreen.ts` once the drawing has stayed the same for a quarter second, only when it changed), and the queue hands out their jobs before the others, in the order drawn; for thumbnails this matters little, since the route makes what is on screen, but the models' work on a file follows the same order ([0047](0047-phase-4-fast-models.md) §17).
- **One read per file.** The first normal thumbnail of an unread file is made with the probe, in either lane: MD5, format, size and the grey image for the perceptual hash ([worker.md](../worker.md#5-perceptual-hash-in-the-go-app)). The job of a file the screen got to first ends as soon as its thumbnail is stored, without waiting for its turn (`Backlog.Shown`), and the file is listed among the Processed files (board 95) like one the backlog made. Only the settings' large size, still to be remade, keeps the job.
- It takes 16 jobs at a time and sends five at once to the worker (`backlogPlaces`). A file the worker cannot draw fails at once with its code; a passing error waits a minute and counts an attempt; jobs of a worker that goes away count as a crash ([0005](0005-worker-process.md)) and the backlog waits for the worker: until the host reports it answering again, not on a timer. A worker resting after 5 minutes idle is not waited for; the backlog's next job starts it ([0040](0040-the-app-keeps-running-in-the-tray.md)).
- The owner's pause holds the backlog and nothing else. The pill says "Thumbnails 380 of 412", or "Paused by you".
- A job carries its file's creation time (`jobs.file_created`), so taking the next 16 of 150,000 costs about a millisecond instead of a 270 ms sort.

### The refill

After a change of size or quality, every image of the library folders gets a job at priority "refill", below the backlog. A job makes the normal size, and the large size only for a file with a large row of another version (`ThumbStore.StoredVersion`). Rows are replaced in place, so old thumbnails go as new ones are made; a file outside the library folders gets its new thumbnail when next shown. The owner's pause holds it. While it runs `JobStatus.Refill` is set: the pill counts it and the settings section shows "Remaking thumbnails · 1,204 of 150,000". An unfinished refill is recorded (`thumbRefill`) and shown again after the start; whether all its files were listed is recorded beside it (`thumbRefillListed`), and a start after one cut off while they were lists them again.

### Worker turns

The worker holds eight requests (`worker.MaxInFlight`). Thumbnails take seven turns, newest first, so an on-screen file goes before the backlog; previews take the eighth, so the viewer never waits behind the grid. A crash re-runs its jobs one at a time ([0005](0005-worker-process.md)). The backlog rate is in [measured-targets.md](../measured-targets.md).

### The preview cache

The viewer's picture of an image the webview cannot draw (a JPEG of 2,560 pixels at quality 90) is kept in a table of its own in `thumbs.db` ([0031](0031-stores-for-thumbnails-and-vectors.md)), one per file, under a version of the file and the preview's own size and quality, so thumbnail settings do not affect it. At most 512 MB (about 250 to 1,000 previews); after each new one the least recently used go until it fits, and the last used always stays. A use counter, not a clock, orders them.

## Alternatives considered

Rejected: one larger size (four times the pixels and the store), three or more sizes, the large size for everything; previews as a third thumbnail size (eviction would have to spare thumbnails), in a fourth database, or in memory only (lost at every start).

## Consequences

- 1.5 to 2 GB at the normal size; the large size adds up to about four times that, only for files viewed large.
- `ThumbStore` and the route take a size; the worker already takes it as a parameter.
