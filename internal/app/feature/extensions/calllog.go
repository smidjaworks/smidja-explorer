package extensions

import (
	"time"

	"reflib/internal/extensions/call"
)

// Call is a line of the extensions' call log, logs\extensions.jsonl
// (docs/design/extensions.md §13): when, which extension, the hook point
// (extensions.Handshake for the handshake), the call's ID, how many files, the
// result ("ok", or the failure's kind, or the tool's error code), the
// milliseconds, and the bytes each way (the request's data and the reply's
// as JSON). Never the caller's key.
type Call struct {
	At        time.Time `json:"at"`
	Extension string    `json:"extension"`
	Hook      string    `json:"hook"`
	ID        string    `json:"call,omitempty"`
	Files     int       `json:"files"`
	Result    string    `json:"result"`
	Ms        int64     `json:"ms"`
	Sent      int64     `json:"sent"`
	Got       int64     `json:"got"`
}

// Whole says whether a line read back is a call.
func (l Call) Whole() bool { return !l.At.IsZero() && l.Extension != "" }

// CallLog keeps the calls: the data folder's rotated log (the assembly's),
// and the latest calls, newest first, for Settings.
type CallLog interface {
	Write(l Call) error
	Latest() []Call
}

// CallsKept are the latest calls the log holds in memory, of all the
// extensions; CallsShown those Settings shows of one.
const (
	CallsKept  = 500
	CallsShown = 20
)

// resultOK is the result of a call that worked.
const resultOK = "ok"

// result is the call log's result of err: resultOK, the tool's error code, or
// the failure's kind.
func result(err error) string {
	if err == nil {
		return resultOK
	}
	f := call.AsFailure(err)
	switch {
	case f == nil:
		return string(call.KindInvalid)
	case f.Kind == call.KindError && f.Code != "":
		return string(f.Code)
	}
	return string(f.Kind)
}

// logCall writes a line of the call log; a log that fails is logged.
func (x *Extensions) logCall(l Call) {
	if x.Log == nil {
		return
	}
	if err := x.Log.Write(l); err != nil {
		logger.Warn("the extensions' call log", "err", err)
	}
}

// Calls are the latest calls of the extension id, newest first, at most
// CallsShown.
func (x *Extensions) Calls(id string) []Call {
	out := []Call{}
	if x.Log == nil {
		return out
	}
	for _, l := range x.Log.Latest() {
		if l.Extension == id && len(out) < CallsShown {
			out = append(out, l)
		}
	}
	return out
}
