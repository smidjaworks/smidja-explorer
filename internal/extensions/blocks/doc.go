// Package blocks reads a view an extension answers with and checks it before
// anything is drawn (ADR 0072; smidja-extensions' docs/core/views.md and
// components.md, the explorer profile §6): the types and limits of every
// block, ids once in the view, refs against the library and the extension's
// folders and tag names against the vocabulary (through funcs the caller
// hands in, asked once a view), the Markdown subset of a text block parsed
// to a small tree, icons by the design system's names, images sniffed and
// their hotspots inside them. What fails is left out or mended and named, by
// its path, in the problems returned for the extension's log; a block type
// the app does not know becomes a notice "needs a newer app". It is pure: no
// file, no network, no app.
//
// Files:
//   - view.go: Check, Env, View, the limits and what a view weighs (images
//     and inline html apart), the codes of the app's notices.
//   - checker.go: the checker of one view, its two passes (gathering the refs
//     and names, then checking with the library's answers) and the helpers
//     every block uses: text, ids, enums, icons, refs, lists.
//   - blocks.go: the block types, a block's type, place, count and id; groups
//     inside groups flattened; the view's three notices.
//   - types.go: the checked blocks, as the schema has them, with the fields
//     the app adds (Text.Tree, Notice.Code, Files.Hidden, Image.Src,
//     Hotspot.Spot).
//   - text.go: heading, text, snippet, fields, facts, status, notice,
//     progress, empty.
//   - actions.go: action items, one primary a view, and the actions block.
//   - lists.go: list and table, a table's columns and cells by kind.
//   - form.go: form and its eleven field kinds with their values; no field
//     named files or items, the names of the view's ticks.
//   - groups.go: section and card.
//   - pictures.go: image (its bytes sniffed, its hotspots, each with its
//     place in the tool's list), chart, canvas.
//   - served.go: Served, a view as the UI takes it (an image by an address
//     of the app's in place of its bytes), Picture, an image of a view by
//     its sum, for the route that answers the address.
//   - walk.go: the one walk of a view's blocks, also those in a section
//     or a card: Walk, Of one type, Forms and Canvases, ActionLabel.
//   - library.go: the profile's files, tags and swatches.
//   - markdown.go: the Markdown subset parsed to Nodes.
//   - icons.go: the design system's icon names.
//   - patch.go: Patch, a patch reply's blocks checked as part of the view
//     they go into (its count, ids, images, depth, one primary button and
//     three notices) and put in place by id; IDOf.
//
// testdata/golden holds each use-case view of internal/extensions/testdata
// as checked, with its problems (go test -update writes them).
package blocks
