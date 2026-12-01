# 0057: Colour palette per image, and search by colour

Status: Accepted in principle (the owner asked for it on 2026-12-01; the numbers are a proposal)

## Context

Phase 4 listed the palette in the viewer and said search by colour was not planned. The owner reversed that: images are found by colour, with the palette kept in a table and made in the same processing as the thumbnails.

## Decision

- **Each image gets a palette**: a few dominant colours (around five) with the share of the image each covers, stored in `library.db` by a new migration, so a colour filter joins tags and search in one query. It records the version of the extraction, so a better one can recompute it.
- **Made in Go from the stored thumbnail**, not by the worker: the thumbnail is already decoded colour, and the worker's 32 by 32 image for the perceptual hash is grey. A file gets its palette when its thumbnail is made. A background job, pausable and shown as a line in the Queue, fills in existing files.
- **Compared in a perceptual colour space** (OKLab): a colour matches when it is close enough and covers enough of the image.
- **Four ways to use it**, all wanted by the owner:
  1. Pick one or more colours from a swatch picker in the search bar.
  2. Type a hex code, also in the search syntax (a `color:` key, read by `internal/search`).
  3. "Like this image's palette" on any image: files with a close palette, most alike first.
  4. The palette in the viewer's side panel; a click on a swatch searches by it.
- New store methods follow the rules: SQLite and in-memory versions with a shared test, the write in `libtest/changes.go` with its areas.

## Consequences

- Boards first: the swatch picker, the viewer's palette and the "like this palette" results.
- Formats with an adapter of [0056](0056-stand-in-images-for-more-formats.md) get a palette from their stand-in's thumbnail, so this phase comes after the adapters.
- The index has to answer at 150,000 files in the search's time budget; the spike for the query is part of the work.
