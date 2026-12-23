# 0019: Three channels between the UI and the app

Status: Accepted

## Context

The Preact UI runs in a webview inside the Go process. Wails v3 ([0002](0002-go-wails-preact.md)) offers service methods (UI to Go with a reply, JSON, cancellable; poor for binary data and pushing), events (either way, no reply, no guaranteed delivery) and services on HTTP routes (bytes for a GET). The grid shows hundreds of images out of 150,000, jobs change data constantly, and a file list can be a megabyte of IDs. [Diagram](../diagrams/ui-bridge.svg).

## Decision

Use all three, each for one job.

### 1. Calls for commands and queries

- One service per area (`AppAPI`, `NavAPI`, `LibraryAPI`, `FileOpsAPI`, `TagAPI`, `ReviewAPI` and the rest, their interfaces in `internal/api`); each method a few lines calling the core.
- Inputs and outputs are plain DTOs (times in Unix milliseconds); store types from [internal/contracts](../../internal/contracts) are not exposed. Wails generates the TypeScript types.
- IDs first ([0017](0017-storage-layout-and-query-strategy.md)): `Query(filter)` returns the ordered IDs and a result token; `Rows(ids)` the rows on screen, kept in a small cache.
- `SetVisible(ids)`, debounced, tells the scheduler what is on screen.
- Wails' error-marshalling hook makes an `APIError` arrive as the error's `cause` with `code` and `message`; screens handle codes.
- Slow methods (`Query`, opening a folder) take a context; the UI cancels a superseded call. Longer work is a job.
- IDs are 64-bit in Go, numbers in the UI, far below JavaScript's precision limit.
- Every call goes through `src/api/` (one file per service behind the barrel `index.ts`); screens never import the generated bindings. The fake API (`frontend/src/test/fakeApi.ts`) is for unit tests only; the UI runs in the app (`wails3 dev`).

### 2. Events say what changed, not carry it

- The event list is in [wails.md](../wails.md#event-hub). Payloads are IDs and counters; the UI refetches through a call, so a lost event costs a stale row, not wrong data. The UI does not send events.
- Each part of the app counts the revisions of its own events. `thumbs.ready` (every thumbnail put in `thumbs.db`), `tags.changed` (every file a tag was put on, taken off, confirmed or rejected, or whose suggestions the merge changed) and `sources.changed` (always a reset: a pass of the reading of sources, a batch's label) go through `event.IDHub` (`internal/app/event/hub.go`): at most one event per 100 ms, `reset: true` instead of a list past 2,000 IDs.
- `api.onMissedEvent` (`frontend/src/api/folders.ts`) checks the revisions of every event that says what changed (`files.changed`, `dirs.changed`, `thumbs.ready`, `tags.changed`, `counts.changed` and the rest); a gap rereads what is shown. `counts.changed` ([ADR 0051](0051-keep-the-last-count-recount-in-the-background.md)) is the one event that carries values, not only what changed: the small counts Go holds (the review counts, the sites), sent only when a recount changed them; a missed one is checked like the others, and a gap reads the held counts again, which costs nothing. Other events carrying a whole state (`jobs.progress`, `worker.state`, `background.state`, `library.scan`, `transfer.progress`) are not checked.

### 3. HTTP routes for bytes

The routes are one middleware of the asset server (`Core.Routes` in `internal/app/routes.go`), matched by path before the UI files and the Vite dev server.

- `GET /thumb/<id>?v=<version>&s=<n or l>` reads `thumbs.db` ([0004](0004-thumbnail-cache-and-asset-handler.md)).
- `GET /file/<id>` serves the original: an image the webview decodes (JPEG, PNG, WebP, GIF, BMP, AVIF, SVG, ICO), or a video, in pieces ([0082](0082-video-thumbnails-playing-and-hover.md)).
- `GET /preview/<id>?v=<version>` serves a worker-made JPEG for the image formats the webview does not decode ([0026](0026-thumbnail-sizes-and-on-screen-priority.md)).
- The other routes: `/anim/` (animated tiles, [0068](0068-animated-previews-in-the-grid.md)), `/icon/` (the system's icons), `/subtitle/` ([0083](0083-file-groups.md)), `/outside/` (a picture searched with that is not in the library, [0055](0055-find-similar-from-anywhere.md)), `/tagpicture/` and `/heldpicture/` (a tag's picture, [0078](0078-a-picture-for-a-tag.md)), `/ext/` ([0072](0072-extensions-hooks-and-blocks.md)) and `/guidepicture/` ([0064](0064-user-guide-and-product-site.md)).
- Versioned URLs are cached long. Image bytes never go through a call.

Wails v3.1.0 buffers responses on Windows, turns a 304 into a 500 (routes never send one), and serves the UI from `http://wails.localhost` ([wails.md](../wails.md#constraints-that-shape-the-code)).

### State

Go owns all data. The UI holds only view state (filter, scroll, selection, open panel) in Preact signals.

## Consequences

- Each screen: call to read, listen to know when to read again, `<img>` for pixels. Services are plain Go, testable without Wails.
- Rejected: calls only with base64 images (uncacheable), a local HTTP/WebSocket server (an open port, no bindings), events carrying data (copies drift).
- Open: whether 150,000 IDs in one call is fast enough (else a binary array from a route). A video is served in ranged pieces on `/file/` ([0082](0082-video-thumbnails-playing-and-hover.md)).
