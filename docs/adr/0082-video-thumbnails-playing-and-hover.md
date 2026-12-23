# 0082: Video: thumbnails, playing and hover

Status: Accepted (the owner asked for the capability on 2026-12-16 and chose ffmpeg alone and where it comes from, §1, the preview of four moments, §3, and Video as a medium, §4). Boards 253 to 256; the design in [video-implementation.md](../design/video-implementation.md). The subtitles of a video are a file group, [0083](0083-file-groups.md).

Diagram: [thumbnails, hover and playing](../diagrams/video.svg).

## Context

Known by its extension alone, a video would have no thumbnail, no length and a plain tile. The owner wants thumbnails, a preview on hover as an option, and to watch a video with its subtitles.

Checked on 2026-12-16 on the owner's Windows 11, with 14 generated files of 20 seconds whose first second is black. Functions only, no timings; another machine's codecs may differ. The web engine was tested in Edge without a window; the app's WebView2 behaves the same (a 3.7 GB MP4 of 44 minutes opened, sought and played, the app at about 120 MB; WebM played; HEVC and AVI gave the offer of the default program).

| File | ffmpeg's frame | Web engine |
|---|---|---|
| MP4 and MOV, H.264 | yes | plays |
| MP4, AV1 | yes | plays |
| MKV, H.264 | yes | plays |
| WebM, VP9 | yes | plays |
| MP4 and MKV, HEVC | yes | sound only, no picture |
| MOV, ProRes | yes | sound only, no picture |
| TS (H.264), AVI (MPEG-4), WMV, MPG (MPEG-2) | yes | does not open |
| FLV, H.264 | yes | does not open |

