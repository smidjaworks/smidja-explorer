// Package conform is the conformance check of an extension against this
// app (smidja-extensions, docs/core/hooks.md §9): Check calls a running
// tool as the app would, with generated data only, and reports each check
// by name. smidja extension check (step 2.4) runs it, and the tests run it
// against internal/extensions/exttest's fake. It never writes: a reply's
// writes are only read.
//
// Files:
//   - check.go: Check, Options, Result and the names of the checks; the
//     handshake, each hook point, and every view returned drawn whole
//     (internal/extensions/blocks).
//   - press.go: files.command, every command with its scope's request;
//     action with no place, pressed in the view a command returned.
//   - rules.go: the rules every tool keeps: a bad request answered
//     invalid, an unknown hook point unsupported, a wrong key told from
//     the right one, a retry answered the same, the events answered 204.
//   - data.go: the generated requests, one per hook point, built from the
//     manifest (its commands by scope, place and component).
package conform
