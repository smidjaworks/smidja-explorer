# 0056: Stand-in images for more formats, one adapter per format

Status: Accepted in principle (the owner asked for the capability on 2026-12-01; the research spike is written up in [phase4e-spike.md](../phase4e-spike.md), and the design below follows it until the owner agrees it)

## Context

The scanner already counts PSD and camera raw files as images (`internal/index/scanner.go`), but only JPEG, PNG, GIF, WebP, AVIF, TIFF and SVG get a thumbnail (`internal/app/thumbs.go`). The libvips `web` build reads no PSD, no raw and no HEIC. The owner wants thumbnails for Clip Studio Paint (`.clip`), PSD and camera raw files including DNG, through an extensible design with one registered adapter per format. HEIC is not wanted now.

## Decision

**An adapter turns a file of its format into a stand-in image that the worker can already decode** (JPEG or PNG bytes), usually the preview the format embeds. Everything after it works unchanged on the stand-in: the thumbnail, the viewer's preview, the probe's size, the perceptual hash, the taggers, the embeddings and the colour palette ([0057](0057-colour-palette-and-search-by-colour.md)).

- **Registry in Go**, keyed by extension, in `internal/standin` (pure Go, no OS checks). An adapter is a small Go type: its name, extensions, version and a function from a file (`io.ReaderAt` and size) to a stand-in and what it knows (the original's width and height, the source and size of the preview). Code that would be repeated per format is written once: the TIFF walker of the raw formats, the JPEG marker splice, the sampler and the encoders.
- **What each adapter reads** ([spike](../phase4e-spike.md)): PSD and PSB, the merged composite decoded row by row and sampled to the preview size, or the 160-pixel thumbnail resource when the composite is not real (`hasRealMergedData` 0); `.clip`, the `CanvasPreview` PNG of the file's SQLite chunk, opened in memory with the SQLite driver the app already has; camera raw, the largest baseline JPEG in the TIFF IFDs (CR2, NEF, ARW, DNG and the other TIFF-based makes), CR3's full-size track or `PRVW` box, RAF's header JPEG. No new library; libvips stays the `web` build (its `all` build includes poppler, GPL).
- **The stand-in reaches the worker as a file** in the data folder (`standins\`), kept a minute after its last use and removed at shutdown and start, through the thumbnail and probe, the viewer's preview and the extractor of the taggers and embedders. The probe keeps the original's MD5 (computed in Go), the adapter's width, height and name; the grey image and hash come from the stand-in. The raw file's orientation and an Adobe RGB profile, when EXIF says so, are written into the stand-in.
- **Go first.** Reading an embedded preview is parsing a container (PSD's image resources, a raw file's TIFF/EXIF structure, `.clip`'s internal database), so adapters are Go. A format that needs a real decoder goes to the worker only if no embedded preview is usable.
- **The order:** PSD, `.clip`, camera raw (CR2, CR3, NEF, ARW, DNG, ORF, RW2 and the others the scanner counts).
- **Files that failed before** are retried once per adapter version: the app records, per extension, the adapter version it last swept for; a newer one puts the extension's failed thumbnail and describe jobs back, makes the missing thumbnail jobs, and drops describe evidence made before the stand-in (the worker's libvips read some TIFF-based raws as their tiny IFD0 thumbnail).
- **The stand-in's source is stored** so the viewer can say "embedded preview" when it shows one, and a better adapter later can redo the file.

**The research spike came first** ([phase4e-spike.md](../phase4e-spike.md)): for each format, whether a preview is embedded, its usual size, how to read it, and the licence of any library needed (MIT code ships it; GPL never; LGPL only as a separate library). The work goes registry and plumbing first, then PSD, `.clip` and camera raw.

## Alternatives considered

- A full decoder per format in the worker: heavier, licences harder, and the previews are enough for a reference library.
- Thumbnails only, other features left out: a stand-in costs nothing more and makes the files searchable and taggable.
- HEIC now: it needs libheif and libde265 (LGPL) and raises patent questions; left out until the owner needs it.

## Consequences

- A file whose embedded preview is small gets a small thumbnail and lower-quality tags: 160 pixels for a PSD saved without maximum compatibility, 256 to 570 for some DNGs and older raws, about 1600 for Sony and CR3's `PRVW`, full size for recent Canon and Nikon files.
- The adapters parse untrusted files in the app's process, not in the worker: every offset and length is checked, loops and depth are bounded, a panic is caught per file, and each reader is fuzzed.
- `.clip`, `.psb`, `.raf` and the other raw extensions an adapter reads join the scanner's image kinds.
- The viewer shows the stand-in, not the layers or the raw data.
