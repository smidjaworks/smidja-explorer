# Videos: thumbnails, Video as a medium, the preview on hover

The plan of [ADR 0082](../adr/0082-video-thumbnails-playing-and-hover.md) §1, §3 and §4, read against the code on 2026-12-16. Boards 253 (canvas page Browse), 254 (Viewer) and 255 (Settings), agreed 2026-12-16 with every recommendation on them. Playing videos (0082 §2, board 256) came after it and is told in the ADR; file groups and subtitles (0083) are not part of it.

All six steps are built. The app is not released with them before the patent question is read (step 6).

| Step | What | Seen by the owner |
|---|---|---|
| 1 | `internal/video`: ffmpeg found and run | nothing |
| 2 | The thumbnail and the length, in Go | nothing yet, the UI ignores them |
| 3 | Tiles, the viewer and the settings' row | board 253 frames 1 and 3, board 254, board 255 frame 2 |
| 4 | Video as a medium | board 253 frame 4 |
| 5 | The preview on hover | board 253 frames 2 and 5 |
| 6 | The download | board 255, the rest |

## What shapes it

- **`formats.Drawn()` means "an image the models may read"**: the taggers, the descriptions, the palettes and the hasher all list by it. So a video is *not* made `drawn`. The registry gets a second, separate answer, `Framed(name)`, true for the video extensions, which only the thumbnails ask. Videos then stay away from the models without a check in each of them.
- **`SetProbe` writes the MD5 and the picture's hash.** The hasher may have hashed a video before its thumbnail is made, and `SetProbe` would blank that. A video gets its own store method.
- **`Thumbs.Version` is what decides whether a job is made.** With no ffmpeg it stays empty for a video, so no job is made and none fails; when ffmpeg appears, the videos not yet read are queued by the query that exists (`Unprobed`).
- **The model manager already downloads a runtime that is no GPU pack**, llama-server: pinned, resumed, checked file by file, listed in Privacy › Sent, from `github.com`. The video pack is a third of that kind, not a new downloader.

## 1. `internal/video`

A package of its own, pure but for the runner it is given. It imports `contracts` and the names of programs alone.

- `Tool{FFmpeg, FFprobe, Version, Source}`; `Find(programs, packDir)`: the pack's folder first, then `PATH`. Both programs are needed. The Windows Store's stand-in is refused, and the version is read once with `-version`.
- `Probe(ctx, path) (Info, error)`: `ffprobe -of json` for the length, the size, the rotation, the shape of a pixel and which stream is the picture. A cover (`attached_pic`) is no picture.
- `Frame(ctx, path, info, to) error`: one JPEG at a tenth of the length, and at 0 when that gives nothing (a video of one frame).
- `Moments(ctx, path, info, size, dir)` and its `Join(ctx, quality)`: the animated WebP of step 5; written here, so all of ffmpeg's arguments are in one place. The moments are read one run at a time into small raw files, then joined, so a smaller copy is joined again without reading the video again.
- Each run through `Programs.StartInJob`: two threads, a memory cap, one process, `-nostdin`, `-protocol_whitelist file`, the name as `file:…`; stopped when `ctx` ends. The output goes to a file, as the job joins stdout and stderr. For `ffprobe`, `-v quiet` leaves only the JSON.
- Errors as the worker's codes: `no_preview` (sound alone), `decode_failed` (damaged, or no video at all), `not_found`.

The memory cap is 2 GB: generated HEVC clips of 4K and 8K, 10 bits, gave their frame and preview under it.

**Tests**: arguments and the JSON read, with a fake runner; the JSON of rotated, cover, sound-only and empty files kept as small golden files. A test with the real ffmpeg on clips it makes itself, skipped when there is none.

## 2. The thumbnail and the length

