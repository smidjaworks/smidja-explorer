# 0004: Thumbnail store in one file, served on an HTTP route

Status: Accepted

## Context

The grid shows thousands of thumbnails per scroll session. Decoding originals in the webview is far too slow, and Go's decoders are slow with patchy WebP and AVIF support. One file per thumbnail would mean 150k small files: block-rounding waste, slow copies, scattered on a hard disk.

## Decision

- libvips in the worker ([0005](0005-worker-process.md)) makes WebP thumbnails in two sizes: a normal one for every file and a large one on demand ([0026](0026-thumbnail-sizes-and-on-screen-priority.md)).
- The worker returns the bytes over the pipe ([0006](0006-worker-protocol.md)); the app stores them, so the worker never writes to app data.
- Storage sits behind a `ThumbStore` interface (put, get, delete). The implementation is `thumbs.db`, a SQLite file holding only pictures the app can make again: the thumbnails, one row per file and size, and the previews and animations ([0031](0031-stores-for-thumbnails-and-vectors.md)).
- **Versioning.** Each row carries a version built from the file's size and modified time and the thumbnail size and quality settings. A put replaces the row; a get with a different version is a miss, so a changed file or changed settings regenerate on their own.
- **The version is in the thumbnail URL**, so the route needs no lookup in `library.db` and the webview caches by URL.
- **A miss is made on the request**: the route makes the thumbnail in the on-screen lane and answers with it. The `thumbs.ready` event is for tiles whose request failed ([0026](0026-thumbnail-sizes-and-on-screen-priority.md)). This also refills the store after `thumbs.db` is deleted.
- **Write order.** The backlog is generated newest-first and the grid reads newest-first, so scrolling is close to a sequential read; the occasional compaction rewrites the file in order.
- The grid loads thumbnails from a service mounted on an HTTP route ([0019](0019-ui-to-app-communication.md)). Image bytes never pass through the call bridge.
- The grid is virtualised: only items on screen exist in the DOM.

## Alternatives considered

One file per thumbnail (see Context; still a valid `ThumbStore`), blobs in `library.db` ([0003](0003-sqlite-single-store.md)), a pre-allocated block file (deferred, [0017](0017-storage-layout-and-query-strategy.md)), Go decoders, Windows shell thumbnails, image data over the call bridge.

## Consequences

- One file of about 1.5 to 2 GB for 150k images, deletable and regenerable.
- The first fill takes a while; the app stays usable because visible items jump the queue.
- Thumbnails cross the pipe as base64 in JSON, about 13 KB each; a binary frame is the upgrade path.
- libvips is a native dependency ([0018](0018-build-and-dependencies.md)).
- Deletions leave free pages; an occasional compaction is needed.
- On Windows each route response is buffered: fine for thumbnails, a reason not to serve full-size originals the same way untested.
- The pure-Go driver does not expose chunked file growth, so the file may fragment on a hard disk ([0017](0017-storage-layout-and-query-strategy.md)).
