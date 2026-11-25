# 0001: Build a dedicated reference library app

Status: Accepted. Widened by [0020](0020-explorer-navigation.md): the app is also a general file explorer.

## Context

The collection is about 150,000 reference images in one folder. Windows Explorer cannot sort it by date in usable time, so the newest downloads are effectively invisible. The owner also wants each image to carry its source (site, artist, caption), and tagging and search, including by character across artists, with models doing most of the work.

## Decision

Build a purpose-made app: an indexed, newest-first image browser first, then source tracking, tagging and model-assisted description on the same foundation.

## Alternatives considered

Everything (voidtools; browsing only, the stopgap until phase 1), XnView MP and FastStone (no sources or model tagging), Eagle and Allusion (unverified at 150k, no control over tagging).

## Consequences

- The owner maintains the app.
- The first milestone must beat Explorer at newest-first over 150k.
- The app indexes the folder in place and does not move or rename originals, so other tools stay usable.