- `formats.Framed`; nothing else of the registry changes. `.ts` stays a video by name: a TypeScript file fails once as `decode_failed` and keeps a plain tile.
- `contracts`: `File.Video()`, and the store method `SetVideoProbe(id, VideoProbe{Width, Height, DurationMs, Format})`, which marks the file probed and leaves `md5` and `phash` alone. SQLite, memory, the shared test, and its row in `libtest/changes.go`. No migration: the columns are there.
- `StandIns.Take` gets a source by path beside the adapters: `Frame` writes into `standins\`, then the entry lives and is swept as the others do.
- `Thumbs.Version` takes a video while there is a tool. It adds `-video1`, the number of our own recipe, not ffmpeg's version: a new ffmpeg must not make every thumbnail again.
- `Thumbs.make` asks the worker for no probe of a video. `keepVideoProbe` stores what `ffprobe` said; the palette (`Coloured`) and the layout (`Greyed`) are not called.
- `Queue` and `Refill` take images and videos. Their jobs are the same `JobThumbnail`, in the same order, at most two ffmpeg at once.
- **When ffmpeg appears or goes** (start, and after the download): `UseVideoTool` sets it, forgets the refusals of this run, has the failed videos tried again once per tool (the failed jobs alone: `RetryFailedByExtension` would have every video read again), and queues the library folders.
- `api.FileRow` gets `videoMs`, and `undrawn` gets its reasons for a video: `no_tool`, `unreadable`, `none`.

**Tests**: a hash made before the probe is kept; no job without a tool, and jobs once there is one; a video never in `Drawn()`, the duplicates by likeness, the palettes or the describe jobs; a damaged one fails once; a changed file is read again.

## 3. Tiles, the viewer, the settings' row

- `picture.ts`: a video with `thumbV` has a picture; `fileUrl` is never used for one.
- `GridView.tsx`: the length as the badge, `formatLength` in `i18n/format.ts`. It stands where the GIF badge does, so a sequence's step or a search's fit still goes before it. The tooltip carries the reason of a plain tile.
- `ViewerStage.tsx`: a `VideoStill` for a video, before the image's path: the large thumbnail, Open with the default program, and board 254's four states. Turn, zoom, faces and colours are not offered; File gets Length.
- Settings › Thumbnails: the row Video support, what is in use and its version.
- English and Czech texts; the guide's page on thumbnails.

**Looked at** in the built app, on generated videos; the owner looks at their own.

## 4. Video as a medium

- Go: `search.MediumGroups` keeps its four groups of tags; `video` is a key beside them that names a kind. `contracts.Query` gets `MediaKinds` and `NoMediaKinds`, so `medium:video medium:photo` takes either and `-medium:video` leaves videos out. Both stores and the shared test.
- `MediaInView` counts videos as a fifth entry, with no tags. A video is in no other group, whatever tag it was given before; its old tags are not removed.
- `SetMedium` refuses a video, and a selection of both does the pictures and says how many videos were left out. A tag of the medium kind is not offered on a video.
- UI: `MediumKey` gets `video`, the film icon, last in the default order; an order the owner saved keeps its own, Video at its end. A drop on the row says that Video is for video files. `noneYet` reads the four guessed groups alone.

## 5. The preview on hover

- `Thumbs.Animation` takes a video: `video.Preview` in place of the worker, in the same lane (one at a time), the same cache and the same route. The request's end stops ffmpeg.
- Four moments at 10, 36, 62 and 88 % of the length, a second each, 12 frames a second; up to 6 seconds long, the video from its start instead. At most 48 frames, 72 for a short one, and at most 2 MB: one larger is made once more at a lower quality, then given up.
- A file whose preview fails keeps its still and is not asked again until the folder is opened again, as an animation.
- The setting `playVideos`, on by default, beside `playAnimations`; disabled while there is no ffmpeg. `animationProps` asks the one that fits the file.

**In a video longer than a minute each moment starts at the keyframe before it** (`-noaccurate_seek`), not at its exact second, which nobody can tell in a preview. A shorter one is read at the exact second: keyframes are often ten seconds apart, so its moments could all start at the same one and show the same second, as the live check's 8-second clip did; there is little of it to read. Measured on 2026-12-16 on five real videos of the owner's, in a script and not the app, at the app's default size of 384 with two threads; every file gave a preview:

| File | Frame | Four moments, exact | Four moments, from keyframes | Memory | Preview |
|---|---|---|---|---|---|
| 1 | 0.2 s | 1.2 s | 0.4 s | 0.4 GB | 126 KB |
| 2 | 0.8 s | 2.2 s | 0.7 s | 0.5 GB | 81 KB |
| 3 | 1.1 s | 4.4 s | 1.5 s | 1.3 GB | 438 KB |
| 4 | 0.2 s | 1.1 s | 0.5 s | 0.2 GB | 220 KB |
| 5 | 2.7 s | 10.5 s | 2.2 s | 1.2 GB | 305 KB |

So four moments stay. The memory is for four inputs open at once; a moment at a time took 0.1 to 0.35 GB in each run, which is how it is built: each moment's clock starts at its keyframe, without which the joining failed. The files were probably in the disk's cache; a first read from a slow drive takes longer.

## 6. The download

- A catalogue entry with the role `runtime:ffmpeg`, system `windows`: the last build of November 2026 (`n8.1.3`, `win64-lgpl-shared`) of FFmpeg-Builds, BtbN's repository, which moved from `BtbN/` to the organisation `FFmpeg-Builds` in November 2026 and answers under both names. The two programs, their libraries and the licence, each pinned by size and SHA-256. A new pin comes only with a new version of the app: a fetched catalogue may not change a runtime ([ADR 0047](../adr/0047-phase-4-fast-models.md) §16).
- The places that knew two runtimes know the third: `IsRuntime`, `layout.go`, `install.go`. No model is checked again after it, it needs no NVIDIA card, and it is kept off the Models screen: `modelmanager/videopack.go` gives it to the settings' row.
- The folder is checked whenever ffmpeg is looked for (at the start, after a download, a removal or a move of the models), as the GPU pack is before it is loaded; one changed file and none of it is run.
- Before its files move or go, no new video is read and those being read are waited for (`LetVideoToolGo`), since a running program cannot be moved. Then ffmpeg is looked for again: the one on `PATH` may be there.
- Cancel keeps nothing of what came; a download stopped by the network, a full drive or the models folder keeps its part, and Try again goes on from it.
- Board 255's frames 1 and 3 to 8. Removing the folder is what the manager does for a runtime; the pictures stay.
- `THIRD-PARTY-NOTICES.md`, `docs/build.md`, `docs/models.md`, the guide and the site's privacy page. The pin's age is in the release steps ([ADR 0058](../adr/0058-release-installer-updates-and-languages.md)): a month's last build is kept for two years.
- **Not released before the patent question is read** (0082 §1).

## Open

- **A newer pin for those who have the old one.** The row shows the installed download; a new version of the app with a newer pin replaces it only after Remove and Download. An Update on the row needs a frame on board 255, when the pin first moves.
- **The owner's sample videos are private and stay on their computer** (the owner, 2026-12-16): nothing made from them is committed, uploaded or shown to an assistant, nor are their names or details; only anonymous numbers are noted. Screens are checked on generated videos, and the owner looks at the real ones.
- The time limit: 30 seconds, as every thumbnail. A disk that has to spin up may pass it; the job is then tried again later.
- Other systems: `StartInJob` is not written for them, so videos keep plain tiles there.
