# 0076: The marketplace's sources

Status: Accepted (the owner decided on the two sources on 2026-12-10 and chose the screens' design, boards 206 to 211 and 223 to 227, on 2026-12-11). What is left to do is in [stage 10](../design/extensions-implementation.md#stage-10-the-marketplace); one question is open at the end.

Diagram: [from a source to an installed extension](../diagrams/marketplace.svg).

## Context

Extensions come as a folder, a file or an address (ADR 0072). The owner decided on 2026-12-10 that the app also installs them from a marketplace, and that the marketplace has **two sources**:

- **The smidja marketplace**, the service of the sister repository `smidja-marketplace` (`../smidja-marketplace`), hosted later at `https://market.smidja.app` (its Q1). It signs its documents with its own key and vouches for three levels: Signed, Verified publisher and Reviewed.
- **A static source**: the repository `smidjaworks/smidja-explorer-extensions`, published on GitHub Pages at `https://smidjaworks.github.io/smidja-explorer-extensions/`. It is one publisher's, built by the marketplace's own `marketplace static` (smidja-marketplace's `docs/decisions/0007-static-sources.md`) and signed by that publisher's own key.

The owner accepted the marketplace's Q1 to Q6 (smidja-marketplace's `docs/plan.md`). The formats are smidja-marketplace's `docs/formats.md` §2 to §5, and its `internal/index` (`VerifyCatalog`, `VerifyIndex`, `Expect.MaxLevel`) is the reference reader.

## Decision

### Two built-in sources, each with its own pinned key

- **The app carries a list of sources** in `internal/extensions/market/sources.json`, embedded. Each source has an ID, a name, a kind (`marketplace` or `static`), a base URL and its public key.
- **A source is verified by its own key, and by no other.** A document names no signer's role; which key verifies it is what says whose it is. A new key for a source ships in a release of the app.
- **A source without a key cannot be reached.** It shows "no key yet". Until the marketplace is hosted it is listed as not open yet, with an empty key and the reason `not_open` (`closed` in `sources.json`); its key is pinned, and `closed` dropped, when it is hosted. The static source's key is its publisher's public key (made with `smidja extension keygen`, the same key that signs the packages), pinned in `sources.json` and in the source's `market/publisher.pub`.

### Static and marketplace

- **The same reader for both.** The app fetches `<base>/v1/products/explorer/catalog.json` and its `.sig`, then the index of extensions the catalogue lists and its `.sig`. It never asks `/v1/products`.
- **A static source claims at most Signed.** Its index is read with `Expect.MaxLevel = signed`. A version above that, a level the app does not know, or a publisher with identities refuses the whole index, as a bad document is refused. It is not quietly lowered.
- **Every URL is resolved against the URL of the document it is in** (RFC 3986). The marketplace's URLs are absolute; a static source's may be host-relative.
- **Bytes, not types.** No route's `Content-Type` is read: GitHub Pages serves some of them as `application/octet-stream`.
- **Each source keeps its own last serials** (catalogue and index), in the setting `extensionsMarketSerials`. A document with a lower serial than the one kept is refused as a rollback.
- **Every check smidja-marketplace's `formats.md` §4 asks is made**: the signature by the pinned key, the format, read before the rest (a format the app does not know says the app needs updating, whatever else the document holds), the product, the expiry, the serial, and the index's SHA-256 against the catalogue.
- **The sources are a feature of their own**, `internal/app/feature/extensionmarket`, apart from the registry of the extensions (`feature/extensions`), as [0069](0069-internal-app-divided-by-feature.md) asks: it says what a source lists, and the registry reviews, adds, updates and switches, a package from a source the same way as a file. Neither imports the other; the assembly hands each the other's calls (`internal/app/extensionmarketuse.go`). What holds for a file too, the least level to install and the refusal of what is revoked, is the registry's.
- **The code is ported, not rewritten.** `internal/extensions/market` ports the marketplace's checks and gives each refusal a code the UI words. Its golden documents are a static source written by the marketplace's own `marketplace static` (`testdata/mirror`; `wails3 task ext:market-sync`, `testdata/SOURCE`).

### Installing, updating and revoking

- **An expired index installs nothing.** An index read earlier in the run and past its expiry since is read again before a review, and refused when that fails; what it listed stays shown.
- **An install is a file's install.** The package is downloaded, and its size and SHA-256 are checked against the index. It must be signed by the key the index lists for that version, and be the item named (`<publisher>.<id>`). It is written to a scratch file (`reflib-market-*.smidja-extension`), and then it gets the same package check and review as a file (`ReviewFile`). Install adds it off, as `AddFile` does, or updates it, as `Update` does: the version before is kept for Go back.
- **An installed extension records its source** (the column `market_source` of `extensions`). It is updated only from that source. A Review from another source is refused, and so is one for an extension added from a file. Whether a listed version is an update of it is decided in Go alone (`offered.go`; `MarketItem.Update`: the same source, a later version, signed by a key that may update it), so a card, the page, Review and Updates agree: of an extension installed from the source, the version offered is chosen among those such a key signed, and a source listing only an older version, or only another key's, offers no update.
- **An ID belongs to the publisher installed under it.** Two publishers may each list an extension of the same short ID, and only one can be installed. An item whose ID another publisher's extension has (or one that names no publisher) is not offered: its card and page say "Its ID is in use" and by which (`MarketItem.TakenBy`), and Review refuses it before the download (`extension_publisher`). The same holds for every update, from a source or a file and whatever key signed it: a package of another publisher than the installed one names is refused, and a new key is vouched for only for the same publisher. An installed one that names no publisher takes an update that names one when its key is the one remembered, or none was. The way on is Remove, then install.
- **A source may take over the updates of one installed from elsewhere** (a file, a folder, an address or another source), only when the installed copy is signed and the source lists a version of the same item signed by the same key (`MarketItem.TakeOver`). The item's page offers it, and the owner confirms first ("Get updates for <name> from <source>?", naming the source, its address and that the key is the same); never on its own. `TakeOver` checks it again, refused otherwise (`market_take_over`), and records the source, marked as taken over (`Extension.TakenOver`), and the level it lists for the installed version; its updates then come from there as for one installed from it, but never signed by another key (below). Another key is not offered: the page says it is updated only from where it came.
- **A new key of the same publisher** (the marketplace's Q3): when the smidja marketplace (not a source of that kind the owner added) lists the update's version as signed by a key other than the one remembered, the update is accepted. No other source vouches for a new key, and no source does for an extension whose updates it took over: a source that copied a publisher's signed package to take over its updates could otherwise switch it to a key of its own. Their update signed by another key is not offered, and is refused before its download as signed by someone else (`extension_signer`). The review says "Signed by a new key of <publisher>" (`ExtensionReview.NewKeyOf`), and the new key is remembered.
- **The download shows its bytes and can be cancelled.** Go tells the bytes so far (`extensions.market.download`, at most every 150 ms); Cancel stops the request (`ExtensionMarketAPI.Cancel`, refusal `market_canceled`, which the UI says nothing of). The bytes are held in memory until all came and were checked, so a cancelled download leaves no file. One package is downloaded at a time: meanwhile Install, Update and Review of the others are off and say why (board 210).
- **A revocation reaches an installed extension however it was installed** (board 211, rule 6). A revoked version applies to the extension of that name and version from any source or a file; a revoked key applies to the extensions of the source that listed it, to those it lists, and, for the smidja marketplace, to every extension signed by it. A static source cannot revoke a key for items it never listed. The extension is switched off with the source's reason and name (`Extension.Off = revoked`, `Extension.Revoked`, `RevokedBy`, `RevokedKey` when the key was revoked). It stays off while that version or key is in use. Switch on is refused; Remove, Go back or an update are offered. The marks are kept in the setting `extensionsMarketRevoked`, one for each source that revoked it (one source's never replaces another's), with whether the extension was on before; they are written before anything is switched off, so one whose switch-off failed is switched off at the next read. **One question is asked everywhere** (`revokedBy`): the marks, then the lists of the sources read in this run. A version it names is not reviewed, added, updated to, gone back to or switched on; marks that cannot be read refuse too. A source the owner removes takes its marks along: an extension it switched off that was on is switched on again (through the switch's own checks), and one the owner had switched off stays off. A revoked version is listed in Versions from the revoked list, with its reason and date, and cannot be installed.
- **The least level to install** (`extensionsMinLevel`: any, the default, signed, verified-publisher or reviewed; Settings › Extensions). Below it, Install, an update and a file's Add are refused (`market_below_level`); the page says why with the setting a press away, and Updates says "Update not offered". An installed extension's level is stored (`extensions.market_level`, the level its source listed it at, or Signed or Unsigned by its signature for a file); one below the least level keeps running, marked "Below your least level".
- **Updates say what waits and what changes.** An update that needs a newer smidja explorer is listed as waiting for it, with the version it needs; one below the least level as not offered. What changes is worked out here: the permissions asked anew and a new key, and What changed opens the release notes of every version after the installed one up to the update, highest first. Review all downloads every update offered in turn and installs them after one confirmation; permissions given stay, a new one is left unticked.

### The README, the release notes and what was checked

- **The index carries them** (smidja-marketplace's `docs/decisions/0015-readme-release-notes-and-checks.md`, `format` still 1, every field optional). Per version: `readmeUrl`, `readmeSha256` and `readmeSize` (all three or none), `notes` (the version's section of its CHANGELOG.md, Markdown, at most 4 KiB), and `checks`, each an `id` and who ran it, `by` `source` or `publisher`. The index's check refuses a README's fields given in part or past 128 KiB, notes past 4 KiB or not UTF-8, a `by` it does not know, and `review` claimed by a publisher or on a version that is not Reviewed (`form`). A check id it does not know is kept, and the page passes over it.
- **The README is read apart, when the page opens** (`ExtensionMarketAPI.Readme`): one more request, in Privacy › Requests to the internet (`market_readme`), at most its listed size, checked against its SHA-256 and as UTF-8 (`check_failed` otherwise). It is kept for the run, so it is asked once. Until it comes, or when it fails, About shows the list's about line; a failure says so with Try again.
- **Someone else's Markdown is drawn as text** (`MarkdownText`, the app's release notes' subset, `releasenotes.ts`): headings, list items and paragraphs, bold and italic. A link shows its words, HTML is dropped, and nothing opens or loads. The README is shown under About, each version's notes under Versions (What changed), and Updates' notes in a dialog.
- **What was checked says who ran each check.** The source's own (the package, its signature and its manifest on every version; the review on a Reviewed one) say "Checked by <source>"; a publisher's (product-check, conformance, tests, stated in a static source's config) say "Its publisher says it ran this". A source that lists none says so.

### Privacy

- **Off until switched on.** One switch, `extensionsMarketOn`, off by default, governs every source; each source can also be switched off on its own.
- **Reached only when Discover opens (Refresh), updates are checked (Updates), or the daily check runs.** The daily check (`extensionsMarketDaily`, off by default, a switch in Settings › Extensions) reads the installed extensions' sources once a day while the marketplace is on, never sooner than two minutes after the start; it sends the same requests as Updates, each in Privacy › Requests to the internet, and tells the UI (`extensions.market.checked`), which toasts the updates new since the last check. The time of the last check is kept in `extensionsMarketDailyMs`.
- **The requests name nothing of the library or of what is installed.** They fetch the same documents for everyone; updates and revocations are worked out on this computer. Updates asks only the sources the installed extensions came from. The client is the app's client of the internet (`fetch.ExternalClient`, the system's proxy), with a user agent that names no one.
- **Every request is in Privacy › Requests to the internet and names its source** (`SentRequest.Source`; `market_catalogue`, `market_index`, `market_signature`, `market_package`, `market_readme`).
- **Sizes are capped.** A catalogue is at most 1 MiB, an index 32 MiB, a signature 4 KiB, a README its index's size (at most 128 KiB), and a package its index's size, never past the package limit of 256 MiB.

### Sources the owner adds

- **The owner may add a source**: a base URL and a public key, the key confirmed by its fingerprint. `CheckSource` shows the fingerprint, and the owner compares it with the one its publisher gives.
- **An owner's source is always read as static**, so it claims Signed at most: a source the owner adds cannot raise its own extensions to Reviewed.
- **Its address is https**, or http only on this computer, for a local marketplace (10.5).
- **Renaming a source** (Rename…, owner's sources only) changes only the name shown; an empty name is refused (`market_source_name`). The installed page says the source's name ("From <source>").
- **Removing a source** keeps the extensions from it. They get no more updates, and its revocations no longer reach them.

## Consequences

- One reader for both sources, and for any static mirror anyone hosts.
- A static source never shows Verified publisher or Reviewed. Its publisher earns those through the marketplace.
- The same item may be listed by two sources. Discover lists it once per source, the marketplace's first; an installed one follows its own source.
- A static source whose scheduled rebuild stops is refused once it expires, as it should be.
- The scratch files are removed after Install or Cancel, and at the next start if the app ended first.

## Open

- **Whether an owner's source may be a marketplace** (levels above Signed), which needs a key the owner trusts to vouch for reviews. Recommended: no.
