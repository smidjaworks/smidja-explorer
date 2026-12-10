// Package serve holds the model servers (ADR 0059 §2, ADR 0071):
// LlamaServer, run by the app, and OwnServer, the owner's; the runners on
// them (ServerCaptioner, ServerEmbedder, ServerResolver, ServerMatcher); the
// OpenAI-style calls; and HoldServer, the governor's hold. Its client
// (loopback.go) is internal/loopback's, which dials only this computer. It
// imports the root of internal/models and never fetch.
package serve

import "reflib/internal/applog"

var logger = applog.For("servers")
