# Extensions, protocol version 1

The design of extensions ([ADR 0072](../adr/0072-extensions-hooks-and-blocks.md), Accepted; how it was built and what is left: [extensions-implementation.md](extensions-implementation.md)): the owner's own tools on this machine, which the app calls at fixed moments (hook points) and whose interface it draws from the design system (blocks). The protocol, the names, the schema and the examples are shared by the smidja family and live in the `smidja-extensions` repository, which wins where the two differ: the core (`docs/core/`), the explorer profile (`docs/profiles/explorer.md`), the profile's schema (`schema/explorer-1.json`, the exact shape of every message), the examples (`examples/explorer/`) and the sample extension, Source lookup (`samples/explorer/source-lookup/`), which shows every part. The app keeps copies of the schema and the examples, with the commit they came from: [internal/extensions/schema](../../internal/extensions/schema/SOURCE) and [internal/extensions/testdata](../../internal/extensions/testdata), copied again by `wails3 task ext:sync`. In order of authority: the ADR (the decision), smidja-extensions (the shared design and the schema), and this document (the app's part: the meaning and the rules as the app builds them). The same, as a page in the site's design with every block drawn beside its JSON: [Extensions](https://claude.ai/artifact/3QN7WSP6eN7N6arxHyCcBv), the whole page (source `design/extensions-page/`). What of the shared design this app has not built is that repository's table "Not built yet in smidja explorer" (`docs/differences.md`).

**Contents**

1. [Purpose and scope](#1-purpose-and-scope)
2. [Overview](#2-overview)
3. [Terms](#3-terms)
4. [Life cycle](#4-life-cycle), with [the manifest file](#41-the-manifest-file-and-its-three-forms), [permissions](#42-permissions) and [starting a tool](#43-starting-a-tool)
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

**An extension is**: a program of the owner's that serves HTTP on this machine; any language; started by the app when its manifest has `run` ([§4.3](#43-starting-a-tool)), else by the owner; trusted as `smidja` is.

**An extension is not**: code loaded into the app; sandboxed; given the owner's files to change; given a port of the app's to call (it calls back through `smidja --json`); able to draw anything but blocks, an image, a chart, or its own canvas inside the app's frame.

**Out of scope for protocol version 1**: extensions on another machine; extensions that push to the app (no server in the app); writing files; settings, models, roles, library folders; the tag manager's edits; a store or catalogue of extensions (that is the marketplace's, stage 10 of [the plan](extensions-implementation.md#stage-10-the-marketplace)).

## 2. Overview

Drawn in full in [extensions.svg](../diagrams/extensions.svg), and how one is installed from a source in [marketplace.svg](../diagrams/marketplace.svg). In short:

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
        │  the owner's tool     │── smidja --json ────────┘ (reads, tag writes; ADR 0028)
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
| **Hook point** | A fixed moment the app calls the tool: `source.find`, `files.command`, the six events, `view`, `action`, `canvas.call`, `file.preview` ([§6](#6-hook-points), [hooks](extensions/hooks.md)) |
| **Call** | One request to one hook point and its reply |
| **Place** | Where an extension's interface shows: the viewer's panel, a tab, a dialog, its settings page ([§7](#7-places)) |
| **View** | What the tool asks the app to show in a place: a list of blocks ([§8](#8-views-and-blocks)) |
| **Block** | One element of a view, drawn by the app from a design-system component |
| **Action** | The owner's use of a button, form, list row or hotspot, sent back to the tool ([§9](#9-actions)) |
| **Result** | An answer the app keeps: a source claim in `extension_results` ([§11](#11-results-and-the-pipeline)) |
| **Permission** | One thing the app may give the tool or take from it (`file.thumbnail`, `tags.add`, `ui.viewer`, …); asked by the manifest, granted by the owner ([§4.2](#42-permissions)) |
| **Component** | A canvas of the extension's own: an HTML entry and its files, declared in the manifest, drawn in a sandboxed frame ([§10.3](#103-canvas)) |
| **Bridge** | The messages between a component and the app ([§10.3](#103-canvas)) |

## 4. Life cycle

| Step | What happens | The owner sees |
|---|---|---|
| **Add** | The Extensions tab › Add: from a folder, from an archive, or by an address ([§4.1](#41-the-manifest-file-and-its-three-forms)). The app reads `extension.json` (or, for an address, `GET /extension`), checks it and the protocol version; nothing runs yet | The name, about, icon, the hosts it says it contacts, the hook points, commands, places, components, and the command it would start |
| **Grant** | The owner grants the permissions asked, all, some or none, and its scope ([§4.2](#42-permissions)) | The permission list, each with a line saying what it gives or allows; the folders |
| **On** | Switched on: its commands join Extensions ›, its places appear, its Queue line shows, its events start | The extension in the list as On |
| **Start** | A tool with `run` is started when first needed ([§4.3](#43-starting-a-tool)); one with an address is checked. The served manifest must match the file; a new version marks results of the older one as older ([§11](#11-results-and-the-pipeline)) | Not reachable, with Try again |
| **Calls** | Each hook point as in [§6](#6-hook-points); every call logged | The Queue line, the places, toasts |
| **Health** | A call that fails counts; three within a minute switch the extension off ([§13](#13-failures)) | A notice: "<name> was switched off after failing three times", Switch on again, Open log |
| **Changed on disk** | A manifest or program whose SHA-256 changed turns the extension off; a new permission is not granted until the owner agrees | A line on the extension: "Changed" or "Asks for more", Review |
| **Off** | Nothing is called; its commands and places go; its results stay and still count | Off |
| **Remove** | The registration goes; Keep what it found (default) or Remove what it found (its `extension_results`, then the sources read again) | A dialog with that choice |

### 4.1 The manifest file and its three forms

An extension is defined by **`extension.json`**, the schema's `manifest`. The sample's (smidja-extensions, `samples/explorer/source-lookup/extension.json`):

```json
{
  "$schema": "https://smidja.app/schema/extensions/explorer-1.json",
  "protocol": [1],
  "app": "explorer",
  "profile": [1],
  "id": "source-lookup",
  "version": "0.1.0",
  "name": "%name%",
  "about": "%about%",
  "icon": "search",
  "permissions": ["file.facts", "file.md5", "file.sources", "file.thumbnail", "sources.claim", "ui.viewer", "ui.command"],
  "declaresHosts": ["saucenao.com"],
  "hooks": ["source.find", "view", "action", "canvas.call"],
  "commands": [{ "id": "find-source", "scope": "files", "label": "%command.find-source%", "max": 50, "hook": "source.find" }],
  "places": [{ "id": "source", "in": "viewer", "title": "%place.source%", "kinds": ["image"] }],
  "components": [{ "id": "compare", "entry": "ui/compare/index.html", "height": 420 }],
  "run": { "runtime": "node", "requires": ">=18", "entry": "server.mjs", "args": ["--port", "{port}"], "idleAfterMinutes": 10 }
}
```

| Form | Added by | Where it lives | For |
|---|---|---|---|
| **Folder** | Add from folder: typed, chosen with Windows' folder dialog, or the folder dropped on the window | Left where it is; a changed manifest or program turns it off until the owner agrees again (watching the folder and offering to reload is not built) | Developing one |
| **Archive** `.smidja-extension` (a zip of the folder with `META/files.sha256` and an optional Ed25519 signature) | Add from file: a path typed, chosen with Windows' own dialog (Choose…, the last folder remembered) or the file dropped on the window anywhere but on a folder (board 189, 3); a double-click through a file association is not built | Unpacked into `<data>\extensions\<id>\<version>\`, the version before kept for Go back; the signer's key remembered and required of every update | Sharing |
| **Address** | Add by address | Nothing on disk; the manifest from `GET /extension`, its texts already resolved ([§5.3](#53-the-handshake)) | A tool the owner runs elsewhere (WSL, Docker, a service) |

A folder or archive holds:

```
extension.json          the manifest
locales/en.json         its words in English (required when the manifest names a key)
locales/cs.json         and in Czech
README.md               for the extension's page (optional; not shown yet)
server.mjs              the tool, or bin/<name>.exe, server.py, …
ui/<component>/…        its canvas components' files
```

The tool's language is free: the protocol is HTTP and JSON. Optional kits give types made from the schema, a small server, the words of `locales/` (`say(key, values)`), a check of the tool's own dependencies, and builders of blocks: TypeScript first (`@smidja/extension`, and `@smidja/canvas` for components), Python and Go after.

**Words in their own files.** Every text of the manifest (`name`, `about`, a command's `label`, a place's `title`) is either `{"en": …, "cs": …}` or a key `"%key%"` looked up in `locales/<language>.json`, a flat object of keys and plain text (the schema's `locales`), as VS Code's `package.nls.json` does. English is required and is the fallback for a key missing in Czech; a key missing in English refuses the manifest. The tool's own sentences in its views may come from the same files through the kit; the app does not translate views (no placeholders or plurals in the protocol).

### 4.2 Permissions

The manifest asks; the owner grants all, some or none; Go checks the grant at every call, so taking one back takes effect at once. A permission not granted leaves its part out of the request, or refuses the write with `denied`; a served manifest asking for more than the file is refused.

| Permission | Gives or allows | Default when asked |
|---|---|---|
| `file.facts` | The public file shape: path relative to its library folder, name, kind, size, dates, width, height, tags | Always given |
| `file.md5` | The MD5 | Ticked |
| `file.sources` | The recorded origin, the settled sources, the sidecars' facts | Ticked |
| `file.metadata` | EXIF, XMP, IPTC, PNG text, without the place | Ticked |
| `file.location` | The position, with the place's names; names without a position are not given (ADR 0067) | Unticked |
| `file.description`, `file.note` | The local model's description; the owner's note | Ticked |
| `file.thumbnail` | The stored thumbnail, 512 px | Ticked |
| `file.preview` | A preview up to 2048 px, made by the worker | Ticked |
| `file.path` | The full path and a `file:///` address; the tool reads the file itself. The hook point `file.preview` needs it | Unticked |
| `file.bytes` (later) | The original's bytes, one file a call, multipart ([§5.5](#55-limits-and-timeouts)); not given yet, so the manifest check warns of it and it is never granted | Unticked, with a warning |
| `library.read` | Search, tags, similar, a file's detail: for a canvas through the bridge | Ticked |
| `sources.claim` | Source claims kept as results | Ticked |
| `tags.add`, `tags.remove` | Tags the library has; one step of undo | Ticked |
| `tags.suggest` (later) | Raw tags as evidence for the merge | Ticked |
| `files.create` (later) | A new file beside the original through `Files.CreateNew` and the file log, never over one | Unticked |
| `ui.viewer`, `ui.tab`, `ui.command`, `ui.settings` | The places and commands | Ticked |
| `events.files`, `events.tags` | The events | Ticked |

**Scope**: every library folder, or those the owner picks; a file outside is never sent or named. The never-send rules of Settings › Privacy apply unless the owner turns them off for that extension (that switch is not built yet, so they always apply).

**Hosts**: `declaresHosts` lists the services the tool says it contacts, shown when it is added and on its page, marked "as the extension says": the app cannot see what a tool does.

**What permissions are**: the owner's consent; an exact record of what the app gave (Privacy › Sent names the permission); a limit on a tool's mistakes. They are not a wall against a hostile tool, which runs as the owner and could read the disk or use `smidja` ([§12.1](#121-trusted-as-a-plugin-of-an-ide-is)).

### 4.3 Starting a tool

When the manifest has `run`, the app starts the tool the first time it is needed:

- its runtime checked first ([§4.4](#44-runtimes-and-what-the-app-checks)), then started through `contracts.Platform`'s `StartInJob` as the runtime says (no window; output to `logs\extensions\<id>.log`), its life bound to the app's job, in the extension's folder;
- with a free loopback port and the caller's key, given as `{port}` in `args` and as `SMIDJA_PORT`, `SMIDJA_KEY`; the address is then `http://127.0.0.1:<port>`;
- ready when `GET /extension` answers with its manifest, within 15 seconds; an answer `unavailable` with `needs` is shown as the tool's missing dependencies and the extension stays off;
- stopped after `idleAfterMinutes` without a call (default 10), and when the extension is switched off or the app quits; a container left by an app that crashed is removed at the next run's first docker start;
- never started while its source has revoked it, Check and Try again included;
- in a Windows job object (through `contracts.Platform`): its memory capped at 1 GiB, at most 16 processes, all of them ended with it;
- three exits within a minute switch the extension off, as three failed calls do ([§13](#13-failures)).

The command as it will run (the runtime's program with its path and version, the entry, the arguments) is shown when the extension is added, and nothing starts before the owner agrees. Without `run`, the manifest's `address` (or the one typed) is used, and the owner runs the tool.

### 4.4 Runtimes and what the app checks

`run` names a **runtime**; the app knows each one: how to find it, how to read its version, and where to send the owner when it is missing. It checks, and never installs anything.

```json
"run": { "runtime": "node", "requires": ">=18", "entry": "server.mjs", "args": ["--port", "{port}"], "idleAfterMinutes": 10 },
"needs": { "programs": ["ffmpeg"] }
```

| Runtime | The manifest gives | The app checks | Started as |
|---|---|---|---|
| `exe` | `entry`: a path, or one per system `{"windows-amd64": "bin/lookup.exe", "linux-amd64": "bin/lookup"}` | An entry for this system exists in the folder | The program itself |
| `node` | `entry`, `requires` (`>=18`) | `node --version` on `PATH` | `node <entry> <args>` |
| `python` | `entry`, `requires` (`>=3.11`) | `py -3 --version`, else `python --version` | `<python> <entry> <args>`, with `PYTHONDONTWRITEBYTECODE=1`, so no `__pycache__` changes the folder's hash |
| `docker` | `image` pinned by digest (`…@sha256:…`; the schema refuses a tag alone), `port` inside it | `docker version`: the client found and its engine running | `docker run --rm --name smidja-ext-<id>-<random> -p 127.0.0.1:{port}:<port> -e SMIDJA_PORT=<port> -e SMIDJA_KEY <image> <args>`; stopped by `docker stop --time 5`, then `docker rm -f` |
| `command` | `command`, `args` | The program exists | As written; the escape hatch, shown whole |

**Recommended** for sharing: `exe`, nothing for the owner to install. **Not a runtime**: Go (`go run` compiles at every start and may download modules; a Go tool ships as an `exe`, and while developing one the folder form points `exe` at the owner's own build).

**What the app checks, and when** (when the extension is added and before each start; nothing of the extension runs until the owner has agreed):

| Layer | Checked by | How | Missing |
|---|---|---|---|
| 1. The runtime and the system | The app | An entry for this system; the runtime found, its version within `requires` (`>=`, `<`, and both, on dotted numbers); Docker's engine answering | "Needs Node 18 or later" with the download page from the app's own table of runtimes, never from the manifest; the extension stays off |
| 2. Programs it calls | The app | `needs.programs`, each found on `PATH` before each start, without running it; one missing refuses the start and is shown as what the tool lacks (a path the owner sets is not built) | "Needs ffmpeg on PATH" |
| 3. Its packages and anything else | The tool | At its start, `GET /extension` answers `unavailable` with `needs` ([§5.3](#53-the-handshake)) | Its message and each `how`, as text to copy; the app runs none of it |

The app never runs `npm install` or `pip install`: that would be network, a changing environment and failures far from the app. The one thing it fetches is a docker tool's image, the one the owner agreed to, pulled before its first start when the engine lacks it ([2.2](extensions-implementation.md#22-starting-a-tool)). A Python tool uses the standard library, ships as an `exe` (PyInstaller), or, later, runs under a `uv` runtime that reads the dependencies declared inside the script.

The review before Agree and the extension's page show What it starts: the runtime found, its version and the command (a Settings › Extensions › Runtimes list, and a runtime's path set by hand, are not built). The review reads the folder as it is now, so a changed manifest's permissions and command are the ones shown, and Agree refuses anything that changed after they were. What the owner agrees to names it: "Runs server.mjs with Node 20.11 (C:\Program Files\nodejs\node.exe)".

**Hashes** ([§4](#4-life-cycle)): for `exe`, the program and the manifest; for `node` and `python`, every file of the folder, as the entry imports the others, so a tool never writes in its own folder, and with them what its links (symbolic links and junctions, such as `npm link` makes, or a linked venv) lead to: each link's real place, the linked file, or every file of the linked folder, each folder once, so links in a circle end. A link that leads nowhere, or to what cannot be read, is in the hash as that. What a linked file itself loads from beside its real place is not looked at. A folder without links has the hash it always had; for `docker`, the image's digest; for `command`, its program and each file its arguments name (whole, or after `=`), those that lie in the extension's folder or that a link there leads to, while a program on `PATH` is not the extension's and what such a file loads is not looked at. A change turns the extension off until the owner agrees again. The command agreed to is compared too: an update or Go back, which only moves a package's program to another version's folder, is the same command. Go back compares the kept version's files with the hashes agreed to while it was in use, remembered as it was replaced: with others, or none remembered, the extension goes back off, until the owner agrees again.

### 4.5 The schema, and what it cannot check

The explorer profile's schema, `explorer-1.json` in smidja-extensions (the core's schema with the profile's names built in), is the one description of the manifest, the `locales` files and every message ([§5](#5-wire-protocol)):

- **For authors**: a manifest names it in `$schema`, `https://smidja.app/schema/extensions/explorer-1.json` (on the family's site, one file per profile version, never changed after release), so an editor completes the fields, lists the permissions and the block types and marks mistakes, with no kit.
- **In the app**: a copy of the same file, embedded ([internal/extensions/schema](../../internal/extensions/schema/SOURCE)), validates every manifest, `locales` file and reply, with [`santhosh-tekuri/jsonschema`](https://github.com/santhosh-tekuri/jsonschema) (draft 2020-12, Apache-2.0); an error names the field (`commands[0].hook: must be source.find`). `wails3 task ext:sync` copies it and the examples again from `../smidja-extensions`, and a test fails when a copy differs from the commit `SOURCE` names.
- **In the tests**: the examples and the use cases' manifests and views ([internal/extensions/testdata](../../internal/extensions/testdata)) pass it, and the negative cases of smidja-extensions' `tools/check.py` fail at the same path.

After the schema passes, the app checks what a schema cannot, and `smidja extension check <folder>` reports the same to an author:

- a command's `hook` is one of `hooks`; a place's and a command's permissions are asked (`ui.viewer`, `ui.command`);
- `run.entry`, every component's `entry` and `locales/en.json` exist in the folder;
- every `%key%` is in `locales/en.json`; keys missing in `cs.json` are warnings;
- the served manifest has the file's ID and asks for nothing more;
- the runtime and `needs` of [§4.4](#44-runtimes-and-what-the-app-checks).

## 5. Wire protocol

### 5.1 Transport

- HTTP/1.1 over TCP to the registered address. `http://` only: the address is loopback ([§12](#12-privacy-and-trust)), and a certificate on loopback adds nothing.
- The address must be `127.0.0.1`, `::1` or `localhost` (resolved once and checked to be loopback), with a port and an optional path prefix. The check is `internal/loopback`'s, shared with the model servers.
- Redirects are not followed. Proxies from the environment are not used.
- `GET {base}/extension` for the manifest; `POST {base}/hooks/{hook point}` for every call.

### 5.2 Envelope

Request body (every `POST`):

| Field | Type | Meaning |
|---|---|---|
| `protocol` | integer | `1` |
| `app` | object | `{"id": "explorer", "name": "smidja explorer", "version": "…", "profile": 1}`: which app is calling and which version of its profile the payload follows; profile 1's payloads use the public shape version 1 ([0062](../adr/0062-the-public-json-shape.md)) |
| `call` | object | `{"id": "<uuid>", "hook": "source.find", "attempt": 1, "at": "<RFC 3339 UTC>"}`; `id` is the same on a retry, so a tool can skip work done |
| `language` | string | `en` or `cs`: the language the window shows (for Windows's own, its display language, English when the app lacks it); the tool answers in it |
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
| `unsupported` | The hook point is not served | Logs it and shows it as the tool's error; not a failure that counts. Nothing is dropped: the manifest alone says what is served |
| `internal` | The tool failed | Counts as a failure |

`message` is the tool's text, in the request's language, shown as it is (at most 500 characters).

The app's own refusals, of a write in a reply or of a component's bridge call, carry the code `denied` and name the permission missing (`{"code": "denied", "permission": "tags.add"}`): in the call log, in a toast for a reply's write, in the `reply` to the component.

### 5.3 The handshake

`GET {base}/extension` returns the manifest (the schema's `manifest`), with every text resolved to `{"en", "cs"}` (a tool added by address has no `locales/` to read) and without `run`. A tool that cannot work answers instead `{"error": {"code": "unavailable", "message", "needs": [{"what", "how"?}]}}`: what is missing (`pillow>=10`) and how to get it (`pip install "pillow>=10"`), shown as text to copy:

| Field | Meaning |
|---|---|
| `protocol` | The protocol versions served, `[1]`; the app uses the highest both know, or refuses |
| `app`, `profile` | `"explorer"` and the profile versions served, `[1]`; a manifest for another app is refused, and the app uses the highest profile both know |
| `id` | Lower-case letters, digits and `-`, at most 40; stable for the tool's life |
| `version` | The tool's version, any string; a change marks older results ([§11](#11-results-and-the-pipeline)) |
| `$schema` | The profile schema's address, for editors; ignored by the app |
| `name`, `about` | `{"en": …, "cs"?: …}` or `"%key%"` ([§4.1](#41-the-manifest-file-and-its-three-forms)); shown as the owner's names are |
| `homepage` | Optional, `https://` |
| `hooks` | The hook points served |
| `events` | The events it wants (a subset of `files.added`, `files.changed`, `files.moved`, `files.removed`, `tags.changed`, `vocabulary.changed`) |
| `commands` | `[{"id", "scope": "files" \| "folder" \| "app", "label": {en, cs}, "max"?, "hook"?, "ask"?}]`: `max` is the most files a call takes (at most 500); `hook` names a hook point the app runs on the picked files instead of `files.command` (`source.find`); `ask` a `form` shown before the call |
| `places` | `[{"id", "in": "viewer" \| "tab" \| "settings", "title": {en, cs}, "kinds"?, "wantsPreview"?}]`: `kinds` limits a viewer part to file kinds (`image`, …); `wantsPreview` gives the viewer's file its 2,048 px preview |
| `sourceFind` | `{"onDemand": true, "background": bool, "perMinute": n}`, when `source.find` is served |
| `icon` | An icon of the design system by name (`"search"`), or the extension's own picture: `{"file": "icon.svg", "fallback"?: "search"}`, a file of the package (SVG or PNG, square, at most 64 KiB, a PNG at least 128 px), listed in `META/files.sha256` and signed with the rest. The app checks it (an SVG holding anything but shapes, paint and text, by an allowlist: a style, a script, an animation, `foreignObject` or an outside reference fails), serves it from its own route and draws it as an image through ExtensionIcon; a failed or missing picture shows `fallback`, else `extension`. Only where the extension as a whole is named; its commands and views keep the system's icons |
| `permissions` | What it asks for ([§4.2](#42-permissions)) |
| `declaresHosts` | The services it says it contacts; shown, not enforced |
| `components` | `[{"id", "entry", "height"?}]`: its canvas components ([§10.3](#103-canvas)) |
| `run` | `{"runtime", "entry"? , "requires"?, "image"?, "port"?, "command"?, "args"?, "idleAfterMinutes"?}`: how the app starts it ([§4.4](#44-runtimes-and-what-the-app-checks)); never served |
| `needs` | `{"programs": [name]}`: programs it calls, which the app finds on `PATH` |
| `address` | Where it listens, when the app does not start it |
| `concurrency` | Calls at once, 1 to 4; default 1. Read by `file.preview` alone |
| `checksKey` | The tool refuses a wrong `X-Smidja-Key`; `smidja extension check` tests it |

### 5.4 The caller's key

When an extension is registered, the app makes a random key; a tool the app starts gets it as `SMIDJA_KEY` (showing it on the extension's page with Copy, for a tool the owner runs, is not built). Every request carries `X-Smidja-Key: <key>`. A tool that checks it knows the call is the app's and not another program on the machine. The app does not require the tool to check it.

### 5.5 Limits and timeouts

| | Limit |
|---|---|
| Request body | 16 MiB (thumbnails are at most 512 px, about 60 KiB each, in base64); later, with `file.bytes`, `multipart/form-data` (the envelope as the part `call`, the original as the part `file`) up to 256 MiB, one file a call ([§21](#21-decisions-left-to-the-owner)). One past it is not sent: a folder command's batch goes in smaller ones, any other call ends with the app's own failure (`request_too_large`), which is not the tool's: not in the call log, not in Sent, not counted |
| Reply body | 256 KiB for the handshake, `source.find` and the events; 8 MiB for `view`, `action`, `files.command`, `canvas.call` and `file.preview`, which may carry an `image` block, a canvas or a picture (`internal/extensions/call/hooks.go`) |
| A view | 256 KiB of JSON past its images and its canvases' inline `html`; 200 blocks, nested ones counted; one level of grouping (`section`, `card`) |
| Text | 500 characters a label or message, 20,000 a `text` block |
| Handshake | 3 s |
| `view` | 5 s (the place shows the loading state from 150 ms) |
| `action` | 15 s |
| `source.find` | 60 s a file |
| `file.preview` | 30 s a file |
| `canvas.call` | 60 s |
| `files.command` | 10 minutes; the Queue line shows it working (with the tool's progress when it streams it, [hooks §3.4](extensions/hooks.md#34-the-calls-life)) and Cancel closes the connection |
| Events | 10 s |

Headers sent: `Content-Type: application/json`, `User-Agent: smidja-explorer/<version>`, `X-Smidja-Key`, `X-Smidja-Call: <call id>`, and on the handshake `X-Smidja-App: explorer; profile=1; version=<version>`.

### 5.6 Retries and order

- **Background calls** (events, the background `source.find` line): retried after 2 s, 10 s, 60 s, then given up and logged; the same `call.id`. Before each retry the app asks whether what the call holds may still be given (the never-send rules, NSFW, the folders, the permissions): when not, the call ends there. A dropped batch of events makes the next one a `reset` ([hooks §7.3](extensions/hooks.md#73-delivery)).
- **Calls the owner made** (a command, Find source, a view, an action): never retried by the app; the failure is shown with Try again.
- **Order**: events go in order per extension, one batch at a time. Of the background lines only `file.preview` asks about several files at once, up to `concurrency`.

## 6. Hook points

**Each hook point is designed in detail in [extensions/hooks.md](extensions/hooks.md)**: what starts it, who waits, what is sent under which permission, the reply, the writes, undo, the Queue, Sent, timing, retries, order, failures and what `smidja extension check` tests. In short:

| Hook point | When | Sends | Reply | Into |
|---|---|---|---|---|
| `source.find` | Find source online, an action's `run`, the background line | One given file a call | Claims | `extension_results`, the sources and the merge ([§11](#11-results-and-the-pipeline)) |
| `files.command` | A command on files, a folder or the app, after its optional `ask` form | Given files, the folder, the search line | Toast, tags, open, a view, claims | One step of undo |
| `files.added`, `files.changed`, `files.moved`, `files.removed` | A file seen, changed, moved or renamed, sent to the recycle bin or gone | Refs and paths, batched every 2 s, numbered by `seq` | 204 | — |
| `tags.changed`, `vocabulary.changed` | A file's tags changed; a tag made, renamed, merged or removed | What was added and removed; the tag and its new name | 204 | — |
| `view` | A place shown, refreshed, Try again, the viewer's file changed | The place, its file or files, aim, state, width, theme | A view ([§8](#8-views-and-blocks)) | — |
| `action` | A press in a view | Its values, the place's files, state | View or patch or close, and writes ([§9](#9-actions)) | One step of undo |
| `canvas.call` | A component's `smidja.tool` | Its payload and the place's files | Any JSON | The component |
| `file.preview` | A file of a format the app does not read, without a picture of its state now | The file with its full path | A picture, or why there is none | A kept stand-in ([its document](extensions/file-preview.md)) |
| Later: `tags.suggest`, `tag.view`, `faces.view` | The tagging pass; a tag's or a face group's panel | A given file; a tag; a group | Raw tags; a view | Evidence; a place |

Every hook point that names files gives each as one **given file**: the public `File` and the parts the permissions grant ([hooks §3.1](extensions/hooks.md#31-the-given-file)). Nothing waits on a tool before a file operation or a write of the owner's ([hooks §13](extensions/hooks.md#13-what-is-not-a-hook-point-and-why)).

## 7. Places

| Place `in` | Where | Called with | Refreshed |
|---|---|---|---|
| `viewer` | A part of the viewer's info panel, titled with the place's title and the extension's name; collapsed until opened, as the other parts | The file shown | When the file changes and the part is open; by `refresh` |
| `tab` | A tool tab, opened from Tools › Extensions › | The tab's `aim` (kept with the tab) | When shown; by `refresh` |
| `dialog` | A dialog, opened by a command's reply `view` | The picked files | Only by actions |
| `settings` | The extension's page in the Extensions tab, under "Its settings" below Permissions and scope | — | When opened |

A place draws the view inside the app's frame: its head, and the states loading (from the wait-slow token, 150 ms), failed, not reachable, needs something, off and busy ([components §2](extensions/components.md#2-the-view-and-the-frame)). The widths of each place and what changes in them are in [components §12](extensions/components.md#12-places-and-widths).

## 8. Views and blocks

A view is `{"id", "title"?, "state"?, "refresh"?, "blocks": [Block]}`:

- `id`: the tool's name for it, sent back with actions.
- `state`: an opaque string (at most 8 KiB) the app sends back with the next `view` and every `action` of this place, so a tool may keep no state of its own.
- `refresh`: seconds (at least 5) to call `view` again while the place is shown.

Every block has `type` and an optional `id` (needed for a patch, [§9](#9-actions)). Unknown types are drawn as a notice "This extension needs a newer smidja explorer" and logged. **Each block is designed in detail in [extensions/components.md](extensions/components.md)**: its fields with types, defaults and limits, the component that draws it, its states, keys, what it sends and an example.

| Group | Block | Drawn by | For |
|---|---|---|---|
| Text | `heading` | `Heading` | A title over what follows, with a count |
| | `text` | The article's type | Words; a Markdown subset, links opened in the browser |
| | `snippet` | `Snippet` | Text to copy as it is |
| Facts and states | `fields` | `PropertyList` | Labels and values, copy, links |
| | `facts` | `Facts` | A few numbers side by side |
| | `status` | `Status` | One state in a word |
| | `notice` | `Banner` | A message that stays, with one action |
| | `progress` | `Progress` | How far, with Stop |
| | `empty` | `EmptyState` | Nothing to show, with one action |
| The library's things | `files` | `GridTile` | Files as tiles, opened or ticked |
| | `tags` | `Chip` | Tag names, with confidence, pressable |
| | `swatches` | `Swatch`, `PaletteStrip` | Colours, pressable |
| Lists | `list` | `ListRow` | Up to 100 rows with actions |
| | `table` | `Table` | Up to 1,000 rows with columns, sorting, ticks, a menu |
| Input | `form` | `Field`, `MenuButton`, `SegmentedControl`, `Checkbox`, `Switch`, `Slider`, the tag field, `Picker` | Eleven field kinds, checked by the app |
| | `actions` | `Button` | Up to six buttons, wrapping onto more lines |
| Grouping | `section` | `Disclosure` | A group that folds, one level |
| | `card` | `Card` | A raised box with its actions |
| Pictures | `image` | `ImageMap` | A picture with hotspots |
| | `chart` | `Chart` | Bar, line, scatter, heatmap |
| | `canvas` | `CanvasFrame` | The extension's own component ([§10.3](#103-canvas); stage 6) |

**Accessibility**: every block is reachable by the keyboard in its order; images and hotspots need `alt` and `label`; a view without them is drawn, and the missing labels are logged.

**Text**: the tool's, in the request's language, shown as it is (the app's i18n holds only the frame's own words). Interface text rules for the tool are in its guide page ([§16](#16-interface-and-design)).

## 9. Actions

An action is sent as `POST /hooks/action` with `data`:

| Field | Meaning |
|---|---|
| `place`, `view` | Where it was used |
| `action` | The button's, row action's, hotspot's or form's `id` |
| `values` | What was pressed gives ([components §3](extensions/components.md#what-an-action-sends)): a form's fields by name with its own submit, or as `<form>.<field>` with the view's `primary` button, `{"item"}` for a row, `{"tag"}` for a chip, `{"colour"}` for a swatch, `{"spot"}` for a hotspot, `{"series", "x", "y"}` for a chart's point; ticked files and rows as `files` and `items` |
| `refs` | The place's files as refs (the viewer's file, a dialog's picked files) |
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
| `data` | Handed to the place's canvas ([§10.3](#103-canvas)), beside any other of these |
| `run` | A hook point the app runs on the place's files with what the permissions give (`source.find`), then the place is shown again, in place of a `view` or `patch` beside it. One the app does not take (elsewhere than the viewer's part, a hook point not served, `sources.claim` not granted, which is told as a refusal) leaves the rest of the reply as it is |
| `errors` | `{"<form>.<field>": text}`: shown under those fields, the typed values kept ([components §11](extensions/components.md#11-changing-a-view)) |

While an action waits, its control shows the system's busy state; the rest of the view stays usable.

## 10. Image, chart and canvas

Three levels of custom visuals, safest first. The frame around each (its title, the loading, the error) is the app's. All three are built (stages 5 and 6 of [the plan](extensions-implementation.md#stage-5-pictures)); the canvas's samples are not yet looked at in the built app (M5, [Open](extensions-implementation.md#open)).

### 10.1 `image`

Its fields and behaviour: [components §10](extensions/components.md#image).

The app checks the bytes' type by sniffing, never by `mime` alone, and serves them from `/ext/<id>/image/<token>` (a token per view, gone with the view). An SVG is shown in an `<img>`, where the browser runs no script and loads nothing. Hotspots are drawn as the system's focus ring on hover and focus, reachable by Tab in their order; a hotspot with an `action` sends it, one with only a `ref` opens the viewer, and a `ref` shows the tile's preview on hover.

### 10.2 `chart`

Its fields and behaviour: [components §10](extensions/components.md#chart).

Drawn by the design system's `Chart` in its own colours, light and dark. A point with an `action` sends it; one with only a `ref` opens the viewer. A heatmap takes each series as a row and its points as the row's cells by `x`; a `time` axis is Unix milliseconds.

### 10.3 `canvas`

The escape hatch for interactive visuals (a timer, drawing, a comparison, live zoom): a **component** of the extension's own.

| Field | Meaning |
|---|---|
| `component` | The ID of one of the manifest's `components`: an HTML entry and its files in the extension's folder |
| `html` | Or one document with its scripts and styles inline, at most 1 MiB, for an extension added by address. It names no component; its `tool` call goes to the extension's own tool, the request without `component` |
| `height` | Starting height in CSS pixels, at most 2,000 |
| `data` | Any JSON, handed to the component when it loads |

- A component is served from `/ext/<id>/component/<component>/` (an inline one from `/ext/<id>/canvas/<token>/`) into `<iframe sandbox="allow-scripts">` (no `allow-same-origin`: its origin is opaque, it cannot reach the app's page, storage or bindings).
- Headers: `Content-Security-Policy: default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'none'`, `'self'` meaning that component's folder only. No network of any kind.
- The app adds the design system's token stylesheet (colours, type, spacing as CSS variables) before the component's styles, so it can look like the app.
- **The bridge**, by `postMessage`, the app checking `event.source` is the frame. Each `call` is checked against the extension's permissions and logged, as a hook call is; at most 8 in flight and about 20 a second. The kit `@smidja/canvas` wraps it as `smidja.call`, `smidja.tool`, `smidja.action`, `smidja.open`, `smidja.resize`, `smidja.toast`, `smidja.on`; the sample's component writes the same in 30 lines.

| From the component | Effect | Permission |
|---|---|---|
| `{"type": "call", "id", "op", "args"}` | The app's API: `file.thumbnail` and `file.preview` (a Blob), `file.detail`, `search`, `similar`, `tags.list`, `tags.add`, `tags.remove`, `sources.claim`; the operations of `internal/capabilities` under a new surface `extension` | The operation's |
| `{"type": "tool", "id", "name", "payload"}` | The tool's `canvas.call` ([hooks §10](extensions/hooks.md#10-canvascall)), for a component of the manifest or an inline canvas (no `component` in the request), always the extension's own tool, `name` at most 60 characters; the reply comes back | — |
| `{"type": "action", "id", "values"?}` | Sent as an action of the place, with the view's ticked files and rows as a button's press sends them (`files`, `items`, unless the values name them); its reply applies, and its `data` comes back | — |
| `{"type": "open", "ref": ref}` | Opens the viewer on a library file, only right after the owner's own click or key in the frame; any other is dropped | — |
| `{"type": "resize", "height"}` | Within the place's limit; it stays until a patch or a new view gives the block another height | — |
| `{"type": "toast", "text"}` | A toast, the extension named; at most one every 2 seconds and 5 a minute, the rest dropped | — |

| To the component | When |
|---|---|
| `{"type": "reply", "id", "value"? , "error"?}` | The answer to a `call`, `tool` or `action` |
| `{"type": "data", "data"}` | On load, and on an action's `data` reply |
| `{"type": "theme", "mode": "light" \| "dark"}` | On load and when it changes |
| `{"type": "selection" \| "item.changed", "data"}` | The picked files changed; the place's file changed |

A component never calls the internet itself: its requests would leave no record, and most services refuse an opaque origin anyway. It asks its tool (`tool`), which may call any service.

As built (stage 6): a reply's `error` is one code, `denied`, `not_found`, `limit`, `invalid`, `failed` or `cancelled`; a message with a key its shape does not name does nothing; `'self'` in the policy is written out as the component's own folder address; a canvas's `src` is always the app's (a tool's own is dropped); a component is served only while a view the app keeps shows it and its extension may be called; a write through the bridge names only the files the place was given; a file is handed only if the app shows it to the owner now, inside the extension's folders and past the never-send rules, and is recorded in Sent; a component that loads another page is taken away; a component's action carries the view's ticks as a button's press does; an inline canvas (of an extension added by address) calls its own tool with no `component` in the request; a component's toast comes at most every 2 seconds and 5 a minute, the rest dropped, never queued; `open` needs the owner's activation: the page's transient user activation (a click or key in the frame activates the page above it too) while the frame holds the focus. The places' limits are 2,000 px in a tab and 720 elsewhere (board 199). What is open is in [the plan](extensions-implementation.md#stage-6-the-canvas).

## 11. Results and the pipeline

- **`extension_results`** keeps each `source.find` answer, and the `claims` of a `files.command`'s and an action's reply, each under its own hook point: file, extension, hook point, the extension's version, the claims, when.
- **In the sources**: the sources pass reads a file's results (`Reader.Extra`) and adds them to `Derive` as `Input.Extra`, model `<id>@<version>`. The extension's evidence is one row a file of producer `extension` (`c.ProducerExtension`), not one of `c.SourceProducers`, so `SaveSourceRead` never touches it; the reads' version folds in each extension's `id@version` (`sources.VersionWith`), so adding, updating or removing one has the library read again.
- **Weight**: trust rank 3 in the merge ([0012](../adr/0012-evidence-and-merge-pipeline.md)); a claim's confidence is capped at 0.75, below a sidecar's 0.8, unless the owner raises the cap for that extension (at most 0.9; the row's `cap`, with no control for it yet). A site settles by `sites.Combine` with the other claims, as today.
- **Sites**: a claim's `site` must be in the site list; otherwise the site is found from `postURL` (`sites.OnSite`); otherwise the claim keeps its post address and artist with no site, shown as a link.
- **Versions**: a result of an older version still counts, marked "found by an older version" in the viewer with Ask again; the background line asks again only for files whose result is older when the owner chooses Ask again for all (not built).
- **Removed extension**: Keep what it found leaves its results (they are the owner's facts now); Remove what it found deletes them and reads the files' sources again.

## 12. Privacy and trust

- **Nothing leaves the machine through the app**: loopback only, checked when registered and on every call (the name is resolved again).
- **What a call sends** is listed per hook point ([§6](#6-hook-points)) and governed by the permissions granted ([§4.2](#42-permissions)); a canvas's calls through the bridge are checked against the same grant.
- **The Sent record**: each file a call names goes into `sent_log` with producer `extension`, host the extension's ID, and what was sent (`facts`, `thumbnail`, `fullPath`, …), so the viewer's Sent shows "given to <name>" with the parts given. Events (refs only) are not recorded yet.
- **Scope**: library folders only, all or those the owner picks, hidden files as the browser shows them; what may be given is asked again at each call, each retry and each write (`feature/extensions/access.go`); the never-send rules of Settings › Privacy apply (the switch that turns them off for one extension is not built, so they always apply).
- **What is never offered**: moving, renaming, copying, writing over or trashing a file (`files.create`, later, only makes a new one); new folders, imports, exports; settings, models, roles, library folders, exclusions; the tag manager's edits; collections and saved views; duplicates' and look-alikes' answers; undo itself. The tool may reach the rest of what `smidja` offers through `smidja`.
- **The owner's tool is the owner's**: what it sends to the internet the app cannot see; the settings page says so in one line.

### 12.1 Trusted, as a plugin of an IDE is

A tool runs as the owner, with no sandbox, as a plugin of IntelliJ IDEA (a JAR in the IDE's own JVM), an extension of VS Code (a Node process) or a plugin of Obsidian or Lightroom does. Those keep their users safe by where a plugin came from (review, signing, a notice for a third party's), consent and switching off; the app does the same for the owner's tools:

| Guard | What the app does | Borrowed from |
|---|---|---|
| A notice on the first add | "An extension is a program that runs as you. Add only ones you trust.", with the command it starts, its declared hosts and its permissions | IntelliJ's note on third-party plugins |
| Consent to the command | Nothing starts before the owner agrees to the exact command | — |
| Hashes | The manifest's and the program's SHA-256; a change turns it off until the owner agrees again | Signing, without a catalogue |
| Limits | A job object: memory, processes, all ended with the tool | — |
| One switch for all | Settings › Extensions › Extensions on, and `smidja extensions off` (a new `smidja` capability) | Obsidian's Restricted mode |
| Start without extensions | After the app ended during a call, the next start offers to switch extensions off and names the one being called | IntelliJ's start without a failing plugin |
| Blame | Every error, timeout and crash logged and shown by extension | IntelliJ's error reports by plugin |

**Later, a sandboxed level**: for extensions from others, a tool could run in an AppContainer (files, registry and network closed unless granted), speaking the same JSON over standard input and output, as loopback into a container needs an administrator's exemption; a single `.exe`; `file.path` not offered; the network only by a permission `network`; the permissions then a wall. About 1,000 to 1,500 lines in `internal/platform/windows`, with Linux's own beside it later (bubblewrap or Landlock). Not planned; the protocol leaves room for it ([§22](#22-alternatives-considered-and-prior-art)).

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

`library.db`, in `internal/library/sqlitelib/migrations`, with its in-memory version (`memlib`), its shared tests (`libtest`) and its rows in `libtest/changes.go`:

| Table | Columns | Notes |
|---|---|---|
| `extensions` | `id` PK, `name`, `version`, `form` (`folder`, `archive`, `address`), `path`, `address`, `manifest` JSON, `manifest_sha256`, `program_sha256`, `command` (the one agreed to), `granted` JSON, `scope` JSON, `enabled`, `cap` REAL (0 the default), `call_key`, `signer` (the package's key fingerprint), `market_source`, `market_level`, `market_taken_over` (the market source its updates come from, the level that source gave the version, whether that source took over its updates; [ADR 0076](../adr/0076-the-marketplaces-sources.md)), `previous_path`, `previous_manifest_sha256`, `previous_program_sha256` (the version kept for Go back: its folder and the hashes agreed to), `added_at`, `seen_at` | One row per registered extension; no area marked (no count reads it) |
| `extension_results` | `file_id`, `extension_id`, `hook`, `version`, `payload` JSON, `at`; PK (`file_id`, `extension_id`, `hook`) | Deleted with the file's row, folded with it into another; outlives its extension's row. No area marked: a result changes a site only through the sources pass, whose `SaveSourceRead` marks `sites` |

`sent_log`: no change of schema; producer `extension`.

The data folder: `logs/extensions.jsonl` and its rotations, each tool's output `logs/extensions/<id>.log` (one file, started again past 2 MiB), an archive unpacked in `extensions/<id>/<version>/`, the crash marker `extensions-calling.json`, and `extensions-containers.json`, docker's containers running for the tools, named in `internal/datafiles` (so Settings › Storage, the uninstaller and the start's clean-ups know them).

## 15. Code map

| Component | Package | Holds | Reuses |
|---|---|---|---|
| Types and rules | `internal/extensions` (pure; depguard `extensions-pure`) | The schema embedded and the validation through it; the manifest (parse, the checks a schema cannot make, fuzzed), the `locales` and `%key%` resolved, the icon's picture checked, the envelope, the claims, the permissions, the grant and what each lets the app send | `capabilities.Parse`'s style; `internal/shape` |
| Packages | `internal/extensions/pack` (pure, the same rule) | A `.smidja-extension` read and checked as the family's container (paths, a part ending in a dot or a space, links, case twins, limits, the list, every hash, the Ed25519 signature), its manifests checked, the verdict with the shared vectors' reason codes; ported from smidja-marketplace's `smidja-marketplace-core/container` | — |
| Runtimes | `internal/extensions/runtime` (the table, pure) and `contracts.Platform` (finding a program, reading its version, the job object) | The table of runtimes: their programs, version commands and pattern, download pages, how each starts; `requires` compared; `needs.programs` found | `program.File`; `contracts.Programs` (`StartInJob`) |
| Blocks | `internal/extensions/blocks` (pure) | A view parsed and checked: types, limits, refs and tag names (through funcs), the Markdown subset, images sniffed, hotspots in bounds | `tagkey` |
| Client | `internal/extensions/call` | The HTTP client: loopback checked per call, limits, timeouts, retries, headers; depguard `extensions-requests`: under `internal/extensions` and the feature, `net/http` only here and in `exttest` | — |
| Test kit | `internal/extensions/exttest` (tests only, depguard `test-support`; `cmd/extfake` serves it as a program) | A fake extension (`httptest`) scripted per hook point | `workertest`'s scripted fake |
| Conformance | `internal/extensions/conform` | The conformance checks of [§17](#17-testing) as a library, for `smidja extension check` and the tests | `call` |
| Feature | `internal/app/feature/extensions` | `Extensions` over `base.Base`: the registry, on and off, the handshake, the switch-off rule, the log, the events' batches and loop guard, `ExtensionService` (Wails) | `job.Parts`, `datafolder.CallLog[T]` (the MCP's call log made generic), the event hub's pattern |
| Feature | `internal/app/feature/extensionmarket` | `Market` over `base.Base`: the marketplace's sources, Discover, an item's page, the download, the updates, revocations and the daily check, `ExtensionMarketService` (Wails); it reviews, adds and updates through the registry's own calls, handed in as funcs (`Registry`), and hands it what a source revoked (`Marketplace`; `internal/app/extensionmarketuse.go`) | `market`, `market/reach` |
| Job | same | One job `extensions` in `internal/app/job/jobplan.go`: the handshakes every 10 minutes, and a manager of the background `source.find` lines, one per extension, held by the pause and the light hold | `job.Periodic` |
| Sources | `internal/sources`, `internal/merge`, `internal/contracts` | `Input.Extra`; `c.ProducerExtension`; its trust row | `Derive`, `trusts` |
| Stores | `internal/contracts`, `sqlitelib`, `memlib`, `libtest` | `ExtensionStore`, `ExtensionResultStore` | — |
| Routes | `internal/app/routes.go`, `feature/extensions/pictures.go` | `/ext/<id>/image/<token>`, answered from the view the app keeps (the token is the view's ID and the picture's sum); `/ext/<id>/component/<component>/` and `/ext/<id>/canvas/<token>/` with their headers (stage 6: `feature/extensions/canvas.go`, `internal/extensions/canvas`) | `serveMade` |
| Assembly | `internal/app/extensionsuse.go`, `extensiongive.go`, `extensionfind.go`, `extensionplace.go`, `commandextensions.go`, `internal/shell` | The feature handed: the given files, the library wrapped for the events (`app.WatchForExtensions`), the results' reader to the sources pass, the files of the background line, `smidja`'s commands | ADR 0069's rules |

Depguard: `internal/app/feature/extensions` and `internal/app/feature/extensionmarket` import no other feature, nor one another; `internal/extensions` and `blocks` are pure; only `call` makes requests.

Frontend:

| Component | File | Holds |
|---|---|---|
| Calls | `frontend/src/api/extensions.ts`, `api/extensioncommands.ts` | The only modules calling `ExtensionService` |
| State | `frontend/src/extensions.ts` (the door), `extensionlist.ts`, `extensionpage.ts`, `extensiondialogs.ts`, `extensionupdates.ts`, `extensionstate.ts` (pure) | The list, the page shown, the dialogs and reviews, kept up to date by `live("extensions")` |
| Commands | `extensioncommands.ts`, `extensionruns.ts`, `views/ContextMenu.tsx`, `views/ToolsMenu.tsx` | "Extensions ›" in the context menus, a run and its end; Tools › Extensions › for the tabs |
| Blocks | `frontend/src/ui/blocks/` | One component per block, typed from the schema (`schema.gen.ts`, generated), with tests; the form's state |
| Places | `extensionplace.ts` (the round trip), `extensionshown.ts`, `extensiondialog.ts`; `views/ViewerExtensions.tsx`, `ExtensionShownFrame.tsx`, `ExtensionTab.tsx` (the tab kind `extension` in `tabs.ts`), `ExtensionDialog.tsx`, `ExtensionSettingsPlace.tsx` | |
| Settings | `views/Extensions.tsx`, `ExtensionPage.tsx`, `ExtensionDialogs.tsx`, `ExtensionVersions.tsx`, `ExtensionActivity.tsx`, `ExtensionScope.tsx`, `ExtensionBackground.tsx` | The list, Add (folder, file, address), the review, the page: permissions and scope, the background line, Activity and Check, the version |
| Canvas host (stage 6) | `frontend/src/ui/CanvasFrame.tsx` (the frame), `ui/blocks/CanvasBlock.tsx` (the iframe), `ui/blocks/bridge.ts` (the bridge's checks), `extensioncanvas.ts` | The iframe, the bridge, the checks |
| Text | `frontend/src/i18n`, `views/extensionText.ts` | The app's own words in English and Czech |

## 16. Interface and design

Drawn and agreed in Claude Design before the code (2026-12-09). The design system's new components: `BlockFrame`, `ExtensionIcon`, `ImageMap`, `Chart`, `CanvasFrame` (marked as the one exception to drawing from the system), `PermissionList`, `TrustMark`, and `from` on `Toast` and `Dialog`; the other blocks use components the system had. The boards: page Extensions of the design canvas, boards 189 to 201 (the list, Add and the review, an extension's page, updates, failures and notices, developer mode, many permissions, commands and the Queue, the viewer's part, a tool tab, a dialog, the canvas, a later catalogue); which step built each is in [the plan, 0.4](extensions-implementation.md#04-the-boards).

**The guide**: chapter 12, Extensions (`docs/guide/{en,cs}/`): adding one, using one, and for authors writing one, the blocks beside their JSON and the ideas, the last two drawn by `design/extensions-page`'s scripts, which `cmd/site` copies in; the home page's Extensions band links it (board 204).

## 17. Testing

| What | How |
|---|---|
| Manifest, envelope, views | Unit tests and fuzzing in `internal/extensions` and `blocks`: every limit, unknown fields, wrong versions, bad refs, the Markdown subset |
| Golden files | smidja-extensions' examples, copied into `internal/extensions/testdata` with the commit in `SOURCE` (`wails3 task ext:sync`), read by both the Go tests and `exttest`; a test compares the copies byte for byte with that commit's files when `../smidja-extensions` is there |
| Client | Against `httptest`: loopback refused otherwise, redirects refused, timeouts, limits, retries with the same call ID, the key sent |
| Feature | With `exttest`'s fake: handshake, on and off, the switch-off rule, events batched and the loop guard, writes as one step of undo, counts marked, `sent_log` rows |
| Sources and merge | `derive_test`: extension claims settle a site; `SaveSourceRead` keeps them; the cap; an older version still counts |
| Stores | `libtest` on SQLite and in memory; `changes.go` |
| Frontend | Vitest: each block (keyboard, labels), the form's checks, the action round trip, the canvas bridge (source checked, unknown messages ignored) |
| Conformance for authors | `smidja extension check <folder>\|<address>` (`extension.check`, `smidja` only): a folder's manifest through the checks, an address through `internal/extensions/conform` (the handshake, each hook point the manifest names with generated data, a bad request, an unknown hook point, the key, a retry, events, and each view by the app's own check of a view) |
| Live checks | In Windows Sandbox on generated folders ([build.md](../build.md#live-checks-in-a-sandbox)): `m1` the dead-link checker against `cmd/fakesites`; `m2` commands and events; `m3` the places, Find source and the dialog's round trip; `frame` the canvas kept closed; `market` the marketplace's sources; `drawn` `file.preview` |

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

The request and reply are [source-find-request.json](../../internal/extensions/testdata/source-find-request.json) and [source-find-reply.json](../../internal/extensions/testdata/source-find-reply.json); the viewer part's view is [view-source.json](../../internal/extensions/testdata/view-source.json); the manifest [manifest.json](../../internal/extensions/testdata/manifest.json) (copies of smidja-extensions' `examples/explorer/`).

### 18.2 A rule engine

A tool subscribed to `files.added` and `tags.changed`, built as smidja-extensions' sample `samples/explorer/rule-engine` (Node). Its rules are a JSON file ("under `Refs/anatomy`, tag `anatomy`"; "tagged `hands` and `feet`, tag `extremities`"). A batch of `files.added` names each file's path, enough for a folder's rule; for `tags.changed` it reads the files a rule's tags find with `smidja find --json`. It writes with `smidja tag add <tag> -`, the refs on standard input (`smidja` takes a file by its ref), inside the call with `SMIDJA_CALL`: the writes are the extension's steps, and the loop guard keeps them from coming back, so the rules chain inside the tool. A reset or a gap in `seq` goes over the library again.

### 18.3 A value study

A viewer part for images: its view is an `image` block with the picture in three to five values (the tool makes it from the thumbnail it is given), a `form` with a slider for the number of values, and the slider's action answered with a `patch` of the image.

### 18.4 A gesture timer

A tool tab whose view is a `form` (a search line, 30 s / 1 min / 5 min, how many) and, on Start, a `canvas` that shows the pictures (handed as data URIs in `data`, from thumbnails the tool fetched through `smidja`) with the timer, Pause and Skip; Skip and the end send actions the tool keeps as the session's history.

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

The stages and milestones are in [extensions-implementation.md](extensions-implementation.md), which notes what was built where it differs from this design, and what is left: stages 0 to 6 (the foundations, the feature, commands and events, blocks and places, pictures, the canvas), stage 10 (the marketplace) and `file.preview` (step 9.2, added to profile 1) are built; the kits, `uv` and profile 2 (stages 7 to 9) are not started.

## 21. Decisions left to the owner

Decided (2026-12-10): every row took its recommendation; "phase" in the rows means the first plan's phases, now the stages of [the plan](extensions-implementation.md) ([ADR 0072](../adr/0072-extensions-hooks-and-blocks.md#decided)).

| Question | Recommended | Why |
|---|---|---|
| Do the never-send rules of Settings › Privacy apply to extensions? | Yes, with a switch per extension to turn them off | A tool may send on what it is given; the rules were made for what may leave |
| How large may `file.bytes` send, once it is built? | 256 MiB, one file a call | Larger originals are video, which `file.path` serves better |
| Does the app keep an extension's secrets (an API key)? | No: the tool keeps its own | Nothing to protect in the app, no settings schema for secrets |
| Is the background `source.find` line in phase 1? | No, phase 2 | On demand proves the path; the background line needs rate rules and the pause |
| May an image block load a picture from an address? | No | The webview would fetch it: a request the app does not record |
| May the app start a tool (`run`, through `contracts.Programs.StartInJob`)? | Yes, in phase 1, after the owner has seen the command | A folder or archive is useless if the owner has to start it by hand |
| Does the app install a tool's packages or a runtime? | Never: it checks and says what is missing | Network, a changing environment and failures far from the app; the tool reports its own packages |
| Is Docker a runtime in phase 1? | Yes (the owner, 2026-12-10) | The first extension, the dead-link checker, runs in a container; the port is published on 127.0.0.1 only, with no privileges and no mounts |
| `files.create` in phase 2? | No, after the boards of a result file | A new file needs the file log's actor and its own undo |
| May a tool hold back or change a file operation or the owner's write (a "before" hook)? | Never | A move, a rename or a trip to the recycle bin would wait on a program the app cannot see; a tool reacts after, by an event ([hooks §13](extensions/hooks.md#13-what-is-not-a-hook-point-and-why)) |
| Are events kept across a quit, to be sent at the next start? | No: as built, `seq` starts again at 1 at each start, which tells the tool the app started again | A queue on disk for each extension buys little over a tool reading again through `smidja` |
| May a canvas reach the network (`canvas.network`)? | Never | Its requests would leave no record; the bridge's `tool` reaches any service through the tool |
| Does `smidja` carry the call ID (`SMIDJA_CALL`) so writes during a call are the extension's? | Yes, in phase 2 | The loop guard and the undo step's name need it |

## 22. Alternatives considered and prior art

**Plugin runtimes weighed** (2026-12-08):

| Way | Verdict |
|---|---|
| Go's `plugin` package | Not built for Windows; the same toolchain and dependencies required |
| WebAssembly in [wazero](https://github.com/tetratelabs/wazero), Go built with `GOOS=wasip1` and [`go:wasmexport`](https://go.dev/blog/wasmexport) | Sandboxed, the network through the app; about 12,000 lines and a public API for good; one thread per call ([golang/go#65199](https://github.com/golang/go/issues/65199)) |
| [Extism](https://github.com/extism/go-sdk) on wazero | Many languages; its HTTP and variables replaced by ours, little left; the [Go kit](https://github.com/extism/go-pdk) quiet since March 2025 |
| [knqyf263/go-plugin](https://github.com/knqyf263/go-plugin) | Protobuf beside the public JSON shape; one author |
| TypeScript plugins in QuickJS on WebAssembly with an iframe for their UI | The Figma model; the same size as wazero, one language |
| A tool in an AppContainer, over standard input and output | A real sandbox on Windows; loopback blocked into it, interpreters awkward, a single `.exe` best; kept as a later trust level ([§12.1](#121-trusted-as-a-plugin-of-an-ide-is)) |
| goja, Yaegi | No memory limit; no sandbox |
| A process per plugin, or an SDK over the pipe | Every right the owner has; no call into the app's own work |

**Prior art**:

| App | How | Taken |
|---|---|---|
| ComfyUI | Python custom nodes imported into the process; JavaScript loaded into the page; later a versioned node API | The cost of exposing internals; a versioned public shape from the start |
| Eagle | JavaScript plugins with Node: windows, background services, inspectors, format extensions | The kinds of extension an image library needs |
| Hydrus Network | A local Client API with keys and permissions; tools outside | Tools outside, the app's facts by a versioned API (`smidja`) |
| Figma | Sandboxed main code, UI in an iframe, network domains declared | The canvas's sandbox and bridge |
| VS Code | A curated, versioned API; contributions declared in a manifest; webviews in iframes; extensions with full rights in a Node process | Commands and places declared in the manifest |
| Obsidian | Plugins in the renderer, trust by review; Restricted mode turns them all off | One switch for all extensions |
| IntelliJ IDEA | Plugins as JARs in the IDE's own JVM, fully trusted; the Marketplace reviews and signs them; a note on the first third-party plugin; a failing plugin switched off at the next start | Trusted tools; the notice on the first add; start without extensions |
| Lightroom Classic | Lua plugins: metadata providers, export services | Hook points that feed the library's facts |
| Radarr and Sonarr (Connect), Paperless-ngx (consume scripts), Git hooks | The app calls the owner's script or address on an event | Hook points as the whole model |
| Home Assistant (config flows), Slack (Block Kit), Microsoft (Adaptive Cards) | A schema of a form or blocks, drawn by the host | Views and blocks drawn by the app |
