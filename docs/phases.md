# Phases in brief

The short form of the [plan](plan.md#phases): what each phase gives, and for the open ones what they need and how we know they are done. The plan has the open work lists, the [next steps](plan.md#next) among them; a done phase points to its ADRs.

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
| 4c | Hardening: what is built made solid, the owner's list of problems, failure paths, Settings › Storage | Closed; the owner's checks on request |
| 4d | Find similar from every picture and from an outside image; search by a sentence; merging tags | Built |
| Review | The code review of 2026-12-02 followed up: the UI's seams, the design system and CSS, the texts, two more linters | Done, rounds 1 to 5 (in git) |
| 4e | PSD, Clip Studio Paint and camera raw; colour palettes and search by colour | Built ([0056](adr/0056-stand-in-images-for-more-formats.md), [0057](adr/0057-colour-palette-and-search-by-colour.md)); the formats not verified for want of samples are checked in phase 7 on your files |
| 5 | Descriptions of every image by a local model, searchable by words and meaning | Built ([0008](adr/0008-two-tier-image-description.md), [0059](adr/0059-model-contracts-and-search-by-meaning.md), [phase5-spike.md](phase5-spike.md)); the owner's check of its Done-when on request |
| List | The owner's list of 2026-12-03: steady Upkeep and Queue, the worker's activity, a Descriptions view, descriptions on demand, one Settings pattern, the Models page, the viewer panel's parts, the sidebar's order, drag and drop, a few selection bugs | Designed and agreed with the owner 2026-12-03 (boards 94 to 99, 102 to 104); to build |
| 7 | An MCP server, so an assistant can search, read and tag the library; a command line (`rl ls`, `rl find`); the app's own name and icon | Planned; the MCP boards (105, 106) agreed 2026-12-03 |
| 8 | The release: a scheduled backup, a signed installer, automatic updates, Czech | Planned |

No dates are set. The order is the owner's list of 2026-12-03, then 7 and 8 ([Next](plan.md#next)). There is no phase 6: what is left for later or not done is listed in the plan ([Not doing, or later](plan.md#not-doing-or-later)).

## Phase 7: command line and MCP server

**Delivers:** `rl mcp`, an MCP server so an assistant can search the library, read a file's tags, suggestions, description, palette, metadata and sources, find similar files, and add or take off tags and answer suggestions, never touching a file ([ADR 0028](adr/0028-command-line-and-mcp-server.md)); it runs in the app, `rl mcp` relaying over a local named pipe; the "never send" rules it honours and the sent list ([0016](adr/0016-privacy-local-and-remote-producers.md)); Settings › Assistants (MCP) (boards 105 and 106). Then `rl.exe`'s commands `ls`, `find`, `info`, `tags`, `similar`, `tag add`, `tag rm` and `status`, each with `--json`. Last, the app's own name and icon from the owner, everywhere.

**Order:** MCP and the command line go first; they do not wait for the name and icon. The name sits in one constant (program, server and pipe names, the client snippet), so the rename changes it once; a client's settings are updated once then. The name and icon still come before the release (phase 8).

| Needs | |
|---|---|
| From earlier phases | Tags and search (3); vectors for `similar` (4); palettes for `palette` and `color:` (4e); descriptions (5) |
| You | Answers to ADR 0028's questions (boards 105 and 106 agreed 2026-12-03); later the name and the icon: SVG or a square PNG of at least 1024 px, and a simpler one for the tray |
| From the core | Queries and DTOs outside the Wails services; the search filter syntax parsed in Go |
| Decisions | Settled: what MCP answers is recorded in the sent list; MCP reaches only the app's own data, no file operations |
| Privacy | MCP off until switched on; Read only or Read and tag, each tool its own switch; library folders only; "never send" folders and tags applied; thumbnails only; paths relative to the library folder |

**Done when:** an MCP client can search, read and tag files without seeing an excluded, hidden or never-send one, has no tool that changes a file, and each answer is in the sent list; `rl ls -r --tags` matches the browser.

## Phase 8: the release

**Delivers:** a scheduled backup of the library (half built on the branch `feat/scheduled-backup`) with a restore from Settings and `rl restore`; a signed Windows installer, automatic updates with your agreement, uninstall that keeps the library, Czech as the second interface language, the grid checked at 100, 150 and 200% scaling ([0058](adr/0058-release-installer-updates-and-languages.md)).

**Needs:** the name and icon (phase 7); a signing certificate; a place to publish updates; NVIDIA's terms read.

**Done when:** a clean Windows machine installs, updates and uninstalls the app, keeping the library.

A Linux build is later, not in phase 8 ([0011](adr/0011-windows-first-portable.md); the estimate on the branch `docs/linux-port-plan`).
