# Phases in brief

The short form of the [plan](plan.md#phases): what each phase gives, and for the open ones what they need and how we know they are done. The plan has the open work lists; a done phase points to its ADRs.

| Phase | You get | Status |
|---|---|---|
| 0 | Measurements and proofs; no app | Closed; the owner's checks on request |
| 1a | An app to browse and view the image folders every day | Built |
| 1b | A full file explorer | Built |
| 1c | Tags added by hand, and a filter by tag | Built |
| 1d | The app in the tray; pinned folders and files; turn, zoom and full screen in the viewer | Built |
| 2 | Where each image came from; duplicates; a file moved outside the app keeps its notes | Built |
| 3 | Suggested tags, review, search, the tag manager | Built |
| 3b | Saved views and collections, undo, export and the update path | Built |
| 4 | Automatic tags, suggestions learned from your examples, "find similar", look-alike groups | Built; the owner's measurements on request |
| 4b | Tags that say what they name: artists apart from characters, a person kind, several series per character, kind prefixes in the tag field | Built |
| 4c | Hardening: what is built made solid, the owner's list of problems, failure paths, Settings › Storage | Built but for the upkeep of old worktree folders and the owner's checks on request |
| 4d | Find similar from every picture and from an outside image; search by a sentence; merging tags | Built (2026-12-02); open: the outside image's tab after "Save it to a folder…", keyboard picking in tables (owner) |
| 4e | PSD, Clip Studio Paint and camera raw; colour palettes and search by colour | Planned; starts with research |
| 5 | Descriptions of every image by a local model, searchable by words and meaning | Planned; starts with a spike |
| 7 | The app's own name and icon; a command line (`rl ls`, `rl find`) and an MCP server | Planned |
| 8 | The release: a scheduled backup, a signed installer, automatic updates, a Linux package, Slovak or Czech | Planned |

No dates are set. The order is 4c, 4d, 4e, 5, 7, 8. There is no phase 6: what is left for later or not done is listed in the plan ([Not doing, or later](plan.md#not-doing-or-later)).

## Phase 4c: hardening, the leftovers

**Delivers:** the Table on the remaining lists; the Queue's merge and scan lines complete; the medium AI-generated settled; find similar and look-alikes seen working with SigLIP 2; the diagram artifact published again; the Go review's open slow paths built or left with a reason; the browser and viewer boards' toolbars brought to the built UI. The list is in the [plan](plan.md#phase-4c-hardening).

**Needs:** your answer on the medium AI-generated; a scratch library with the models installed.

**Done when:** each item of the plan's 4c list is built, closed with a reason, or moved to a later phase.

## Phase 4d: find similar everywhere, search by a sentence, merging tags

**Delivers:** Find similar from every screen with a picture, as one shared action and a button on the tile; search with an image dropped or pasted from outside the library; search by a sentence, locally through SigLIP 2; merging several tags into one as one step of undo ([0055](adr/0055-find-similar-from-anywhere.md), [0047](adr/0047-phase-4-fast-models.md) question 18).

**Needs:** phase 4's vectors; boards agreed first.

**Done when:** Find similar starts from a picture on every screen, an outside image finds its look-alikes, and a sentence finds pictures matching it.

## Phase 4e: more formats and colour

**Delivers:** PSD, Clip Studio Paint and camera raw files (DNG included) with thumbnails, tags, find similar and palettes, through a stand-in image per format ([0056](adr/0056-stand-in-images-for-more-formats.md)); a palette per image and search by colour: swatch, hex code, `color:`, "like this image's palette", the palette in the viewer ([0057](adr/0057-colour-palette-and-search-by-colour.md)); searching inside Japanese and Chinese text.

**Needs:** a research spike on the formats, written up first; boards agreed first.

**Done when:** a PSD, a `.clip` and a DNG file behave like a JPEG, and a colour search over 150,000 files answers in search's time.

## Phase 5: descriptions

**Delivers:** a description of every image by MiniCPM-V 4.6 (or Qwen3.5-2B) in a local `llama-server` the app starts and stops; descriptions in the viewer, in search and in `rl info`; description vectors joined with the image vectors when searching by a sentence; later the leftover resolver and the check of suggested tags ([0008](adr/0008-two-tier-image-description.md)). Nothing leaves the machine.

**Needs:** a spike on your card (speed, memory, the prompt, the text embedding model); the models' licences checked; boards agreed first.

**Done when:** a new file gets a description within minutes while you are not gaming, a sentence finds images by their descriptions, and nothing is sent off the machine.

## Phase 7: command line and MCP server

**Delivers:** first, the app's own name and icon from the owner, everywhere; then `rl.exe`, a console program with `ls`, `find`, `info`, `tags`, `similar`, `tag add`, `tag rm` and `status`, each with `--json`; and `rl mcp`, an MCP server so an assistant can list, search and read the library as a tool ([ADR 0028](adr/0028-command-line-and-mcp-server.md)), with the "never send" rules it honours ([0016](adr/0016-privacy-local-and-remote-producers.md)).

| Needs | |
|---|---|
| From earlier phases | Tags and search (3); vectors for `similar` (4). Descriptions appear once phase 5 is built |
| You | The name and the icon: SVG or a square PNG of at least 1024 px, and a simpler one for the tray |
| From the core | Queries and DTOs outside the Wails services; the search filter syntax parsed in Go |
| Decisions | Whether MCP answers go in the sent list |
| Privacy | MCP off until switched on; everything on the library except delete; library folders only; "never send" rules applied; thumbnails only |

**Done when:** `rl ls -r --tags` matches the browser, and an MCP client can search and read files without seeing an excluded one.

## Phase 8: the release

**Delivers:** a scheduled backup of the library with a restore from Settings and `rl restore`; a signed Windows installer and a Linux package, automatic updates with your agreement, uninstall that keeps the library, Slovak or Czech as the second interface language, the grid checked at 100, 150 and 200% scaling ([0058](adr/0058-release-installer-updates-and-languages.md)).

**Needs:** the name and icon (phase 7); a signing certificate; a place to publish updates; NVIDIA's terms read; your choice of Slovak or Czech.

**Done when:** a clean Windows machine and a clean Linux machine install, update and uninstall the app, keeping the library.
