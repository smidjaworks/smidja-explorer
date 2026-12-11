# 0076: The marketplace's sources

Status: Proposed (2026-12-10). The Go side is built (stage 10.1, 10.2 and the Go parts of 10.3 and 10.4 of [extensions-implementation.md](../design/extensions-implementation.md#stage-10-the-marketplace)); so are the screens (boards 206 to 211), but for the minimum level setting. The open questions are at the end.

## Context

Extensions come as a folder, a file or an address (ADR 0072). The owner decided on 2026-12-10 that the app also installs them from a marketplace, and that the marketplace has **two sources**:

- **The smidja marketplace**, the service in `smidja-marketplace`, hosted later at `https://market.smidja.app` (its Q1). It signs its documents with its own key and vouches for three levels: Signed, Verified publisher and Reviewed.
- **A static source**: the repository `smidjaworks/smidja-explorer-extensions`, published on GitHub Pages at `https://smidjaworks.github.io/smidja-explorer-extensions/`. It is one publisher's, built by the marketplace's own `mkt static` (the marketplace's decision 0007) and signed by that publisher's own key.

The owner accepted the marketplace's Q1 to Q6 (its `docs/plan.md`). The formats are its `docs/formats.md` §2 to §5. Its `internal/index` (`VerifyCatalog`, `VerifyIndex`, `Expect.MaxLevel`) is the reference reader.

## Decision

### Two built-in sources, each with its own pinned key

- **The app carries a list of sources** in `internal/extensions/market/sources.json`, embedded. Each source has an ID, a name, a kind (`marketplace` or `static`), a base URL and its public key.
- **A source is verified by its own key, and by no other.** A document names no signer's role; which key verifies it is what says whose it is. A new key for a source ships in a release of the app.
- **A source without a key cannot be reached.** It shows "no key yet". Until the marketplace is hosted it is listed as not open yet, with an empty key and the reason `not_open`. The static source's key is its publisher's public key (made with `rl extension keygen`, the same key that signs the packages), pinned in `sources.json` and in the source's `market/publisher.pub`.

### Static and marketplace

- **The same reader for both.** The app fetches `<base>/v1/products/explorer/catalog.json` and its `.sig`, then the index of extensions the catalogue lists and its `.sig`. It never asks `/v1/products`.
- **A static source claims at most Signed.** Its index is read with `Expect.MaxLevel = signed`. A version above that, a level the app does not know, or a publisher with identities refuses the whole index, as a bad document is refused. It is not quietly lowered.
- **Every URL is resolved against the URL of the document it is in** (RFC 3986). The marketplace's URLs are absolute; a static source's may be host-relative.
- **Bytes, not types.** No route's `Content-Type` is read: GitHub Pages serves some of them as `application/octet-stream`.
- **Each source keeps its own last serials** (catalogue and index), in the setting `extensionsMarketSerials`. A document with a lower serial than the one kept is refused as a rollback.
- **Every check `formats.md` §4 asks is made**: the signature by the pinned key, the format (a format the app does not know says the app needs updating), the product, the expiry, the serial, and the index's SHA-256 against the catalogue.
- **The code is ported, not rewritten.** `internal/extensions/market` ports the marketplace's checks and gives each refusal a code the UI words. Its golden documents are a static source written by the marketplace's own `mkt static` (`testdata/mirror`; `wails3 task ext:market-sync`, `testdata/SOURCE`).

### Installing, updating and revoking

- **An install is a file's install.** The package is downloaded, and its size and SHA-256 are checked against the index. It must be signed by the key the index lists for that version, and be the item named (`<publisher>.<id>`). It is written to a scratch file (`reflib-market-*.smidja-extension`), and then it gets the same package check and review as a file (`ReviewFile`). Install adds it off, as `AddFile` does, or updates it, as `Update` does: the version before is kept for Go back.
- **An installed extension records its source** (the column `market_source` of `extensions`). It is updated only from that source. A Review from another source is refused, and so is one for an extension added from a file.
- **A new key of the same publisher** (the marketplace's Q3): when the source lists the update's version as signed by a key other than the one remembered, the update is accepted. The review says "Signed by a new key of <publisher>" (`ExtensionReview.NewKeyOf`), and the new key is remembered.
- **A source's revoked lists apply only to its own extensions.** A revoked version, or a version signed by a revoked key, switches the extension off with the source's reason (`Extension.Off = revoked`, `Extension.Revoked`). It stays off while that version or key is in use. Switch on is refused; Remove, Go back or an update are offered. The marks are kept in the setting `extensionsMarketRevoked`.

### Privacy

- **Off until switched on.** One switch, `extensionsMarketOn`, off by default, governs every source; each source can also be switched off on its own.
- **Reached only when Browse opens (Refresh) or updates are checked (Updates).** There is no request in the background and none at the start.
- **The requests name nothing of the library or of what is installed.** They fetch the same documents for everyone; updates and revocations are worked out on this computer. Updates asks only the sources the installed extensions came from. The client is the app's client of the internet (`fetch.ExternalClient`, the system's proxy), with a user agent that names no one.
- **Every request is in Privacy › Sent and names its source** (`SentRequest.Source`; `market_catalogue`, `market_index`, `market_signature`, `market_package`).
- **Sizes are capped.** A catalogue is at most 1 MiB, an index 32 MiB, a signature 4 KiB, and a package its index's size, never past the package limit of 256 MiB.

### Sources the owner adds

- **The owner may add a source** (recommended, and built): a base URL and a public key, the key confirmed by its fingerprint. `CheckSource` shows the fingerprint, and the owner compares it with the one its publisher gives.
- **An owner's source is always read as static**, so it claims Signed at most: a source the owner adds cannot raise its own extensions to Reviewed.
- **Its address is https**, or http only on this computer, for a local marketplace (10.5).
- **Removing a source** keeps the extensions from it. They get no more updates, and its revocations no longer reach them.

## Consequences

- One reader for both sources, and for any static mirror anyone hosts.
- A static source never shows Verified publisher or Reviewed. Its publisher earns those through the marketplace.
- The same item may be listed by two sources. Browse lists it once per source, the marketplace's first; an installed one follows its own source.
- A static source whose scheduled rebuild stops is refused once it expires, as it should be.
- The scratch files are removed after Install or Cancel, and at the next start if the app ended first.

## Open questions

1. **The static source's key**: made 2026-12-11 and pinned in `sources.json`. The source can be read once it is published to GitHub Pages (`task publish`, `task pages`, then the push).
2. **The marketplace's key**: made when it is hosted (its phase 5); then `closed` is dropped from `sources.json`.
3. **A check for updates on a schedule** (once a day while the switch is on, as the app's own updates) or only when the owner asks. Built: only when asked.
4. **The minimum level setting** of stage 10.4 (install only from Reviewed, say): not built; it waits for the boards.
5. **Whether an owner's source may be a marketplace** (levels above Signed), which needs a key the owner trusts to vouch for reviews. Recommended: no.
