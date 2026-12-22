# 0009: Sources from local records

Status: Accepted. Sources, batches and file identity in detail: [0043](0043-sources-batches-and-file-identity.md)

## Context

The owner downloads runs of images from one source and wants each to keep its origin: site, artist, post link, caption, tags. Image files do not carry it. What Windows and the browser record at download is reliable; recovering a post afterwards only works when it can be found again. The owner saves mostly with "Save as" in the browser.

## Decision

**What is recorded at download.**

1. **Recorded origin.** Read the `Zone.Identifier` stream browsers attach on NTFS (host URL, referrer URL), as a background job after the scan. Chrome and Edge write both fields; Firefox and private windows are unverified, so it is best-effort. It is the main source of origin for the existing collection and for new files. Files dropped on the app from Explorer ([0025](0025-library-folder-rules-and-exclusions.md)) keep whatever Windows recorded.
2. **Automatic batches.** Files saved close together from the same site form a batch the owner labels once.
3. **No downloader.** The app downloads nothing from sites; gallery-dl was dropped ([0032](0032-no-reverse-lookup.md)).

**What the files themselves tell.**

4. **Filename patterns.** Site-specific parsers recover a post from IDs or hashes in the name (Pixiv artwork IDs, Danbooru MD5 names).
5. **Sidecar files.** A same-named file next to an image (`.txt` tags, `.json` or `.yaml` metadata, including gallery-dl's own when the owner runs it) is read as evidence.

There is no reverse lookup ([0032](0032-no-reverse-lookup.md)).

**Where metadata lives.** In the database, as evidence ([0012](0012-evidence-and-merge-pipeline.md)). Image files are never modified, since that changes their hash. The export is one file per library, written where the owner picks ([0046](0046-phase-3b-views-undo-export-and-update-path.md)). Metadata files are written beside the images only when the owner asks ([0061](0061-sequences-and-metadata-files.md) §5).

Saving from the browser with the source beside the file is smidja downloader, a separate browser extension whose sidecar file the app reads as any other ([0084](0084-media-source-sidecar.md)).

## Alternatives considered

Scraping everything afterwards (Twitter's file names do not map back to a tweet), a browser extension first (most work), official site APIs (none usable for Twitter/X or Pixiv), metadata written into the files, manual entry only.

## Consequences

- Twitter images already in the collection get the image host and little else.
- The recorded origin is worth reading: of a sample of 3,000 real files, 2,995 had a `Zone.Identifier` stream, all zone 3; the referrers are the site's root only, and 92% matched a site of the list. Zerochan, pixivFANBOX, Reddit and Civitai were added to the list from it.
