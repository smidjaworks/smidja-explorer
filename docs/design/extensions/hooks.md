# Extensions: the hook points

The detailed design of every hook point, the moments the app calls an extension: what starts each one, who is waiting, what the app sends under which permission, what the tool answers, what the app writes, undo, the Queue, Sent, the log, timing, retries, order, failure, and what `smidja extension check` tests. Part of [the extensions design](../extensions.md) (§5, §6) and of [ADR 0072](../../adr/0072-extensions-hooks-and-blocks.md), accepted; the explorer profile's schema (smidja-extensions, `schema/explorer-1.json`; the core's hook points in `docs/core/hooks.md`, the profile's in `docs/profiles/explorer.md` §5, which win where they differ from this file; a copy here in [internal/extensions/schema](../../../internal/extensions/schema/SOURCE)) holds every request and reply written here, and [the components](components.md) design what a view is made of.

## Contents

1. [The hook points at a glance](#1-the-hook-points-at-a-glance)
2. [Three ways a hook point is called](#2-three-ways-a-hook-point-is-called)
3. [Shared parts](#3-shared-parts): the given file, the folder, a write, the call's life
4. [The handshake](#4-the-handshake-get-extension): `GET /extension`
5. [`source.find`](#5-sourcefind)
6. [`files.command`](#6-filescommand)
7. [Events](#7-events): `files.added`, `files.changed`, `files.moved`, `files.removed`, `tags.changed`, `vocabulary.changed`
8. [`view`](#8-view)
9. [`action`](#9-action)
10. [`canvas.call`](#10-canvascall)
11. [Later hook points](#11-later-hook-points): `tags.suggest`, `tag.view`, `faces.view`; `file.preview`, built
12. [What `smidja extension check` tests](#12-what-smidja-extension-check-tests)
13. [What is not a hook point, and why](#13-what-is-not-a-hook-point-and-why)
14. [A new hook point](#14-a-new-hook-point)

## 1. The hook points at a glance

| Hook point | Started by | Who waits | Permission | Reply | Writes | Built |
|---|---|---|---|---|---|---|
| `GET /extension` | Adding, each start, Test, every 10 minutes while in use | The app | — | The manifest | The extension's row | Yes |
| `source.find` | Find source online, a `run` reply, the background line | The owner, or no one (background) | `sources.claim` | Claims | `extension_results`; the sources read again | Yes, on demand and in the background |
| `files.command` | A command of the context menu (the palette and keys: not built) | The owner, in the Queue | `ui.command` | Toast, tags, open, a view | Tags as one undo step | Yes |
| `files.added` | A file is seen and its MD5 is known | No one | `events.files` | 204 | — | Yes |
| `files.changed` | A file's content changed | No one | `events.files` | 204 | — | Yes |
| `files.moved` | A file was moved or renamed | No one | `events.files` | 204 | — | Yes |
| `files.removed` | A file went to the recycle bin or vanished | No one | `events.files` | 204 | — | Yes |
| `tags.changed` | A file's tags changed | No one | `events.tags` | 204 | — | Yes |
| `vocabulary.changed` | A tag was made, renamed, merged or removed | No one | `events.tags` | 204 | — | Yes |
| `view` | A place shown, refreshed, Try again | The owner | `ui.viewer`, `ui.tab`, `ui.settings` | A view | — | Yes |
| `action` | A press in a view | The owner | the place's | A view, patch, close, toast, tags, claims, open, run, data, errors | Tags as one undo step; claims | Yes |
| `canvas.call` | A canvas component's `smidja.tool` | The component | the place's | Any JSON | — | Yes |
| `tags.suggest` | The tagging pass, a command | No one | `tags.suggest` | Raw tags | Evidence | Later |
| `file.preview` | A file of a format the app does not read | The background line | `file.path` | JSON: a picture, or why there is none | A kept stand-in | Yes |
| `tag.view`, `faces.view` | A tag's panel, a face group's panel | The owner | `ui.viewer` | A view | — | Later |

Every call is `POST {base}/hooks/{hook point}` with the envelope of [design §5.2](../extensions.md#52-envelope); the handshake alone is a `GET`.

## 2. Three ways a hook point is called

| | Asked | Background | Shown |
|---|---|---|---|
| Hook points | `files.command`, `source.find` on demand | The events, `source.find`'s background line, `file.preview`, `tags.suggest` | `view`, `action`, `canvas.call`, `tag.view`, `faces.view` |
| Who waits | The owner, with a Queue line | No one | The owner, looking at a place |
| Retried by the app | Never: Try again | After 2 s, 10 s, 60 s with the same `call.id`, then given up and logged | Never: Try again |
| While paused, or the governor holds | Runs: the owner asked | Held, then resumed in order | Runs |
| Cancel | Queue's Cancel closes the connection | The pause; switching the extension off | Leaving the place closes the connection |
| A failure shows | A toast with Try again and Open log | Only in the log and the extension's line, until three in a minute switch it off | The place's Failed state |
| Counts toward the switch-off (three failures a minute) | Yes | Yes | Yes |

**At once**: an extension takes at most `concurrency` calls at once (1 to 4; as built only `file.preview`'s line goes by it, nothing counts the calls across hook points); asked and shown calls go before background ones, which wait for a free slot; events go one batch at a time, in order.

## 3. Shared parts

### 3.1 The given file

Every hook point that names files gives each as one object: the public `File` of the command line ([0062](../../adr/0062-the-public-json-shape.md)), and the parts the owner granted, each left out when not granted or not known.

| Field | Permission | Meaning |
|---|---|---|
| `ref`, `path`, `name`, `folder`, `kind`, `size`, `added`, `modified`, `width`, `height`, `tags` | `file.facts` (always) | The public `File`: `path` from the library folder down under its name, times RFC 3339 UTC, the confirmed tags' names |
| `md5` | `file.md5` | Lower-case hex, when read |
| `origin` | `file.sources` | `{"host", "referrer"}` as Windows recorded them at download |
| `sources` | `file.sources` | The public `Sources`: the settled posts, the batch, the sidecars' names |
| `sidecars` | `file.sources` | Each sidecar's parsed facts: `{"name", "site"?, "postURL"?, "artist"?, "names"?}` |
| `metadata` | `file.metadata` | The viewer's metadata parts: `[{"part", "fields": [{"label", "value"}]}]`, without the place; at most 20 parts of 500 fields |
| `location` | `file.location` | `{"lat", "lon", "place"?}`: the position, with the names of the place the file writes ("Bennelong Point, Sydney, Australia"); left out for a file that has names alone |
| `description` | `file.description` | The local model's description: `{"text", "model"}` |
| `note` | `file.note` | The owner's note |
| `thumbnail` | `file.thumbnail` | `{"mime", "width", "height", "data"}`: the stored thumbnail, at most 512 px, base64 |
| `preview` | `file.preview` | The same, at most 2,048 px, made by the worker on demand (slower: asked only by the hook points that say so) |
| `fullPath`, `fileURL` | `file.path` | The path on disk and its `file:///` address |

A text past the schema's limit is cut and ends with an ellipsis ("…"): a metadata value, the note and the description at 20,000 characters, a label or a tag at 200. A list past it is cut short, and an address too long is given without its query, else as its site, else not at all.

A file outside the extension's scope ([design §4.2](../extensions.md#42-permissions)) is never given or named; a file the never-send rules hold back is given as its `ref` and `kind` alone, with `"held": true`, so the tool can say why it has nothing. Both are asked again for each call of a run, for each retry of a background call and for each reply's writes, with the permissions as they are then. A file given as held is given to be named only: a reply does not write to it. What each call gave is recorded in Sent, per file, with the permissions used.

Which parts a hook point fills: `source.find` all granted; `files.command` all granted but `preview` (a command of 500 files would make 500 previews; `smidja` hands no picture out either); `view` and `action` all granted for the place's one file, facts alone for more; events none (refs only, [§7](#7-events)).

### 3.2 The folder

`{"path", "name", "files"}`: a library folder or one under it, `path` as a file's, `files` the count under it. Given with `file.facts`.

### 3.3 A write in a reply

Replies of `files.command` and `action` may write tags; `action` may also keep claims. The rules are the same for both:

| Rule | Meaning |
|---|---|
| By name | `{"add": [{"refs": [int], "names": [string]}], "remove": [...]}`; at most 5,000 pairs a reply |
| Names the library has | A name is matched as the library matches one (its other names too); a name the vocabulary lacks is made only under `add` when the manifest's `tags` declares it, else refused (`unknown_tag`, as is a tag the never-send rules name, declared or not, as for the assistants; its closest names, as for MCP, [0028](../../adr/0028-command-line-and-mcp-server.md), are not given yet); the rest is written; the toast says what was refused |
| Files the call named | A ref the call did not give, gave only as `held`, or that may no longer be given (out of scope, held back since) is refused (`not_given`); a tool cannot tag what it was not shown |
| What changes | Only the files the tag changes are written and counted; a reply that changes nothing makes no step. A write the library could not make is refused as `failed`, with its count |
| Granted | `tags.add` for `add`, `tags.remove` for `remove`; else `denied`, naming the permission, and in the call log under the call's ID |
| One step of undo | Named "<extension>: <command or action's label>"; counts marked (0051) |
| Before the view | Writes are made before a `view` or `patch` of the same reply is drawn, so the view may show them |
| Toast | "Source lookup added 3 tags to 12 files", with Undo |

### 3.4 The call's life

1. The app checks the extension is on, reachable and granted for the hook point, and the files in scope.
2. It builds the request, records what it gives in Sent, and writes the call's start to the log.
3. It sends; the timer runs ([design §5.5](../extensions.md#55-limits-and-timeouts)).
4. It checks the reply against the schema and the limits (of a view and a patch the frame alone; their blocks one by one, [components §13](components.md#13-limits)), then the writes against the grant, then makes the writes, then draws.
5. It writes the call's end to the log: code, milliseconds, bytes each way.

A tool may answer any call with `error` ([design §5.2](../extensions.md#52-envelope)); `not_found` and `unavailable` are answers, not failures.

**Progress**: a call the owner waits on for long (`files.command`, `source.find` over many files) may be answered as `application/x-ndjson`: lines `{"progress": {"done", "total"?, "text"?}}`, then the reply envelope as the last line. The Queue line shows it; a line every 250 ms at most is read, the rest skipped. A plain JSON reply is always accepted.

## 4. The handshake: `GET /extension`

**When**: on adding (the add dialog shows the answer); on every start of a tool the app starts, before any call; on Test; every 10 minutes while a place or a line of it is in use. An answer `unsupported` starts none.

**Request**: `GET {base}/extension` with `X-Smidja-Key` and `X-Smidja-App: explorer; profile=1; version=<version>`.

**Reply**: the manifest ([design §5.3](../extensions.md#53-the-handshake)), its texts resolved to `{en, cs}`, without `run`; or `error` with `needs` when the tool cannot work.

**The app compares** it with what it holds:

| Change | The app |
|---|---|
| `id` differs | Refuses: "This address now answers as another extension" |
| `version` differs | From an address, keeps it; a folder's or an archive's version stays its manifest file's; older results are marked ([design §11](../extensions.md#11-results-and-the-pipeline)) |
| Asks for a permission not granted | Runs with the old grant; the extension's page shows it as asking for more, with the review to agree |
| A hook point, place or command gone | Dropped at once; open places show Not reachable |
| The manifest file's hash differs (a folder or archive) | Off until the owner agrees again ([design §12.1](../extensions.md#121-trusted-as-a-plugin-of-an-ide-is)) |

**Timing**: 3 s. Not reachable: Not reachable, retried every 60 s, then every 10 minutes ([design §13](../extensions.md#13-failures)).

## 5. `source.find`

Ask the tool where a picture came from.

**Started by**:

| From | Files | Who waits |
|---|---|---|
| A command whose `hook` is `source.find` (Find source online) | The picked files, up to the command's `max` | The owner: a Queue line "Finding sources: 3 of 20" |
| An action's `run: "source.find"` | The place's files | The owner: the control's busy state, then the place again |
| The viewer's Sources part, Ask again | The file shown | The owner |
| The background line, when the manifest says `background` and the owner switched it on (`ExtensionService.SetBackground`) | Files of no settled site, newest first, never answered by this extension (by any version) | No one |

The app sends **one file a call**, one after another (`concurrency` is not used here); a command over 20 files is 20 calls under one Queue line.

**Request `data`**: `{"file": GivenFile, "reason": "asked" | "background" | "again"}`. All granted parts, `preview` included.

**Reply `ok`**: `{"claims": [Claim], "note"?}`; at most 20 claims. A claim: `site`, `postURL`, `mediaURL`, `artist`, `names` (with roles), `confidence` 0 to 1, `title`. `[]` is an answer: kept, so the background line does not ask about the file again, whatever the extension's version (only Ask again and Ask again for all do, [design §11](../extensions.md#11-results-and-the-pipeline)).

**The app**: needs `sources.claim` granted (without it Find source online is refused, `extension_denied`); keeps one row of `extension_results` (file, extension, hook, version, claims, when); marks the file due for a read of its sources; the sources pass adds the claims as producer `extension` with the confidence capped ([design §11](../extensions.md#11-results-and-the-pipeline)).

**Undo**: none; a result is evidence. Forget what was found (on the Sources part) replaces the row by an answer without a claim, so the background line does not find the same again, and reads the sources again.

**The background line**:

| Rule | Value |
|---|---|
| Which files | Images in scope with no settled site and no result from this extension, of any version; a file answered by an older version is asked again only when the owner chooses Ask again for all (not built) |
| Order | Newest added first |
| Rate | The manifest's `perMinute` (1 to 600; 6 when it names none), and `retryAfter` of `rate_limited` (at most an hour) |
| Daily budget | Optional per extension in its settings; past it, the line waits for midnight (not built) |
| Held | By the pause and the governor's light hold, as the app's other background lines |
| Queue | The extension's line, "<extension>: finding sources in the background", with Done of Total (Pause on the line itself: not built) |

**Timing**: 60 s a file. **Failures**: `not_found` is `[]`; `unavailable` holds the background line for `retryAfter` or 10 minutes; others count. In a run the owner started, a failure of one file (a timeout, a reply off the schema, `internal`) passes over that file, and the end says how many; a tool not reachable, `unavailable`, `rate_limited` or one switched off by its failures ends the run.

```json
{ "file": { "ref": 42, "path": "Refs/cats/a.png", "name": "a.png", "folder": "Refs/cats", "kind": "image", "size": 123456, "added": "2026-12-01T09:30:00Z", "modified": "2026-11-30T18:05:00Z", "width": 1920, "height": 1080, "tags": ["cat"], "md5": "9e107d9d372bb6826bd81d3542a419d6" }, "reason": "asked" }
```

## 6. `files.command`

The owner runs one of the extension's commands on files, a folder or the app.

**Started by**: Extensions › *name* › *command* in the context menu of a selection (`scope: files`) or a folder (`folder`); later the command palette (`app`, and the others on the current selection) and a key the owner bound to it, neither built. The entry is disabled past `max` files, with its reason ("Takes at most 50 files").

**Request `data`**:

| Field | Meaning |
|---|---|
| `command` | The command's `id` |
| `scope` | `files`, `folder`, `app` |
| `files` | `[GivenFile]`: the picked files for `files`; for `folder` the batch's, always present, empty for a folder without files (all granted but `preview` in both); none for `app` |
| `folder` | The folder for `folder` ([§3.2](#32-the-folder)) |
| `batch` | For `folder`, `{"run", "index", "count"}`: a call takes at most the command's `max` files, and fewer when they would be past the request's limit; `count` then grows during the run, and the last call is the one whose `index` is its `count` |
| `search` | The current tab's search line, when it has one, so a command can act on "what I see" |
| `values` | The answers to the command's `ask` form, when it has one (below) |

**Asking first**: a command may declare `ask`, a `form` block ([components §8](components.md#form)); the app shows it in a dialog before calling, checks it in Go and sends its values (not switched on yet: such a command is shown disabled, "Needs a newer smidja explorer"). A command needing a live dialog answers with a `view` instead.

**Reply `ok`**: any of `toast`, `tags` ([§3.3](#33-a-write-in-a-reply)), `open` (`{"search"}` or `{"file"}`), `view` (shown in a dialog, [design §7](../extensions.md#7-places)), `claims` (`[{ref, claims}]`, as `source.find`'s, with `sources.claim`).

**Too large**: a selection is one call; one past the request's limit ([design §5.5](../extensions.md#55-limits-and-timeouts)) is not sent, and the owner is told to try fewer files.

**The Queue**: a line "Source lookup: Check links" while it runs, its progress if the tool streams it ([§3.4](#34-the-calls-life)); Cancel closes the connection, and a reply that comes after is dropped; a write is never half made.

**Timing**: 10 minutes. **Order**: two different commands of one extension may run at once (`concurrency` is not used here); the same command is refused while it runs, whichever files ("Already running").

```json
{ "command": "check-links", "scope": "files", "files": [{ "ref": 42, "path": "Refs/cats/a.png", "name": "a.png", "folder": "Refs/cats", "kind": "image", "size": 123456, "added": "2026-12-01T09:30:00Z", "modified": "2026-11-30T18:05:00Z", "tags": ["cat"] }] }
```

## 7. Events

What changed in the library, for a tool that keeps something in step (a rule engine, a sync of tags to another program, an index of its own).

### 7.1 The six events

| Event | Sent when | `changes` |
|---|---|---|
| `files.added` | A file is seen and its MD5 is known (not waiting for its thumbnail), at the path it has then; a folder with files entered the library, or is no longer left out of it: a `reset` | `[{"ref", "path"}]` |
| `files.changed` | A listing found a file's size or modified time changed; one that could not be compared is a `reset` of this and of `files.added` | `[{"ref", "path"}]` |
| `files.moved` | A file was moved or renamed, by the app, `smidja` or outside it (found by the scan with its MD5) | `[{"ref", "from", "to"}]` |
| `files.removed` | A file went to the recycle bin, or the scan found it gone; a folder with files left the library, or is left out of it: a `reset` | `[{"ref", "path", "trashed": bool}]` |
| `tags.changed` | A file's confirmed tags changed, by anyone | `[{"ref", "added": [name], "removed": [name]}]` |
| `vocabulary.changed` | A tag was made, renamed, merged or removed | `[{"kind": "made" \| "renamed" \| "merged" \| "removed", "tag", "to"?}]` |

The manifest's `events` names those it wants; `events.files` grants the first four, `events.tags` the last two.

A file event's `path`, `from` and `to` are the file's library path, as a given file's `path`: from the library folder down under its name, with forward slashes (`Refs/cats/a.png`). The path on disk is never in an event; `file.path` alone gives it, on a given file.

### 7.2 The request

```json
{ "event": "tags.changed", "seq": 118, "changes": [{ "ref": 42, "added": ["sleeping"], "removed": [] }], "reset": false, "by": "owner" }
```

| Field | Meaning |
|---|---|
| `event` | The event |
| `seq` | Counts up by one per batch per extension, across all its events; a gap means batches were lost and the tool should read again |
| `changes` | What changed, in the order it happened, at most 2,000 |
| `reset` | True instead of `changes` when more than 2,000 changes came in one batch, or batches were dropped: "read again what you need" |
| `by` | `owner` (the window), `cli` (the command line, `smidja`), `mcp`, `scan` (found on disk), `job` (the app's own work), or `extension` with `"extension": "<id>"` for another one's write |

**Scope**: a file outside the extension's scope is never named; a move out of scope is sent as `files.removed`, a move into it as `files.added`, also to an extension that does not listen to `files.moved`. What the never-send rules hold back, or the window hides as NSFW, is out of scope in the same way: the file is not named, nor is a never-send tag. When the rules cannot be read the event is a `reset`. A batch is judged again when it is sent, and before each retry: one that names what may no longer be told is sent as a `reset`.

### 7.3 Delivery

| Rule | Value |
|---|---|
| Batching | Per extension and event, at most one batch every 2 s; a batch waits until the change has committed |
| Order | One batch at a time per extension, in `seq` order, across events (a move after a tag is sent after it) |
| Retries | 2 s, 10 s, 60 s, the same `call.id`, while what it names may still be told; then the batch is dropped and the next is `reset` |
| Not reachable | Batches pile up to 2,000 changes, then fold into one `reset` |
| Paused | Held, then sent in order |
| The app closed | Nothing is kept across a quit; `seq` starts again at 1, which tells the tool the app started again (no marker says whether changes were dropped, so the first batch is not a `reset`) |
| Loop guard | A change made by this extension's own reply, or by `smidja` during one of its calls (`SMIDJA_CALL`), is left out of its own events |
| Reply | 204, or `ok: {}`; 10 s |

**The tool reads** what it needs through `smidja --json` (`smidja info <ref>`), as events carry no file parts.

## 8. `view`

Ask the tool what a place shows.

**Started by**: a place shown (a viewer part opened, a tab opened or shown again, a dialog from a reply, the extension's settings page), its `refresh`, Try again, Refresh in the frame's menu; for a viewer part, the file shown changing while the part is open (the previous call is cancelled).

**Request `data`**:

| Field | Meaning |
|---|---|
| `place` | The place's `id` from the manifest |
| `file` | The viewer part's file (all granted parts, `preview` only if the place declares `wantsPreview`) |
| `files` | A dialog's files (facts only) |
| `aim` | A tab's aim, kept with the tab: a search line or what the tool set with `open` |
| `state` | The last view's `state` for this place |
| `width` | The place's width in CSS pixels, so a tool may make an image to fit |
| `theme` | `light` or `dark`, for an image the tool draws |
| `why` | `shown`, `refresh`, `again`, `file` |

**Reply `ok`**: a view ([components §2](components.md#2-the-view-and-the-frame)).

**Timing**: 5 s; the place shows loading from 150 ms. A refresh that fails is meant to keep the last view with a `notice` of the failure above it (as built it shows Failed, as a first load that fails does).

## 9. `action`

Tell the tool something was pressed.

**Started by**: a button, a row's action, a chip, a swatch, a hotspot, a chart's point, a form's submit, a switch with `sends`, a canvas's `smidja.action`.

**Request `data`**: `place`, `view` (the view's `id`), `action`, `values` ([components §3](components.md#what-an-action-sends)), `refs` (the place's files), `point` (an image's), `state`.

**Reply `ok`**: [design §9](../extensions.md#9-actions): `view` or `patch` or `close`, and any of `toast`, `tags`, `claims`, `open`, `run`, `data`, `errors`.

**Writes**: as [§3.3](#33-a-write-in-a-reply); the undo step is named after the action's label.

**Timing**: 15 s; the pressed control is busy, the rest usable; two presses of the same control while one waits send one action.

## 10. `canvas.call`

A canvas component asks its own tool.

**Started by**: `smidja.tool(name, payload)` in a component ([design §10.3](../extensions.md#103-canvas)).

**Request `data`**: `{"component", "name", "payload", "refs"}`: the component of the manifest that asks, the name (at most 60 characters), the payload as the component gave it (at most 1 MiB), the place's files. An inline canvas (of an extension added by address) has no component: its request leaves `component` out, and it goes to that extension's own tool as every canvas's call does.

**Reply `ok`**: any JSON, at most 8 MiB, handed to the component as the call's value; an `error` is handed as a rejected call with its code and message.

**Timing**: 60 s; at most 8 calls of one place's components at once, with the bridge's other calls, the rest refused at once with the bridge's code `limit`. Leaving the place cancels its calls.

## 11. Later hook points

Designed now so the protocol leaves room; built when a need is agreed. `file.preview` is the one built.

### `tags.suggest`

**Started by**: the tagging pass, per file, after the app's own taggers, when the extension is switched on for it; a command Suggest tags with *name*. **Request**: `{"file": GivenFile}` (thumbnail and preview when granted). **Reply**: `{"tags": [{"name", "confidence", "kind"?}], "model": "<name>@<version>"}`, at most 200. **Into**: evidence `raw_tags` of producer `extension`, model `<id>@<model>`, merged by the trust the owner sets for the extension (default rank 3, below the app's taggers); shown in Review as the other suggestions, with the extension's `SourceChip`. **Background**, as `source.find`'s line.

### `file.preview`

The whole of it, with why it is so, is in [its document](file-preview.md).

**Started by**: a background line of the Queue, one per extension, for each file of the formats in `previews: {"version": 1, "formats": [".blend"]}` without a picture of its state now. **Request**: `{"file": GivenFile, "maxSide": 2560}` with `fullPath` (needs `file.path`). **Reply**: `{"picture": {"mime", "width", "height", "data"}, "size"?: {"width", "height"}}`, a PNG or a JPEG, or `{"none": "no-preview" | "unreadable"}`. **Into**: a kept stand-in ([0056](../../adr/0056-stand-in-images-for-more-formats.md)). **Timing**: 30 s a call, at most four at once (the manifest's `concurrency`); held while paused.

**Which formats**: the registry the app's own adapters are in (`internal/formats`) gives them while the extension is installed. Refused, each on its own: a format the app reads, PSD, `.clip`, `.pur` and camera raw among them (`built-in`); a video's, a document's or a text's (`other-kind`); one an extension added earlier has (`taken`). The manifest's check says the first two early, the registry decides.

### `tag.view`, `faces.view`

Places, called as `view` is, with `{"tag": {"name", "kind", "count"}}` or `{"group": {"id", "name"?, "count"}}` in place of a file; for an artist's card from a local wiki, names for a face group.

## 12. What `smidja extension check` tests

`smidja extension check <folder>|<address> [--address <address>]` checks a folder's manifest as the app does on add, and calls a tool at an address as the app would (`internal/extensions/conform`), against generated files only, and reports each check; it does not start a folder's tool:

| Check | Pass when |
|---|---|
| Handshake | The manifest is valid, its `id` and texts resolve, every hook point named answers |
| Each hook point | A request built from the schema's example is answered in time with a reply valid against the schema |
| A bad request | `data` missing its fields is answered `invalid`, not a crash |
| An unknown hook point | Answered `unsupported` |
| The key | A wrong `X-Smidja-Key` is refused, when the manifest says `checksKey`: 401, 403, or an error the right key does not get; the same error to both could not tell, and is skipped |
| Retry | The same `call.id` twice gives the same answer, for background hook points |
| Views | Every view returned draws whole, as the app draws it: no block left out, no label missing; a canvas with inline `html` only for an address, never for a folder |
| Events | A batch, a `reset` and a gap in `seq` are each answered 204 or `ok` |

It never writes to a library: replies' writes are checked against the grant and reported, not made.

## 13. What is not a hook point, and why

| Asked for | Instead |
|---|---|
| Before a file is moved, renamed or sent to the recycle bin ("veto" hooks) | Not offered: a file operation waits for no tool ([0033](../../adr/0033-deleting-is-an-option-with-guards.md)); a tool reacts to `files.moved` and `files.removed` |
| Before a tag is written (to change it) | Not offered: the owner's write is the owner's; a tool reacts to `tags.changed` and may answer with its own step |
| The app starting or quitting | The handshake at a tool's start; a tool the app starts is stopped with the app |
| Search results from a tool | Not now: search stays the app's and fast; a tool's results reach a search by `open: {"search"}` or a `files` block |
| Every file the scan reads, before it is kept | Not offered: the scan does not wait on a tool; `files.added` comes after |
| A timer | The tool keeps its own; a view's `refresh` for what is shown |

## 14. A new hook point

1. A need two extensions share, which no event, command or place meets.
2. Its row in [§1](#1-the-hook-points-at-a-glance): who starts it, who waits, its permission, its reply, its writes.
3. The schema: its request and reply; the protocol's minor version raised.
4. Go: its name in `internal/extensions/hooks.go`, its time and reply limit in `internal/extensions/call/hooks.go`, the checks, the fake's answer in `exttest`, the conformance check in `internal/extensions/conform`.
5. This file, the design's §6 and the page.
