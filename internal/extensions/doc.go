// Package extensions holds what the app and an extension say to each other
// (ADR 0072), checked against the explorer profile's schema of the shared
// design (the smidja-extensions repository): the schema embedded and the
// validator over it, the types of the envelope, the manifest, the errors,
// the given file and the claims, and the versions. It is pure: it reads no
// file and reaches no network; the client (later internal/extensions/call)
// sends what it builds.
//
// Files:
//   - schema.go: the schema embedded and compiled, Validate, Encode, and the
//     generic Decode and DecodeReply that validate, then unmarshal; Problem.
//   - pattern.go: the schema's patterns compiled, with the leading negative
//     lookaheads Go's regexp lacks.
//   - versions.go: Protocol, Profile, the app's ID, and Highest, the version
//     both sides serve.
//   - envelope.go: Request, Reply, App, Call, Error and its codes, Progress.
//   - manifest.go: Manifest and its parts (commands, places, components, run).
//   - text.go: the fields that are a string or an object: Localised, Icon,
//     Entry, and the generic helper they share.
//   - file.go: GivenFile, Folder, Claim, and source.find's request and reply.
//
// schema/ holds the copy of smidja-extensions' schema/explorer-1.json and
// SOURCE, the commit it came from; testdata/ the examples and the use cases.
// Both are copied by cmd/extsync (wails3 task ext:sync), never edited here.
package extensions
