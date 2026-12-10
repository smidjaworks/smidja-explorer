// Package extensions is the extensions as the app holds them (ADR 0072,
// docs/design/extensions.md §4, §13, §14; steps 2.1, 2.2 and 3.3): Extensions
// over the base, with the stores it uses, the registry of the extensions
// the owner added, their handshakes, on and off, the call log, and the
// tools the app starts; ExtensionService,
// Settings › Extensions as the UI calls it. It imports no other feature;
// the assembly (internal/app/extensionsuse.go) hands it the call log, the
// tools' output files and the sources read again.
//
// Files:
//   - extensions.go: Extensions, Config, the stores it takes, what it holds
//     in memory of each extension, and the event extensions.changed.
//   - add.go: AddFolder, AddPackage and AddAddress: the manifest read and
//     checked (internal/extensions), the row written, the key made.
//   - folder.go: an extension's folder read through contracts.Files (the
//     owner's), its manifest, texts and hashes.
//   - extensionfiles.go: an archive unpacked into the data folder's
//     extensions\<id>\, every path checked, and removed again.
//   - handshake.go: the handshake on add, on Reach, at the start and every
//     ten minutes (the job), and the comparison of smidja-extensions'
//     core/protocol.md §4: another id refused, a new version kept, a hook
//     point gone dropped, more permissions asked not granted, a changed
//     manifest file off until agreed.
//   - health.go: a call made and logged (Do), the failures counted and the
//     switch-off after three within a minute.
//   - underway.go: the hook calls under way by their IDs, and CallOf, the
//     extension whose call rl names with SMIDJA_CALL (step 2.4).
//   - calllog.go: Call, a line of logs\extensions.jsonl, and CallLog.
//   - switches.go: on and off, the switch for all, Grant, Scope, Remove.
//   - tools.go: Tools, the tools with run started when a call needs them
//     (contracts.Programs.StartInJob, a free loopback port, SMIDJA_PORT and
//     SMIDJA_KEY, ready when the handshake answers within 15 s), stopped
//     when idle, switched off, removed or when the app quits (docker's
//     container by its stops), three exits a minute switching it off.
//   - consent.go: the command agreed to (runtime.Shown) kept with the
//     program's hash, checked before a start and a switch on; CheckRun.
//   - marker.go: the crash marker, extensions-calling.json, written while
//     a hook call runs and read at the start (the notice crashed).
//   - conformance.go: Test, the conformance checks against the tool, and
//     Reach, the handshake now (Try again).
//   - refusals.go: the UI's errors of the extensions.
//   - events.go: the six events (step 3.3): Change, Tell and Listening,
//     the extensions that listen (on, asked, granted events.files or
//     events.tags) built again when the extensions change, the scope, who
//     made a change (by) and the loop guard; FromRL marks rl's commands.
//   - eventhub.go: one extension's batches, sent through Do at most every
//     2 s, one at a time with seq, folded into resets past 2,000 or after
//     a batch dropped, held by the pause, dropped at a quit.
//   - eventlib.go, eventtags.go: Watched, the library as the events see
//     it: the writes of the files and the tags told after they commit.
//   - service.go: ExtensionService and the DTOs.
package extensions

import "reflib/internal/applog"

var logger = applog.For("extensions")
