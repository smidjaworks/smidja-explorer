// Package extensionmarket is the marketplace's sources as the app holds
// them (ADR 0076, docs/design/extensions.md): Market over the base, with
// the extensions' rows and the settings, and ExtensionMarketService, the
// sources, Discover, an item's page, installing and the updates as the UI
// calls them. What a source signs is read and checked by
// internal/extensions/market, and fetched by its reach. The extensions
// themselves are the feature extensions': this one imports no other, and
// the assembly (internal/app/extensionmarketuse.go) hands each the other's
// calls. The tests of the two together are the assembly's.
//
// Files:
//   - market.go: Market, and Registry, what it asks of the registry; the
//     sources in this run (ADR 0076, stage
//     10): the switch for reaching them (off by default), the sources'
//     settings, the serials kept per source, Use (the client of
//     internal/extensions/market/reach, every request in Sent with its
//     source's name).
//   - sources.go: State, SwitchMarket, SwitchSource,
//     CheckSource, AddSource (the owner's, static, the key's fingerprint
//     confirmed), RenameSource, RemoveSource, and reachable.
//   - read.go: Refresh, a source's catalogue and index read and
//     verified, its revoked lists applied.
//   - revoked.go: a source's revocation of an extension however it
//     was installed (a version everywhere, a key of the extensions it
//     gave or lists, of everything for the smidja marketplace): a mark
//     kept for each source, then the extension switched off; RevokedBy,
//     the one question an add, an update, Go back and the switch ask.
//   - offered.go: the version offered against what is installed, the one
//     answer Browse, a page, Review and Updates go by, and an ID another
//     publisher's extension stands under.
//   - browse.go: Browse and Item, from the reads of this run: each
//     version's level against the least, its release notes and checks,
//     and the versions revoked.
//   - readme.go: Readme, a version's README read apart, checked
//     against the index and kept for the run.
//   - icon.go: Icon, an item's own picture, asked for as it is drawn,
//     checked and kept for the run.
//   - install.go: Review (the package downloaded, checked against
//     the index, written to a scratch file, then the registry's review of a file),
//     Install (the registry's add or update, the source and level recorded) and
//     Cancel.
//   - download.go: a download's bytes told to the UI as they come
//     (api.EvMarketDownload) and its stop by Cancel.
//   - updates.go: Updates, each extension's update from its
//     own source: offered, or waiting for a newer app or below the least
//     level; what changes (permissions asked anew, a new key, the release
//     notes of each version since the installed one).
//   - takeover.go: TakeOver, the updates of one installed from a
//     file or another source got from a source that lists it signed by
//     the same key, after the owner confirms (board 208).
//   - daily.go: the daily check of updates (off by default; only
//     while the marketplace is on), told with what was not told before,
//     kept across runs (api.EvMarketChecked).
//   - service.go: ExtensionMarketService.
package extensionmarket

import "reflib/internal/applog"

var logger = applog.For("extensions")
