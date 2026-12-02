# 0057: Colour palette per image, and search by colour

Status: Accepted (the owner asked for it on 2026-12-01). The thresholds below are the starting values, to be tuned on the owner's library.

## Context

Phase 4 listed the palette in the viewer and said search by colour was not planned. The owner reversed that: images are found by colour, with the palette kept in a table and made in the same processing as the thumbnails.

## Decision

- **Each image gets a palette**: up to five dominant colours with the share of the image each covers, stored in `library.db`, so a colour filter joins tags and search in one query. It records the version of the extraction (`palette.Version`), so a better one makes them again.
- **Made in Go from the stored thumbnail**, not by the worker: the thumbnail is already decoded colour, and the worker's 32 by 32 image for the perceptual hash is grey. Go decodes the normal thumbnail (WebP, with `golang.org/x/image/webp`) and `internal/palette` makes the palette; it is pure and deterministic.
  - About 4,096 pixels are read on an even grid; pixels under half opaque are left out. The colours are in OKLab.
  - Median cut into at most five boxes (the box whose widest side is widest is cut at its median), then at most eight rounds of k-means from the boxes' means; clusters nearer than 0.03 are joined, so a plain image is one colour. A colour under 1% of the image is dropped. No randomness: the same thumbnail always gives the same palette. About 1.5 ms per thumbnail.
  - A thumbnail that cannot be read gets a palette with no colours, as does a transparent image; neither is read again until the version changes.
- **When**: a file gets its palette when its normal thumbnail is stored (`Thumbs.Coloured`). A background job, `palette` in the Queue, pausable and held like the other light jobs, fills in the images that have a thumbnail and no palette of the current version, newest first; it runs at start and when a thumbnail made while it was held wakes it. An image whose thumbnail is not stored yet waits for it.
- **Compared in OKLab, in thousandths** (whole numbers, so both stores compare exactly):
  - A colour matches a palette when one of its colours is within **0.120** of it (`MatchNear`) and covers at least **5%** of the image (`MinShare`). Red `#ff0000` finds crimson (0.078) and a light red (0.096), not orange (0.155) nor a dark red `#8b0000` (0.247); mid grey finds the greys a step lighter and darker.
  - Two palettes are compared by a greedy earth mover's distance: each palette's shares taken as a whole image, moved onto the other's colours, the nearest pairs first. 0 is the same palette.
- **Storage**: `palettes` (file, version) and `palette_colours` (file, rank, L, a, b, share and a cell), deleted with the file. OKLab is cut into cells 0.1 on a side; a colour searched for reads only the cells within reach through the covering index `palette_colours_cell (cell, share, l, a, b, file_id)`, once for the query. At 150,000 images with random palettes a colour answers in 50 to 130 ms, two colours in about 90, "not this colour" in about 260; search's one word takes about 200 (`TestColoursOfAWholeLibrary`, a scale test).
- **Four ways to use it**, all wanted by the owner:
  1. Pick one or more colours from a swatch picker in the search bar.
  2. Type a hex code in the search syntax: `color:#c03030` (`colour:` the same; `#` optional, three or six digits; several, or `c1,c2`, all of them; `-color:` without it). A value that is not a hex code is named in `SearchState.UnknownColours`, and the search finds nothing, as for an unknown tag.
  3. "Like this image's palette" on any image (`PaletteAPI.PaletteLike`): files with a close palette, most alike first, in the library, the folder or below it. Only files that have the image's first colour, covering at least half its share, are compared: a file with less of it is far anyway, and it keeps the palettes read to a few thousand (about 170 ms at 150,000).
  4. The palette in the viewer's side panel (`PaletteAPI.Palette`, hex codes and shares); a click on a swatch searches by it.
- New store methods follow the rules: SQLite and in-memory versions with a shared test, the write in `libtest/changes.go`. `SetPalette` marks no area: no count reads the palettes, as none reads the search index.

## Consequences

- Boards first: the swatch picker, the viewer's palette, the "like this palette" results and the Queue's line for the palettes. The back end is built; the UI waits for them.
- Formats with an adapter of [0056](0056-stand-in-images-for-more-formats.md) get a palette from their stand-in's thumbnail.
- A file's palette is made again when its thumbnail is (after the file changed, or the thumbnail settings did); until then the old one answers.
- A better extraction raises `palette.Version`; the job then makes every palette again, newest first.