- ffmpeg 8.0.1 (the owner's, a GPL build) gave a frame at second 2 of all 14, and `ffprobe` the length and frame size of each. BtbN's LGPL build (n8.1) did the same, the previews of §3 too. Upright, very short, odd-named and cover-carrying videos gave a frame; one cut short, one of sound alone and a file that is no video failed with an error. Windows' own thumbnails did 10 of the 14: not HEVC, ProRes or FLV.
- Where the engine played a file, it also went to second 15 and on from there when each reply held at most 256 KB. It asks for `bytes=0-`, so a server that answers in full sends the whole file. A WebVTT subtitle showed.
- Wails on Windows keeps a whole reply in memory (`responsewriter_windows.go`), and `serveFile` uses `http.ServeFile`. Answered as other files are, a 4 GB video would be read into memory for that first request.
- An LGPL build of ffmpeg is a download of about 78 MB (shared) or 170 MB (static), BtbN's builds.

## Decision

### 1. The thumbnail comes from ffmpeg

**ffmpeg alone, nothing of one system's** (the owner, 2026-12-16: "we don't want to tie ourselves to Windows"): the same code and the same pictures on every system.

1. The app's video pack when it was fetched, else the `ffmpeg` and `ffprobe` on `PATH` (`Programs.FindProgram`).
2. With neither, videos keep their plain tile, which says why and where to get the video pack.

`ffprobe` gives the length, the frame size and the rotation; `ffmpeg` writes one frame as a JPEG, from about a tenth of the way in, so it is not a black first one.

**The video pack** (the owner's choice, 2026-12-16) is a ready-made LGPL build of ffmpeg, BtbN's shared one, as an optional download in the app. It is not in the installer.

- Fetched only when the owner asks, by the model manager as llama-server is: pinned by version, size and SHA-256. Only the programs `ffmpeg` and `ffprobe`, the libraries they need and the licence are kept.
- **Straight from BtbN's releases on GitHub** (the owner, 2026-12-16), no copy of our own; the repository is `FFmpeg-Builds/FFmpeg-Builds` since November 2026. The pin names the last build of a month, which is kept for two years; a daily one goes after 14. So a release of the app moves the pin within that time. It gets its rows in `THIRD-PARTY-NOTICES.md` and `docs/build.md`.
- **A release that moves the pin offers an update of the one downloaded** (`VideoDownload.Update`), by the version's numbers, so an older app offers none. It is fetched only when the owner presses Update and agrees, beside the old one, which goes on serving; once the new one is checked and ready, no video is read with the old one any more and it is removed as Remove does it (`retireVideoPacks`; also at the next start, when the app closed in between). Cancel gives up the new one alone.
- 78 MB to download, about 161 MB on disk (n8.1.3 of 30 November 2026, `win64-lgpl-shared`).
- Always run as a separate program, never linked into the worker.
- **The patent question was read, and the download stays** (the owner, 2026-12-17). The LGPL covers copyright, not the patents on H.264 and HEVC. The app is free and MIT, ffmpeg is not bundled, and it comes from BtbN only when the owner asks, so the app's publisher does not distribute the decoders. No source read speaks of an app that only starts such a download, so this is a risk taken, not a question settled. It is read again before ffmpeg is ever bundled or the app charged for.
- A smaller build of our own can take its place later; only the download changes.

- **In a process of its own.** Codecs reading an untrusted file can crash or hang. Each runs as a short-lived process through `Programs.StartInJob`, with a memory cap and a time limit, never in the app's process.
- **The frame becomes a stand-in** ([0056](0056-stand-in-images-for-more-formats.md)), so the thumbnail needs no new path. `standin.Adapter` reads bytes through an `io.ReaderAt`; this source needs the path, so it is a second kind of source in `formats`, as an extension's pictures are. The number of our own recipe is in the thumbnail's version, not ffmpeg's, so a new ffmpeg does not make them all again. Once ffmpeg is there, the videos without a thumbnail are tried again.
- **What the stand-ins' probe does that a video must not**: read the whole file for its MD5 (the hasher does that, up to 1 GiB), and keep the frame's hash, which would put videos among the duplicates and look-alikes.
- **ffmpeg's frame goes to a file, not its output**: `StartInJob` joins the output and the messages in one stream. A file name is given as `file:…` and only the file protocol is allowed, so a video cannot have it read elsewhere.
- **The kind stays video**: the probe never turns a video into an image.
- **The length** goes in `files.duration_ms`. `File.Animated` asks for an image as well, so a video with a length is not taken for an animated one.
- **The models do not read the frame at first.** One frame says little about a video, and the lists of what to describe use the same `Drawn()`. Tags by several frames stay a later decision ([0015](0015-extractors-and-describers.md)).
- Existing videos are done in the background with the thumbnails' backlog, the one on screen first.

### 2. The viewer plays with the web engine

- A `<video>` on `/file/<id>`, with the design system's own controls (`PlayerBar`, board 256). No ffmpeg is needed for it. Nothing plays by itself; a video pauses when it is left or the window is hidden; its place is kept while the window is open, so it is forgotten when the app closes or has been in the tray for five minutes, and the level of the sound for good.
- A double click on a video opens the viewer, as on a picture; the owner's usual player is Open with the default program in the file's menu.
- **`/file/` answers a video in pieces**: a range is cut to 4 MB and answered 206 with its true `Content-Range`; a video asked for without a range gets its first piece the same way.
- A file that does not open, or opens with no picture (`videoWidth` 0: HEVC, ProRes), says so and offers Open with the default program. Nothing is converted.

### 3. Hover plays a short preview

The owner's idea, 2026-12-16: make a short preview and play it on hover.

- **ffmpeg makes an animated WebP** of the normal thumbnail size, without sound, when the pointer first rests on the tile. It is served by `/anim/<id>` and kept in the animation cache (256 MB, least recently used out), so the tile, the route and the cache are those of [0068](0068-animated-previews-in-the-grid.md). A `<video>` is not needed, and every format that gets a thumbnail gets a preview.
- **What it shows**: four moments across the video, a second each, at 12 frames a second; a video of a few seconds plays from its start. In a video longer than a minute a moment starts at the keyframe before it, which is several times quicker; in a shorter one at its exact second, as several could share a keyframe. The frames are capped, and so are the bytes, as 0068 caps them.
- The rules are 0068's: after 300 ms, one tile at a time, the still until the preview is there, never with reduced motion. A pointer that leaves stops the making.
- **A switch of its own**, "Play videos in the grid".
- Checked on the 14 files: all gave a preview, about 140 KB each (the moments) or 100 KB (3 seconds in one piece). They are drawn test pictures. Five real videos of the owner's gave 81 to 438 KB in 0.4 to 2.2 seconds, each moment starting at the keyframe before it; at the exact second it took up to 10.5 ([the plan](../design/video-implementation.md#5-the-preview-on-hover)). The TS file gave twice the frames asked for, hence the cap.

### 4. Video is a medium of its own

The owner, 2026-12-16: "video is a separate kind of medium".

- **A fifth group of the sidebar's Medium**, Video, beside Photo, Art, AI-generated and Screenshot, and `medium:video` in the search.
- **Decided by the kind of file, not by a tag**: its files are those of kind `video`. So it is certain, never a suggestion, never in Review, and not among the media the classifier weighs (0047). It cannot be given to a picture, and a video takes no other medium.
- The models leave videos alone: no tags suggested, descriptions, Find similar, colours or look-alikes. Tags by hand work as on any file.

## Alternatives considered

- **ffmpeg in the installer**: works at once and offline, but every copy of the app then has its size and its decoders.
- **A small build of our own from the start**: a smaller download, for a build script to maintain.
- **ffmpeg's libraries in the worker**: quicker for many frames of one video, but a C shim with seeking and a decode loop to write, and a bad video restarts the worker. To look at again if videos are tagged by many frames.
- **Windows' own thumbnails, or Media Foundation**: nothing to fetch on Windows, but a second way to keep for one system alone, and fewer formats.
- **The web view draws the frame**: nothing for AVI, WMV, MPG, TS, HEVC and ProRes, and it ties background work to an open window.
- **Hover plays the file itself** in a `<video>`: nothing to make, but not HEVC, AVI, WMV and the others the web engine does not show, and it reads a large file on each hover.
- **Previews made ahead for every video**: long background work for tiles nobody points at.

## Consequences

- Without ffmpeg there is no video thumbnail at all, so for most people the video pack is what gives them, and its patent question matters more.
- Another system needs its `StartInJob` written, and a pack of its own in the catalogue; nothing else here is one system's.
- HEVC, common from phones, gets a thumbnail but did not show a picture in the web engine.

## To check

- The time limit for files on a slow or sleeping drive.
