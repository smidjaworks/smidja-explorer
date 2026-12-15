package call

import (
	"time"

	"reflib/internal/extensions"
)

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
)

// hookSpec is how a hook point is called: its reply's definition in the
// schema ("" for any object), its time, the most bytes of its reply, what
// is checked of it beyond the schema (nil for nothing), and whether it is an event, answered 204 as well.
type hookSpec struct {
	reply   string
	timeout time.Duration
	limit   int64
	check   func(reply []byte) []extensions.Problem
	event   bool
}

// hooks are the hook points of profile 1. view, action, files.command and
// canvas.call may carry an image block or a canvas, and file.preview a
// picture, so their replies are held to the larger limit.
var hooks = map[string]hookSpec{
	extensions.HookSourceFind:         {reply: "sourceFindReply", timeout: 60 * time.Second, limit: SmallReply},
	extensions.HookFilePreview:        {reply: "filePreviewReply", timeout: 30 * time.Second, limit: LargeReply, check: extensions.CheckPreview},
	extensions.HookFilesCommand:       {reply: "filesCommandReply", timeout: 10 * time.Minute, limit: LargeReply},
	extensions.HookView:               {reply: "view", timeout: 5 * time.Second, limit: LargeReply},
	extensions.HookAction:             {reply: "actionReply", timeout: 15 * time.Second, limit: LargeReply},
	extensions.HookCanvasCall:         {timeout: 60 * time.Second, limit: LargeReply},
	extensions.EventFilesAdded:        eventSpec,
	extensions.EventFilesChanged:      eventSpec,
	extensions.EventFilesMoved:        eventSpec,
	extensions.EventFilesRemoved:      eventSpec,
	extensions.EventTagsChanged:       eventSpec,
	extensions.EventVocabularyChanged: eventSpec,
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
