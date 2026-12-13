// Package exttest is test support for the extensions (ADR 0072): a fake
// extension, an http.Handler served on loopback, that answers the
// handshake and every hook point of profile 1 as a well-behaved tool does
// (generated answers valid against the schema, invalid for a request the
// schema refuses, unsupported for a hook point it does not serve, 401 for
// a wrong key, 204 to events), records every request, and is scripted per
// hook point to break a rule: another reply or status, progress lines, a
// delay, a dropped connection, a body that never ends, a reply that
// differs on every call; SetView answers one place's view with a view
// given. The conformance check (internal/extensions/conform)
// is tested against it; cmd/extfake serves it as a program for live checks.
// Only _test files and cmd/extfake import it (depguard test-support).
//
// Files:
//   - fake.go: Fake, New, its settings and Serve (its connections' states
//     logged to the test); the requests recorded.
//   - handle.go: the handler: the handshake, a hook call, the scripts.
//   - answers.go: the default manifest (Manifest, DefaultKey), the
//     default replies, and OK and Failure, a reply to write as JSON.
package exttest
