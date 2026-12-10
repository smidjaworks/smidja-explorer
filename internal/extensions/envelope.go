package extensions

import "time"

// Request is what every POST to a hook point carries: the envelope and the
// hook point's data.
type Request[T any] struct {
	Protocol int    `json:"protocol"`
	App      App    `json:"app"`
	Call     Call   `json:"call"`
	Language string `json:"language"`
	Data     T      `json:"data"`
}

// App says which app calls and which version of its profile the data
// follows.
type App struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Profile int    `json:"profile"`
}

// Call is one call: its ID, the same on a retry; the hook point; the
// attempt, from 1; when it was first made.
type Call struct {
	ID      string    `json:"id"`
	Hook    string    `json:"hook"`
	Attempt int       `json:"attempt"`
	At      time.Time `json:"at"`
}

// Reply is a hook point's answer: OK when it did what was asked, else
// Error.
type Reply[T any] struct {
	Protocol int    `json:"protocol"`
	OK       *T     `json:"ok,omitempty"`
	Error    *Error `json:"error,omitempty"`
}

// Error is a reply's error. RetryAfter is in seconds (at most 3600); Needs
// says what the tool lacks, on the handshake.
type Error struct {
	Code       ErrorCode `json:"code"`
	Message    string    `json:"message"`
	RetryAfter int       `json:"retryAfter,omitzero"`
	Needs      []Need    `json:"needs,omitempty"`
}

// Need is something a tool lacks and how to get it, shown as text to copy.
type Need struct {
	What string `json:"what"`
	How  string `json:"how,omitempty"`
}

// ErrorCode is an error's code.
type ErrorCode string

// The codes a tool answers with.
const (
	CodeInvalid     ErrorCode = "invalid"      // the request was not understood
	CodeNotFound    ErrorCode = "not_found"    // nothing for this item or action
	CodeUnavailable ErrorCode = "unavailable"  // try later
	CodeRateLimited ErrorCode = "rate_limited" // too many calls; wait RetryAfter
	CodeUnsupported ErrorCode = "unsupported"  // the hook point is not served
	CodeInternal    ErrorCode = "internal"     // the tool failed
)

// CodeDenied is the app's own refusal, of a write in a reply or of a
// component's bridge call, naming the permission missing; a tool never
// sends it.
const CodeDenied ErrorCode = "denied"

// Progress is a line of a streamed reply, before the reply itself.
type Progress struct {
	Progress ProgressState `json:"progress"`
}

// ProgressState is how far a long call is.
type ProgressState struct {
	Done  int    `json:"done"`
	Total int    `json:"total,omitzero"`
	Text  string `json:"text,omitempty"`
}
