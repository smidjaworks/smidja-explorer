// Package extensions holds what the app and an extension say to each other
// (ADR 0072), checked against the explorer profile's schema of the shared
// design (the smidja-extensions repository): the schema embedded and the
// validator over it, the types of the envelope, the manifest, the errors,
// the given file and the claims, the versions, the manifest's checks after
// the schema and the permissions. It is pure: it reads no file and reaches
// no network; the caller hands it the bytes and the extension's files
// (Files), and the client, internal/extensions/call, sends what it
// builds. The package file is read in pack/, the runtimes in runtime/,
// the marketplace's sources and their signed documents in market/, what a
// live check's fixture of an extension is packed with in fixture/.
//
// Files:
//   - schema.go: the schema embedded and compiled, Validate, Encode, and the
//     generic Decode and DecodeReply that validate, then unmarshal; Problem;
//     SameJSON.
//   - viewframe.go: DecodeReplyFrame, a reply whose view and patch are held
//     to the schema by their frame alone, their blocks left to blocks/.
//   - pattern.go: the schema's patterns compiled, with the leading negative
//     lookaheads Go's regexp lacks.
//   - versions.go: Protocol, Profile, the app's ID, its Languages, and
//     Highest, the version both sides serve.
//   - envelope.go: Request, Reply, App, Call, Error and its codes, Progress.
//   - manifest.go: Manifest and its parts (commands, places, components, run).
//   - text.go: the fields that are a string or an object: Localised, Icon,
//     Entry (For, its program on a system), and the generic helper they
//     share.
//   - file.go: GivenFile, Folder, Claim, and source.find's request and reply.
//   - preview.go: Previews, the formats a tool makes the pictures of,
//     file.preview's request and reply, and CheckPreview, the picture
//     checked by its bytes.
//   - command.go: files.command's request (with a folder's Batch) and
//     reply (Toast, TagWrite, Open, RefClaims), the command scopes, MaxOf.
//   - action.go: action's request and reply (with Patch), PlaceDialog
//     and PlacePermission.
//   - view.go: view's request, why it is asked and the themes.
//   - check.go: CheckManifest, Check, CheckServed and CheckAddressed, the
//     checks a schema cannot make (smidja-extensions, core/manifest.md §6),
//     as Findings with stable codes; Checked; ManifestNames and
//     ReadManifest, the manifest in a folder.
//   - rules.go: those checks: hook points, permissions, entries, locales.
//   - hooks.go: the hook points' and the events' names, Handshake (the
//     handshake where hook points are named), Events, IsEvent and
//     EventPermission, the permission each event needs.
//   - locales.go: Files and FileMap, Locales read and checked, Resolve,
//     the manifest's Texts and their %key%s.
//   - icon.go: an icon's own picture checked as smidja-marketplace does.
//   - svg.go: an SVG read as XML, only shapes, paint and text allowed (CheckSVG);
//     icons and views' images.
//   - permissions.go: the profile's table of permissions, Grant, Allowed,
//     AsksMore, and Give, the given file as a grant lets the app send it.
//
// schema/ holds the copy of smidja-extensions' schema/explorer-1.json and
// SOURCE, the commit it came from; testdata/ the examples, the use cases
// and the shared package vectors (packages/). All are copied by
// cmd/extsync (wails3 task ext:sync), never edited here.
package extensions
