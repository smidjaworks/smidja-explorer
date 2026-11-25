# 0019: Three channels between the UI and the app

Status: Proposed (2026-11-22)

## Context

The Preact UI runs in a webview inside the Go process. Wails v3 ([0002](0002-go-wails-preact.md)) gives three ways for the two sides to talk, each good at one thing:

| Mechanism | Direction | Carries | Weak at |
|---|---|---|---|
| Service methods | UI to Go, with a reply | JSON; the UI gets a promise it can cancel | Binary data (it would be base64 inside JSON); pushing from Go |
| Events | Either way, no reply | JSON | Guaranteed delivery; large payloads |
| Services mounted on HTTP routes | UI to Go, HTTP GET | Bytes with headers | Anything that is not a GET of a resource |

The grid shows hundreds of images at a time out of 150,000, background jobs change data constantly, and the same file list can be a megabyte of IDs. Using one mechanism for everything fails on at least one of those.

[Diagram](../diagrams/ui-bridge.svg).

## Decision

Use all three, each for one job.

### 1. Calls for commands and queries

- A small number of service structs are registered, one per area: `AppAPI`, `NavAPI`, `LibraryAPI`, `FileOpsAPI`, `TagAPI`, `ReviewAPI`, `JobAPI`, `ModelAPI`, `CaptureAPI`, `SettingsAPI`. Each method is a few lines that call the core. No logic lives in them.
- Inputs and outputs are plain DTO structs written for the UI: integers, strings, slices, times as Unix milliseconds. Store types from [internal/contracts](../../internal/contracts) are not exposed directly, so the storage can change without breaking the UI. Wails generates the TypeScript types from the DTOs.
- Browsing is IDs first ([0017](0017-storage-layout-and-query-strategy.md)): `Query(filter)` returns the ordered ID list and a result token; `Rows(ids)` returns display rows for the hundred or so on screen. The UI keeps a small cache of rows.
- The UI tells the scheduler what is on screen with one debounced call, `SetVisible(ids)`.
- Errors: the app sets Wails' error-marshalling hook so that an `APIError` arrives in the UI as the rejected error's `cause`, an object with `code` and `message`. One wrapper in the UI reads it, so screens handle codes, not text.
- Methods that can be slow (`Query`, opening a folder) take a context. The UI cancels the previous call when a newer one replaces it, and the Go side stops. Longer work is still a job, not a call.
- IDs are 64-bit integers in Go and plain numbers in the UI. They are database row numbers and stay far below the point where a JavaScript number loses precision.
- Every call from the UI goes through one API module. Screens never import the generated bindings. That module is also what a browser-only mock replaces during UI development.

### 2. Events to say what changed, not to carry it

- Go emits a short, fixed list of events: `files.changed`, `thumbs.ready`, `tags.changed`, `review.count`, `jobs.progress`, `models.progress`, `worker.state`, `capture.progress`.
- Payloads are IDs and counters. The UI reacts by refetching what it is showing through a call. A lost or duplicated event then costs a stale row, not wrong data.
- One event hub in Go coalesces: it collects changes and emits each event type at most about ten times a second. A backlog run that finishes 300 thumbnails a second produces 10 events, not 300.
- Each event carries a revision counter. If the UI sees a gap it refetches the current view.
- The UI does not use events to talk to Go. Calls do that.

### 3. HTTP routes for bytes

Each route is a small service that implements an HTTP handler and is mounted on a path. Wails checks these routes before it serves UI files or, in dev mode, before it forwards to the Vite dev server, so they behave the same in both.

- `GET /thumb/<id>?v=<version>&s=<n or l>` reads `thumbs.db` ([0004](0004-thumbnail-cache-and-asset-handler.md)).
- `GET /file/<id>` serves the original for the viewer, when the webview can decode the format (JPEG, PNG, WebP, GIF, AVIF).
- `GET /preview/<id>?size=<pixels>` serves a worker-made WebP for formats the worker can decode but the webview cannot show, and for very large images. Which formats those are depends on the libvips build chosen in phase 0; PSD is not among them.
- URLs with a version are served with a long cache lifetime, so the webview's own cache does the work on scroll-back.
- Image bytes never go through a call.

### State

Go owns all data. The UI holds only view state: the filter, the scroll position, the selection, which panel is open. Preact signals hold it; there is no second copy of the library in the UI to keep in sync.

## Alternatives considered

- **Wails v2**: no cancellation, errors as text, and an asset handler that fails in dev mode with current Vite. See [0002](0002-go-wails-preact.md).
- **Calls only, images as base64**: one mechanism, but every thumbnail is encoded, wrapped in JSON, parsed and decoded again, and the webview cannot cache it.
- **A local HTTP and WebSocket server for everything**: full control, streaming, works in any browser. It opens a port that other programs on the machine can reach, so it needs a token and origin checks, and it gives up the generated typed bindings. Kept as the fallback for one case, below.
- **Events carrying the data**: fewer round trips, but the UI then holds a copy of the data that drifts when an event is missed.

## Consequences

- Three mechanisms to learn, but each screen uses them the same way: call to read, listen to know when to read again, `<img>` for pixels.
- The services are plain Go and can be tested without Wails.
- The UI can be tested without Go against a fake API module (the unit tests). Running it in a normal browser against fake data was dropped for now (amendment below).
- Not verified, for phase 0:
  - How long a call returning 150,000 IDs takes end to end. Calls are HTTP requests with a JSON body and no documented size limit. If it is slow, the list is fetched from a route as a binary array of 32-bit integers.
  - Whether range requests, which our own code must answer, give working video seeking. Each range is buffered whole on Windows. If it does not work, video is served from a loopback HTTP server with a per-session token.
- Amended 2026-11-23: the event list has grown with `dirs.changed`, `walk.progress` and `background.state`; [wails.md](../wails.md#event-hub) holds the current list.
- Amended 2026-11-25 (phase 1a, as built): there is no single hub; each part of the app that changes something counts the revisions of its own events. The two events that name files, `thumbs.ready` and `tags.changed`, go through `IDHub` (`internal/app/hub.go`): it gathers the IDs, sends at most one event every 100 ms, and past 2,000 IDs sends `reset: true` in place of the list. `thumbs.ready` names every thumbnail put in `thumbs.db` (by the route, the backlog or the refill); `tags.changed` every file a tag was put on or taken off. The UI checks the revisions of the four events that say what changed (`files.changed`, `dirs.changed`, `thumbs.ready`, `tags.changed`) in one place, `api.onMissedEvent`; a gap reads the open folder, its rows, the tree, the tags and the missing files again. The events that carry a whole state (`jobs.progress`, `worker.state`, `background.state`, `library.scan`, `transfer.progress`) are not checked: the next one replaces what was missed.
- Checked on 2026-11-22 against Wails v3.1.0: responses are fully buffered on Windows, a 304 answer is turned into a 500 so the routes never send one, and the UI's origin is `http://wails.localhost`. Details in [wails.md](../wails.md#constraints-that-shape-the-code).

## Amended 2026-11-25: no browser mock for now

The owner decided that the UI does not need to run in a plain browser against fake data for now. The fake API exists for the unit tests only (`frontend/src/test/fakeApi.ts`); the UI runs in the app (`wails3 dev` for hot reload).
