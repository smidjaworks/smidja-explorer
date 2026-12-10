---
id: guide.extension-blocks
title: Blocks, each beside its JSON
chapter: Extensions
lead: Every panel an extension shows is a list of blocks the app draws from its own components. Here each block is drawn beside the JSON that makes it, and a sample extension is played back call by call.
version: 0.1.0
minutes: 8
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

The app checks a view before it draws it. What fails a check is left out and named in the extension's log, and a block type the app doesn't know is drawn as a notice, **This extension needs a newer smidja explorer.**, so a newer tool never breaks an older app. A block with an `id` can be replaced alone, by a patch, while the rest keeps what the owner typed.

> **Note**
> The panels on this page are drawn by a small copy of the app's renderer, from the same JSON. The examples are in English. This version of the app doesn't draw `image`, `chart` and `canvas` yet.

## Every block

There are twenty-one blocks, in seven groups: text, facts and states, the library's things, lists, input, grouping, and pictures. Each is one component of the design system. Press the buttons and chips to see what the app would send.

```extension-blocks
```

## Actions and replies

When a button, list row, chip, form or hotspot is used, the app calls `action` with the view's ID, the action's ID, the values and the panel's files. The reply says what happens next:

```props
view: Replaces the panel's view.
patch: Replaces blocks by their id; the rest keeps its values.
close: Closes a dialog.
toast: A short message naming the extension.
tags: Adds and removes tags, as one step of undo; needs tags.add or tags.remove.
claims: Keeps where a file came from; needs sources.claim.
open: Opens a file in the viewer, or a search.
run: Runs a hook point on the panel's files, then shows the panel again.
```

`view`, `patch` and `close` exclude each other. Field errors come back by the field's name, and the form stays as it was.

## A panel, played back

The source lookup is the sample extension of the specification: a command, a part of the viewer, and a component of its own. It looks a picture up and offers the matches, each with **Use this source** and **Compare**. Below, its panel is drawn from the replies its tool gives. Press its buttons: the request the app sends and the reply are shown under it.

```extension-playback
```

## Related

- [Writing an extension](writing-extensions.md)
- [Ideas for extensions](extension-ideas.md)
