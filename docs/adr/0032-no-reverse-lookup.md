# 0032: No reverse lookup; gallery-dl is an option

Status: Accepted (2026-11-24). Changes [0009](0009-source-capture.md), [0010](0010-typed-tags-and-character-identification.md), [0012](0012-evidence-and-merge-pipeline.md) and [0016](0016-privacy-local-and-remote-producers.md).

## Context

The owner's rule is that tagging and the logic around it run on this machine and do not call web services. The plan had two features that went against it, both in phase 5 and both off unless a privacy rule allowed them:

| Feature | What it sent | To whom |
|---|---|---|
| Lookup by image | The image | SauceNAO, to find the post it came from |
| Lookup by MD5 | A hash of the file | Danbooru, to fetch the post and its curated tags |

They were there because no local model knows who drew an image or where it was posted, and a tagger knows only the characters that existed when it was trained.

## Decision

**Both are dropped.** The app never sends an image, or a hash of one, to a service in order to identify it. There is no `ReverseLookup`, no "booru lookup" producer and no lookup job.

What gives the same kind of information stays, and all of it is local or asked for by the owner:

- The tagger, for characters and series it knows.
- Naming a cluster once and tagging all of it, for characters it does not know ([0010](0010-typed-tags-and-character-identification.md)).
- The browser's download record, file-name patterns and sidecar files ([0009](0009-source-capture.md)).
- The tags of a source post, when the post is fetched with gallery-dl.

**gallery-dl stays, as an option the owner turns on.** It sends no image and no hash: it asks the site an image came from for a post, as a browser would, with the owner's cookies where the site needs them. Settings has a "Downloader" section with three things:

| Setting | Default | Does |
|---|---|---|
| Download | Not downloaded | Fetches the gallery-dl program into the tools folder ([0014](0014-model-management.md)); later, looks for a newer one or removes it |
| Use the downloader | Off | On: pasting a post or artist address saves its images with their details, and "fetch this post's details" works on a file whose post is known |
| Also fetch the details of posts on its own | Off | On: the enrich job of [0009](0009-source-capture.md) runs in the background for files whose post is known |

Until the program is downloaded and the first switch is on, the app contacts no site at all, and the capture screen says where to turn it on. The switch is gallery-dl's permission under [0016](0016-privacy-local-and-remote-producers.md): no separate rule is needed for it, and what it fetched is still written to the sent list.

**Still open:** whether a caption or resolver model may run on another machine of the local network. 0016 governs it until that is settled.

## Alternatives considered

- **gallery-dl always on once downloaded**, as planned: one switch fewer, but a background job that visits sites with the owner's cookies should be something the owner chose.
- **No gallery-dl**: nothing would ever contact a site, but a saved post would lose its artist, caption and tags, which no local model can supply.
- **Keep the MD5 lookup as a button**: it sends only a hash and is the cheapest way to correct artist and character names for files that came from a booru. Rejected by the owner: one rule without an exception is easier to trust.
- **Keep both behind the privacy rules**, as planned: off by default, but the code that uploads an image would exist in the app.

## Consequences

- Images that reached the collection with no recorded origin, a Twitter image saved by hand for one, keep only what the local models and the owner say about them. Their artist and post stay unknown unless the owner adds them.
- A file's MD5 is still computed: it finds exact duplicates and matches a file name that is a hash.
- Danbooru and other boorus remain sites like any other: a post from one can still be downloaded with gallery-dl, and its tags arrive as the tags of a source post.
- Trust rank 2 of [0012](0012-evidence-and-merge-pipeline.md) is now the source post and sidecar files.
- Phase 5 loses the lookup and its quota handling, and gains the Downloader settings. The privacy rules are left with one producer to name: a caption or resolver model that is not on this machine.
