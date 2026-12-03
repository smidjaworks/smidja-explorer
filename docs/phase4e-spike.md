# Phase 4e spike: stand-in images for PSD, Clip Studio Paint and camera raw

The research spike of [ADR 0056](adr/0056-stand-in-images-for-more-formats.md), written up on 2026-12-02 before any code: for PSD (and PSB), Clip Studio Paint `.clip` and camera raw (CR2, CR3, NEF, ARW, RAF, DNG), where the embedded picture is, how large it is, how it is read, what libvips can do, and the licences. Functional checks only, on public sample files and files made for the spike: nothing here is a timing ([ADR 0039](adr/0039-measuring-performance-on-request.md)); costs are described, not measured.

The spike's Go programs stayed in a scratch folder and are not in git; section 11 says where.

## 1. In short

| Format             | The stand-in                                                                                                                                             | Read by                                                            | New dependency |
|--------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------|----------------|
| PSD, PSB           | The merged composite (image data section), decoded in Go and sampled down to `PreviewSize`; the 160-pixel thumbnail resource when the composite is blank | About 400 lines of Go                                              | None           |
| `.clip`            | The `CanvasPreview` PNG inside the file's SQLite database                                                                                                | About 120 lines of Go and `modernc.org/sqlite`, already in the app | None           |
| CR2, NEF, ARW, DNG | The largest baseline JPEG among the TIFF IFDs (IFD0, SubIFDs, Nikon's maker note)                                                                        | About 300 lines of Go, one TIFF walker for all                     | None           |
| CR3                | The full-size JPEG of track 1, else the `PRVW` JPEG (1620×1080)                                                                                          | About 120 lines of Go over the ISO box tree                        | None           |
| RAF                | The JPEG named by the header at bytes 84 and 88                                                                                                          | About 30 lines                                                     | None           |

Every adapter is pure Go over an `io.ReaderAt`, with no decoder in the worker and no new library. libvips stays the `web` build. Every raw and `.clip` sample, and every PSD composite the spike decoded, gave a stand-in that the worker's libvips opens (section 2).

## 2. What the worker reads today

The worker's libvips is the `web` build of `build-win64-mxe` 8.18.7 (`deps.lock.json`). `vips -l foreign` lists jpeg, png, webp, gif, tiff, heif (AVIF only), svg, uhdr, csv, matrix, vips and `rawload`, which loads raw pixel arrays, not camera raw. There is no `magickload`, `dcrawload` (LibRaw, added in libvips 8.17), `openslideload` or `pdfload`.

`vipsheader` from that build, on the samples:

| File                                           | libvips' answer                                                                                                     |
|------------------------------------------------|---------------------------------------------------------------------------------------------------------------------|
| PSD, `.clip`, CR3, ARW, RAF                    | "is not a known file format"                                                                                        |
| NEF (Nikon D3200)                              | 160×120 RGB: `tiffload` takes IFD0, the tiny thumbnail                                                              |
| DNG (Adobe converter, 5D Mark III)             | 256×171: IFD0's thumbnail, with warnings                                                                            |
| DNG (iPhone 12 Pro)                            | 4032×3024: IFD0 there is the preview JPEG                                                                           |
| CR2 (EOS 450D)                                 | 2256×1504 with **4 bands**, after "Photometric tag is missing, assuming data is YCbCr": a misreading of IFD0's JPEG |
| Every stand-in the spike extracted (JPEG, PNG) | Opened at its full size by `jpegload`, `pngload` or `uhdrload` (the iPhone preview carries a gain map)              |

**A latent fault found on the way.** `thumbFormats` (`internal/app/thumbs.go`) keeps thumbnails to the formats the worker reads, but the describe jobs do not: `DescribeDue` picks every file of kind image, and `imageExtractor` hands the original's path to the worker. A NEF or DNG whose IFD0 is a thumbnail is then embedded and tagged from a 160 or 256-pixel picture, a CR2 from a misread one, and the evidence is stored, so `DescribeDue` never offers the file again. PSD, CR3, ARW and RAF fail as `unsupported`. The adapters' first change must send these formats through the stand-in and redo the describe evidence and vectors of the files of the adapters' extensions once (section 9). Until then, the describe jobs are kept to `thumbFormats` as the thumbnails are (`DescribeScan.Exts`, from `probedExts`); evidence already stored for the other formats stays until that one-time drop.

**libvips with more loaders is no answer.** The `all` build adds ImageMagick (Apache-2.0-style licence, reads PSD's composite), LibRaw 0.22.3 (LGPL-2.1 or CDDL-1.0) and OpenSlide (LGPL-2.1), but also **poppler (GPL-2.0)**, so it cannot ship with the app. A build of our own with LibRaw and without poppler would be possible in licence (LGPL in the separate libvips DLL), but it means keeping an MXE build, and LibRaw decodes the sensor data when the embedded JPEG would do; it also knows nothing of `.clip`. Not recommended.

## 3. PSD and PSB

**Where the picture is.** After the 26-byte header, the colour mode data and the image resources, and the layer and mask section, a PSD ends with the image data section: the merged composite of the whole document, planar (all rows of channel 1, then channel 2, ...), raw or PackBits RLE (with a table of row lengths: 2 bytes each in PSD, 4 in PSB), in the document's depth (1, 8, 16 or 32 bits) and colour mode (bitmap, grey, indexed, RGB, CMYK, multichannel, duotone, Lab). PSB is the same with version 2, an 8-byte length for the layer section, and 4-byte RLE counts.

**How reliably it is real.** The resource `0x0421` (version info) carries `hasRealMergedData`. With "Maximize PSD and PSB file compatibility" off, Photoshop writes the flag 0 and a composite that is not the picture; the thumbnail resource `0x040C` (JPEG, 160 pixels on the long side) is still written unless the owner turned image previews off in Photoshop. Files from other programs (GIMP, psd-tools) have no version info; their composite is real.

**Checked** on 17 files from psd-tools' test set (MIT), written by Photoshop, GIMP and psd-tools, and on files the spike wrote (an RLE PSD with the flag 1, one with the flag 0 and a white composite, a 6000×4000 PSB):

- The header, resources and image data section are found in every file, PSD and PSB.
- 8-bit RGB, RGBA and grey composites decode in Go to the right picture (the `artboard.psd` composite reads "First Artboard"; the 6000×4000 PSB sampled to 2048×1365), and libvips opens the PNG written from them.
- `hasRealMergedData`: 1 in the 13 files that have version info, 0 in the spike's own file. Four files have none (GIMP's and three likely not from Photoshop); their composites are real. **No Photoshop file saved without maximum compatibility was available**, so what Photoshop puts in the blank composite is from the specification, not seen.
- The thumbnail resource is a JPEG of at most 160 pixels in the same 13 files, absent in the four.
- An ICC profile (`0x040F`) is in 13 of 17 files: sRGB-sized profiles of 3,144 bytes, grey ones of 432, a 557,168-byte CMYK one.
- Not decoded by the spike: 16 and 32 bits, CMYK, Lab, indexed, bitmap (their headers and thumbnails were read).

**How to read it in Go.** A reader of our own, row by row: read the RLE table, then for each output row the rows of each channel it needs, sampled down with a box filter to `PreviewSize` (2560) on the long side, so a 30,000-pixel PSB costs a few rows of memory, never the whole picture. Modes: RGB and grey at 8 and 16 bits; 32-bit float clamped (a tone map is later); CMYK by the naive formula unless the embedded profile is applied (no colour management in Go; a CMYK file's colours will be approximate, as is the thumbnail in most file browsers); indexed through its palette; bitmap; Lab by the CIE formulas; zip-compressed composites (modes 2 and 3) with `compress/zlib`. About 400 lines with tests. The stand-in is PNG when the document has transparency, JPEG at quality 90 otherwise, written with Go's encoders.

[`github.com/oov/psd`](https://github.com/oov/psd) (MIT, 160 stars, pushed 2026-08) reads PSD and PSB, RLE and zip, bitmap, grey, indexed, RGB and 8/16-bit CMYK, but not Lab, duotone or multichannel, decodes the composite whole into an `image.Image`, and calls itself "still in development". A 10,000×10,000 16-bit RGBA document would be 800 MB in memory. Not recommended; it is a good reference.

**Cost.** Reading the composite reads most of the file (the layers are skipped by their length); decoding RLE is a byte loop. More than a raw file's JPEG, less than a decode in libvips. With the flag 0, only the thumbnail resource is read.

## 4. Clip Studio Paint

**Where the picture is.** A `.clip` file is a chunk container: `CSFCHUNK`, the file size (8 bytes, big-endian), the offset of the first chunk (24), then chunks of `CHNK`, a 4-letter type and an 8-byte length: `Head`, many `Exta` (the layers' pixel blocks), one `SQLi` and `Foot`. `SQLi` is a whole SQLite database. Its table `CanvasPreview` (`MainId`, `CanvasId`, `ImageType`, `ImageWidth`, `ImageHeight`, `ImageData`) holds the preview as PNG; `Canvas` has the canvas size, resolution and colour profiles; `LayerThumbnail` the layers' thumbnails.

**Checked** on the one public sample found, `test_export_all_features.clip` from [dobrokot/clip_to_psd](https://github.com/dobrokot/clip_to_psd) (MIT), 3.2 MB:

- The chunk walk finds 1 `Head`, 333 `Exta`, 1 `SQLi` of 1,126,400 bytes near the end, and 1 `Foot`, reading only the chunk headers.
- The `SQLi` bytes open in memory through `modernc.org/sqlite`'s `Deserialize` (on a `database/sql` connection's `Raw`), read only; no file is written.
- `CanvasPreview` has one row: a 928×647 RGBA PNG, the same size as the canvas, decodable by Go and by libvips, and it shows the whole composited canvas, text and filter layers included.

**Not verified**, for want of samples: whether a large canvas (an A4 page at 600 dpi) gets a preview capped below the canvas size; whether a file can lack the row (other readers, such as `clip2preview`, pick "the largest row" and know a "no usable preview row" error, and also accept JPEG and WebP blobs); old versions of the format; `.cmc` multi-page projects. The adapter takes the largest row, detects the image by its bytes, and records the preview's size against the canvas's, so the first real files show how small the previews are.

**How to read it in Go.** The chunk walk (about 40 lines) and one query (about 60), with the SQLite driver the app already has. The database is opened outside `internal/sqlitedb`, deliberately: it is a file of the owner's, read once in memory, never migrated or written, so the rule "every database file is opened through `internal/sqlitedb`" (which is about the app's own three) needs a line naming this exception. The `SQLi` chunk is held in memory: 1 MB here; it holds metadata and previews, not the layers' pixels, so it should stay small, and the adapter refuses one above a limit (say 64 MB).

## 5. Camera raw

Samples from [raw.pixls.us](https://raw.pixls.us/) (CC0), one per make; every JPEG found was read by Go's `image/jpeg` for its size and frame type:

| File                                   | Previews found                                                                                                                                                              | Largest            | Orientation                        | Colour                                                                                    |
|----------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------|------------------------------------|-------------------------------------------------------------------------------------------|
| CR2, EOS 450D (2008)                   | IFD0: JPEG 2256×1504; IFD1: 160×120; IFD2: uncompressed RGB 539×356; IFD3 is the raw data (lossless JPEG, SOF3, which `image/jpeg` refuses: the filter that tells it apart) | 2256×1504, 0.96 MB | IFD0: 1; none in the JPEG          | EXIF ColorSpace 65535 (uncalibrated), file name `_MG_`: Adobe RGB, no profile in the JPEG |
| CR3, EOS M50 (2018)                    | `THMB` in Canon's `uuid` box in `moov`: 160×120; `PRVW` `uuid` box: 1620×1080; track 1's one sample: 6000×4000                                                              | 6000×4000, 1.7 MB  | `CMT1` (IFD0): 1; none in the JPEG | ColorSpace 1 (sRGB)                                                                       |
| NEF, D3200 (2012)                      | IFD0: uncompressed RGB 160×120; SubIFD 0: JPEG 6016×4000; SubIFD 2: 1632×1080; the maker note's PreviewIFD: 570×375                                                         | 6016×4000, 2.3 MB  | IFD0: 1; none in the JPEG          | none recorded                                                                             |
| ARW, a6000 (2014)                      | IFD0: JPEG 1616×1080; IFD1: 160×120                                                                                                                                         | 1616×1080, 1.1 MB  | IFD0 and IFD1: 1; none in the JPEG | ColorSpace 1                                                                              |
| RAF, X-T1 (2014)                       | The header's JPEG: 1920×1280                                                                                                                                                | 1920×1280, 0.87 MB | 1, in the JPEG's own EXIF          | none in the JPEG                                                                          |
| DNG, Adobe DNG Converter (5D Mark III) | IFD0: JPEG 256×171; SubIFD 1: 1024×683; SubIFD 2: 5760×3840 (the converter's "full size" preview option)                                                                    | 5760×3840, 1.2 MB  | IFD0: 1                            | `PreviewColorSpace` 2 (sRGB) on each                                                      |
| DNG, iPhone 12 Pro                     | IFD0: JPEG 4032×3024                                                                                                                                                        | 4032×3024, 5.4 MB  | IFD0: **6**, and 6 in the JPEG     | Display P3 profile (548 bytes) in the JPEG, and a gain map                                |

**How reliably a preview is there.** In every sample, and by design: cameras write a JPEG preview so that their own screen and other programs can show the file. Its size varies by make and age: full size in recent Canon and Nikon files, about 1600×1080 in Sony's and in CR3's `PRVW`, 1920 pixels in Fujifilm's, and for DNG whatever the writer chose (Adobe's converter offers none, medium (1024) or full size; a DNG may hold only a 256-pixel one). A file whose largest preview is under 1024 pixels gets the stand-in anyway, and its source and size are recorded (section 8).

**How to read it in Go.** One TIFF walker serves CR2, NEF, ARW, DNG and the other TIFF-based makes the scanner counts (ORF, RW2, PEF; RW2 and ORF have their own header magic): IFD chains, SubIFDs (`0x14A`), the EXIF IFD (`0x8769`) and Nikon's maker note (its own TIFF after `Nikon\0`). A candidate is an IFD with `JPEGInterchangeFormat` or a single JPEG strip; the largest one whose frame is baseline or progressive wins. The spike's walker is 300 lines with the reporting; CR3's box walk 120; RAF's header 30. Every offset and length is checked against the file's size, and a loop or depth limit stops a crafted file.

The libraries: [`evanoberholster/imagemeta`](https://github.com/evanoberholster/imagemeta) (MIT, pushed 2026-09) reads raw metadata and has `PreviewCR3`, but no preview API for the other formats, no release and no stated API stability; [`rwcarlsen/goexif`](https://github.com/rwcarlsen/goexif) (BSD-2-Clause) last changed in 2022 and reads one IFD chain; [`dsoprea/go-exif`](https://github.com/dsoprea/go-exif) (MIT) last changed in 2024; [`abema/go-mp4`](https://github.com/abema/go-mp4) and [`Eyevinn/mp4ff`](https://github.com/Eyevinn/mp4ff) (MIT, active) parse ISO boxes but know nothing of Canon's. None covers the job, and the hand-written readers are small. Written by hand; `imagemeta` is a reference for the makes the samples do not cover.

**Cost.** Reading a preview is a few small reads of the IFDs and one read of 0.2 to 5 MB. The file's MD5 (section 8) reads the whole file, 15 to 35 MB here, which dominates.

## 6. Orientation, colour, and no preview

**Orientation.** A raw file's orientation is in its IFD0 (in CR3, in `CMT1`), and its previews are stored unrotated. Only the RAF and iPhone previews carry an EXIF block of their own. The adapter therefore puts the raw's orientation into the stand-in: a minimal EXIF segment (`APP1`, one `Orientation` entry, 40 bytes) inserted after the JPEG's start, replacing any EXIF block it had. Checked: the a6000's 1616×1080 preview with orientation 6 inserted gives a 267×400 thumbnail from `vipsthumbnail`, without it 400×267; the worker's thumbnail applies the tag the same way. DNG's specification says previews follow IFD0's orientation; the iPhone sample agrees (6 in both). PSD and `.clip` have no orientation.

**Colour.** The worker turns an embedded profile into sRGB, and treats a picture without one as sRGB.

- The iPhone preview's Display P3 profile is converted; nothing to do.
- A camera set to Adobe RGB writes previews in Adobe RGB **without a profile** (the 450D sample: ColorSpace 65535, `_MG_` name), so they would look dull. The adapter adds an Adobe RGB profile to the stand-in when EXIF says ColorSpace 65535 or InteropIndex `R03`, or DNG's `PreviewColorSpace` says 3 (Adobe RGB); a ProPhoto profile likewise for `PreviewColorSpace` 4. Compatible profiles under CC0 are in [saucecontrol/Compact-ICC-Profiles](https://github.com/saucecontrol/Compact-ICC-Profiles) (`AdobeCompat-v2.icc`, 374 bytes, and a ProPhoto one); Adobe's own profile has a licence of its own and is not needed. Not checked on a sample with a profile attached.
- PSD: the stand-in carries the document's profile (`0x040F`) when it is RGB or grey, and libvips converts. CMYK and Lab are converted in Go (section 3) and the stand-in is sRGB.
- `.clip`: the preview PNG has no profile in the sample; treated as sRGB. `Canvas` has columns for source and display profiles, empty in the sample.

**No preview.** When an adapter finds nothing usable (a DNG with only raw data, a PSD with a blank composite and no thumbnail, a `.clip` without a preview row), it fails with its own code, `no_preview` (built: [0056](adr/0056-stand-in-images-for-more-formats.md), board 81), and the file is shown as today: the plain tile with the system's icon, failed in the Queue with the reason "No embedded preview". No decoder is added to make one.

## 7. Dependencies and licences

| Candidate                                                          | Licence                                          | Verdict                                                                       |
|--------------------------------------------------------------------|--------------------------------------------------|-------------------------------------------------------------------------------|
| Hand-written PSD, `.clip`, TIFF, CR3 and RAF readers               | MIT (ours)                                       | **Use**                                                                       |
| `modernc.org/sqlite` (for `.clip`)                                 | BSD-3-Clause, already shipped                    | **Use**, no new dependency                                                    |
| Compact ICC profile `AdobeCompat-v2.icc`                           | CC0-1.0                                          | Use, embedded as bytes; a row in `THIRD-PARTY-NOTICES.md` and `docs/build.md` |
| `github.com/oov/psd`                                               | MIT                                              | Not used: decodes whole, no Lab                                               |
| `evanoberholster/imagemeta`, `rwcarlsen/goexif`, `dsoprea/go-exif` | MIT, BSD-2, MIT                                  | Not used: no preview API for most makes, or unmaintained                      |
| libvips `all` build                                                | Includes poppler (GPL-2.0)                       | **No**                                                                        |
| libvips with LibRaw, built by us                                   | LibRaw LGPL-2.1 or CDDL-1.0, in the separate DLL | Allowed, not needed                                                           |
| ImageMagick                                                        | ImageMagick licence (Apache-2.0-style)           | Not needed                                                                    |

## 8. The proposed design

### The registry: `internal/standin`

A new package, pure Go, standard library only (plus the SQLite driver for `.clip`): it reads bytes and checks no OS, so it is not `internal/platform`. One interface, since each format is an implementation of it:

```go
// Adapter turns a file of its format into a picture the worker decodes.
type Adapter interface {
	Name() string         // "psd", "clip", "raw": the probe's Format
	Extensions() []string // ".psd", ".psb"
	Version() int         // raised when it would read a file differently
	Extract(ctx context.Context, r io.ReaderAt, size int64) (Picture, error)
}

// Picture is a stand-in and what the adapter knows of the original.
type Picture struct {
	Data          []byte // JPEG or PNG
	Width, Height int    // of the original: the canvas, the camera's image
	Source        Source // "composite", "thumbnail", "canvas-preview", "embedded-jpeg"
	PreviewWidth, PreviewHeight int // of Data, to tell a small preview
}

func For(ext string) (Adapter, bool) // the registry: a map built once from a list
```

Shared code is written once: the TIFF walker (raw formats), the JPEG marker splice (orientation, profile), the box-filter sampler and the encoders. The "no preview" failure is one error value that the app maps to `no_preview`. Each adapter has golden tests on small files made by a generator in Go (the spike's PSD writer, a TIFF with a JPEG strip, a CSF container around a SQLite database made by the test), as `cmd/tinyonnx` makes the worker's: no third-party sample goes into the repository.

### How the stand-in reaches the worker

The worker reads files, never bytes ([protocol](design/protocol.md); `scratch.go` already writes a pasted image to a file for it), and a base64 stand-in of 5 MB would come close to the 8 MiB line limit. So the app writes the stand-in to a file of its own in the data folder and hands that path to the worker, through the same three doors:

- **Thumbnail and probe** (`internal/app/thumbs.go`): for an extension with an adapter, the stand-in's path goes in `ThumbnailParams.Path` instead of the original's. `thumbFormats` becomes "the worker's formats or an adapter's".
- **Viewer** (`/preview`): the same, at `PreviewSize`; the stored preview in `thumbs.db` is reused as now. `/file` is never used for these files, since the probe's `Format` is the adapter's name.
- **Taggers, embeddings, find similar** (`imageExtractor`): `View.ImagePath` is the stand-in's path, as `contracts.View` already foresees ("an extracted frame in a temp folder").

The app corrects what the worker learned from the stand-in before it is stored:

| Probe field                                 | From                                                                                                                                          |
|---------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------|
| MD5                                         | **The original's**, computed in Go in one pass over the file (the stand-in's would break exact duplicates and the match of a hash-named file) |
| Width, height                               | The adapter's: the canvas or the camera's image size, not the preview's                                                                       |
| Format                                      | The adapter's name                                                                                                                            |
| Grey 32×32, perceptual hash, colour palette | The stand-in's, unchanged                                                                                                                     |
| Metadata                                    | Empty for raw stand-ins (their JPEGs carry no EXIF); the raw's own EXIF for the metadata panel is a later step through the same TIFF walker   |

The stand-in's source and preview size are stored with the probe, so the viewer can say "embedded preview" (a board first, as the plan says) and the adapters' later versions can find the files to redo.

### Caching: none kept

Extraction is cheap for raw and `.clip` (one read of the preview), and dearer for a PSD composite, but each file needs its stand-in only a few times: its thumbnail and probe, the viewer's preview on a miss, and one pass per model, which the describe job sends back to back. So:

- The stand-in is written to `standins\` in the data folder under a name made from the file's ID, size, modification time and adapter version, and kept for a short while (a minute after its last use, at most 256 MB in all), so the thumbnail, the probe and the models of one pass extract once.
- Everything in it is removed at shutdown and at the next start, as the export's scratch is (`DropStaleScratch`). The file that removes them is added to the exclusions in `.golangci.yml` with its reason (ADR 0050 §6: the data folder's own files).
- Not in `thumbs.db`: the worker needs a path anyway, and the thumbnails and previews it makes from the stand-in are what `thumbs.db` keeps.

### Files that failed before: once per adapter version

The failures are jobs today (`thumbnail` and `describe`, state `failed`, reason the worker's code), and their PSD and raw files were never offered a thumbnail. In place of recording the adapter in each failure, the app keeps, per extension, the adapter version it last swept for (a setting in `library.db`). At start, for each extension whose registered version is newer:

1. The failed `thumbnail` and `describe` jobs of files with that extension go back to pending (`RetryFailedByExtension`, a new library method with its SQLite and memory versions, its shared test and its row in `libtest/changes.go`).
2. Thumbnail jobs are made for those files that have none, and their stored thumbnails, previews and probes are remade, since their version changes with the adapter's.
3. Their describe evidence and vectors from before the stand-in (section 2's fault) are dropped so the describe jobs run again.
4. The swept version is recorded. A file that fails again fails for good, until the next version.

### Kinds the scanner counts

`internal/index/scanner.go` counts `psd` and the raw extensions as images but not `psb`, `clip`, `raf`, `pef`, `srw`, `nrw`, `sr2`, `3fr`, `iiq` or `x3f`. Each adapter adds its extensions there in the same change. Sigma's X3F has no TIFF structure and is left out.

## 9. Recommendation and order of work

Adopt pure-Go adapters in `internal/standin`, with no worker change and no new library.

1. **The registry and the plumbing**, with the raw adapter's simplest member first (ARW or RAF) to prove it end to end: `internal/standin`, the stand-in files, the three doors, the probe's corrections, the source stored with the probe (a migration), the sweep per adapter version, and the describe jobs kept to readable formats until an adapter exists. The board for the viewer's "embedded preview" note first.
2. **PSD and PSB**: composite in RGB and grey at 8 and 16 bits, the thumbnail resource as fallback; then CMYK, Lab, indexed, bitmap and 32 bits.
3. **`.clip`**.
4. **Camera raw**: the TIFF walker (CR2, NEF, ARW, DNG, ORF, RW2, PEF), CR3, RAF; orientation and the Adobe RGB profile.

This keeps the ADR's order (PSD, `.clip`, raw) for the formats, with the plumbing first since all three need it.

Risks:

- **Small previews.** Some DNGs and older raws carry only 160 to 570-pixel previews, and PSDs saved without maximum compatibility only 160 pixels: blurry thumbnails, weaker tags and embeddings. The stored source and size let the UI say so and a later decoder redo them.
- **Untrusted parsing in the app's process.** The adapters run in Go, not in the worker that a crash may take down: every length and offset is checked, recursion and loops are bounded, allocations are capped by the file size limit the worker already uses (256 MB), and fuzz tests run over each reader. Go's panics on a bad slice are caught per file and turned into `decode_failed`.
- **A misread raw.** A make the samples did not cover may put its largest JPEG elsewhere or name a wrong size. The adapter takes only JPEGs that decode as baseline or progressive and that libvips then reads; the rest fail cleanly.
- **Colour.** CMYK and Lab PSDs without a colour engine, and Adobe RGB previews depending on the EXIF hint, will be close, not exact.
- **The `.clip` format is unpublished.** One sample was checked; CELSYS may change it. The adapter depends on one table and the chunk header only.
- **Existing evidence**: the sweep in step 1 must drop what the describe jobs stored from IFD0 thumbnails, or those files keep poor tags.

## 10. Not verified

- A Photoshop file saved without maximum compatibility (what its composite holds); PSD composites other than 8-bit RGB and grey were not decoded.
- `.clip`: large canvases, files without a preview row, JPEG or WebP previews, old versions, `.cmc` projects.
- Raw makes and models beyond the seven samples: Olympus ORF, Panasonic RW2, Pentax PEF, Samsung SRW and others; a camera set to Adobe RGB with a profile attached; previews with borders.
- That the worker gives the same answers through the app as `vipsheader` and `vipsthumbnail` gave here (same library, same build; not run through the app).
- Costs: described from the sizes read, not measured.

## 11. The scratch folder

Everything is in the session's scratch folder, `C:\Users\ppincak\AppData\Local\Temp\claude\faee27281c87b8ca\0e7d1c1a-623d-4f9b-86c6-0a5c00898a52\scratchpad\spike-4e`, which a cleanup may remove:

| Folder                                   | What                                                                                                                                                                                                                                                                                                  |
|------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `prog`                                   | The spike's Go module: `tiff.go` (the TIFF walker), `raw.go` (CR3, RAF and the report), `psd.go` (the PSD writer and reader), `clip.go` (the chunk walk and the in-memory SQLite), `orient.go` (the EXIF splice), `main.go`; scripts that list the libraries' repositories and fetch psd-tools' files |
| `samples`, `samples-psd`, `samples-clip` | The downloaded samples (raw.pixls.us, CC0; psd-tools' tests, MIT; clip_to_psd's test, MIT), kept apart and never run                                                                                                                                                                                  |
| `gen`                                    | The PSD and PSB files the spike wrote                                                                                                                                                                                                                                                                 |
| `out`, `out-psd`, `out2`                 | The extracted stand-ins and the libvips thumbnails of the orientation check                                                                                                                                                                                                                           |
