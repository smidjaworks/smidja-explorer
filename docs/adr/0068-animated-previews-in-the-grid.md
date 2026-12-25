# 0068: Animated previews of GIF and WebP in the grid

Status: Accepted (by recommendation: the owner asked for it on 2026-12-05 and goes with the recommendations). [Board 150](../../design/canvas/project/UiAnimatedTiles.dc.html).

## Context

The owner, 2026-12-05: "we should support previews of GIFs and Webp Animations as thumbnails".

A GIF or an animated WebP plays in the viewer, which draws the file itself. In the grid its thumbnail is the first frame, a still like any picture, and nothing on the tile would say the file moves. A library of references holds many short loops (a turn-around, a walk cycle, a brush stroke), and which one a tile is shows only when it plays.

## Decision

### 1. The still thumbnail stays as it is

The thumbnail in `thumbs.db` is the first frame as a still WebP, at both sizes ([0026](0026-thumbnail-sizes-and-on-screen-priority.md)). The palette ([0057](0057-colour-palette-and-search-by-colour.md)), the picture an assistant is sent ([0028](0028-command-line-and-mcp-server.md)), the perceptual hash and the models read it, and Go's WebP decoder reads no animation. A grid of 150,000 tiles also stays what it was: nothing moves until the owner points at a tile.

### 2. The probe says which files are animated

The worker's probe reads two more facts from the header libvips already reads: `frames`, how many frames the file has, and `duration_ms`, how long they play.

- **The length is the length as played.** A frame whose delay is 10 ms or less counts as 100 ms, which is what the webview (and every browser) does with it. So a looping two-frame WebP with no delay is 200 ms, and a length above zero means frames that play.
- A file of one frame has the length 0, whatever its format: a one-frame GIF is a still.
- Go keeps the length in `files.duration_ms`, for GIF and WebP with two frames or more, and 0 for everything else. The column is the length of anything that plays. **An image is animated when its length is above 0**: no new column and no migration of `library.db`, and the frame count is not stored, since nothing reads it.
- `FileRow` carries `animMs`, the length in milliseconds, 0 for a file that is not animated.

Files probed before the length was read are read again once, in the background: the job `sweep.animations` (no line of the Queue) asks the worker for the header alone of each `.gif` and `.webp` already probed (the new method `header`: no pixel is decoded, no thumbnail made again) and sets the length. How far it came is the setting `animations.swept.2`, so a stop goes on where it was. The files of a library folder that cannot be reached are left: the setting keeps the folder and where its files begin, and each start looks only whether it is back, then reads its files alone. A file the worker is killed for (its 60-second deadline) is passed over, and one the worker ends at when it stops the sweep a second time. `done` with no folder left ends it for good. The first sweep, `animations.swept`, counted the files of such folders as read, so this one runs once more for every library. It is held with the backlog.

### 3. A tile of an animated file has a badge

The tile's format badge, bottom left, the one a stand-in's tile has ([0056](0056-stand-in-images-for-more-formats.md), board 81): the file's type, `GIF` or `WEBP`. The badge is the one place of the tile, so the marks that already take it go first: a stand-in's format, a turn, a step of a sequence, how well a sentence fits. An animated tile has the badge whether or not it may play.

### 4. The animation is made on demand, into a capped cache

- The tile that plays asks for `/anim/<file id>?v=<thumbnail version>`. Go answers from the table `animations` of `thumbs.db`, or has the worker make it and keeps it.
- **What it is**: an animated WebP at the normal thumbnail size and the thumbnail quality setting, **the first 3 seconds of the file, at most 48 frames, at least 2**, each frame with its own delay, looping for ever. A longer file plays its start: a preview says what moves, the viewer plays the whole. In a tile drawn from the large thumbnail the animation is the normal size stretched, a little soft while it plays.
- **The cache**: one animation per file, at most 256 MB (`AnimationCacheBytes`), the least recently used going first, as the viewer's previews do ([0026](0026-thumbnail-sizes-and-on-screen-priority.md)); the one used last always stays. Its version is the thumbnail's with the caps, so a change of the file, of the thumbnail settings or of the caps makes it again. Making for every animated file ahead would spend minutes of decoding and hundreds of megabytes on tiles nobody points at.
- It is made in the previews' lane of the worker, one at a time, and a request that went away (the pointer moved on) does not wait its turn.
- Settings › Storage lists "Animated previews" as a part of `thumbs.db`. The clean-up removes those of files the library no longer has, with their thumbnails.

### 5. Which tile plays

- **One tile at a time**: the tile under the pointer, after 300 ms; while the pointer is on no animated tile, the cursor's tile (the one the keyboard moved to or a click chose). Leaving stops it, and the still is back.
- The still stays drawn under the animation until the animation has loaded, so nothing blinks; an animation that cannot be made leaves the still, and the tile does not ask again until the folder is opened again.
- The behaviour is the tile component's (`GridTile`: `animation`, `playing`), so it is the same wherever a tile shows a file: the grid, the cards, the results of a search. A place that draws a thumbnail without the tile (a table's small picture, the viewer's strip) does not animate.
- **Off**: with the system's reduced motion, and with the setting "Play animations in the grid" (Settings › Thumbnails, with the thumbnails' size and quality; on until the owner turns it off) off. The badge stays; nothing is asked of Go.

### 6. Limits

| Limit | Value | When it is passed |
|---|---|---|
| The file | 256 MB, the worker's `max_file_mb` | Refused as today (`unsupported`) |
| Pixels decoded for one animation | frames × width × height ≤ 128 million | Fewer frames; under two, refused (`unsupported`) |
| The animation's bytes | 5 MiB, so its reply line stays under the protocol's 8 MiB | Half the frames, again until it fits; under two, refused |
| Length and frames | 3 s, 48 frames | The first part |

A refusal is `/anim/` answering 415: the tile keeps its still. A file of one frame asked for as an animation is refused the same way.

### 7. Protocol

No version change: optional fields and a method ([protocol](../design/protocol.md#versioning)).

- `thumbnail` takes `frames` and `max_ms`: with `frames` the result is the animation (WebP only, no probe with it).
- A `thumbnail` with `probe` also returns `frames` and `duration_ms`.
- `header` reads a file's header alone: size, format, `frames`, `duration_ms`.

## Not part of it

- **Video**: not the worker's; its thumbnails and hover previews are ffmpeg's ([0082](0082-video-thumbnails-playing-and-hover.md)), through this route and cache.
- **Stepping through frames in the viewer.**
- **APNG, animated AVIF, JPEG XL**: the bundled libvips (8.18, the "web" build) reads a PNG's first frame only (no APNG), reads an AVIF sequence's frames through libheif, whose delays were not checked here, and has no JPEG XL loader. Each needs its own look; the rule "length above 0" and the tile would take them as they are.
- **Animations of the large size**, and making them ahead.

## Consequences

- `thumbs.db` has a table of its own for them; `library.db` has no new column.
- The worker decodes up to 48 frames for one request, on demand only; the guard bounds what a crafted file can cost.
- The header sweep is one more light job, once, held with the backlog.
