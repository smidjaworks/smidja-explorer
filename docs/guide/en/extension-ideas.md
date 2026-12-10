---
id: guide.extension-ideas
title: Ideas for extensions
chapter: Extensions
lead: Twenty-five ideas for extensions, each worked out against the design: the hook points it would use, the permissions it would ask for, its manifest, what happens step by step, and its panel drawn.
version: 0.1.0
minutes: 12
screens: []
---

# Ideas for extensions

These ideas were gathered while extensions were designed, and each was worked out to see whether it fits. Take one as a starting point for your own.

## All the ideas

> **Note**
> These are ideas, not extensions you can add. Each one says which stage of the app's extensions it needs, and some need hook points this version doesn't have yet. The examples are in English.

```extension-ideas
```

## How to read an idea

Each idea says what it does for you and where it shows: a part of the viewer, a tab of its own, a dialog after a command, a settings page, or nowhere, when it works on changes in the background. It names the runtime its tool would be written for, the stage of the app it needs, and roughly how large the tool would be. The steps follow one use, from your press to what the app writes. Beside them is its panel, drawn by the same renderer as [the blocks](extension-blocks.md), and its manifest.

```extension-cases
```

## What can't be an extension

Some ideas come up again and again and are left out by design: an extension never moves, renames or deletes your files, and never holds back your own changes. Each has a way that does work.

```extension-not
```

## Related

- [Writing an extension](writing-extensions.md)
- [Blocks, each beside its JSON](extension-blocks.md)
