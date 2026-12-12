package exchange

import (
	"bytes"
	"encoding/json"
	"errors"

	"reflib/internal/shape"
)

// The metadata files beside the pictures (ADR 0061 §5.2, §5.3): one JSON
// object a file, not lines. Each format has its name and its own version,
// by the export's rule: a reader ignores fields it does not know, a field
// added keeps the version, a change of meaning raises it, and a file of a
// newer version is refused by naming it. The parts they share with each
// other and with the export are defined once: Head, FileRef, Source and
// Origin here, the tag in the public JSON shape (shape.FileTag, ADR 0062).

// The formats and the versions this build writes and reads.
const (
	FormatSidecar   = "reflib-sidecar"
	SidecarVersion  = 1
	FormatSequence  = "reflib-sequence"
	SequenceVersion = 1
)

// ErrNotMetaFile says a file is not of the format asked for.
var ErrNotMetaFile = errors.New("not a metadata file of this kind")

// Head is what each of the app's one-object files starts with: its format
// and version, the app's version that wrote it and when (Unix
// milliseconds).
type Head struct {
	Format    string `json:"format"`
	Version   int    `json:"version"`
	App       string `json:"app"`
	WrittenAt int64  `json:"writtenAt"`
}

// FileRef is a picture as the app's files name it: by its name in its
// folder (they lie beside it), with its size, MD5, dimensions and times
// (Unix milliseconds), so a reader can tell it is the same picture.
type FileRef struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	MD5      string `json:"md5,omitempty"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
	Created  int64  `json:"created,omitempty"`
	Modified int64  `json:"modified,omitempty"`
}

// Sidecar is the file beside one picture, picture.png.reflib.json: what
// the owner gave it. Only confirmed tags; no suggestions, evidence or
// vectors (the export's rule).
type Sidecar struct {
	Head
	File        FileRef         `json:"file"`
	Tags        []shape.FileTag `json:"tags,omitempty"`
	Description *Description    `json:"description,omitempty"`
	Note        string          `json:"note,omitempty"`
	Sources     []Source        `json:"sources,omitempty"`
	Origin      *Origin         `json:"origin,omitempty"`
	Sequence    *SequencePlace  `json:"sequence,omitempty"`
}

// Who wrote a description.
const (
	ByOwner = "owner" // the owner's own words
	ByModel = "model" // a description model's, written only when the owner ticked it
)

// Description is a picture's description and who wrote it; Model names
// the model when By is ByModel.
type Description struct {
	Text  string `json:"text"`
	By    string `json:"by"`
	Model string `json:"model,omitempty"`
	// At is when the owner wrote it, in Unix milliseconds: in an export
	// only, so an import keeps the day.
	At int64 `json:"at,omitempty"`
}

// SequencePlace is the picture's place in a sequence: the sequence by its
// UID and name, its state, the step (1-based) of how many, its role, and
// the names of the steps before and after it, beside it.
type SequencePlace struct {
	UID      string `json:"uid"`
	Name     string `json:"name"`
	State    string `json:"state"`
	Step     int    `json:"step"`
	Steps    int    `json:"steps"`
	Role     string `json:"role,omitempty"`
	Previous string `json:"previous,omitempty"`
	Next     string `json:"next,omitempty"`
}

// SequenceFile is a sequence's own file, <name>.sequence.reflib.json, in
// the folder of its first step: its steps in order.
type SequenceFile struct {
	Head
	UID   string         `json:"uid"`
	Name  string         `json:"name"`
	State string         `json:"state"`
	Steps []SequenceStep `json:"steps"`
}

// SequenceStep is one step: the picture and its role.
type SequenceStep struct {
	FileRef
	Role string `json:"role,omitempty"`
}

// MarshalMeta is a metadata file's bytes: indented, with a line end after
// it, the same bytes for the same value.
func MarshalMeta(v any) ([]byte, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// ReadSidecar reads a sidecar: ErrNotMetaFile when it is not one, a
// *NewerError when it is of a newer version.
func ReadSidecar(data []byte) (Sidecar, error) {
	return readMeta[Sidecar](data, FormatSidecar, SidecarVersion)
}

// ReadSequence reads a sequence's file, as ReadSidecar.
func ReadSequence(data []byte) (SequenceFile, error) {
	return readMeta[SequenceFile](data, FormatSequence, SequenceVersion)
}

// readMeta reads one object of the format, refusing a newer version.
func readMeta[T any](data []byte, format string, version int) (T, error) {
	var out T
	data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	var head Head
	if json.Unmarshal(data, &head) != nil || head.Format != format || head.Version < 1 {
		return out, ErrNotMetaFile
	}
	if head.Version > version {
		return out, &NewerError{Format: format, Version: head.Version, Supported: version}
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return out, errors.Join(ErrNotMetaFile, err)
	}
	return out, nil
}
