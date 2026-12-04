# 0058: The release: an installer, updates from GitHub Releases, a second language

Status: Accepted in principle (the owner's choices of 2026-12-01 and 2026-12-04; the screens are drawn on boards 119 to 122, to be agreed)

## Context

The app runs as a portable folder (`wails3 task portable`). There are no updates, no signing and no installer. The owner wants the installer as the last phase and a second interface language late; Linux comes later, after the release ([0011](0011-windows-first-portable.md)). macOS is not planned ([0011](0011-windows-first-portable.md)).

## Decision

Phase 8 makes the release:

- **A Windows installer, unsigned for now.** The NSIS installer Wails v3 makes, for the current user. Without a certificate Windows's SmartScreen warns at the first install; the release page says how to pass it and gives each file's SHA-256. Signing is a later item of the phase, when the owner gets a certificate (board 121).
- **Updates from GitHub Releases of this repository.** The app checks only when the owner asks, or at most once a day while a setting allows it; it shows what is new and installs only with the owner's agreement for each update. The address to check is a value of the build and is empty, so updates are off, until the repository is public under the app's name. A check sends nothing about the library, and the sent list records it. The databases update at the next start, as they do now (board 120).
- **Uninstall keeps the data folder** (the library, thumbnails, vectors, logs) and the models folder unless the owner asks to remove them (board 121).
- **A second interface language: Czech** (the owner's choice), on the groundwork of [0030](0030-interface-languages.md). **Claude translates it**: the app's text and the names the app ships (the medium tags and their groups, the tag kinds). Names the owner gave stay as they are, and a shipped name the owner renamed is the owner's. Both languages use Latin script, so no CJK fonts or right-to-left layout (board 119).
- **Scheduled copies of `library.db`**, every day by default (week, month or off), 7 kept by default (1, 3, 14 or 30), beside `library.db`, each made only after a quick check passes; `thumbs.db` and `vectors.db` are not copied, being made again from the files. **A restore** of any copy (scheduled or before an update) is chosen in Settings or with `rl restore` and done at the next start, before the library opens: the copy is checked first, and the library as it was is kept as `.before-restore-<when>.bak` (the newest only), so a restore can be undone the same way. A waiting restore is recorded in `restore.json` in the data folder and shown by a banner and a status bar segment (board 122).
- **The grid checked at 100, 150 and 200% scaling and on several monitors.**
- **NVIDIA's files come only from NVIDIA.** The app downloads CUDA and cuDNN from NVIDIA's own addresses after the owner accepts their licence; there is no mirror, and the installer ships none of them. NVIDIA's terms for the app fetching them for another user are read before the release (a listed risk).
- **The app's own name and icon**, given by the owner, are in place before this phase ([plan](../plan.md), phase 7).

## Consequences

- The "Not covered by any phase" rows for updates, signing and uninstall in the plan are covered here; signing stays open as a later item.
- The update check is a third kind of outbound connection, beside the downloads the owner starts and the catalogue's update; the plan's Telemetry row names it.
- A release publishes the installer, the portable zip and a list of their SHA-256s on GitHub Releases; how the download is checked beyond that list is decided on board 120.
- A Linux package is not part of the release; it comes with the Linux build, later ([0011](0011-windows-first-portable.md), the branch `docs/linux-port-plan`).
