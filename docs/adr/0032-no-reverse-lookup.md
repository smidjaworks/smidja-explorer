# 0032: No reverse lookup and no downloader

Status: Accepted. Changes [0009](0009-source-capture.md), [0010](0010-typed-tags-and-character-identification.md), [0012](0012-evidence-and-merge-pipeline.md) and [0016](0016-privacy-local-and-remote-producers.md).

## Context

Tagging runs on this machine and calls no web services. Lookup by image (SauceNAO) or MD5 (Danbooru) would send an image or hash to learn an artist and post no local model knows. gallery-dl could fetch a post's details from its site, with the owner's cookies.

## Decision

**The app never sends an image, or a hash of one, to a service to identify it.** There is no `ReverseLookup`, no "booru lookup" producer and no lookup job.

**The app does not download from sites either.** gallery-dl was planned as an option (paste a post address, fetch a post's details); the owner dropped it on 2026-12-01. There is no Downloader section in Settings, no paste-an-address capture and no enrich job.

The same kind of information comes from local sources or the owner:

- The tagger, for characters and series it knows.
- Naming a cluster once and tagging all of it, for characters it does not know ([0010](0010-typed-tags-and-character-identification.md)).
- The browser's download record, file-name patterns and sidecar files ([0009](0009-source-capture.md)), including the `.json` files gallery-dl writes when the owner runs it themselves.
- An extension of the owner's ([0072](0072-extensions-hooks-and-blocks.md)): a tool the owner runs may look an image up online and answer with source claims. The app ships no lookup code and sends nothing to identify an image itself; it hands the tool only what its granted permissions give, and records each part in the Sent log.

## Alternatives considered

Rejected: the MD5 lookup as a button (one rule without exception is easier to trust), lookups behind the privacy rules (the upload code would still exist), gallery-dl as an option off by default (dropped by the owner: it visits sites with the owner's cookies, breaks when sites change, and is GPL).

## Consequences

- Images with no recorded origin keep only what local models and the owner say; their artist and post stay unknown unless the owner adds them or a sidecar file says.
- MD5 is still computed, for exact duplicates and file names that are a hash.
- Trust rank 2 of [0012](0012-evidence-and-merge-pipeline.md) is the source post as sidecar files give it.
- No code for gallery-dl is kept: no fetcher contract, downloader settings, capture jobs or capture API. The producer `source_post` stays reserved for a source post; nothing writes it.
- Nothing in the plan sends data out; the privacy rules of [0016](0016-privacy-local-and-remote-producers.md) wait for a remote producer.
