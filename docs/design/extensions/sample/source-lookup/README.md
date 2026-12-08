# Source lookup, a sample extension

A sample of an extension of smidja explorer ([the design](../../../extensions.md), [ADR 0072](../../../../adr/0072-extensions-hooks-and-blocks.md), Proposed): nothing in the app runs it yet. It shows every part of an extension: the manifest, the hook points, a viewer part made of blocks, a command, and a canvas component that uses the bridge.

| File | What it is |
|---|---|
| `extension.json` | The manifest: the permissions, the hook points, the command, the viewer part, the canvas component and how to start the tool |
| `server.mjs` | The tool: Node 18 or later, no packages, about 250 lines |
| `ui/compare/index.html` | The canvas component: the picture and the match side by side or over each other |

## What it does

- **Find source online** on picked files: the app runs `source.find` on each, with the thumbnail (permission `file.thumbnail`); the tool answers with the best match as a claim; the app keeps it, reads the file's sources again, and the merge may suggest the artist.
- **The viewer's part** "Source lookup": the matches found for the file shown, each with Use this source and Compare; Find source when none was looked for.
- **Compare**: a canvas that asks the app for the file's thumbnail (`smidja.call("file.thumbnail")`) and its own tool for the match's picture (`smidja.tool("match-preview")`), drawn side by side or over each other with an opacity slider.

With `SAUCENAO_KEY` set in the environment the tool asks SauceNAO, which receives the thumbnail; without it the matches are made up from the file's MD5, and nothing is sent anywhere.

## Trying the tool by hand

```
node server.mjs --port 7811
curl http://127.0.0.1:7811/extension
curl -X POST http://127.0.0.1:7811/hooks/source.find -d @../../examples/source-find-request.json
```

The replies follow [schema.json](../../schema.json).
