# App icon candidates

Seven concepts for the icon of smidja explorer (`smidja-explorer.exe`). **`07-loupe-pixel.svg` is the one in use** (mark 04 "loupe" of the pixel variations, https://claude.ai/artifact/S247Rv8jCjSW3WyBLnEhYF, chosen by the owner on 2026-12-08; it replaced `02-print-stack.svg`, chosen "for now" on 2026-11-23). The files in `build/` (`appicon.png`, `windows/icon.ico`, the installer's `windows/nsis/welcome.bmp`) are made from it with `python design/scripts/app_icon.py design/icons/07-loupe-pixel.svg`; the tray's with `tray_icons.py` and `tray_ico.py`; the site takes it as its Wordmark's mark and its favicon (`cmd/site`).

Published for review at https://claude.ai/artifact/93nNM5SHPpPZekSzARPe24 (01 to 07, 07 first and marked in use). Or open `preview.html` to see every candidate at 256, 48, 32 and 16 px on a light and a dark ground.

| File                  | Idea                     | Rationale                                                                                                 |
|-----------------------|--------------------------|-----------------------------------------------------------------------------------------------------------|
| `01-folder-grid.svg`  | Folder of tiles          | A folder outline holding a two-by-two thumbnail grid: the app's main view inside the thing it browses.    |
| `02-print-stack.svg`  | Stack of prints          | A print on top of a receding stack on an ink plate: one image in front, a deep library behind it.         |
| `03-pinned-card.svg`  | Pinned reference card    | A tilted card pinned up with an image and a caption line: a reference on the studio wall, with its note.  |
| `04-monogram-r.svg`   | Monogram R               | A drawn R on an ink plate whose bowl is filled like a thumbnail: the name's initial with a picture in it. |
| `05-folded-sheet.svg` | Sheet with a corner fold | A file with a folded corner that holds a small landscape: an image seen as a file on disk.                |
| `06-loupe-tiles.svg`  | Loupe over tiles         | A loupe picking one tile out of a grid on a paper plate: finding the one reference among many.            |
| `07-loupe-pixel.svg`  | Loupe over pixel tiles   | A loupe over a grid of tiles on a 16 by 16 pixel grid, finding the one amber picture among many. In use.  |

## How they are drawn

- `viewBox="0 0 256 256"`, basic shapes and paths only, no fonts, images, scripts or styles. The R in 04 is a path.
- Colours come from `design/system/project/tokens.json` (Atelier Paper): `text` #151515, `panel` #ffffff, `bg` #e7e7e7, `line` #c4c4c4, `mute` #5a5a5a and #a6a6a6, and one accent per icon, `thumb-warm` #8c7767 or `thumb-cool` #6b7f93.
- No stroke is thinner than 12 units, so nothing is under about 0.75 px at 16 px.
- For both taskbars: 01, 03 and 05 are paper shapes with an ink outline; 02 and 04 are ink plates whose paper artwork stands alone on a dark taskbar; 06 is a paper-grey plate whose ink artwork stands alone on a light one.

## The mark in use: 07, loupe over pixel tiles

- `viewBox="0 0 16 16"`, `shape-rendering="crispEdges"`, whole-unit `<rect>`s only, in four colours of its own: paper #f3efe8, stone #b9b0a4, deep slate #34495e (the loupe), amber #f0b35a (the picture found).
- It is pixel art: every size is drawn on the 16 px grid and scaled by a whole multiple, never smoothed. A size that is not a multiple (20, 24 and 40 px in `icon.ico`, 20 and 24 in the tray's files) holds the largest multiple that fits, centred with a transparent margin.
- **Contrast.** As picked, the two paper tiles (#f3efe8) all but vanish on white or a light taskbar (#f3f3f3): about 1.1 to 1 against white, so the grid of five tiles reads as four. The smallest change that keeps the look: each paper tile gets a one-unit stone edge, the mark's own stone, leaving a paper unit in its middle, so all five tiles read on light as the stone ones do (about 2.1 to 1 on white) and the loupe and amber are untouched. `07-loupe-pixel.svg` is that version and is used wherever the ground is unknown or light: the app icon (Windows shows one `icon.ico` on light and dark taskbars), the installer, the site, the tray on a light taskbar. `07-loupe-pixel-on-dark.svg` is the mark exactly as picked, used only where the ground is known to be dark: the tray on a dark taskbar and the installer's welcome picture. On a dark taskbar (#202020) the deep slate loupe is low in contrast (about 1.8 to 1) but its amber fill carries it; it is left as picked.
