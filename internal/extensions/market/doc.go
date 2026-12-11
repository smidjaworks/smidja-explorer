// Package market is the extension marketplace as the app reads it (ADR
// 0076; smidja-marketplace's docs/formats.md §2 to §5, its decision 0007):
// the sources, the documents they sign, their verification and what an
// index means for the extensions installed. Bytes in, values out: it
// reaches nothing; reach, below it, fetches through the app's client of
// the internet.
//
// Files:
//   - documents.go: the catalogue and the index, ported from the
//     marketplace's index package (the types only), with a version's
//     README, release notes and checks (its decision 0015).
//   - verify.go: VerifyCatalog and VerifyIndex, ported from its
//     index/signed.go: the source's pinned key, the product, the format,
//     the expiry, the serial never lower than the last kept, the index's
//     SHA-256 against the catalogue, the form of each version's README,
//     notes and checks, and the level cap (Expect.MaxLevel); each refusal
//     with a code (Refusal). CheckReadme, a README's bytes against its
//     version.
//   - sign.go: Sign, the marketplace's signing of a document, for the
//     tests' sources.
//   - sources.go: Source, the built-in list (sources.json, embedded; a key
//     empty until its owner makes it), a source the owner adds (static,
//     its key confirmed by its fingerprint), the base checked and every
//     URL resolved against its document's (RFC 3986).
//   - plan.go: the version offered (requires against the app's version),
//     an update of one installed and the newer one that waits for a newer
//     app, and the revocations of a source's index: a version revoked of
//     however it was installed, a key revoked of what the source gave or
//     lists (of everything, the smidja marketplace's).
//
// testdata/mirror is a static source written by the marketplace's own
// `marketplace static` (testdata/SOURCE names its commit; wails3 task
// ext:market-sync, cmd/marketsync, writes it again): the golden documents
// the tests verify.
package market
