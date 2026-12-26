package mcp

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/contracts"
	"reflib/internal/instance"
	"reflib/internal/shape"
)

// Library is all the tools reach: the app's own data about the files of
// the library folders, with the privacy rules applied (ADR 0028). The app
// implements it over the same core the window uses; nothing here can move,
// write or open a file of the owner's, or change a setting.
type Library interface {
	// Access is the level and the tools switched off, read on every call.
	Access(ctx context.Context) (Access, error)
	Info(ctx context.Context) (LibraryInfo, error)
	Search(ctx context.Context, a SearchArgs) (SearchAnswer, error)
	File(ctx context.Context, a FileArgs) (FileAnswer, error)
	Thumbnail(ctx context.Context, a ThumbnailArgs) (Picture, error)
	Tags(ctx context.Context, a ListTagsArgs) (TagPage, error)
	Tag(ctx context.Context, a TagArgs) (TagAnswer, error)
	Similar(ctx context.Context, a SimilarArgs) (SimilarAnswer, error)
	Suggestions(ctx context.Context, a SuggestionArgs) (SuggestionPage, error)
	Status(ctx context.Context) (StatusAnswer, error)
	Collections(ctx context.Context) (Collections, error)
	// The writes: each one step of undo naming the client (contracts.MCPClientOf).
	AddTags(ctx context.Context, a TagWriteArgs) (WriteAnswer, error)
	RemoveTags(ctx context.Context, a TagWriteArgs) (WriteAnswer, error)
	AnswerSuggestions(ctx context.Context, a AnswerArgs) (WriteAnswer, error)
	RequestDescription(ctx context.Context, a DescribeArgs) (DescribeAnswer, error)
	AddToCollection(ctx context.Context, a CollectionArgs) (CollectionOut, error)
	// RecordSent notes in each file's sent list what an answer sent of it
	// to the client.
	RecordSent(ctx context.Context, client string, files []int64, what []string) error
}

// The access levels (Settings › Assistants).
const (
	AccessOff  = "off"
	AccessRead = "read"
	AccessTag  = "tag"
)

// Access is what the owner allows: the level and the tools switched off.
type Access struct {
	Level string   `json:"level"`
	Off   []string `json:"off"`
}

// Allows says the tool may run, or the code of why not.
func (a Access) Allows(t Tool) (bool, string) {
	switch {
	case a.Level != AccessRead && a.Level != AccessTag:
		return false, CodeOff
	case t.Write && a.Level != AccessTag:
		return false, CodeReadOnly
	case slices.Contains(a.Off, t.Name):
		return false, CodeToolOff
	}
	return true, ""
}

// The codes of a refused or failed call: the client's assistant words
// them, and Settings shows them in the latest calls.
const (
	CodeOff         = instance.CodeOff
	CodeReadOnly    = "read_only"
	CodeToolOff     = "tool_off"
	CodeNotFound    = shape.CodeNotFound
	CodeUnknownTag  = shape.CodeUnknownTag
	CodeInvalid     = shape.CodeInvalid
	CodeUnavailable = shape.CodeUnavailable
	CodeInternal    = shape.CodeInternal
)

// Error is a refusal or a failure as the client gets it.
type Error = shape.Error

// Fail is an Error.
func Fail(code, message string) *Error { return &Error{Code: code, Message: message} }

// NotFound is the answer for a file or tag that is not there for the
// client: also one that is hidden, excluded or never sent.
func NotFound(name string) *Error {
	return &Error{Code: CodeNotFound, Message: "no such file or tag", Name: name}
}

// ErrorOf is an error as a client is told it: its code, internal for one
// that is neither an Error nor one of the app's codes a client is told.
func ErrorOf(err error) *Error {
	if e, ok := errors.AsType[*Error](err); ok {
		return e
	}
	if ae, ok := errors.AsType[*api.APIError](err); ok {
		if code, ok := apiCodes[ae.Code]; ok {
			return Fail(code, ae.Message)
		}
	}
	return Fail(CodeInternal, "internal error; see the app's log")
}

// apiCodes are the app's error codes a client is told as they are.
var apiCodes = map[string]string{
	api.APINotFound:    CodeNotFound,
	api.APIInvalid:     CodeInvalid,
	api.APIUnavailable: CodeUnavailable,
	api.APIBusy:        CodeUnavailable,
}

// WithClient is ctx naming the client a call came from
// (contracts.WithMCPClient, which the app reads without this package).
func WithClient(ctx context.Context, client string) context.Context {
	return contracts.WithMCPClient(ctx, client)
}

// Call is one line of the call log (logs/mcp.jsonl).
type Call struct {
	At     time.Time         `json:"at"`
	Client string            `json:"client"`
	Tool   string            `json:"tool"`
	Args   map[string]any    `json:"args"`
	Files  int               `json:"files"`
	Result string            `json:"result"` // "ok", or the code of a refusal or failure
	Values map[string]string `json:"values,omitempty"`
	Ms     int64             `json:"ms"`
}

// CallLog keeps the calls.
type CallLog interface {
	Write(c Call) error
}

// clientName is a client's name as a sent list and the log keep it.
func clientName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "unknown"
	}
	if len(name) > 64 {
		name = name[:64]
	}
	return name
}
