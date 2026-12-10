// Package extensions is the extensions as the app holds them (ADR 0072,
// docs/design/extensions.md §4, §13, §14; step 2.1): Extensions over the
// base, with the stores it uses, the registry of the extensions the owner
// added, their handshakes, on and off, and the call log; ExtensionService,
// Settings › Extensions as the UI calls it. It imports no other feature;
// the assembly (internal/app/extensionsuse.go) hands it the call log and the
// sources read again.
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
//   - conformance.go: Test, the conformance checks against the tool, and
//     Reach, the handshake now (Try again).
//   - refusals.go: the UI's errors of the extensions.
//   - service.go: ExtensionService and the DTOs.
package extensions

import "reflib/internal/applog"

var logger = applog.For("extensions")
