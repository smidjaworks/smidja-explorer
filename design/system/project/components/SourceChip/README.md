Where a suggestion came from, beside it: the source in words, the model or the format, and that source's own score.

- 20px, `raised`, 4px corners, 12px text: the source in `text`, the rest in `mute`, the score in mono. A stroke icon at the left: a page for a file name or a sidecar, a box for metadata, a download for an origin, a sparkle for a tagger, an eye for the image model; in a search by meaning, a picture for the picture's own source and a book for the descriptions' source.
- Not a tag: it is never filled or dashed, so it never reads as one. It follows the suggestion it explains.
- One chip per source; a suggestion found three ways has three. The words come from the evidence: the image model is named with the embedding model's name, and says whether it matched the tag's description or the owner's examples.
- The same words split the Found from filter in Review.
- The book also stands for the description model in Review: `Description model (Qwen3.5-2B)` with `checked` when it looked at the picture with a tag's description, or `new name read` when it read a new name as a tag (board 92).
- The words are the screen's: the chip writes no text of its own.

## Props

| Prop | Type | Notes |
|---|---|---|
| `source` | `'filename' \| 'metadata' \| 'sidecar' \| 'origin' \| 'tagger' \| 'description' \| 'examples' \| 'image' \| 'caption' \| 'hand' \| 'other'` | Where it came from; sets the icon. `image` and `caption` are the two sources of a search by meaning: the picture itself and its description. |
| `label` | `string` | The source in words: `File name`, `Metadata`, `Sidecar .txt`, `Download record`, `Tagger`, `Image model (SigLIP)`. Left out on a tile of a search by meaning: the icon and the score stand alone, and `title` says the words (board 86). |
| `detail` | `string` | What more it says, in `mute`: the model's name, `description`, `your examples`, the site. |
| `score` | `string` | Its own score, such as `92%`. |
| `title` | `string` | Tooltip: the whole evidence in a line. |
| `onClick` | `() => void` | Makes it a button, such as one that opens Why. |

Mount it as `AtelierPaper.SourceChip`.
