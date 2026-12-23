// Package call is the extensions' client (ADR 0072, docs/design/extensions.md
// §5): the app's side of the wire protocol, over HTTP to a tool on this
// computer. Every request goes through internal/loopback's client (the
// address resolved and checked to be loopback at every call, no proxy, no
// redirect), carries the envelope and the headers, and every reply is
// checked against the explorer profile's schema before it is used. The
// caller's key is sent, never logged and never put in an error.
//
// Files:
//   - client.go: Options, Client and New (the address checked, the
//     connections kept only for a literal loopback address, CloseIdle for
//     a client used once), the requests and their headers, one exchange
//     read within its limits.
//   - hooks.go: the hook points' table (their names, the handshake's and
//     the events' are internal/extensions'): the reply's definition, the time and the
//     reply's limit of each; the request's limit.
//   - handshake.go: Handshake, GET /extension, in up to three tries on
//     connections of their own: the manifest or the tool's error, the
//     versions both serve.
//   - do.go: Call, Do (a hook call, retried with the same call ID when it
//     runs in the background, while what it holds may still be sent), Raw (a body sent as it is, for the
//     conformance check), Envelope and NewID.
//   - read.go: a reply read: a JSON body or an ndjson stream of progress
//     lines then the reply, the progress passed on at most every 250 ms.
//   - failure.go: Failure and its Kind, a failed call classified.
package call
