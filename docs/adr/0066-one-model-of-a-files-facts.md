# 0066: One model of a file's facts

Status: Accepted by recommendation (2026-12-04), from the review of 2026-12-04 (C19); boards 132, 133.

## Context

Four formats carry "my tags outside the app" (the review of 2026-12-04, C19): the export (`.jsonl`, [0046](0046-phase-3b-views-undo-export-and-update-path.md) §4), the JSON sidecar `picture.png.reflib.json` ([0061](0061-sequences-and-metadata-files.md) §5), the XMP sidecar and `smidja --json` with MCP's `get_file` (the public shape, [0062](0062-the-public-json-shape.md)). Made each from its own reads, they held different things, and a fact added to one did not reach the others.

## Decision

### One model, built once

`internal/exchange/facts` is the model of what the library knows of a file that is the owner's work: where and what it is (path, size, MD5, dimensions, times), its tags (ID, name, kind, the owner's answer, `by`: `hand` or `accepted`, a character's series by name), its description (text, `by`: `owner` or `model`, the model), note, turn, sources (the posts), the recorded origin, its batch, and its place in a confirmed sequence (UID, name, state, step of steps, role, every step's file and name). Pure: no reads.

The app builds it in one place, `internal/app/facts.go`: `factsOf(ids, want)` reads what every view needs with the export's one read (`Lib.ExportFiles`) and the file rows, and reads the other parts only when a view asks (`factsWant`: the tags' names and how each was put on, the owner's description, the model's where the owner wrote none, the sequence's place).

### Each format a view of it

| Fact                        | Export (`reflib-export` 2)                       | JSON sidecar (`reflib-sidecar` 1)               | XMP sidecar                                                        | `smidja --json`, MCP `get_file` (shape 1)          |
|-----------------------------|--------------------------------------------------|-------------------------------------------------|--------------------------------------------------------------------|------------------------------------------------|
| Tags                        | by ID with the answer, confirmed and rejected    | confirmed, by name, kind, `by`, series           | `dc:subject` (names), `lr:hierarchicalSubject` (`Kind\|Name`)     | confirmed, as the sidecar (never-send ones left out for an assistant) |
| Description                 | `description`, the owner's only, with when       | the owner's, or the model's when ticked, with `by` | `dc:description` (x-default), `reflib:descriptionBy`, `reflib:descriptionModel` | the description part, with its state           |
| Note                        | `note`                                           | `note`                                           | `reflib:note`                                                      | `note`                                         |
| Sources, origin             | `sources`, `origin`                              | `sources`, `origin`                              | `dc:source` (the first post's address, else the page it was saved from) | `sources` (posts, origin, batch)               |
| Sequence                    | a `sequence` line for each confirmed sequence    | `sequence` (uid, name, state, step, steps, role, previous, next) | `dc:relation` (the other steps' names), `reflib:sequence`, `sequenceName`, `step`, `steps`, `role` | `sequence` (name, step, of, role, others; only the steps an assistant may see) |
| Collections, answers, look-alike groups | from the vocabulary's reads          | no                                               | no                                                                 | no                                             |

- The views: `exchange.FileLineOf` (the export's file line, without its place and the vocabulary's parts) and `exchange.SidecarOf`, `xmp.Of`, and `facts.ShapeTags`, `ShapeSources`, `ShapeSequence` for the public shape. The metadata files keep only what the dialog ticked (`metaContent.ticked`).
- **A fact added to the model is added to every view whose format carries its kind**, in the same change, by each format's versioning rule: a field added keeps the version, a change of meaning raises it ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §4, [0062](0062-the-public-json-shape.md)). The golden files hold each format: `internal/exchange/testdata`, `internal/exchange/xmp/testdata`, `internal/shape/testdata/v1`.
- `FileDetail` has `sequence` (shape 1, optional), MCP's `get_file` the part `sequence`; `smidja info` prints it.
- The owner's own description is a field of the export's line, a model's is not: it is made again. The export asks for it itself (`ExportFile.Own`), so the views that were not asked for a description still leave it out. The pins are no fact of a file and have a line of their own ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §4).
- The pictures said not to be a sequence and the pictures given to tags are lines of the export of their own; nothing of faces is in it ([0081](0081-faces-kept-as-they-are.md)). What is a fact of one file becomes a field of the model and a field of the export's line.

### The XMP view

`internal/exchange/xmp` writes the XMP sidecar from a picture's facts and merges into another tool's: their elements, attributes, comments and processing instructions are kept as read (names with their prefixes, namespaces resolved by the declarations in scope, never by the prefix); `dc:subject`, `lr:hierarchicalSubject` and `dc:relation` get the app's items added, never theirs removed; `dc:description` and `dc:source` are set only where the file has none, or the text the app wrote and nobody changed since; the app's namespace is replaced. What the app put in the shared properties is listed in its namespace (`reflib:addedSubject`, `addedHierarchicalSubject`, `addedRelation`, and `reflib:owned`, the shared properties it made, the description and the source each with the MD5 of its text), so writing the file again takes back only that: the same facts give the same bytes, and a tag taken off in the app leaves the file without taking anything of theirs. A description or a source whose text is no longer the one noted is theirs and stays; one noted without its sum, as earlier versions did, is the app's only in a file unchanged since the app wrote it. A character XML does not allow is written as a space. A packet that is not namespace-well-formed XMP is not merged (`ErrNotXMP`), and is left as it is. Held by golden files (a new sidecar; digiKam's sidecar merged) and two fuzz tests, of the file's bytes and of the picture's texts (never a panic; merging the result again gives the same bytes).

- **The namespace** is `http://reflib.invalid/ns/1.0/`, prefix `reflib`. The URI never changes, whatever the app is called: `.invalid` is reserved and resolves for no one, so no one else can own it; the prefix may follow the app's name, as a reader goes by the URI (board 133, D1). The JSON files already carry `reflib` in their format names and suffix for the same reason.

## Alternatives considered

- **Each format kept its own reads**: what C19 found; a fact reached one format and not the others.
- **The JSON sidecar dropped once XMP exists** (the review's question): kept. It is the app's own lossless format (series, `by`, the sequence's state, previous and next), read by scripts and a later import; XMP is what other tools read. Both are views of one model, so they cannot drift.
- **The model in `internal/contracts`**: it is no contract between implementations, and the views (`exchange`, `xmp`) and the shape's view are its only users; a package of its own keeps contracts to interfaces and shared structs.
- **A namespace URI under a domain**: none is owned, and the namespace must not change with the app's name; a URI naming a domain someone else may register later could be theirs.

## Consequences

- The sidecar's content and the export's file line come from the same model.
- A new fact is one change to `internal/exchange/facts`, the builder and each view, with each format's golden files.
- Reading other tools' `.xmp` as evidence of tags is later ([plan](../plan.md)).
