---
id: guide.extension-blocks
title: Blocks, each beside its JSON
chapter: Extensions
lead: Every panel an extension shows is a list of blocks the app draws from its own components. Here each block is drawn beside the JSON that makes it, and a sample extension is played back call by call.
version: 0.1.0
minutes: 9
screens: [boards 196, 197, 198, 199]
---

# Blocks, each beside its JSON

An extension never sends the app HTML. It answers with a view, a list of blocks, and the app draws each block with the same components as the rest of the app, in its light or dark theme. The tool says what to show; the app says how.

## How a view is drawn

A view has an ID, a title and its blocks:

```json
{
  "id": "dead-links",
  "title": "Dead links: 1",
  "blocks": [
    { "type": "list", "id": "found", "items": [{ "id": "42", "title": "a.png", "detail": "pinterest.com · Not found (404)" }] },
    { "type": "actions", "items": [{ "id": "tag", "label": "Tag them \"dead link\"", "variant": "primary" }] }
  ]
}
```

The app checks a view before it draws it. What fails a check is left out and named in the extension's log, and a block type the app doesn't know is drawn as a notice, **This extension needs a newer smidja explorer.**, so a newer tool never breaks an older app. A text past its length is cut with "…". A block with an `id` can be replaced alone, by a patch, while the rest keeps what the owner typed.

> **Note**
> The panels on this page are drawn by a small copy of the app's renderer, from the same JSON. The examples are in English.

## Every block

There are twenty-one blocks, in seven groups: text, facts and states, the library's things, lists, input, grouping, and pictures. Each is one component of the design system. Press the buttons and chips to see what the app would send.

```extension-blocks
```

## Actions and replies

When a button, list row, chip, form or hotspot is used, the app calls `action` with the view's ID, the action's ID, the values and the panel's files. What the values hold depends on what was used:

```props
A form's own submit: Its fields by name, such as service.
The primary button of an actions block: The fields of every form without a submit, as <form>.<field>, such as lookup.service.
Any other button: No field of a form.
A list row, a chip, a swatch, a hotspot: Its item, tag, colour or spot.
Each of them: The ticked files and rows too, as files and items.
```

A view has one primary button; a second is drawn as a secondary one. The app checks required fields, numbers and lengths itself, and sends nothing until they're right. A file field that is empty or was cleared is left out of the values.

The reply says what happens next:

```props
view: Replaces the panel's view.
patch: Replaces blocks by their id; the rest keeps its values.
close: Closes a dialog.
toast: A short message naming the extension.
tags: Adds and removes tags, as one step of undo; needs tags.add or tags.remove.
claims: Keeps where a file came from; needs sources.claim.
open: Opens a file in the viewer, or a search.
run: Only source.find, and only from a part of the viewer: asks where the file shown came from, then shows the panel again.
errors: Shows a text under a field and keeps what was typed.
data: Any JSON, handed to the panel's canvas.
```

`view`, `patch` and `close` exclude each other. `run` needs `source.find` among your hooks and the permission `sources.claim`; anywhere else it does nothing. `errors` names each field with its form:

```json
{ "protocol": 1, "ok": { "errors": { "lookup.service": "This service needs a key." } } }
```

A view with `refresh` is asked for again after that many seconds, at least 5, while it's shown. A press goes first: a refresh on its way is given up, and none starts while a press waits. What your tool must remember between calls can go in the view's `state`, up to 8 KiB, which comes back with the next call.

## Your own page in a canvas

A canvas is a page of yours, for what blocks can't draw. The manifest names it under `components`, and a `canvas` block shows it:

```json
{ "type": "canvas", "component": "compare", "height": 480, "data": { "left": 42, "right": 57 } }
```

Write it as one HTML file, with its script, styles and pictures inside. In this version, files beside it don't load.

`height` is from 40 to 2,000 pixels, and 320 when nothing names it. The page can ask for another with a `resize` message. A tab gives it at most 2,000 pixels, every other place 720; past that, the page scrolls inside.

It talks to the app with `parent.postMessage`: `tool` calls your tool, `call` asks the app for a thumbnail or a search, `action` presses one of the panel's actions. At most eight calls run at once; one more is answered with the error `limit`.

## A panel, played back

The source lookup is the sample extension of the specification: a command, a part of the viewer, and a component of its own. It looks a picture up and offers the matches, each with “Use this source” and “Compare”. Below, its panel is drawn from the replies its tool gives. Press its buttons: the request the app sends and the reply are shown under it.

```extension-playback
```

## Related

- [Writing an extension](writing-extensions.md)
- [When your extension runs](running-extensions.md)
- [Ideas for extensions](extension-ideas.md)
