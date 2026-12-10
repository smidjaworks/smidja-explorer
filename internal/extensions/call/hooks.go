package call

import "time"

// The limits of the protocol (docs/design/extensions.md §5.5).
const (
	// MaxRequest is the most bytes a request's body may hold.
	MaxRequest = 16 << 20
	// SmallReply is the most bytes of a reply, of the handshake and of most
	// hook points.
	SmallReply = 256 << 10
	// LargeReply is the most bytes of a reply that may carry a view with an
	// image block or a canvas.
	LargeReply = 8 << 20
	// HandshakeTime is how long the handshake may take.
	HandshakeTime = 3 * time.Second
	// Handshake names the handshake in Options.Timeouts.
	Handshake = "extension"
)

// The hook points of profile 1, by name.
const (
	HookSourceFind   = "source.find"
	HookFilesCommand = "files.command"
	HookView         = "view"
	HookAction       = "action"
	HookCanvasCall   = "canvas.call"
)

// Events are profile 1's events, each a hook point answered 204.
func Events() []string {
	return []string{"files.added", "files.changed", "files.moved", "files.removed", "tags.changed", "vocabulary.changed"}
}

// hookSpec is how a hook point is called: its reply's definition in the
// schema ("" for any object), its time, the most bytes of its reply, and
// whether it is an event, answered 204 as well.
type hookSpec struct {
	reply   string
	timeout time.Duration
	limit   int64
	event   bool
}

// hooks are the hook points of profile 1. view, action, files.command and
// canvas.call may carry an image block or a canvas, so their replies are
// held to the larger limit.
var hooks = map[string]hookSpec{
	HookSourceFind:       {reply: "sourceFindReply", timeout: 60 * time.Second, limit: SmallReply},
	HookFilesCommand:     {reply: "filesCommandReply", timeout: 10 * time.Minute, limit: LargeReply},
	HookView:             {reply: "view", timeout: 5 * time.Second, limit: LargeReply},
	HookAction:           {reply: "actionReply", timeout: 15 * time.Second, limit: LargeReply},
	HookCanvasCall:       {timeout: 60 * time.Second, limit: LargeReply},
	"files.added":        eventSpec,
	"files.changed":      eventSpec,
	"files.moved":        eventSpec,
	"files.removed":      eventSpec,
	"tags.changed":       eventSpec,
	"vocabulary.changed": eventSpec,
}

// eventSpec is how every event is called.
var eventSpec = hookSpec{timeout: 10 * time.Second, limit: SmallReply, event: true}

// handshakeSpec is how the handshake is read.
var handshakeSpec = hookSpec{reply: "manifest", timeout: HandshakeTime, limit: SmallReply}

// specOf is hook's spec; a hook point the profile lacks (only Raw sends one)
// is called as an event's time and limit, without 204.
func specOf(hook string) hookSpec {
	if s, ok := hooks[hook]; ok {
		return s
	}
	return hookSpec{timeout: eventSpec.timeout, limit: SmallReply}
}

// IsEvent says whether hook is one of the profile's events.
func IsEvent(hook string) bool {
	return hooks[hook].event
}
