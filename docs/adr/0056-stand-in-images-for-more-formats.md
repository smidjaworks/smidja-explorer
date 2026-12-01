# 0056: Stand-in images for more formats, one adapter per format

Status: Accepted in principle (the owner asked for the capability on 2026-12-01; the design waits on a research spike)

## Context

The scanner already counts PSD and camera raw files as images (`internal/index/scanner.go`), but only JPEG, PNG, GIF, WebP, AVIF, TIFF and SVG get a thumbnail (`internal/app/thumbs.go`). The libvips `web` build reads no PSD, no raw and no HEIC. The owner wants thumbnails for Clip Studio Paint (`.clip`), PSD and camera raw files including DNG, through an extensible design with one registered adapter per format. HEIC is not wanted now.

## Decision

**An adapter turns a file of its format into a stand-in image that the worker can already decode** (JPEG or PNG bytes), usually the preview the format embeds. Everything after it works unchanged on the stand-in: the thumbnail, the viewer's preview, the probe's size, the perceptual hash, the taggers, the embeddings and the colour palette ([0057](0057-colour-palette-and-search-by-colour.md)).

- **Registry in Go**, keyed by extension, in one package. An adapter is a small Go type: its extensions and a function from a file to a stand-in and what it knows (width, height, the source of the preview). Code that would be repeated per format is written once.
- **Go first.** Reading an embedded preview is parsing a container (PSD's image resources, a raw file's TIFF/EXIF structure, `.clip`'s internal database), so adapters are Go. A format that needs a real decoder goes to the worker only if no embedded preview is usable.
- **The order:** PSD, `.clip`, camera raw (CR2, CR3, NEF, ARW, DNG, ORF, RW2 and the others the scanner counts).
- **Files that failed before** are retried once when an adapter for their extension appears: the adapter's version is part of what a failure records.
- **The stand-in's source is stored** so the viewer can say "embedded preview" when it shows one, and a better adapter later can redo the file.

**First a research spike**, written up before any code: for each format, whether a preview is embedded, its usual size, how to read it, and the licence of any library needed (MIT code ships it; GPL never; LGPL only as a separate library). The registry's shape above is checked against what the spike finds.

## Alternatives considered

- A full decoder per format in the worker: heavier, licences harder, and the previews are enough for a reference library.
- Thumbnails only, other features left out: a stand-in costs nothing more and makes the files searchable and taggable.
- HEIC now: it needs libheif and libde265 (LGPL) and raises patent questions; left out until the owner needs it.

## Consequences

- A file whose embedded preview is small gets a small thumbnail and lower-quality tags. The spike measures how small.
- `.clip` joins the scanner's image kinds.
- The viewer shows the stand-in, not the layers or the raw data.
