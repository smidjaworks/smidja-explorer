# 0082: Video: thumbnails, playing and hover

Status: Accepted in principle (the owner asked for the capability on 2026-12-16 and chose where ffmpeg comes from, §1; the rest is a proposal). Nothing is built, and the screens need boards first. The subtitles of a video are a file group, [0083](0083-file-groups.md).

## Context

A video is known by its extension alone: no thumbnail, no length, a plain tile in the viewer. The owner wants thumbnails, a preview on hover as an option, and to watch a video with its subtitles.

Checked on 2026-12-16 on the owner's Windows 11, with 14 generated files of 20 seconds whose first second is black. Functions only, no timings; another machine's codecs may differ. The web engine was tested in Edge without a window, not yet in the app's WebView2.

| File | Windows' thumbnail | Web engine |
|---|---|---|
| MP4 and MOV, H.264 | yes | plays |
| MP4, AV1 | yes | plays |
| MKV, H.264 | yes | plays |
| WebM, VP9 | yes | plays |
| MP4 and MKV, HEVC | no | sound only, no picture |
| MOV, ProRes | no | sound only, no picture |
| TS (H.264), AVI (MPEG-4), WMV, MPG (MPEG-2) | yes | does not open |
| FLV, H.264 | no | does not open |

- Windows' thumbnails were not the black first second. Windows also gave the length of every file but the FLV, and the frame size of all but the MKV, WebM and FLV ones.
- Where the engine played a file, it also went to second 15 and on from there when each reply held at most 256 KB. It asks for `bytes=0-`, so a server that answers in full sends the whole file. A WebVTT subtitle showed.
- Wails on Windows keeps a whole reply in memory (`responsewriter_windows.go`), and `serveFile` uses `http.ServeFile`. Today a 4 GB video would be read into memory for that first request.
- An LGPL build of ffmpeg is a download of about 78 MB (shared) or 170 MB (static), BtbN's builds.

## Decision

### 1. The thumbnail comes from Windows, then from ffmpeg

1. **Windows' own thumbnail** (`IShellItemImageFactory`, thumbnail only), behind a method of `contracts.Platform`. Nothing to ship, and it uses the codecs the machine has.
2. **ffmpeg, for files Windows refuses**: the app's video pack when it was fetched, else the one on `PATH` (`Programs.FindProgram`). It writes one frame as a JPEG to its output.
3. With neither, the tile stays plain, says why and offers the video pack.

**The video pack** (the owner's choice, 2026-12-16) is a ready-made LGPL build of ffmpeg, BtbN's shared one, as an optional download in the app. It is not in the installer.

- Fetched only when the owner asks, pinned by version, size and SHA-256 as the GPU pack is. Only `ffmpeg.exe`, the DLLs it needs and the licence are kept.
- Served from a copy on the app's own GitHub releases, with the matching source beside it, as BtbN's older builds are understood not to stay up (to check). It gets its rows in `THIRD-PARTY-NOTICES.md` and `docs/build.md`.
- Always run as a separate program, never linked into the worker.
- **Not published before the patent question is settled**: hosting a build with H.264 and HEVC decoders makes the app's publisher its distributor.
- A smaller build of our own can take its place later; only the download changes.

- **In a process of its own.** Codecs reading an untrusted file can crash or hang. Either way runs in a short-lived process through `Programs.StartInJob`, with a memory cap and a time limit, never in the app's process.
- **The frame becomes a stand-in** ([0056](0056-stand-in-images-for-more-formats.md)), so the thumbnail and the palette need no new path. `standin.Adapter` reads bytes through an `io.ReaderAt`; this source needs the path, so it is a second kind of source in `formats`, as an extension's pictures are. Its name and version are in the thumbnail's version, so installing ffmpeg or a codec can have the failed ones tried again.
- **The kind stays video.** `thumbwork` draws only `KindImage` today, and the probe must not turn a video into an image.
- **The length** goes in `files.duration_ms`. `File.Animated` already asks for an image as well, so a video with a length is not taken for an animated one.
- **The models do not read the frame at first.** One frame says little about a video, and the lists of what to describe use the same `Drawn()`. Tags by several frames stay a later decision ([0015](0015-extractors-and-describers.md)).
- Existing videos are done in the background with the thumbnails' backlog, the one on screen first.

### 2. The viewer plays with the web engine

- A `<video>` on `/file/<id>`, with the design system's own controls (a board first).
- **`/file/` answers a video in pieces**: a range is cut to a few MB and answered 206 with its true `Content-Range`; a video asked for without a range gets its first piece the same way. This comes before any `<video>` is drawn.
- A file that does not open, or opens with no picture (`videoWidth` 0: HEVC, ProRes), says so and offers Open with the default program. Nothing is converted.

### 3. Hover plays the video itself

- The tile under the pointer plays the same file muted in a `<video>`, from a little way in, for a few seconds in a loop. No clips to make, and no cache.
- The rules are those of [0068](0068-animated-previews-in-the-grid.md): after 300 ms, one tile at a time, the still underneath until it plays, never with reduced motion.
- **A switch of its own**, "Play videos in the grid", as a video costs more to read and decode than a small WebP.
- A file the engine cannot show keeps its still. Frames made by ffmpeg for those are a later choice.

## Alternatives considered

- **ffmpeg in the installer**: works at once and offline, but every copy of the app then has its size and its decoders.
- **A small build of our own from the start**: a smaller download, for a build script to maintain.
- **ffmpeg's libraries in the worker**: quicker for many frames of one video, but a C shim with seeking and a decode loop to write, and a bad video restarts the worker. To look at again if videos are tagged by many frames.
- **Media Foundation directly**: more control over the frame, much more code, for the codecs Windows' thumbnails already use.
- **The web view draws the frame**: nothing for AVI, WMV, MPG, TS, HEVC and ProRes, and it ties background work to an open window.
- **Clips made ahead for hover**, as for GIF: a decoder, a cache and minutes of work, where the engine can play the file.

## Consequences

- On another system the thumbnails start from ffmpeg alone, until its own way is written.
- HEVC, common from phones, has neither thumbnail nor picture on this machine without a codec; the video pack gives it the thumbnail, not the playing.

## To check before building

- Pieces, seeking and memory in the built app's WebView2 with a file of several GB.
- HEVC in the app's window: the test ran without one, where hardware decoding may be missing.
- Whether Windows' thumbnails answer for files on a slow or sleeping drive within the time limit.
