# Design sources

Local copies of what is published as Claude artifacts: the artifacts are what you look at, these files what they were published from. The decisions are in [ADR 0023](../docs/adr/0023-ui-foundation-and-design-system.md) and the "UI design" section of [docs/plan.md](../docs/plan.md). The links are private to the owner's Claude account.

| Folder or file | Holds | Published as |
|---|---|---|
| `canvas/project/` | One `.dc.html` per board, `canvas.json` with their positions, and `ds/atelier-paper/`, the canvas's copy of the design system. Boards 1 to 106 on thirteen pages by flow, in this order (page ids in brackets): Browse (`ui`), Viewer (`viewer`), Search (`search`), Tags and review (`tags`), Library and sources (`library`), Duplicates and look-alikes (`dupes`), Queue and work (`queue`), Models (`models`), Settings (`system`), App (`app`), Components (`components`), Earlier versions (`earlier`), Exploration (`explore`). The first board, Start here (`UiStartHere.dc.html`), is the index: each page, its flows and each board's number and title. On a page each flow is a row of boards, left to right then down, under a heading note (`flow-<page>-<n>`), 80 px apart across and 120 down, the next flow 200 below. A new board goes in its flow, on the page of its function, and into Start here; a board a later one replaces moves to Earlier versions, and its flow's heading there names the boards that replace it. Deep links are by file stem (`#artboard-UiQueueCards`), so moving a board between pages keeps them. Earlier explorations on the Exploration page, with board 10 (Capture), dropped with gallery-dl (ADR 0032) | https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M |
| `system/project/` | The Atelier Paper design system: `design-system.json`, `tokens.json`, a preview and README per component, and the bundle (`bundle.js`, `bundle.css`, `index.d.ts`) | https://claude.ai/artifact/V9ZakVYfjXG8XquyVydfuW |
| `diagram-page.html` | The ten architecture diagrams on one page; also separate SVGs in [docs/diagrams](../docs/diagrams) | https://claude.ai/artifact/A4x5sKeWetLZ5BZqWsYPB7 |
| `icons/` | Six candidate app icons as SVG with a preview page; `02-print-stack` is in use. `icons/tray/`: the tray icons of board 33, four states for a light and a dark taskbar at 16 and 32 px, with `preview.html` | https://claude.ai/artifact/93nNM5SHPpPZekSzARPe24 |
| `scripts/` | The Python scripts that generated or converted these files | Not published |

## Scripts

Run from the repository root; the paths at the top of each script were written for another folder, so check them first.

| Script | Does |
|---|---|
| `app_icon.py` | Builds `build/appicon.png` and `build/windows/icon.ico` from the chosen icon; needs Pillow |
| `gen2.py` | Generates the design system's `bundle.css`, `index.d.ts`, and each component's preview and props table (`python design/scripts/gen2.py design/system`). `bundle.js` is hand-written |
| `bundletest/t.js` | Loads the bundle in Node and checks that all 51 components export; run it with `NODE_PATH` set to a folder with React 18 and ReactDOM 18 installed |
| `tray_icons.py` | Writes the tray icons into `icons/tray/` and their preview (`python design/scripts/tray_icons.py`) |
| `tray_ico.py` | Builds the tray's `.ico` files in `build/tray/` from that artwork; needs Pillow |
| `gen_screens.py`, `boards2.py`, `excl.py` | Generated boards 13 to 25, edited afterwards: running them again overwrites those edits |

## Notes

- The boards load the design system from a copy inside the canvas artifact, `canvas/project/ds/atelier-paper/`, not from `system/`. The copy is made by copying, not generated: `components/bundle.js`, `components/bundle.css` and `tokens.json` from `system/project/`, byte for byte. After changing the design system, copy them again and publish them with the canvas, and bring the `designSystems` record in `canvas.json` to the system's new version.
- Board text is sentence case; names the user owns are shown as they are.
