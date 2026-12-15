package formats

import (
	"strings"
	"sync"

	c "reflib/internal/contracts"
)

// Reason is why an extension was refused a format: a code for the
// interface's words.
type Reason string

const (
	// ReasonBuiltIn is a format the app reads itself.
	ReasonBuiltIn Reason = "built-in"
	// ReasonOtherKind is a video's, a document's or a text's: an extension
	// does not make an image of it.
	ReasonOtherKind Reason = "other-kind"
	// ReasonTaken is a format another extension registered first.
	ReasonTaken Reason = "taken"
	// ReasonInvalid is not an extension as contracts.FileExt gives them.
	ReasonInvalid Reason = "invalid"
)

// Refusal is one format an extension did not get.
type Refusal struct {
	Ext    string
	Reason Reason
	Owner  string // who has it, for ReasonTaken
}

// Register gives owner, an extension's ID, the formats exts, as
// contracts.FileExt gives them, whose pictures it makes. Each is given or refused on its own, so a refusal costs the extension
// that format and nothing else. An extension may have a format the app does
// not know, or an image the app cannot draw; never one the app reads, also
// where the app finds no picture in a file of it. The formats given are
// taken back by remove, which may be called more than once.
func (r *Registry) Register(owner string, exts []string) (remove func(), refused []Refusal) {
	r.mu.Lock()
	defer r.mu.Unlock()
	before := map[string]format{} // what each format given was
	for _, ext := range exts {
		f, ok := r.byExt[ext]
		if reason := refusal(ext, f, ok); reason != "" {
			refused = append(refused, Refusal{Ext: ext, Reason: reason, Owner: f.owner})
			continue
		}
		before[ext] = f
		r.byExt[ext] = format{kind: c.KindImage, drawn: true, owner: owner}
	}
	return sync.OnceFunc(func() { r.restore(before) }), refused
}

// Refused is why owner would not be given ext, as contracts.FileExt gives
// it; false for one it has or would be given.
func (r *Registry) Refused(owner, ext string) (Refusal, bool) {
	f, ok := r.of(ext)
	if ok && f.owner != "" && f.owner == owner {
		return Refusal{}, false
	}
	reason := refusal(ext, f, ok)
	return Refusal{Ext: ext, Reason: reason, Owner: f.owner}, reason != ""
}

// refusal is why ext, which is f when known, is not given; "" when it is.
func refusal(ext string, f format, known bool) Reason {
	switch {
	case ext == "" || ext != c.FileExt("x."+ext) || strings.TrimSpace(ext) != ext:
		return ReasonInvalid
	case !known:
		return ""
	case f.owner != "":
		return ReasonTaken
	case f.drawn:
		return ReasonBuiltIn
	case f.kind != c.KindImage:
		return ReasonOtherKind
	}
	return ""
}

// restore puts the formats back as they were before an extension had them.
func (r *Registry) restore(before map[string]format) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for ext, f := range before {
		if f.kind == "" { // the app did not know it
			delete(r.byExt, ext)
			continue
		}
		r.byExt[ext] = f
	}
}
