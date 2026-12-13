package canvas

import (
	"reflib/internal/capabilities"
	"reflib/internal/extensions"
)

// The bridge's limits (core/canvas.md §3; hooks §4; board 199).
const (
	// MaxInFlight are the calls of one place under way at once; one more
	// is answered with CodeLimit.
	MaxInFlight = 8
	// MaxName is the most characters of a tool call's name (the schema's
	// canvasCallRequest).
	MaxName = 60
	// MaxPayload is the most a tool call's payload may be, as JSON.
	MaxPayload = 1 << 20
	// MaxArgs is the most a call's arguments may be, as JSON.
	MaxArgs = 64 << 10
	// MaxRefs are the files one write may name.
	MaxRefs = 100
)

// The codes a bridge call is refused or fails with, as the component reads
// them in a reply's error (board 199: denied, not_found, limit, invalid);
// failed is the tool's failure or the app's own, cancelled a call the
// place's closing dropped.
const (
	CodeDenied    = "denied"
	CodeNotFound  = "not_found"
	CodeLimit     = "limit"
	CodeInvalid   = "invalid"
	CodeFailed    = "failed"
	CodeCancelled = "cancelled"
)

// Kind is how the app answers an operation.
type Kind int

// The kinds.
const (
	// Picture: a file's thumbnail or preview, handed as bytes.
	Picture Kind = iota
	// Detail: a file as the extension's grant gives it, without pictures.
	Detail
	// Read: a search, the similar files, the tags.
	Read
	// Write: tags put on or taken off, a source claimed.
	Write
)

// LibraryRead is the permission of the bridge's reads.
const LibraryRead = "library.read"

// Op is an operation the bridge offers: its name in a call, the
// permission the extension needs granted at the moment of the call, and
// how it is answered.
type Op struct {
	Name       string
	Permission string
	Kind       Kind
}

// The operations by name.
const (
	OpThumbnail  = "file.thumbnail"
	OpPreview    = "file.preview"
	OpDetail     = "file.detail"
	OpSearch     = "search"
	OpSimilar    = "similar"
	OpTags       = "tags.list"
	OpTagsAdd    = "tags.add"
	OpTagsRemove = "tags.remove"
	OpClaim      = "sources.claim"
)

// ops are the profile's operations (explorer.md §8): each needs the
// permission of the same part, the reads library.read.
var ops = []Op{
	{OpThumbnail, extensions.PermThumbnail, Picture},
	{OpPreview, extensions.PermPreview, Picture},
	{OpDetail, LibraryRead, Detail},
	{OpSearch, LibraryRead, Read},
	{OpSimilar, LibraryRead, Read},
	{OpTags, LibraryRead, Read},
	{OpTagsAdd, extensions.PermTagsAdd, Write},
	{OpTagsRemove, extensions.PermTagsRemove, Write},
	{OpClaim, extensions.PermClaim, Write},
}

// Ops are the bridge's operations, a copy.
func Ops() []Op { return append([]Op(nil), ops...) }

// OpOf is the operation of a call's name; false for a name the bridge
// does not offer, and for one internal/capabilities does not give the
// surface extension: the list there is the one that says what may be used.
func OpOf(name string) (Op, bool) {
	for _, op := range ops {
		if op.Name == name {
			return op, capabilities.Allows(capabilities.Extension, name)
		}
	}
	return Op{}, false
}
