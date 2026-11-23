# 0001: Build a dedicated reference library app

Status: Accepted (2026-11-22). Widened the same day by [0020](0020-explorer-navigation.md): the app is also a general file explorer.

## Context

The collection is about 150,000 downloaded reference images in one folder. Windows Explorer cannot sort it by date in usable time, so the newest downloads are effectively invisible. Changing the folder template and sort column did not make it usable.

Beyond browsing, the owner wants each image to carry its source (site, artist, caption) and wants tagging and search, including by character across artists, with models doing most of the work.

## Decision

Build a purpose-made app: an indexed, newest-first image browser first, then source tracking, tagging and model-assisted description on the same foundation.

## Alternatives considered

- **Everything (voidtools)**: instant date sorting from the NTFS index, with a thumbnail view. Solves browsing only; still the recommended stopgap until phase 1 exists.
- **XnView MP, FastStone**: image browsers with caches. No source tracking or model tagging.
- **Eagle, Allusion**: reference managers with tags and a browser extension. Closest existing fit; unverified at 150k images, and no control over the tagging pipeline.

## Consequences

- The owner maintains the app.
- The first milestone must beat Explorer on the one thing that hurts: newest-first at 150k.
- Existing tools stay usable alongside it, because the app indexes the folder in place and does not move or rename originals.
