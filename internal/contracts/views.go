package contracts

import "context"

// Views and extractors (ADR 0015)

// ViewKind is the kind of content a tagger or embedder reads.
type ViewKind string

const (
	ViewImage ViewKind = "image"
	ViewText  ViewKind = "text"
	// ViewFace is one face of a picture (ADR 0065 §5): its vector is kept
	// under the recogniser's ID, the view's Index the face's number in the
	// picture, from 1, as VectorStore.PutFaces numbered the detector's
	// list. A face is a part of the picture, so it is never Index 0.
	ViewFace ViewKind = "face"
)

// ViewRef says which part of a file something is about.
//
// Index 0 means the file as a whole: the only view of an image, and the
// aggregate of a video or document. Parts are numbered from 1 (frame, page or
// chunk, or a face of a picture for ViewFace), so the aggregate and the
// first part never collide.
type ViewRef struct {
	Kind   ViewKind
	Index  int   // 0 = whole file; 1.. = frame, page, chunk or face
	TimeMs int64 // position of a video frame; 0 otherwise
}

// View is one thing a tagger or embedder can look at. Phase 4 needs no
// other payload; a later kind adds one field and a ViewKind (ADR 0047 §15).
type View struct {
	Ref       ViewRef
	ImagePath string // for ViewImage: the original, or an extracted frame in a temp folder
	Text      string // for ViewText
}

// Extracted is what an extractor gets out of a file.
type Extracted struct {
	Views    []View
	Metadata map[string]string // embedded metadata: EXIF, XMP keywords, PNG text chunks
	// Release frees what the extractor made for the views, a stand-in's
	// file (ADR 0056), once the model has read them; nil when nothing.
	Release func()
}

// Done calls Release when there is one.
func (x Extracted) Done() {
	if x.Release != nil {
		x.Release()
	}
}

// Extractor turns a file of some kind into views. Extractors are per file
// type; taggers and embedders never see the original file.
type Extractor interface {
	// Kinds lists the file kinds this extractor handles.
	Kinds() []MediaKind
	Extract(ctx context.Context, path string, f File) (Extracted, error)
}
