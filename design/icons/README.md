# App icon candidates

Six concepts for the icon of Reference library (`reflib.exe`). **`02-print-stack.svg` is the one in use** (chosen by the owner on 2026-11-23, "for now"). The files in `build/` are made from it with `python design/scripts/app_icon.py design/icons/02-print-stack.svg`.

Published for review at https://claude.ai/artifact/93nNM5SHPpPZekSzARPe24. Or open `preview.html` to see every candidate at 256, 48, 32 and 16 px on a light and a dark ground.

| File                  | Idea                     | Rationale                                                                                                 |
|-----------------------|--------------------------|-----------------------------------------------------------------------------------------------------------|
| `01-folder-grid.svg`  | Folder of tiles          | A folder outline holding a two-by-two thumbnail grid: the app's main view inside the thing it browses.    |
| `02-print-stack.svg`  | Stack of prints          | A print on top of a receding stack on an ink plate: one image in front, a deep library behind it.         |
| `03-pinned-card.svg`  | Pinned reference card    | A tilted card pinned up with an image and a caption line: a reference on the studio wall, with its note.  |
| `04-monogram-r.svg`   | Monogram R               | A drawn R on an ink plate whose bowl is filled like a thumbnail: the name's initial with a picture in it. |
| `05-folded-sheet.svg` | Sheet with a corner fold | A file with a folded corner that holds a small landscape: an image seen as a file on disk.                |
| `06-loupe-tiles.svg`  | Loupe over tiles         | A loupe picking one tile out of a grid on a paper plate: finding the one reference among many.            |

## How they are drawn

- `viewBox="0 0 256 256"`, basic shapes and paths only, no fonts, images, scripts or styles. The R in 04 is a path.
- Colours come from `design/system/project/tokens.json` (Atelier Paper): `text` #151515, `panel` #ffffff, `bg` #e7e7e7, `line` #c4c4c4, `mute` #5a5a5a and #a6a6a6, and one accent per icon, `thumb-warm` #8c7767 or `thumb-cool` #6b7f93.
- No stroke is thinner than 12 units, so nothing is under about 0.75 px at 16 px.
- For both taskbars: 01, 03 and 05 are paper shapes with an ink outline; 02 and 04 are ink plates whose paper artwork stands alone on a dark taskbar; 06 is a paper-grey plate whose ink artwork stands alone on a light one.

## Still to do

- Hint the 16 and 32 px sizes to the pixel grid if they look soft on a real taskbar.
