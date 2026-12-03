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
- **In the UI** (boards 78, 79, 80 and 82, agreed with the owner):
  - The picker is a palette button after the search with an image: 24 fixed swatches, a hex code, the 8 colours searched last (`recentColours` in the settings, written by `SettingsAPI.SaveRecentColour`). A press picks or unpicks at once. Library folders only; elsewhere the button is disabled and a typed `color:` is an error. Colour names (`color:red`) are not offered.
  - A colour in the line is a chip with its swatch. Picking one picks Best match, which with colours and no words orders by how much of the image the colours cover: the smallest share among the colours searched, largest first (`SortMatch` in both stores; `SearchState.Colours` offers it).
  - While a colour is searched each tile shows its palette as a thin strip under its name, the band of the first colour found marked; the rows on screen ask `PaletteAPI.Palettes` once each, as the matches of words are asked. A banner counts the images read while the palette job has some left (`PaletteAPI.Coverage`).
  - The viewer's Colours part sits after the tags, before the note, and folds. A press on a colour opens a new browser tab searching the whole library for it; a colour's menu searches by it or copies its code (Ctrl+C too). Shift+C is "Like this palette", as Shift+S is Find similar.
  - "Like this palette" opens find similar's tab over the palettes: no number on the tiles, each one's strip, and its closeness in words in the tooltip (`PaletteResult.Closeness`: very close under 50, close under 120, somewhat alike beyond). "Palettes like these" for several pictures is left for later.
  - The Queue's card "Colour palettes" sits in New and changed files, right after the thumbnails.
- **One look for a palette** (agreed with the owner on 2026-12-03, boards 79, 80, 78 and 88): a picture's palette is shown one way everywhere, by the design system's `Palette`: at `md` the strip and each colour's code and share in one wrapping line where the palette is the subject (the viewer's Colours and the head of Like this palette's tab), at `sm` the 8px strip alone under a tile. "Like this palette" sits wherever Find similar sits, right after it: a button after Find similar in the viewer's bar, disabled until the colours are read; the line after Find similar in every picture's menu; Shift+C. It left the Colours heading, which, like every part of the viewer's panel, is a Disclosure with no action of its own, folded to its count of colours.
- New store methods follow the rules: SQLite and in-memory versions with a shared test, the write in `libtest/changes.go`. `SetPalette` marks no area: no count reads the palettes, as none reads the search index.

## Consequences

- The palette of a format read through a stand-in (board 81) waits for the adapters of [0056](0056-stand-in-images-for-more-formats.md).
- Formats with an adapter of [0056](0056-stand-in-images-for-more-formats.md) get a palette from their stand-in's thumbnail.
- A file's palette is made again when its thumbnail is (after the file changed, or the thumbnail settings did); until then the old one answers.
- A better extraction raises `palette.Version`; the job then makes every palette again, newest first.
