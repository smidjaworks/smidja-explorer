# 0055: Find similar from any picture, from an outside image, and by a sentence

Status: Accepted. The owner agreed boards 71 to 74 with every recommendation.

## Context

Find similar and "Find images like these" ([0047](0047-phase-4-fast-models.md) §5, board 25) start from the context menu, the selection bar, the viewer's top bar and Shift+S, with results in a tab of their own. The owner asked for "a generic way" to do it from any image, on every screen, Review, Duplicates and Batches included, and for a search by a sentence that needs no model server.

## Decision

Three things, on the stored vectors and the scan:

1. **One action on every picture.** Every screen that shows a picture offers Find similar through the same shared action: the context menu, Shift+S and, for a selection, "Find images like these". The look-only viewer (board 57) keeps leaving it out.
2. **A visible trigger on the tile.** A small button on a picture tile, shown on hover and on keyboard focus, runs Find similar. It is one design-system component used by every grid and row of pictures.
3. **Search with an image from outside the library.** An image dropped on the app or pasted from the clipboard is embedded by the worker and searched like a file of the library. The image is not added to the library; it is held only in memory and in a temporary file the app removes after the search. Results open in the same tab as Find similar, with the outside image as its header.

**Searching by a sentence** is local: the sentence is embedded by the image similarity model's text half, already used for tag descriptions, and scanned against the vectors. It needs no model server. It is the key `like:"…"` of the search line (board 73), and is built on meaning sources joined by reciprocal rank fusion: the image-space source in 4d, the descriptions' source in phase 5 ([0059](0059-model-contracts-and-search-by-meaning.md)).

Choosing what "similar" means (character, style, composition) is not planned; it needs other models.

## Consequences

- Boards 71 to 74 draw it: the tile's button in the design system (GridTile's `action`), the drop and paste target, the sentence search, the merge of several tags.
- The worker needs no new command: it already embeds an image file.
- Only Windows-specific clipboard handling goes in `internal/platform`.
- Needs the embedding model installed and a supported NVIDIA card, like the rest of 0047; without them, the actions are disabled with the reason.
