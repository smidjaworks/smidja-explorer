# Extensions, protocol version 1

The design of extensions ([ADR 0072](../adr/0072-extensions-hooks-and-blocks.md), Proposed): the owner's own tools on this machine, which the app calls at fixed moments (hook points) and whose interface it draws from the design system (blocks). In order of authority: the ADR (the decision), this document (the meaning and the rules), [schema.json](extensions/schema.json) (the exact shape of every message) and the [examples](extensions/examples), which become golden files when built. Nothing here is built yet.

**Contents**

1. [Purpose and scope](#1-purpose-and-scope)
2. [Overview](#2-overview)
3. [Terms](#3-terms)
4. [Life cycle](#4-life-cycle)
5. [Wire protocol](#5-wire-protocol)
6. [Hook points](#6-hook-points)
7. [Places](#7-places)
8. [Views and blocks](#8-views-and-blocks)
9. [Actions](#9-actions)
10. [Image, chart and canvas](#10-image-chart-and-canvas)
11. [Results and the pipeline](#11-results-and-the-pipeline)
12. [Privacy and trust](#12-privacy-and-trust)
13. [Failures](#13-failures)
14. [Storage and the data folder](#14-storage-and-the-data-folder)
15. [Code map](#15-code-map)
16. [Interface and design](#16-interface-and-design)
17. [Testing](#17-testing)
18. [Examples](#18-examples)
19. [Extension ideas](#19-extension-ideas)
20. [Phases and sizes](#20-phases-and-sizes)
21. [Decisions left to the owner](#21-decisions-left-to-the-owner)
22. [Alternatives considered and prior art](#22-alternatives-considered-and-prior-art)

## 1. Purpose and scope

The owner asked, on 2026-12-08, for extensions that automate the library, add producers (the first: find an image's source, online if need be) and add panels and commands, written by the owner first. After weighing plugin runtimes ([§22](#22-alternatives-considered-and-prior-art)), the owner chose hooks: "It would just do http calls, it can call local tools, we dont need to solve sandboxing or anything", the interface drawn by the app with the logic "from external calls", and "a canvas type" for custom visuals.

**An extension is**: a program of the owner's that serves HTTP on this machine; any language; started by the owner (or, later, by the app, [§21](#21-decisions-left-to-the-owner)); trusted as `rl` is.

**An extension is not**: code loaded into the app; sandboxed; given the owner's files to change; given a port of the app's to call (it calls back through `rl --json`); able to draw anything but blocks, an image, a chart, or its own canvas inside the app's frame.

**Out of scope for protocol version 1**: extensions on another machine; extensions that push to the app (no server in the app); writing files; settings, models, roles, library folders; the tag manager's edits; a store or catalogue of extensions; signing.

## 2. Overview

```
 ┌──────────────────────── smidja explorer ───────────────────────────┐
 │                                                                    │
 │  sources pass ─┐   Extensions › command ─┐   viewer part / tab ─┐   │
 │                ▼                         ▼                      ▼   │
 │        internal/app/feature/extensions  (Queue lines, log, rules)  │
 │                │ hook calls (POST, JSON)          ▲ replies         │
 │                ▼                                  │                 │
 │        internal/extensions/call  (loopback only, limits, retries)  │
 └────────────────┬──────────────────────────────────┬────────────────┘
                  │ http://127.0.0.1:<port>/hooks/…  │
                  ▼                                  │
        ┌──────────────────────┐                     │
        │  the owner's tool     │── rl --json ────────┘ (reads, tag writes; ADR 0028)
        │  (Python, Go, Node …) │── the internet, if the tool wants (the tool's own)
        └──────────────────────┘

 Replies land in: extension_results (claims) → sources.Derive → merge → suggestions
                  undo steps (tags)  ·  views drawn from the design system  ·  Privacy › Sent
```

## 3. Terms

| Term | Meaning |
|---|---|
| **Extension** | One registered tool: an ID, a name, an address on loopback, switched on or off |
| **Manifest** | What the tool says of itself at `GET /extension` ([§5.3](#53-the-handshake)) |
| **Hook point** | A fixed moment the app calls the tool: `source.find`, `files.command`, the events, `view`, `action` ([§6](#6-hook-points)) |
| **Call** | One request to one hook point and its reply |
| **Place** | Where an extension's interface shows: the viewer's panel, a tab, a dialog, its settings page ([§7](#7-places)) |
| **View** | What the tool asks the app to show in a place: a list of blocks ([§8](#8-views-and-blocks)) |
| **Block** | One element of a view, drawn by the app from a design-system component |
| **Action** | The owner's use of a button, form, list row or hotspot, sent back to the tool ([§9](#9-actions)) |
| **Result** | An answer the app keeps: a source claim in `extension_results` ([§11](#11-results-and-the-pipeline)) |
| **Wants** | What a tool asks to be sent beyond the defaults (the thumbnail, the full path, …), given only when the owner ticks it ([§12](#12-privacy-and-trust)) |

## 4. Life cycle

| Step | What happens | The owner sees |
|---|---|---|
| **Register** | Settings › Extensions › Add: the owner types an address (`http://127.0.0.1:7811`). The app checks loopback, reads the manifest, checks the protocol version | The manifest's name, about, hook points, commands, places, wants; Add or Cancel |
| **Allow** | The owner ticks which wants to give (thumbnail, full path, sidecars, description); none ticked by default | The list of wants, each with a line saying what it sends |
| **On** | Switched on: its commands join Extensions ›, its places appear, its Queue line shows, its events start | The extension in the list as On |
| **Start of the app** | The manifest is read again; an unreachable tool stays on but marked Not reachable; a new version marks results of the older one as older ([§11](#11-results-and-the-pipeline)) | Not reachable, with Try again |
| **Calls** | Each hook point as in [§6](#6-hook-points); every call logged | The Queue line, the places, toasts |
| **Health** | A call that fails counts; three within a minute switch the extension off ([§13](#13-failures)) | A notice: "<name> was switched off after failing three times", Switch on again, Open log |
| **Changed manifest** | A new hook point, place or want takes effect only once the owner agrees; a want added is unticked | A line on the extension: "Asks for more", Review |
| **Off** | Nothing is called; its commands and places go; its results stay and still count | Off |
| **Remove** | The registration goes; Keep what it found (default) or Remove what it found (its `extension_results`, then the sources read again) | A dialog with that choice |

The app never starts the tool in protocol version 1 ([§21](#21-decisions-left-to-the-owner)).

## 5. Wire protocol

### 5.1 Transport

- HTTP/1.1 over TCP to the registered address. `http://` only: the address is loopback ([§12](#12-privacy-and-trust)), and a certificate on loopback adds nothing.
- The address must be `127.0.0.1`, `::1` or `localhost` (resolved once and checked to be loopback), with a port and an optional path prefix. The check is `serve.OwnServer`'s, moved to `internal/extensions` and shared.
- Redirects are not followed. Proxies from the environment are not used.
- `GET {base}/extension` for the manifest; `POST {base}/hooks/{hook point}` for every call.

### 5.2 Envelope

Request body (every `POST`):

| Field | Type | Meaning |
|---|---|---|
| `protocol` | integer | `1` |
| `app` | object | `{"name": "smidja explorer", "version": "…", "shape": 1}`: the app, and the version of the public shape the payloads use ([0062](../adr/0062-the-public-json-shape.md)) |
| `call` | object | `{"id": "<uuid>", "hook": "source.find", "attempt": 1, "at": "<RFC 3339 UTC>"}`; `id` is the same on a retry, so a tool can skip work done |
| `language` | string | `en` or `cs`: the app's language; the tool answers in it |
| `data` | object | The hook point's request ([§6](#6-hook-points)) |

Reply body (HTTP 200):

| Field | Type | Meaning |
|---|---|---|
| `protocol` | integer | `1` |
| `ok` | object | The hook point's reply, when it did what was asked; or |
| `error` | object | `{"code", "message", "retryAfter"?}`: when it did not |

An event's reply may be HTTP 204 with no body. Any other status, a body that is not JSON, a reply that is neither `ok` nor `error`, or one past its limit is a **failed call** ([§13](#13-failures)).

Error codes:

| Code | Meaning | The app |
|---|---|---|
| `invalid` | The request was not understood | Logs it; counts as a failure |
| `not_found` | Nothing for this file or action | Shows the message; not a failure |
| `unavailable` | Try later (the tool's own service is down) | Retries a background call after `retryAfter` or the backoff; a call the owner made shows the message and Try again |
| `rate_limited` | Too many calls | Waits `retryAfter` seconds (at most 3600) before the next background call |
| `unsupported` | The hook point is not served | Logs it; the hook point is dropped until the manifest is read again |
| `internal` | The tool failed | Counts as a failure |

`message` is the tool's text, in the request's language, shown as it is (at most 500 characters).

### 5.3 The handshake

`GET {base}/extension` returns the manifest (the schema's `manifest`):

| Field | Meaning |
|---|---|
| `protocol` | The protocol versions served, `[1]`; the app uses the highest both know, or refuses |
| `id` | Lower-case letters, digits and `-`, at most 40; stable for the tool's life |
| `version` | The tool's version, any string; a change marks older results ([§11](#11-results-and-the-pipeline)) |
| `name`, `about` | `{"en": …, "cs": …}`, both required; shown as the owner's names are |
| `homepage` | Optional, `https://` |
| `hooks` | The hook points served |
| `events` | The events it wants (a subset of `files.added`, `files.changed`, `tags.changed`) |
| `commands` | `[{"id", "scope": "files" \| "folder" \| "app", "label": {en, cs}, "max"?}]`: `max` is the most files a call takes (at most 500) |
| `places` | `[{"id", "in": "viewer" \| "tab" \| "settings", "title": {en, cs}, "kinds"?}]`: `kinds` limits a viewer part to file kinds (`image`, …) |
| `sourceFind` | `{"onDemand": true, "background": bool, "perMinute": n}`, when `source.find` is served |
| `wants` | What it asks for beyond the defaults: `thumbnail`, `fullPath`, `sidecars`, `metadata`, `description` |
| `concurrency` | Calls at once, 1 to 4; default 1 |

### 5.4 The caller's key

When an extension is registered, the app makes a random key and shows it on the extension's settings page (Copy). Every request carries `X-Smidja-Key: <key>`. A tool that checks it knows the call is the app's and not another program on the machine. The app does not require the tool to check it.

### 5.5 Limits and timeouts

| | Limit |
|---|---|
| Request body | 16 MiB (thumbnails are at most 512 px, about 60 KiB each, in base64) |
| Reply body | 256 KiB; 8 MiB when it carries an `image` block or a canvas |
| A view | 200 blocks, nesting none (blocks are flat; a form holds its fields) |
| Text | 500 characters a label or message, 20,000 a `text` block |
| Handshake | 3 s |
| `view` | 5 s (the place shows the loading state from 300 ms) |
| `action` | 15 s |
| `source.find` | 60 s a file |
| `files.command` | 10 minutes; the Queue line shows it working and Cancel closes the connection |
| Events | 10 s |

Headers sent: `Content-Type: application/json`, `User-Agent: smidja-explorer/<version>`, `X-Smidja-Key`, `X-Smidja-Call: <call id>`.

### 5.6 Retries and order

- **Background calls** (events, the background `source.find` line): retried after 2 s, 10 s, 60 s, then given up and logged; the same `call.id`.
- **Calls the owner made** (a command, Find source, a view, an action): never retried by the app; the failure is shown with Try again.
- **Order**: events go in order per extension, one batch at a time. Other calls may overlap up to `concurrency`.

## 6. Hook points

Each hook point: when, the request's `data`, the reply's `ok`, what the app writes, undo, the Queue.

### 6.1 `source.find`

**When**: Find source online… on picked files (Extensions › *name* › Find source, also in the viewer's Sources part); and, when the manifest says `background` and the owner switches it on, a background line over files with no settled site, newest first, at most `perMinute`. Never in the sources pass itself: the pass reads what was found ([§11](#11-results-and-the-pipeline)).

**Request `data`**:

| Field | Always | Meaning |
|---|---|---|
| `file` | yes | The public `File` (relative path, name, kind, size, dates, width, height, tags) |
| `md5` | yes | Lower-case hex, when read |
| `origin` | yes | `{"host", "referrer"}` as Windows recorded them at download; empty when none |
| `sources` | yes | The public `Sources` as the app has settled them |
| `fullPath` | want | The full path |
| `thumbnail` | want | `{"mime", "width", "height", "data"}`, at most 512 px, never the original |
| `sidecars` | want | The sidecar files' parsed facts |

**Reply `ok`**: `{"claims": [Claim], "note"?}`, where a claim is:

| Field | Meaning |
|---|---|
| `site` | A site ID of the app's site list (`pixiv`, `danbooru`, …) or empty |
| `postURL` | The post's address; the site is found from it when `site` is empty |
| `mediaURL`, `artist` | Optional |
| `names` | Optional raw tags with roles, as a sidecar's (`{"name", "role"?: "artist" \| "character" \| "series" \| "general"}`) |
| `confidence` | 0 to 1 |
| `title` | Optional, a line shown with the claim |

No claims is an answer too (`"claims": []`): the app keeps it, so the file is not asked again for this version.

**Writes**: one row of `extension_results` per file; the file marked due for a read of its sources. **Undo**: none needed; a result is evidence, not a tag; the owner's acceptance of a suggested artist is the owner's step as ever. **Queue**: the extension's line, "Finding sources: 3 of 20".

### 6.2 `files.command`

**When**: the owner picks Extensions › *name* › *command* from the context menu of a selection (`scope: files`), a folder (`folder`), or the command palette (`app`). The menu entry is disabled past `max` files, with its reason.

**Request `data`**: `{"command": "<id>", "scope", "files": [File], "folder"?: Folder, "search"?: "<the view's search line>"}` and the wants ticked.

**Reply `ok`**: any of `toast` (`{"text"}`), `tags` (`{"add": [{"refs", "names"}], "remove": [{"refs", "names"}]}`), `open` (`{"search"}` or `{"file": ref}`), `view` (shown in a dialog, [§7](#7-places)).

**Writes**: tags only, by name; a name the library does not have is refused with the closest names, as for MCP ([0028](../adr/0028-command-line-and-mcp-server.md)), and shown in the toast; **one step of undo** named "<extension>: <command>"; counts marked. **Queue**: the line shows the command while it runs; Cancel.

### 6.3 Events: `files.added`, `files.changed`, `tags.changed`

**When**: after the change commits, batched per extension at most every 2 seconds (the `event.IDHub` pattern); a batch past 2,000 files is sent as `reset: true` with no refs. Held while the app is paused, released after.

**Request `data`**: `{"event", "refs": [int], "reset": bool}`. The tool reads what it needs through `rl --json`.

**Reply**: HTTP 204 or `ok: {}`.

**Loop guard**: a change made by this extension's own reply, or by `rl` during its call (the call ID is carried to `rl` in `SMIDJA_CALL`, [§21](#21-decisions-left-to-the-owner)), is not sent back to it.

### 6.4 `view` and `action`

**When**: a place is shown ([§7](#7-places)); an action is used ([§9](#9-actions)).

**`view` request `data`**: `{"place": "<id>", "file"?: File, "files"?: [File], "aim"?: string, "state"?: string}`: the file shown for a viewer part, the picked files for a dialog, the tab's aim, and the opaque `state` the last view of this place carried.

**`view` reply `ok`**: a View ([§8](#8-views-and-blocks)).

### 6.5 Later hook points

| Hook point | Request | Reply | Into |
|---|---|---|---|
| `tags.suggest` | A file, thumbnail if wanted | Raw tags with confidence and kind if known | Evidence `raw_tags`, producer `extension`, merged by trust the owner sets per extension |
| `file.preview` | A file of an extension the manifest names, its full path | An image (PNG or JPEG) | A stand-in ([0056](../adr/0056-stand-in-images-for-more-formats.md)); its version is the extension's |
| `tag.view`, `faces.view` | A tag; a face group | A View | A tag's panel; the Faces view's group panel |

## 7. Places

| Place `in` | Where | Called with | Refreshed |
|---|---|---|---|
| `viewer` | A part of the viewer's info panel, titled with the place's title and the extension's name; collapsed until opened, as the other parts | The file shown | When the file changes and the part is open; by `refresh` |
| `tab` | A tool tab, opened from Extensions › *name* › *place* or Tools | The tab's `aim` (kept with the tab) | When shown; by `refresh` |
| `dialog` | A dialog, opened by a command's reply `view` | The picked files | Only by actions |
| `settings` | The extension's page in Settings › Extensions, below the app's own rows (address, key, wants, log) | — | When opened |

A place shows the design system's loading state from 300 ms, `LoadFailed` with Try again on a failed call, and Not reachable when the extension is.

## 8. Views and blocks

A view is `{"id", "title"?, "state"?, "refresh"?, "blocks": [Block]}`:

- `id`: the tool's name for it, sent back with actions.
- `state`: an opaque string (at most 8 KiB) the app sends back with the next `view` and every `action` of this place, so a tool may keep no state of its own.
- `refresh`: seconds (at least 5) to call `view` again while the place is shown.

Every block has `type` and an optional `id` (needed for a patch, [§9](#9-actions)). Unknown types are drawn as a notice "This extension needs a newer smidja explorer" and logged.

| Block | Fields | Drawn by | Rules |
|---|---|---|---|
| `heading` | `text`, `level` 1 or 2 | `Heading` | |
| `text` | `text`, `markdown` | `Snippet`'s typography | Markdown: bold, italic, code, lists, links `https://` and `http://` only, opened in the default browser; no images, no HTML |
| `fields` | `items: [{label, value, copy?}]` | `PropertyList` | `copy` adds the system's Copy |
| `files` | `refs: [int]`, `size`: `small` \| `medium` | `GridTile` | Refs not in the library (or hidden from the owner's view) are left out, with a line saying how many; a click opens the viewer, as everywhere |
| `tags` | `names: [string]`, `action`? | `Chip` | Names the library has show as its tags (kind icon); others as plain chips; `action` makes each chip an action with its name as value |
| `list` | `items: [{id, title, detail?, file?, actions?: [{id, label}]}]` | `ListRow` | `file` puts its thumbnail at the start; at most 100 items |
| `form` | `id`, `fields: [Field]`, `submit: {id, label}` | `Field`, `Checkbox`, `Switch`, `Slider`, `Picker`, the tag field, the folder picker | Field kinds: `text`, `number`, `select`, `checkbox`, `switch`, `slider`, `tag`, `folder`; `required`, `min`, `max`, `step`, `options`; checked in Go before the action is sent; `folder` gives a library folder's relative path only |
| `actions` | `items: [{id, label, variant, confirm?}]` | `Button` | `variant`: `primary` (one a view), `secondary`, `danger`; `confirm` asks with the system's Dialog first |
| `notice` | `tone`, `text` | `Banner` | `tone`: `info`, `success`, `warning`, `error` |
| `progress` | `value` (0 to 1, or null), `text` | `Progress` | Use with `refresh` |
| `empty` | `title`, `text`? | `EmptyState` | |
| `image` | [§10](#10-image-chart-and-canvas) | the image block | |
| `chart` | [§10](#10-image-chart-and-canvas) | the chart component | |
| `canvas` | [§10](#10-image-chart-and-canvas) | the canvas frame | |

**Accessibility**: every block is reachable by the keyboard in its order; images and hotspots need `alt` and `label`; a view without them is drawn, and the missing labels are logged.

**Text**: the tool's, in the request's language, shown as it is (the app's i18n holds only the frame's own words). Interface text rules for the tool are in its guide page ([§16](#16-interface-and-design)).

## 9. Actions

An action is sent as `POST /hooks/action` with `data`:

| Field | Meaning |
|---|---|
| `place`, `view` | Where it was used |
| `action` | The button's, row action's, hotspot's or form's `id` |
| `values` | A form's values by field name; a chip's name; a list row's `id` |
| `files` | The place's files (the viewer's file, a dialog's picked files) |
| `point` | `{x, y}` in image pixels, for a click on a clickable image outside its hotspots |
| `state` | The view's `state` |

The reply `ok` holds one or more of these; `view`, `patch` and `close` exclude one another, and writes (`tags`, `claims`) are made before the view changes:

| Reply | Effect |
|---|---|
| `view` | Replaces the place's view |
| `patch` | `[{"id", "block"}]`: replaces blocks by `id`; an unknown `id` fails the reply |
| `close` | Closes a dialog; elsewhere ignored |
| `toast` | `{"text"}`, the system's Toast |
| `tags` | As `files.command`'s; one step of undo named "<extension>: <action's label>" |
| `claims` | `{"ref", "claims": [Claim]}`: as `source.find`'s, saved for that file (Use this source) |
| `open` | `{"search"}` or `{"file"}` |
| `data` | Handed to the place's canvas ([§10.3](#103-canvas)) |

While an action waits, its control shows the system's busy state; the rest of the view stays usable.

## 10. Image, chart and canvas

Three levels of custom visuals, safest first. The frame around each (its title, the loading, the error) is the app's.

### 10.1 `image`

| Field | Meaning |
|---|---|
| `mime` | `image/png`, `image/jpeg`, `image/webp`, `image/svg+xml` |
| `data` | Base64, at most 4 MiB decoded, at most 4096 px a side |
| `width`, `height` | Its pixels; the block scales it to the place's width, keeping its shape |
| `alt` | Required |
| `hotspots` | `[{shape: "rect" \| "poly", coords: [numbers in image pixels], label, action? \| file?}]`, at most 500 |
| `clickable` | A click outside the hotspots sends an action with `point` |

The app checks the bytes' type by sniffing, never by `mime` alone, and serves them from `/ext/<id>/image/<token>` (a token per view, gone with the view). An SVG is shown in an `<img>`, where the browser runs no script and loads nothing. Hotspots are drawn as the system's focus ring on hover and focus, reachable by Tab in their order; a `file` hotspot opens the viewer and shows the tile's preview on hover.

### 10.2 `chart`

| Field | Meaning |
|---|---|
| `kind` | `bar`, `line`, `scatter`, `heatmap` |
| `title`, `x`, `y` | Labels; `x.type`: `number`, `time`, `category` |
| `series` | `[{name, points: [{x, y, file?, action?}]}]`, at most 10 series, 5,000 points |

Drawn by the system's chart component (not yet in the design system, [§16](#16-interface-and-design)) in its own colours, light and dark. A point with `file` opens the viewer; with `action`, sends it.

### 10.3 `canvas`

The escape hatch for interactive visuals (a timer, drawing, live zoom).

| Field | Meaning |
|---|---|
| `html` | One document with its scripts and styles inline, at most 1 MiB |
| `height` | Starting height in CSS pixels, at most 2,000 |
| `data` | Any JSON, handed to the canvas when it loads |

- Served from `/ext/<id>/canvas/<token>/` into `<iframe sandbox="allow-scripts">` (no `allow-same-origin`: its origin is opaque, it cannot reach the app's page, storage or bindings).
- Headers: `Content-Security-Policy: default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:` (no network of any kind).
- The app adds the design system's token stylesheet (colours, type, spacing as CSS variables) before the tool's styles, so a canvas can look like the app.
- **The bridge**, by `postMessage`, the app checking `event.source` is the frame:

| From the canvas | Effect |
|---|---|
| `{"type": "action", "id", "values"?}` | Sent as an action; its reply's `data` comes back |
| `{"type": "open", "file": ref}` | Opens the viewer on a library file |
| `{"type": "resize", "height"}` | Within the place's limit |

| To the canvas | When |
|---|---|
| `{"type": "data", "data"}` | On load, and on an action's `data` reply |
| `{"type": "theme", "mode": "light" \| "dark"}` | On load and when it changes |

## 11. Results and the pipeline

- **`extension_results`** keeps each `source.find` answer (and an action's `claims`): file, extension, hook point, the extension's version, the claims, when.
- **In the sources**: the sources pass (`sources.Pass.one`) reads a file's results and adds them to `Derive` as claims of producer `extension`, model `<id>@<version>`. Their evidence is not one of `c.SourceProducers`, so `SaveSourceRead` keeps it apart; `sources.Version()` is not changed by extensions, as their results are stored, not computed in the pass.
- **Weight**: trust rank 3 in the merge ([0012](../adr/0012-evidence-and-merge-pipeline.md)); a claim's confidence is capped at 0.75, below a sidecar's 0.8, unless the owner raises the cap for that extension (at most 0.9). A site settles by `sites.Combine` with the other claims, as today.
- **Sites**: a claim's `site` must be in the site list; otherwise the site is found from `postURL` (`sites.OnSite`); otherwise the claim keeps its post address and artist with no site, shown as a link.
- **Versions**: a result of an older version still counts, marked "found by an older version" in the viewer with Ask again; the background line asks again only for files whose result is older when the owner chooses Ask again for all.
- **Removed extension**: Keep what it found leaves its results (they are the owner's facts now); Remove what it found deletes them and reads the files' sources again.

## 12. Privacy and trust

- **Nothing leaves the machine through the app**: loopback only, checked when registered and on every call (the name is resolved again).
- **What a call sends** is listed per hook point ([§6](#6-hook-points)); the defaults hold no full path and no picture. `thumbnail`, `fullPath`, `sidecars`, `metadata` and `description` are sent only when the owner ticks them for that extension.
- **The Sent record**: each file a call names goes into `sent_log` with producer `extension`, host the extension's ID, and what was sent (`facts`, `thumbnail`, `fullPath`, …), so the viewer's Sent shows "given to <name>". Events (refs only) are recorded as `refs`.
- **Scope**: an extension sees what the owner sees, as `rl` does: library folders only, hidden files as the browser shows them. Whether the never-send rules of Settings › Privacy also apply is open ([§21](#21-decisions-left-to-the-owner)); recommended: yes, since a tool may send on what it gets.
- **What is never offered**: moving, renaming, copying, writing, trashing a file; new folders, imports, exports; settings, models, roles, library folders, exclusions; the tag manager's edits; collections and saved views; duplicates' and look-alikes' answers; undo itself. The tool may reach the rest of what `rl` offers through `rl`.
- **The owner's tool is the owner's**: what it sends to the internet the app cannot see; the settings page says so in one line.

## 13. Failures

| Case | The app |
|---|---|
| Not reachable (connection refused, timeout on connect) | Marks it Not reachable; places show Not reachable with Try again; background calls wait and try every 60 s, then every 10 minutes; does not count toward the switch-off |
| A call times out, fails (status, JSON, limits), or answers `invalid` or `internal` | Logs it with the reason; counts one failure; the place or the toast says so with Try again |
| Three failures within a minute | Switches the extension off; a notice with Switch on again and Open log |
| A view with an unknown block, missing labels, refs outside the library | Draws what it can; logs what it left out |
| The app quits during a call | Closes the connection; the call is logged as cancelled |

The log, `logs/extensions.jsonl`: one line per call (time, extension, hook point, call ID, files, result code, milliseconds, bytes each way), rotated at 10 MB with ten kept, as `mcp.jsonl`; Settings shows the latest 20 per extension.

## 14. Storage and the data folder

`library.db`, one migration pair in `internal/library/sqlitelib/migrations`, with its in-memory version (`memlib`), its shared tests (`libtest`) and its rows in `libtest/changes.go`:

| Table | Columns | Notes |
|---|---|---|
| `extensions` | `id` PK, `name`, `address`, `enabled`, `key`, `manifest` JSON, `version`, `wants` JSON, `cap` REAL, `background` BOOL, `added_at`, `seen_at` | One row per registered extension |
| `extension_results` | `file_id`, `extension_id`, `hook`, `version`, `payload` JSON, `at`; PK (`file_id`, `extension_id`, `hook`) | Deleted with the file's row; area `sites` marked on a write |

`sent_log`: no change of schema; producer `extension`.

The data folder: `logs/extensions.jsonl` and its rotations, named in `internal/datafiles` (so Settings › Storage, the uninstaller and the start's clean-ups know them).

## 15. Code map

| Component | Package | Holds | Reuses |
|---|---|---|---|
| Types and rules | `internal/extensions` (pure; depguard `pure`) | The manifest (parse, check, fuzzed), the envelope, the claims, the wants, the loopback check (moved from `serve.OwnServer` and shared) | `capabilities.Parse`'s style; `internal/shape` |
| Blocks | `internal/extensions/blocks` (pure) | A view parsed and checked: types, limits, refs and tag names (through funcs), the Markdown subset, images sniffed, hotspots in bounds | `tagkey` |
| Client | `internal/extensions/call` | The HTTP client: loopback checked per call, limits, timeouts, retries, headers; depguard: `net/http` here and in `internal/models/serve`, `internal/models/fetch` only | — |
| Test kit | `internal/extensions/exttest` (tests only, depguard `test-support`) | A fake extension (`httptest`) scripted per hook point; the conformance checks of [§17](#17-testing) | `workertest`'s scripted fake |
| Feature | `internal/app/feature/extensions` | `Extensions` over `base.Base`: the registry, on and off, the handshake, the switch-off rule, the log, the events' batches and loop guard, `ExtensionService` (Wails) | `job.Parts`, `datafolder`'s rotated `CallFile`, `event.IDHub` |
| Job | same | One job `extensions` in `job/jobplan.go`, its lines one per extension (the plan's entry holds lines made at run time); held by the pause and the light hold | `job.Loop` |
| Sources | `internal/sources`, `internal/merge`, `internal/contracts` | `Input.Extra`; `c.ProducerExtension`; its trust row | `Derive`, `trusts` |
| Stores | `internal/contracts`, `sqlitelib`, `memlib`, `libtest` | `ExtensionStore`, `ExtensionResultStore` | — |
| Routes | `internal/app/routes.go` | `/ext/<id>/image/<token>`, `/ext/<id>/canvas/<token>/` with their headers | `serveMade` |
| Assembly | `internal/app/extensionsuse.go`, `internal/shell` | The feature handed: the tag writes as undo steps (`Assistant`'s), the results' reader to the sources pass, the menu's feed, the routes | ADR 0069's rules |

Depguard: `internal/app/feature/extensions` imports no other feature; `internal/extensions` and `blocks` are pure; only `call` makes requests.

Frontend:

| Component | File | Holds |
|---|---|---|
| Calls | `frontend/src/api/extensions.ts` | The only module calling `ExtensionService` |
| State | `frontend/src/extensions.ts` | The list, reachability, the places, kept up to date (`live("extensions", …)`) |
| Commands | `commands.ts`, `ContextMenu.tsx`, `keyhelp.ts` | A scope `extension` whose entries are added while running, labelled with the manifest's text |
| Blocks | `frontend/src/ui/blocks/` | One component per block, each typed exactly, with tests; the form's state; the action round trip |
| Places | `views/ExtensionPart.tsx`, a tab kind `extension` in `tabs.ts`, `views/ExtensionDialog.tsx`, `views/ExtensionSettings.tsx` | |
| Settings | `views/Extensions.tsx` | The list, Add, Test, on and off, wants, the key, the log |
| Canvas host | `frontend/src/ui/blocks/CanvasFrame.tsx` | The iframe, the bridge, the checks |
| Text | `frontend/src/i18n` | The frame's own words in English and Czech |

## 16. Interface and design

Before any interface code (the design rules of `AGENTS.md`), in Claude Design:

**Design system (new components)**

| Component | States |
|---|---|
| Block frame | Title with the extension's name; loading; failed with Try again; Not reachable; off |
| Image with hotspots | Rest, hover, focus, a file hotspot's preview; keyboard order |
| Chart | Bar, line, scatter, heatmap; light and dark; a point's hover and focus |
| Canvas frame | The frame around foreign content, its resize limit; marked as the one exception to drawing from the system |

The other blocks use components the system has: `Heading`, `Snippet`, `PropertyList`, `GridTile`, `Chip`, `ListRow`, `Field`, `Checkbox`, `Switch`, `Slider`, `Picker`, `Button`, `Banner`, `Progress`, `EmptyState`, `LoadFailed`, `Dialog`, `Toast`.

**Boards**

1. Settings › Extensions: the list, Add (address, the manifest shown, wants), an extension's page (key, wants, the background line, the cap, the log)
2. Extensions › in the context menu and the command palette; the Queue line
3. The viewer's part: the source lookup (Find source, matches, Use this source), the claim in Sources ("found by …"), Sent
4. A tool tab with a view (the similarity map) and with a canvas (the gesture timer)
5. A dialog view after a command
6. The notices: switched off, asks for more, needs a newer app

**The guide**: `docs/guide/{en,cs}/extensions.md` when built: what an extension is, adding one, what it is sent, and for authors a link to this document.

## 17. Testing

| What | How |
|---|---|
| Manifest, envelope, views | Unit tests and fuzzing in `internal/extensions` and `blocks`: every limit, unknown fields, wrong versions, bad refs, the Markdown subset |
| Golden files | `docs/design/extensions/examples` become golden files read by both the Go tests and `exttest`; compared byte for byte, LF |
| Client | Against `httptest`: loopback refused otherwise, redirects refused, timeouts, limits, retries with the same call ID, the key sent |
| Feature | With `exttest`'s fake: handshake, on and off, the switch-off rule, events batched and the loop guard, writes as one step of undo, counts marked, `sent_log` rows |
| Sources and merge | `derive_test`: extension claims settle a site; `SaveSourceRead` keeps them; the cap; an older version still counts |
| Stores | `libtest` on SQLite and in memory; `changes.go` |
| Frontend | Vitest: each block (keyboard, labels), the form's checks, the action round trip, the canvas bridge (source checked, unknown messages ignored) |
| Conformance for authors | `rl extension check <address>` (a later row in `capabilities.json` for `rl`): runs the handshake and each hook point the manifest names against fixed files, and reports what fails |
| Live check | `REFLIB_DATA`, `REFLIB_PLACES` on generated folders, `REFLIB_BACKGROUND=1`; `exttest`'s fake served as a program; Find source on a file, the claim in the viewer, the line in Sent (UI Automation, no system dialogs) |

## 18. Examples

### 18.1 The source lookup, end to end

```
owner            app                                     tool (127.0.0.1:7811)        lookup service
  │ picks 20 files, Find source                                │                            │
  │──────────────────▶│ Queue line "Finding sources: 0 of 20"  │                            │
  │                   │ POST /hooks/source.find (file 1,        │                            │
  │                   │   md5, origin, thumbnail: ticked)       │                            │
  │                   │──────────────────────────────────────▶ │  (the tool's own call)     │
  │                   │                                         │──────────────────────────▶ │
  │                   │                                         │◀────────────────────────── │
  │                   │ ◀── ok {claims: [pixiv, post, artist,   │                            │
  │                   │          0.91]}                         │                            │
  │                   │ sent_log: file 1 → extension, thumbnail │                            │
  │                   │ extension_results ← claims; file due    │                            │
  │                   │ sources pass: Derive + extension claim  │                            │
  │                   │   (capped 0.75) → site pixiv settles    │                            │
  │                   │ merge: artist suggested                 │                            │
  │◀──────────────────│ Review shows the suggestion; the viewer's Sources "found by Source lookup"
```

The request and reply are [source-find-request.json](extensions/examples/source-find-request.json) and [source-find-reply.json](extensions/examples/source-find-reply.json); the viewer part's view is [view-source.json](extensions/examples/view-source.json); the manifest [manifest.json](extensions/examples/manifest.json).

### 18.2 A rule engine

A tool subscribed to `files.added`. On each batch it reads the files through `rl info --json`, and for each rule ("in `Refs/anatomy`, tag `anatomy`") calls `rl tag add`. Its writes are the owner's steps through `rl`; the loop guard keeps its own changes from coming back.

### 18.3 A value study

A viewer part for images: its view is an `image` block with the picture in three to five values (the tool makes it from the thumbnail it is given), a `form` with a slider for the number of values, and the slider's action answered with a `patch` of the image.

### 18.4 A gesture timer

A tool tab whose view is a `form` (a search line, 30 s / 1 min / 5 min, how many) and, on Start, a `canvas` that shows the pictures (handed as data URIs in `data`, from thumbnails the tool fetched through `rl`) with the timer, Pause and Skip; Skip and the end send actions the tool keeps as the session's history.

## 19. Extension ideas

The catalogue gathered while deciding, by the hook point and blocks each needs.

| Idea | Hook points | Blocks and places |
|---|---|---|
| Source lookup (SauceNAO, IQDB, ASCII2D, an MD5 lookup) | `source.find`, `view`, `action` | Viewer part: list, files, actions |
| Local archive matcher (gallery-dl, Hydrus or Eagle archives, by MD5 and name) | `source.find` (background) | — |
| Artist profile card | `tag.view` (later) | fields, list |
| Dead link checker for saved post addresses | `files.command` | Dialog: list, actions |
| Wayback archiver of post addresses | `files.command` | Toast |
| The owner's own tagger | `tags.suggest` (later) | — |
| Rule engine | events | — |
| Tag translator (Japanese, Chinese, Korean raw tags to names and aliases) | `files.command` | Dialog: list with Accept |
| Series and character wiki from a local dump | `tag.view` (later) | fields, actions |
| Pose and anatomy overlay; similar poses | `view`, `action` | Viewer part: image with hotspots |
| Value and notan study | `view`, `action` | Viewer part: image, form |
| Colour harmony | `view` | Viewer part: chart or image (SVG) |
| Composition guides | `view`, `action` | Viewer part: image, form |
| Depth map and lighting | `view` | Viewer part: image; canvas for a tilt |
| Similarity map of a folder or search | `view`, `action` | Tab: image with file hotspots, or canvas |
| Batch timeline | `view` | Tab: chart |
| A sequence's steps with their differences | `view` | Viewer part: image |
| Gesture drawing timer | `view`, `action` | Tab: form, canvas |
| Study sheet (references by tag or palette, printable) | `files.command` | Dialog: image, actions |
| Drawing comparison (the owner's drawing over a reference) | `view`, `action` | Tab: canvas |
| Quality checker (blurry, tiny, watermarked; tags, never deletes) | `files.command` | Dialog: files, actions |
| Upscale suggestions (copies made by the tool beside the original, found by the scan) | `files.command` | Dialog: image (before and after) |
| Export to other tools (PureRef, Eagle, Krita, Anki) | `files.command` | Dialog: form |
| Sync of tags to another program | `tags.changed` | — |
| Names for unnamed face groups from a folder of named portraits | `faces.view` (later) | files, actions |

Better built into the app than as extensions: reading AI images' embedded parameters (the metadata panel's job), the value study and composition guides (core to a reference library), the quality checker (beside the duplicates). Not possible by design: anything that moves, renames or deletes a file; a downloader inside the app ([0032](../adr/0032-no-reverse-lookup.md)).

## 20. Phases and sizes

Each its own branch and merge; sizes are lines with tests.

| # | Phase | Holds | Size | Done when |
|---|---|---|---|---|
| 0 | Design | The boards and the design-system components of [§16](#16-interface-and-design) agreed; ADR 0072 accepted and 0032, 0012, 0016, 0028 edited | — | The owner agrees |
| 1 | Hooks and the source lookup | `internal/extensions`, `call`, `exttest`, the feature and its job, the stores, `source.find` (on demand), the sources and merge, Sent, the log, the switch-off rule, Settings › Extensions | 2,500 to 3,500 | Find source on generated files against the fake fills Sources and Sent |
| 2 | Commands and events | `files.command`, the events, the loop guard, tags as undo steps, the menu's scope, the background `source.find` line | 800 to 1,200 | A rule-engine example tags new files |
| 3 | Blocks and places | `blocks`, the renderer, the viewer part, the tab kind, the dialog, the settings page, actions and patches | 1,800 to 2,500 | The source lookup's viewer part as on board 3 |
| 4 | Image with hotspots | The block, its route, the sniffing | 300 to 500 | A similarity map opens files |
| 5 | Chart | The design system's chart component, the block | 600 to 900 | A batch timeline |
| 6 | Canvas | The frame, the route and headers, the bridge | 800 to 1,200 | A gesture timer |

About 5,500 to 7,000 lines in all, by phase 4 about 5,500.

## 21. Decisions left to the owner

| Question | Recommended | Why |
|---|---|---|
| Do the never-send rules of Settings › Privacy apply to extensions? | Yes | A tool may send on what it is given; the rules were made for what may leave |
| Does the app keep an extension's secrets (an API key)? | No: the tool keeps its own | Nothing to protect in the app, no settings schema for secrets |
| Is the background `source.find` line in phase 1? | No, phase 2 | On demand proves the path; the background line needs rate rules and the pause |
| May an image block load a picture from an address? | No | The webview would fetch it: a request the app does not record |
| May the app start a tool (a command line per extension, through `worker.StartProcess`)? | Later | Starting and stopping, logs, a tool's own crashes; the owner runs it meanwhile |
| Does `rl` carry the call ID (`SMIDJA_CALL`) so writes during a call are the extension's? | Yes, in phase 2 | The loop guard and the undo step's name need it |

## 22. Alternatives considered and prior art

**Plugin runtimes weighed** (2026-12-08):

| Way | Verdict |
|---|---|
| Go's `plugin` package | Not built for Windows; the same toolchain and dependencies required |
| WebAssembly in [wazero](https://github.com/tetratelabs/wazero), Go built with `GOOS=wasip1` and [`go:wasmexport`](https://go.dev/blog/wasmexport) | Sandboxed, the network through the app; about 12,000 lines and a public API for good; one thread per call ([golang/go#65199](https://github.com/golang/go/issues/65199)) |
| [Extism](https://github.com/extism/go-sdk) on wazero | Many languages; its HTTP and variables replaced by ours, little left; the [Go kit](https://github.com/extism/go-pdk) quiet since March 2025 |
| [knqyf263/go-plugin](https://github.com/knqyf263/go-plugin) | Protobuf beside the public JSON shape; one author |
| TypeScript plugins in QuickJS on WebAssembly with an iframe for their UI | The Figma model; the same size as wazero, one language |
| goja, Yaegi | No memory limit; no sandbox |
| A process per plugin, or an SDK over the pipe | Every right the owner has; no call into the app's own work |

**Prior art**:

| App | How | Taken |
|---|---|---|
| ComfyUI | Python custom nodes imported into the process; JavaScript loaded into the page; later a versioned node API | The cost of exposing internals; a versioned public shape from the start |
| Eagle | JavaScript plugins with Node: windows, background services, inspectors, format extensions | The kinds of extension an image library needs |
| Hydrus Network | A local Client API with keys and permissions; tools outside | Tools outside, the app's facts by a versioned API (`rl`) |
| Figma | Sandboxed main code, UI in an iframe, network domains declared | The canvas's sandbox and bridge |
| VS Code | A curated, versioned API; contributions declared in a manifest; webviews in iframes | Commands and places declared in the manifest |
| Obsidian | Plugins in the renderer, trust by review | — |
| Lightroom Classic | Lua plugins: metadata providers, export services | Hook points that feed the library's facts |
| Radarr and Sonarr (Connect), Paperless-ngx (consume scripts), Git hooks | The app calls the owner's script or address on an event | Hook points as the whole model |
| Home Assistant (config flows), Slack (Block Kit), Microsoft (Adaptive Cards) | A schema of a form or blocks, drawn by the host | Views and blocks drawn by the app |
