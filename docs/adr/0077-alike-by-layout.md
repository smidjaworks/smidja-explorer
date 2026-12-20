# 0077: Alike by layout

Status: Accepted (the owner, by the recommendations of board 221, 2026-12-11).

## Context

The app knows two kinds of alike. Duplicates are the same picture, found by the perceptual hash of the 32 by 32 greys the worker returns with a file's probe (`internal/phash`). Look-alikes are alike in content, by the image similarity model's vectors (ADR 0047).

Neither finds a sketch from its render. The perceptual hash reads brightness, so black lines on white and a dark painted render share almost none of its bits. The model reads content and style, and may put a line drawing far from a painting. The owner asked for a way to find the drawings of one composition whatever their colours: a sketch, its flat and its shaded render, a crop of the same pose (board 221, "Alike by layout: a sketch found by its render, colour left out").

## Decision

- **A third kind of alike, the layout.** It has its own word everywhere: never a duplicate, never "look alike" (board 161). It leaves colour out on purpose, and the words say so ("whatever the colours").
- **What a layout is** (`internal/layout`, pure Go beside `internal/phash`):
  - Made from the same 32 by 32 greys the perceptual hash reads.
  - The Sobel edge strength at each grey pixel, pooled to 16 by 16 cells (D4: 8 by 8 cannot tell a hand from a sleeve; 16 is the finest that pools the greys 2 by 2).
  - Each cell set against the picture's own mean edge, `v / (v + mean)`, so a pale sketch and a dark render of one drawing give the same map. The mean, not the median: a sketch's median cell has no edge at all.
  - 256 bytes a file. Its definition is `layout.Version`; a new version reads every layout again.
- **The score** of two layouts is 1 less twice the mean difference of their cells, from 0 to 1: the same picture scores 1, unrelated pictures about a half. From 80 % the words say "Same layout" (`layout.Same`).
- **Stored in `vectors.db`**, never in `library.db`: the table `layouts(file_id, version, cells)` by its own migration pair, behind `contracts.LayoutStore`, a part of `VectorStore` with its memory twin and `vectest`'s shared tests. A file's layout goes with its other rows there (`DeleteFileVectors`, the sweep).
- **How a layout is read:**
  - A new file gets its layout when the worker returns its greys with the probe (`Thumbs.Greyed`). The worker does not change.
  - The files read before get theirs from the background job **Layouts** (`internal/app/feature/layouts`, a line of the Queue, held with the backlog, newest first). The worker takes only paths, so the job decodes the stored normal thumbnail in Go (`golang.org/x/image/webp`, as the palettes do, ADR 0057) and makes the greys as the worker does: on white, the brightness, squeezed to 32 by 32. It takes the files' lookup, the thumbnails and the layouts store only.
  - A thumbnail that cannot be read gets an empty map, so it is not read again until the version changes.
- **Find similar by layout** (`LookalikeService.FindSimilarByLayout`): every stored layout in the scope compared in Go with the files asked about (their mean for several), the most alike first, in find similar's result shape. The layouts are read from `vectors.db` for each search, not held in memory. Files whose layout is not read are left out and counted, as Find similar does for the model; `layout_not_read` when none of the files asked about has one.
- **Where it shows** (D1): Find similar's **Alike by: Content | Layout** beside the scope; **Why it is here** (I) on a file found by layout, the two layouts side by side (`LayoutMap`) with the five cells that differ most outlined (`LookalikeService.LayoutWhy`); and one line, **Layout**, in a look-alike group's Why it is here when both layouts are read (`LookalikeMember.Layout`).
- **No grouping by layout** (D2): look-alike groups stay the model's; the layout is a clue beside them. A layout group page can come later with its own board.
- **No switch** (D3): it costs no model, no card and a few hundred bytes a file.
- **Find similar runs on every computer** (D5): while the image model cannot run on the files asked about (no supported card, no model in use, or not read yet), Find similar opens on Layout, with Content greyed and its reason. The menu's line, the tile's button and the viewer's button are not disabled for the model.

## Consequences

- Board 221's own Compare button is not part of it; Compare (board 220) opens from the files picked.
- A search by layout reads about 38 MB from `vectors.db` for 150,000 files; holding the layouts in memory can come if it is slow.
- New files get their layout from the worker's greys of the full picture, older files from their thumbnail's; the two differ a little, well under what tells two layouts apart.
