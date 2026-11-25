# Design sources

Local copies of what is published as Claude artifacts. The artifacts are what you look at; these files are what they were published from. The decisions behind them are in [docs/adr/0023](../docs/adr/0023-ui-foundation-and-design-system.md) and the "UI design" section of [docs/plan.md](../docs/plan.md).

| Folder or file | Holds | Published as |
|---|---|---|
| `canvas/project/` | One `.dc.html` file per board and `canvas.json` with their positions. Boards 1 to 29 on the "Full UI" page; the earlier explorations on the other page | https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M |
| `system/project/` | The Atelier Paper design system: `design-system.json`, `tokens.json`, and per component a preview and a README; the bundle (`bundle.js`, `bundle.css`, `index.d.ts`) | https://claude.ai/artifact/V9ZakVYfjXG8XquyVydfuW |
| `diagram-page.html` | The nine architecture diagrams on one page. The diagrams themselves are also in [docs/diagrams](../docs/diagrams) as separate SVG files | https://claude.ai/artifact/A4x5sKeWetLZ5BZqWsYPB7 |
| `icons/` | Six candidate app icons as SVG, with a preview page. `02-print-stack` is in use | https://claude.ai/artifact/93nNM5SHPpPZekSzARPe24 |
| `scripts/` | The Python scripts that generated or converted these files | Not published |

## Scripts

| Script | Does |
|---|---|
| `app_icon.py` | Builds `build/appicon.png` and `build/windows/icon.ico` from the chosen icon. Run from the repository root; needs Pillow |
| `gen2.py` | Generates the design system's `bundle.css`, `index.d.ts`, and each component's preview and props table. `bundle.js` is written by hand and is not generated. Run from the repository root as `python design/scripts/gen2.py design/system` |
| `bundletest/t.js` | Loads the bundle in Node and checks that all 25 components export |
| `gen_screens.py`, `boards2.py`, `excl.py` | Generated boards 13 to 25. Their output was edited afterwards, so running them again overwrites those edits |
| `conv_atelier.py`, `conv2.py`, `conv3.py`, `caps.py`, `qwen.py`, `vec.py` | One-off conversions and patches, kept as a record |

The scripts use paths relative to the temporary folder they were written in; check the paths at the top before running one here.

## Notes

- The boards load the design system from a copy stored inside the canvas artifact, not from `system/` here. After changing the design system, the copy in the canvas has to be refreshed when publishing.
- Board text follows one rule: sentence case for everything the interface writes; names the user owns are shown as they are.
- The links are private to the owner's Claude account.
