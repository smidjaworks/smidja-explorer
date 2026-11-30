# 0009: Source capture at download time, enrichment for the backlog

Status: Proposed

## Context

The owner downloads runs of images from one source and wants each to keep its origin: site, artist, post link, caption, tags. Image files do not carry it. Capturing at download is reliable (the post URL is known, it survives deleted posts); recovering afterwards only works when the post can be found again. The owner saves mostly with "Save as" in the browser.

## Decision

**Going forward: capture.**

1. **Recorded origin.** Read the `Zone.Identifier` stream browsers attach on NTFS (host URL, referrer URL), as a background job after the scan. Chrome and Edge write both fields; Firefox and private windows are unverified, so it is best-effort. It is the main source of origin for the existing collection and for new files until phase 5. Files dropped on the app from Explorer ([0025](0025-library-folder-rules-and-exclusions.md)) keep whatever Windows recorded.
2. **Automatic batches.** Files saved close together from the same site form a batch the owner labels once.
3. **Paste a URL.** The app runs gallery-dl on a post or artist URL and imports the images with author, caption, date, post link and tags.

**For the backlog: enrich what is recoverable.**

4. **Filename patterns.** Site-specific parsers recover a post from IDs or hashes in the name (Pixiv artwork IDs, Danbooru MD5 names).
5. **Sidecar files.** A same-named file next to an image (`.txt` tags, `.json` or `.yaml` metadata) is read as evidence.
6. **Enrich job.** For a file with a known post URL, gallery-dl in metadata-only mode (`-j`) stores the result.

There is no reverse lookup ([0032](0032-no-reverse-lookup.md)).

**Where metadata lives.** In the database, as evidence ([0012](0012-evidence-and-merge-pipeline.md)). Image files are never modified, since that changes their hash. The export is one file per library, written where the owner picks; nothing is written beside the images ([0046](0046-phase-3b-views-undo-export-and-update-path.md)).

**gallery-dl is an option.** It is not bundled: it is downloaded as the standalone executable from the project's Codeberg releases and updated like a model ([0014](0014-model-management.md)), and switched on in settings, off by default. The background enrich job needs a second switch, also off by default.

A browser extension (right-click, save to library) is in phase 6.

## Alternatives considered

Scraping everything afterwards (Twitter's file names do not map back to a tweet), a browser extension first (most work), official site APIs (none usable for Twitter/X or Pixiv), metadata written into the files, manual entry only.

## Consequences

- Twitter images already in the collection get the image host and little else.
- gallery-dl needs the owner's cookies for some sites and breaks when sites change; being a download makes it easy to update.
- gallery-dl is GPL; running it as a separate downloaded program keeps it apart from the app's code.
- Phase 0 checks how much `Zone.Identifier` data the real files hold.
