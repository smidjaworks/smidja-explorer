# 0058: The release: an installer with signing and updates, a second language

Status: Accepted in principle (the owner's choices of 2026-12-01; the tools are a proposal)

## Context

The app runs as a portable folder (`wails3 task portable`). There are no updates, no signing and no installer. The owner wants the installer as the last phase and a second interface language late; Linux comes later, after the release ([0011](0011-windows-first-portable.md)). macOS is not planned ([0011](0011-windows-first-portable.md)).

## Decision

Phase 8 makes the release:

- **A Windows installer, signed**, so SmartScreen does not warn. Getting the certificate is part of the phase.
- **Automatic updates**: the app checks for a new version and installs it when the owner agrees. The databases migrate at start, as they do now.
- **Uninstall keeps the data folder** (the library, thumbnails, vectors, models, logs) unless the owner asks to remove it.
- **A second interface language: Czech** (the owner's choice), on the groundwork of [0030](0030-interface-languages.md). Both use Latin script, so no CJK fonts or right-to-left layout.
- **The grid checked at 100, 150 and 200% scaling and on several monitors.**
- **NVIDIA's terms** for the app fetching CUDA and cuDNN for another user are read before the release (a listed risk).
- **The app's own name and icon**, given by the owner, are in place before this phase ([plan](../plan.md), phase 7).

## Consequences

- The "Not covered by any phase" rows for updates, signing and uninstall in the plan are covered here.
- The update source needs a place to publish builds; it is chosen in the phase.
- A Linux package is not part of the release; it comes with the Linux build, later ([0011](0011-windows-first-portable.md), the branch `docs/linux-port-plan`).
