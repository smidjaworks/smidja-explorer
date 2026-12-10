package serve

import (
	"net"
	"net/http"
	"time"

	"reflib/internal/loopback"
)

// The client of a model server on this computer (ADR 0059 §2), from
// internal/loopback: dialling only a loopback address, never through a
// proxy, with a limit on each request, never redirected to another host;
// and the most of an answer that is read.

// The most a server's body is read of: an answer of the OpenAI-style API,
// and a body only probed and dropped (a health check's).
const (
	maxAnswer = 16 << 20
	maxProbe  = 64 << 10
)

// healthLimit is the longest a model server's health or list of models
// may take to answer.
const healthLimit = 10 * time.Second

// loopbackClient is the client of a model server on this computer, each
// request ended after limit: loopback.Client, following a redirect only to
// the host first asked (loopback.SameHost).
func loopbackClient(limit time.Duration) *http.Client {
	hc := loopback.Client(limit, net.DefaultResolver)
	hc.CheckRedirect = loopback.SameHost
	return hc
}

// ServerClient is the client of a model server the owner names, each
// request ended after limit; as loopbackClient.
func ServerClient(limit time.Duration) *http.Client { return loopbackClient(limit) }
