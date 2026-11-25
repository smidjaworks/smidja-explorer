# 0032: No reverse lookup; gallery-dl is an option

Status: Accepted. Changes [0009](0009-source-capture.md), [0010](0010-typed-tags-and-character-identification.md), [0012](0012-evidence-and-merge-pipeline.md) and [0016](0016-privacy-local-and-remote-producers.md).

## Context

Tagging runs on this machine and calls no web services. Lookup by image (SauceNAO) or MD5 (Danbooru) would send an image or hash to learn an artist and post no local model knows.

## Decision

**The app never sends an image, or a hash of one, to a service to identify it.** There is no `ReverseLookup`, no "booru lookup" producer and no lookup job.

The same kind of information comes from local sources or the owner's request:

- The tagger, for characters and series it knows.
- Naming a cluster once and tagging all of it, for characters it does not know ([0010](0010-typed-tags-and-character-identification.md)).
- The browser's download record, file-name patterns and sidecar files ([0009](0009-source-capture.md)).
- The tags of a source post fetched with gallery-dl.

**gallery-dl is an option the owner turns on.** It sends no image or hash: it asks the site an image came from for a post, as a browser would, with the owner's cookies where needed. Settings has a "Downloader" section:

| Setting | Default | Does |
|---|---|---|
| Download | Not downloaded | Fetches gallery-dl into the tools folder ([0014](0014-model-management.md)); later updates or removes it |
| Use the downloader | Off | Pasting a post or artist address saves its images with details; "fetch this post's details" works on a file whose post is known |
| Also fetch the details of posts on its own | Off | The enrich job of [0009](0009-source-capture.md) runs in the background for files whose post is known |

Until it is downloaded and the first switch is on, the app contacts no site; the capture screen says where to turn it on. The switch is gallery-dl's permission under [0016](0016-privacy-local-and-remote-producers.md); what it fetched is still written to the sent list.

**Open:** whether a caption or resolver model may run on another machine of the local network; 0016 governs it until then.

## Alternatives considered

Rejected: gallery-dl always on once downloaded (visiting sites with the owner's cookies should be chosen), no gallery-dl (posts lose artist, caption and tags), the MD5 lookup as a button (one rule without exception is easier to trust), lookups behind the privacy rules (the upload code would still exist).

## Consequences

- Images with no recorded origin keep only what local models and the owner say; their artist and post stay unknown unless the owner adds them.
- MD5 is still computed, for exact duplicates and file names that are a hash.
- Boorus are sites like any other: a post can be downloaded with gallery-dl and its tags arrive as a source post's.
- Trust rank 2 of [0012](0012-evidence-and-merge-pipeline.md) is the source post and sidecar files.
- Phase 5 has the Downloader settings and no lookup. The privacy rules name one remote producer: a caption or resolver model not on this machine.
