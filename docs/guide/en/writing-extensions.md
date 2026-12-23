---
id: guide.writing-extensions
title: Writing an extension
chapter: Extensions
lead: An extension is a folder with a manifest and a small web server in any language. How one is put together, what the app sends it and what it may answer, and how to check it before you add it.
version: 0.1.0
minutes: 8
screens: [boards 190, 194, 261]
---

# Writing an extension

Your tool listens on this computer, and the app calls it over HTTP with JSON. No kit is needed and nothing is compiled into the app: a schema describes every message, and the app checks each one against it. This article is the way in; [When your extension runs](running-extensions.md) has the errors, the retries, the events and the limits. Two finished extensions, a template and how to publish are in [smidja-explorer-extensions](https://github.com/smidjaworks/smidja-explorer-extensions).

## How it works

Your tool is a program of its own, running beside the app. The app starts it, or calls one you run yourself. It's always the app that calls: it sends a request at the moments your manifest names, and your tool answers.

![Everything goes through the app, in both directions. A canvas can't reach your web server on its own.](../img/en/extension-model.png)

When your tool has something to show, there are two ways:

```props
Blocks: JSON that says what to show; the app draws it. Right for nearly everything.
Canvas: A page of your own in a closed frame, for what blocks can't draw.
```

A canvas has no network, not even to your own tool. It sends the app a message, the app passes it on as `canvas.call`, and the answer comes back the same way. Whatever needs the internet, your tool fetches.

Your tool itself isn't closed in: it can do whatever a program you start can. The permissions limit what the app gives it and does for it.

## The folder

```
extension.json        the manifest
locales/en.json       its words in English
locales/cs.json       and in Czech
icon.svg              its own icon, if it has one
the tool              a program, a script, or a Dockerfile for its image
```

While you write it, add the folder on the **Extensions** tab, under **Installed**, with **Add** › **From a folder…**. The app leaves it where it is. If you then change its program or files, it's switched off as **Changed on disk** until you review it again, and **Check** on its page calls it as the app would.

## The manifest

`extension.json` says who the extension is, what it asks for and how it's started. The dead-link checker's:

```json
{
  "$schema": "https://smidja.app/schema/extensions/explorer-1.json",
  "protocol": [1],
  "app": "explorer",
  "profile": [1],
  "id": "dead-links",
  "version": "0.1.1",
  "name": "%name%",
  "about": "%about%",
  "icon": { "file": "icon.svg", "fallback": "link" },
  "permissions": ["file.facts", "file.sources", "tags.add", "ui.command"],
  "declaresSourceHosts": true,
  "tags": [{ "name": "dead link", "kind": "meta" }],
  "hooks": ["files.command", "action"],
  "commands": [
    { "id": "check-links", "scope": "folder", "label": "%command.check-links%", "max": 100 },
    { "id": "check-links-files", "scope": "files", "label": "%command.check-links%", "max": 100 }
  ],
  "concurrency": 1,
  "checksKey": true,
  "run": { "runtime": "docker", "image": "ghcr.io/smidjaworks/dead-links:0.1.1@sha256:…", "port": 8080, "idleAfterMinutes": 10 }
}
```

```props
id: Lower case letters, digits and hyphens. It never changes: it is how the app knows the extension.
version: Three numbers, such as 1.2.0. In a folder it may be any text, in a package it may not.
name, about: A %key% looked up in locales/<language>.json, or {"en": …, "cs": …}.
permissions: What it asks for; the owner grants all, some or none.
hooks: The moments the app may call it.
events: The changes it wants to hear of. Each is named in hooks too, or the manifest is refused.
commands: Its entries in the menus: scope files or folder, and max, the most files a call takes.
tags: Tags its replies may make when the library lacks them, with their kind.
run: The runtime (exe, node, python, docker or command) and its entry or image; the tool leaves it out when it serves the manifest.
```

A Docker image is named with its digest, `…@sha256:…`. A tag alone is refused, since the image behind it can change.

## Hook points

At start, the app asks `GET /extension` and expects the manifest back, without `run`. Then it calls `POST /hooks/<hook>` at each moment the extension serves:

```props
files.command: The owner picked one of its commands, on files or on a folder (in batches of max). Up to 10 minutes.
source.find: The app asks where a picture came from; the answer is claims of a post, site and artist.
file.preview: The app asks for the picture of a file whose format it doesn't read. 30 seconds.
view, action: One of its panels is shown, or a button, row or form in it is used. A few seconds.
canvas.call: Its own canvas sent a message; the answer goes back to it.
files.added, files.changed, files.moved, files.removed: Files changed; sent in batches, after the change.
tags.changed, vocabulary.changed: A file's tags changed, or a tag was made, renamed, merged or removed.
```

Every call is an envelope, with the app's key in the `X-Smidja-Key` header. A tool the app starts gets its port and that key as `SMIDJA_PORT` and `SMIDJA_KEY`. A call of `files.command`:

```json
{
  "protocol": 1,
  "app": { "id": "explorer", "name": "smidja explorer", "version": "0.1.0", "profile": 1 },
  "call": { "id": "6f1c2a4e-8b0d-4c39-9e57-2d1f0a6b7c11", "hook": "files.command", "attempt": 1, "at": "2026-12-10T14:05:00Z" },
  "language": "en",
  "data": {
    "command": "check-links-files",
    "scope": "files",
    "files": [
      {
        "ref": 42, "path": "Refs/cats/a.png", "name": "a.png", "folder": "Refs/cats", "kind": "image", "size": 123456,
        "added": "2026-12-01T09:30:00Z", "modified": "2026-11-30T18:05:00Z", "tags": ["cat"]
      }
    ]
  }
}
```

## Replies

A reply is `{"protocol": 1, "ok": …}`, or `{"protocol": 1, "error": {"code": …, "message": …}}`. A long call may answer as `application/x-ndjson`: first lines of `{"progress": {"done", "total", "text"}}`, which the Queue shows, then the reply as the last line.

```json
{
  "protocol": 1,
  "ok": {
    "tags": { "add": [{ "refs": [42], "names": ["dead link"] }] },
    "toast": { "text": "Links checked: 1. Dead: 1, on pictures: 1." }
  }
}
```

```props
toast: A short message naming the extension.
tags: Tags to add and remove, by name, on files the call gave; one step of undo.
claims: Where a file came from: post, site, artist and how sure.
open: A search or a file to open.
view: A panel in a dialog, made of blocks.
```

Everything a reply writes is checked first: a tag the library lacks is refused unless the manifest names it in `tags`, and a file the call didn't give can't be tagged.

## Pictures of a format the app doesn't read

An extension can draw files of a format the app doesn't know. They then have a thumbnail, a preview, tags and look-alikes, like any picture. The manifest names the formats, the hook and the permission to know where the file is:

```json
{
  "permissions": ["file.facts", "file.path"],
  "hooks": ["file.preview"],
  "previews": { "version": 1, "formats": [".vox", ".qb"] },
  "concurrency": 2
}
```

The app asks about each file once, in the background, at most four at a time. The call's data is the file with its `fullPath`, and `maxSide`, the longest side the picture may have. The tool reads the file and answers with a PNG or a JPEG:

```json
{
  "protocol": 1,
  "ok": {
    "picture": { "mime": "image/png", "width": 2048, "height": 2048, "data": "iVBORw0KGgo…" },
    "size": { "width": 4096, "height": 4096 }
  }
}
```

`data` is base64, and `size` is the original's own size, if it has one. A file with nothing to show is answered `{"none": "no-preview"}`, and one the tool can't read `{"none": "unreadable"}`. Both are answers, not failures.

The app keeps the picture, so it stays when the extension is switched off. It asks again when the file changes, and about every file when you raise `previews.version`: do that when your tool draws better than before. A new version of the extension alone doesn't.

A format the app reads itself, such as `.psd`, isn't given to an extension, nor is one of a video, a document or a text. The first extension that draws a format keeps it. Its page says how far it is with each format under **Files it draws**, and why one was **Not given**.

## Views and blocks

A view is a list of blocks: headings, text, facts, a list, a table, a form, buttons, files, tags, swatches and more. The app draws each one from its own design system, so you say what to show and the app says how. [Every block is drawn beside its JSON](extension-blocks.md), with a sample extension played back.

## The icon and the words

The icon is one of the app's icons by name, such as `"search"`, or a picture of the extension's own: `{"file": "icon.svg", "fallback": "link"}`, SVG or PNG, square, at most 64 KiB. It shows only where the extension as a whole is named; its commands keep the app's icons.

Every text of the manifest is a `%key%` in `locales/en.json`, and in `locales/cs.json` for Czech. English is required and used for any key Czech lacks. `language`, beside `call` in every envelope, is `en` or `cs`: the one the owner reads. Write your views, toasts and errors in it.

## Check it

`smidja extension check` makes the checks the app makes when an extension is added, without the app:

```props
smidja extension check <folder>: The manifest against the schema, its words, its files, the runtime and the programs it needs
smidja extension check <address>: Calls a running tool as the app would, with made-up files only, and checks every answer
smidja extension check <folder> --address <address>: Both, and the manifest the tool serves held to the file
--key <key>: The key to send; SMIDJA_KEY by default
--json: The results as JSON, for a script
```

Nothing the check calls touches your library. It doesn't start the tool of a folder: start it yourself and give its address.

## Share it and update it

To give the extension to someone else, make the folder into one `.smidja-extension` file, signed with your own key if you have one:

```props
smidja extension keygen <key file>: Makes your key, and its public half beside it as .pub; keep the key outside the folder
smidja extension pack <folder>: The package, not signed
smidja extension pack <folder> --key <key file>: The package, signed; --out says where it goes
```

`pack` refuses a folder that holds a link or a private key. `--key` takes the file `keygen` made, or the one the smidja marketplace's own tool makes. Keep that file safe: without it you can't publish an update.

Others can find an extension in **Discover** when a source lists it. A source is a set of signed files on a web server, such as GitHub Pages; [smidja-explorer-extensions](https://github.com/smidjaworks/smidja-explorer-extensions) is one, and its docs describe the steps.

For an update, raise the version and pack again. The ID, the publisher and the key stay the same, or the update is refused. What the owner granted stays granted. The review shows them what is new and asks about each new permission. If the command changed, the extension stays off until they agree to the new one on its page.

## Related

- [When your extension runs](running-extensions.md)
- [Blocks, each beside its JSON](extension-blocks.md)
- [Adding an extension](extensions.md)
