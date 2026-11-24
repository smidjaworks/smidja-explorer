# 0009: Source capture at download time, enrichment for the backlog

Status: Proposed (2026-11-22, revised the same day)

## Context

The owner often downloads a run of images from one source, for example twenty pieces by one artist from Twitter, and wants each image to keep its origin: site, artist, post link, caption, tags. Image files do not carry that information. It can be captured at download time, or recovered afterwards if something still points back to the post.

Capturing at download is more reliable: the post URL is known, it survives deleted posts, and it is one request made while the owner is already there. Scraping afterwards only works when the post can be found again, and bulk requests are more likely to be blocked.

## Decision

**Going forward: capture.**

1. **Recorded origin.** Read the `Zone.Identifier` stream that browsers attach to downloads on NTFS (host URL, referrer URL). This opens a stream per file, so it runs as a background job after the scan, not inside it. Chrome and Edge are confirmed to write both fields; Firefox and private windows are unverified, so treat it as best-effort.
2. **Automatic batches.** Group files saved close together from the same site into a batch, which the owner labels once.
3. **Paste a URL.** The app runs gallery-dl on a post or artist URL and imports the images with author, caption, date, post link and tags.

**For the backlog: enrich what is recoverable.**

4. **Filename patterns.** Site-specific parsers recover a post from the file name where the name carries an ID or hash (Pixiv artwork IDs, Danbooru MD5 names).
5. **Sidecar files.** A file next to an image with the same name (`.txt` tags, `.json` or `.yaml` metadata) is read as evidence.
6. **Enrich job.** For any file with a known post URL, a background job runs gallery-dl in metadata-only mode (`-j`) and stores the result. The same job serves captures and recovered files.

**Where metadata lives.** In the database, as evidence ([0012](0012-evidence-and-merge-pipeline.md)). Image files are never modified, because that changes their hash and breaks duplicate detection and MD5 lookups. A sidecar JSON per image is available as an export.

**gallery-dl is not bundled.** The app downloads the standalone executable from the project's Codeberg releases on first use and can update it, like a model ([0014](0014-model-management.md)).

A browser extension (right-click, save to library) is deferred.

## Alternatives considered

- **Scrape everything afterwards**: fails wherever nothing recorded the post. Twitter's default file names are a media key that does not map back to a tweet.
- **Browser extension first**: the best experience, but the most work, with per-site logic for reading captions.
- **Official site APIs**: Twitter/X has no usable free read tier; Pixiv has no public API.
- **Writing metadata into the image files**: portable, but changes the files.
- **Manual entry only**: does not scale to runs of twenty images.

## Consequences

- For Twitter images already in the collection, expect the image host and little else.
- gallery-dl needs the owner's login cookies for some sites and can break when a site changes. It is an optional path, and being a download makes it easy to update.
- gallery-dl is GPL-licensed; running it as a separate program that the app downloads keeps it apart from the app's own code.
- How much `Zone.Identifier` data the existing files hold is unknown until checked on real files.

## Amended 2026-11-23

The owner saves images mostly with "Save as" in the browser. So the recorded origin (point 1) is the main source of where a file came from for the existing collection and for new files until phase 5, and phase 0 checks how much of it the real files hold. A browser extension is acceptable where it helps, and stays in phase 6. Files can also arrive by being dropped on the app from Explorer ([0025](0025-library-folder-rules-and-exclusions.md)); they keep whatever origin Windows recorded.

## Amended 2026-11-24

Reverse lookup, point 7 of the backlog list, is dropped ([0032](0032-no-reverse-lookup.md)). gallery-dl is an option: it is downloaded and switched on in settings, off by default, and the enrich job of point 6 runs in the background only with a second switch, also off by default.
