// Package extensions is the extensions as the app holds them (ADR 0072,
// docs/design/extensions.md §4, §13, §14; steps 2.1, 2.2, 2.3, 2.6, 3.1,
// 3.2, 3.3, 3.4, 4.6, 4.7 and 6.1 to 6.3): Extensions
// over the base, with the stores it uses, the registry of the extensions
// the owner added, their handshakes, on and off, the call log, and the
// tools the app starts; ExtensionService,
// Settings › Extensions as the UI calls it, and the marketplace's sources
// (ExtensionMarketService, ADR 0076). It imports no other feature;
// the assembly (internal/app/extensionsuse.go) hands it the call log, the
// tools' output files and the sources read again.
//
// Files:
//   - extensions.go: Extensions and its settings, the stores it takes, what
//     it holds in memory of each extension, the one clock, and the event
//     extensions.changed.
//   - manifest.go: the manifest the app goes by (the served, else the
//     agreed) and the agreed one read from the row.
//   - add.go: AddFolder, AddPackage and AddAddress: the manifest read and
//     checked (internal/extensions), the row written, the key made; one
//     install at a time with Update, GoBack, Agree and Remove; a market
//     source and its level are in the row added.
//   - dropped.go: Add without typing a path (boards 189, 205): Dragged,
//     whether what is dragged over the window or dropped on it is one
//     .smidja-extension or one extension's folder; ChooseAddFile and
//     ChooseAddFolder, the system's dialogs beside Add's field.
//   - folder.go: an extension's folder read through contracts.Files (the
//     owner's), its manifest, texts and hashes.
//   - extensionfiles.go: a package unpacked into the data folder's
//     extensions\<id>\<version>\, every path checked, the manifest
//     last so a part is told from a version, the versions kept listed, and removed again.
//   - versions.go: a package of an installed ID reviewed as an update
//     (step 2.6, board 192), the key first installed with required, the
//     update held until Update or Forget, the previous version kept for
//     GoBack.
//   - versionservice.go: the service's calls of the versions.
//   - handshake.go: the handshake on add, on Reach, at the start and every
//     ten minutes (the job), and the comparison of smidja-extensions'
//     core/protocol.md §4: another id refused, a new version kept, a hook
//     point gone dropped, more permissions asked not granted, a changed
//     manifest file off until agreed.
//   - health.go: a call made and logged (Do), a dropped call told apart
//     from its tool's exit, the failures counted and the switch-off after
//     three within a minute.
//   - underway.go: the hook calls under way by their IDs, and CallOf, the
//     extension whose call smidja names with SMIDJA_CALL (step 2.4).
//   - calllog.go: Call, a line of logs\extensions.jsonl, and CallLog; an extension's latest call but the handshakes, for Installed's line (board 224).
//   - lifecycle.go: turnOff, the one way an extension goes off (its row,
//     then its commands, tool and views), and holdTool, which keeps its
//     tool from starting while its version is swapped or it is removed.
//   - switches.go: on and off, the switch for all, Grant (the page), Scope, Remove.
//   - reviewnow.go: the review: ReviewNow, the extension as it is now (a
//     changed folder's manifest, the command it would start with), and
//     Agree, which agrees to exactly that, refused when it changed since.
//   - agreedrow.go: what Agree agreed to written onto the row (only its
//     columns: SetExtensionAgreed), and the manifest's columns of a row.
//   - tools.go: Tools, the tools with run started when a call needs them
//     (contracts.Programs.StartInJob, a free loopback port, SMIDJA_PORT and
//     SMIDJA_KEY, ready when the handshake answers within 15 s), stopped
//     when idle, switched off, removed or when the app quits (docker's
//     container by its stops; in the background, the quit waiting for all),
//     three exits a minute switching it off, one only per crash.
//   - dockerpull.go: a docker tool's image inspected, and pulled on a
//     line of the Queue of its own, before its first start.
//   - commands.go: Commands, the commands the owner may run now (the
//     menus' feed), and the checks before a run.
//   - commandrun.go: RunCommand and CancelCommand: the files given (Give,
//     FolderFiles, handed in by the assembly), a folder in batches of the
//     command's max, one line of the Queue with the tool's progress, the
//     event extensions.ran (a last call's view kept for its dialog).
//   - replies.go: replyWriter, what the replies of a command's run or an
//     action's press write (step 3.2): their tags, in one step of undo, a
//     declared tag made on first use, each write checked against the
//     grant; claims as results of the hook point that answered.
//   - access.go: what an extension may be given and may write now: a run's
//     grant and folders read again before each call and each reply's
//     writes, MayGive and HeldBack, handed in by the assembly.
//   - dialogs.go: a command's dialog (step 4.6): the last reply's view
//     checked (internal/extensions/blocks) and kept, at most one a command
//     and maxDialogs in all (places shown counted), each at most
//     maxDialogView (the protocol's most); an extension's forgotten when
//     it is removed, switched off or given other folders, none kept once
//     the app quits; Dialog and CloseDialog; RefsIn and FolderIn, handed
//     in by the assembly.
//   - chooser.go: the chooser of a view's folder and file fields (board
//     205): ChooseIn and ChooserList check the field against the view kept
//     and ask the rows of ChooserRows, handed in by the assembly, with the
//     extension's folders now.
//   - places.go: a place shown (step 4.7): ShowPlace asks view for a part
//     of the viewer (its file given as the grant allows; a file held back
//     or outside the scope not), a tool tab or the settings, keeps the
//     view as a dialog's, one a place, and drops an ask a later one
//     replaced; an action's run of source.find on the viewer's file.
//   - act.go: Act, a press in a dialog or a place sent as an action with
//     the place's files and the view's state, one at a time a dialog,
//     under the caller's context and the dialog's; its reply's writes
//     made as a command's are, then its run, view, patch or close taken.
//   - pictures.go: an image block's bytes (step 5.1): the view handed to
//     the UI names /ext/<id>/image/<token> in place of them, Picture
//     answers it from the view kept (an Answer, plain data that
//     internal/app writes); and the point of a press on a
//     clickable image, sent only for that image and inside it.
//   - canvas.go: an extension's own component (step 6.1): where each
//     canvas of a kept view is served from (placeCanvases; an inline
//     one's html kept by a token, gone with the view), and Canvas,
//     the route's answers: a component's entry and files from the
//     extension's folder, only while a kept view shows it, every answer
//     with the policy of internal/extensions/canvas.
//   - bridge.go: the bridge (steps 6.2 and 6.3): Bridge, an operation
//     checked against the grant at the call, logged as bridge.<op>, a
//     file given as the tool would be, a write made as an action's are;
//     CanvasCall, the extension's own tool's canvas.call with the
//     place's files, for a component the view shows or an inline one;
//     CanvasOpens; at most eight calls of a place at once, ended with
//     the place.
//   - checks.go: Go's own checks of a press's values (required, a
//     field's limits and pattern, the library's tags, a folder or a file in
//     the folders the row names now), only the values checked sent.
//   - sourcefind.go: Find source online, a command whose hook is
//     source.find: one file a call, a file held back not sent, what was
//     given recorded in Sent (sent.go), the answer kept, the sources read
//     again.
//   - found.go: the Source part's Found by chip (board 196): AskAgain,
//     source.find for one file through Find source online's path, and
//     ForgetFound, the extension's results and evidence of one file
//     dropped and its sources read again.
//   - background.go: the background lines of source.find (step 3.4), off
//     by default and switched on per extension (SetBackground, the setting
//     extensionsBackground), started and stopped by a manager as the
//     extensions change, woken when sources were read (WakeFinders), held
//     by the pause and the light hold.
//   - backgroundline.go: one line: the files due (those never answered by
//     the extension, whatever its version), one a call paced by perMinute,
//     the waits after rate_limited, unavailable and a tool not reachable,
//     the answers kept and the sources read again.
//   - sent.go: the Sent rows, what a call of source.find or of a command
//     gave of each file, written when its request went out.
//   - claims.go: the claims checked, kept in extension_results and written
//     as the extension's evidence; Extra and SourceVersions, what the
//     sources' pass reads of them.
//   - consent.go: the command agreed to (runtime.Shown) kept with the
//     program's hash, checked before a start and a switch on.
//   - marker.go: the crash marker, extensions-calling.json, naming the
//     hook calls under way, written by one writer in the background (tried
//     again on a failure, empty at the quit) and read at the start (the
//     notice crashed).
//   - conformance.go: Test, the conformance checks against the tool, and
//     Reach, the handshake now (Try again).
//   - refusals.go: the UI's errors of the extensions.
//   - events.go: the six events (step 3.3; their names are
//     internal/extensions'): Change, Tell and Listening,
//     the extensions that listen (on, asked, granted events.files or
//     events.tags) built again when the extensions change, the scope, who
//     made a change (by) and the loop guard; a file is named by its library
//     path (c.LibraryPath), its path on disk deciding the scope only;
//     FromCLI marks smidja's commands.
//   - eventheld.go: what the events leave out: files the never-send rules
//     hold back and the tags they name.
//   - eventhub.go: one extension's batches, sent through Do at most every
//     2 s (longer after failures in a row, up to a minute), one at a time
//     with seq, folded into resets past 2,000 or after a batch dropped,
//     held by the pause, dropped when a call is refused before it is sent
//     and at a quit.
//   - eventlib.go, eventtags.go: Watched, the library as the events see
//     it: the writes of the files and the tags told after they commit.
//   - service.go: ExtensionService and the DTOs.
//   - market.go: the marketplace's sources in this run (ADR 0076, stage
//     10): the switch for reaching them (off by default), the sources'
//     settings, the serials kept per source, UseMarket (the client of
//     internal/extensions/market/reach, every request in Sent with its
//     source's name).
//   - marketsources.go: MarketState, SwitchMarket, SwitchSource,
//     CheckSource, AddSource (the owner's, static, the key's fingerprint
//     confirmed), RenameSource, RemoveSource, and reachable.
//   - marketread.go: Refresh, a source's catalogue and index read and
//     verified, its revoked lists applied.
//   - marketrevoked.go: a source's revocation of an extension however it
//     was installed (a version everywhere, a key of the extensions it
//     gave or lists, of everything for the smidja marketplace): a mark
//     kept for each source, then the extension switched off; revokedBy,
//     the one question an add, an update, Go back and the switch ask.
//   - marketlevels.go: the least level to install (board 211, 2;
//     SetMinLevel), each version's and installed extension's level, and
//     the refusal of an install or update below it, from a source or a
//     file.
//   - marketbrowse.go: Browse and Item, from the reads of this run: each
//     version's level against the least, its release notes and checks,
//     and the versions revoked.
//   - marketreadme.go: Readme, a version's README read apart, checked
//     against the index and kept for the run.
//   - marketinstall.go: Review (the package downloaded, checked against
//     the index, written to a scratch file, then ReviewFile's review),
//     Install (AddPackage or Update, the source and level recorded) and
//     Cancel.
//   - marketdownload.go: a download's bytes told to the UI as they come
//     (api.EvMarketDownload) and its stop by Cancel.
//   - marketupdates.go: MarketUpdates, each extension's update from its
//     own source: offered, or waiting for a newer app or below the least
//     level; what changes (permissions asked anew, a new key, the release
//     notes of each version since the installed one).
//   - markettakeover.go: TakeOver, the updates of one installed from a
//     file or another source got from a source that lists it signed by
//     the same key, after the owner confirms (board 208).
//   - marketdaily.go: the daily check of updates (off by default; only
//     while the marketplace is on), told with what is new
//     (api.EvMarketChecked).
//   - marketservice.go: ExtensionMarketService.
package extensions

import "reflib/internal/applog"

var logger = applog.For("extensions")
