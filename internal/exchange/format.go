// Package exchange is the app's own JSON files: the export (ADR 0046 §4),
// one JSON value per line, a header first, then the vocabulary, then one
// line per file that holds something of the owner's; and the metadata
// files beside the pictures (ADR 0061 §5, metafiles.go). It knows the
// shape of the files and their versions; what goes in them is the app's.
//
// The export and the import that write and read the export are
// internal/app/feature/exchanges; the metadata files reflib-sidecar and
// reflib-sequence, with their golden files, are written by
// internal/app/feature/metafiles. A file line is a view of internal/facts
// (facts.go).
package exchange

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"

	c "reflib/internal/contracts"
)

// Format names an export in its header; Version is the version this build
// writes and the newest it reads. A field or a line type added keeps the
// version, as a reader passes over a type it does not know (ADR 0047
// §10); a change of meaning raises it.
const (
	Format  = "reflib-export"
	Version = 2 // 2: a tag's series is a list (ADR 0049 §11)
)

// ErrNotExport says the first line is not the header an export starts with.
var ErrNotExport = errors.New("not an export of the library")

// NewerError is a file of the app's made by a newer version, which this
// one does not read: an export, or a metadata file of Format. Supported
// is the newest version of it this one reads.
type NewerError struct {
	Format    string
	Version   int
	Supported int
}

func (e *NewerError) Error() string {
	return fmt.Sprintf("the file is %s version %d; this version reads up to %d", e.Format, e.Version, e.Supported)
}

// Header is the first line.
type Header struct {
	Format     string `json:"format"`
	Version    int    `json:"version"`
	App        string `json:"app"`
	ExportedAt int64  `json:"exportedAt"` // Unix milliseconds
	Roots      []Root `json:"roots"`
	Counts     Counts `json:"counts"`
	// Collection names the collection exported alone; empty for the library.
	Collection string `json:"collection,omitempty"`
	// Rest says the file holds the files an import did not match, kept in
	// the data folder: its roots are the folders here, and its collections
	// and views are those that import made.
	Rest bool `json:"rest,omitempty"`
}

// Root is a folder the paths of the file lines are below: a library folder,
// or, with Library false, the drive of a file outside every library folder.
type Root struct {
	ID      int    `json:"id"`
	Path    string `json:"path"`
	Library bool   `json:"library"`
	Files   int    `json:"files"`
}

// Counts are what the file holds.
type Counts struct {
	Files       int `json:"files"`
	Tags        int `json:"tags"`
	Aliases     int `json:"aliases"`
	Collections int `json:"collections"`
	Views       int `json:"views"`
	Batches     int `json:"batches"`
}

// The types of the lines after the header.
const (
	TypeTag        = "tag"
	TypeIgnored    = "ignored"
	TypeNotSame    = "notSame"
	TypeCollection = "collection"
	TypeView       = "view"
	TypeBatch      = "batch"
	TypeFile       = "file"
	TypeRoleRule   = "roleRule"
	TypeSequence   = "sequence"
	TypePin        = "pin"
	TypeNsfwFolder = "nsfwFolder"
)

// Tag is a tag of the library, numbered inside the file.
type Tag struct {
	Type        string   `json:"type"`
	ID          int      `json:"id"`
	Kind        string   `json:"kind"`
	Name        string   `json:"name"`
	Aliases     []string `json:"aliases"`
	Description string   `json:"description,omitempty"`
	// Media is which files the tag is for, "image" or "video"; left out
	// for any (ADR 0053). A reader before it ignores it.
	Media string `json:"media,omitempty"`
	// Series are a character's series by their IDs in the file. Version 1
	// wrote one as a number, which is read as a list of one.
	Series SeriesList `json:"series,omitempty"`
	// Parent is the older name of one series, read and never written.
	Parent int `json:"parent,omitempty"`
	// Links are the web pages the owner keeps with the tag, in order
	// (board 111). A reader before them ignores them.
	Links []Link `json:"links,omitempty"`
	// ByFace is a person's switch Recognise by face, left out when off
	// (ADR 0065 §6). A reader before it ignores it.
	ByFace bool `json:"byFace,omitempty"`
	// Picture is the picture the owner gave the tag (ADR 0078). A reader
	// before it ignores it.
	Picture *TagPicture `json:"picture,omitempty"`
}

// The sources of a tag's picture.
const (
	PictureLibrary = "library" // a file of the library, by its root, path and MD5
	PictureDisk    = "disk"    // a file anywhere, by its full path
)

// TagPicture is a tag's picture: the app's own small copy (a WebP, in
// base64), the part of the file it was cut from, the owner's turn of the
// file then, and the file. A file of the library is named by its root,
// path and MD5, as an Answer names one, and has none when its row was
// gone; a file on disk by its full path, with Root 0.
type TagPicture struct {
	From  string `json:"from"`
	Root  int    `json:"root,omitempty"`
	Path  string `json:"path,omitempty"`
	MD5   string `json:"md5,omitempty"`
	Box   Box    `json:"box"`
	Turn  int    `json:"turn,omitempty"`
	Cut   []byte `json:"cut"`
	SetAt int64  `json:"setAt,omitempty"` // Unix milliseconds
}

// Box is a part of a picture as fractions of its width and height, after
// its orientation tag and before the owner's turn: a face's box, or the
// part cut for a tag's picture.
type Box struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// Point is a place in a picture, as a Box's fractions.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Link is a tag's link: an http or https address and the owner's title.
type Link struct {
	URL   string `json:"url"`
	Title string `json:"title,omitempty"`
}

// AllSeries is the tag's series, Parent among them, each once.
func (t Tag) AllSeries() []int {
	out := slices.Clone(t.Series)
	if t.Parent != 0 && !slices.Contains(out, t.Parent) {
		out = append(out, t.Parent)
	}
	return out
}

// SeriesList is a list of IDs in the file, read from a list or from one
// number.
type SeriesList []int

func (s *SeriesList) UnmarshalJSON(data []byte) error {
	var one int
	if json.Unmarshal(data, &one) == nil {
		*s = nil
		if one != 0 {
			*s = SeriesList{one}
		}
		return nil
	}
	var list []int
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	*s = list
	return nil
}

// Ignored is the owner's word on a name the merge drops.
type Ignored struct {
	Type    string `json:"type"`
	Key     string `json:"key"`
	Ignored bool   `json:"ignored"`
}

// NotSame is a pair of tags answered "Not the same", by their IDs in the file.
type NotSame struct {
	Type string `json:"type"`
	Tags [2]int `json:"tags"`
}

// Collection is a collection, in the owner's order of the lines; its files
// say their place in it.
type Collection struct {
	Type    string `json:"type"`
	ID      int    `json:"id"`
	Name    string `json:"name,omitempty"`
	Builtin string `json:"builtin,omitempty"`
}

// View is a saved view, in the owner's order of the lines. Its folder is a
// root and a path below it, or, with Root 0, the path as it was.
type View struct {
	Type  string       `json:"type"`
	Name  string       `json:"name"`
	Query c.SavedQuery `json:"query"`
	Root  int          `json:"root,omitempty"`
	Path  string       `json:"path,omitempty"`
}

// Batch is a batch of downloads, numbered inside the file.
type Batch struct {
	Type      string `json:"type"`
	ID        int    `json:"id"`
	Site      string `json:"site"`
	Label     string `json:"label"`
	Root      int    `json:"root,omitempty"`
	Path      string `json:"path,omitempty"`
	StartedAt int64  `json:"startedAt"`
	EndedAt   int64  `json:"endedAt"`
}

// RoleRule is a folder's rule for a conditional role (ADR 0047 §3): the
// role, "always" or "never", and the folder as a root and a path below it,
// or, with Root 0, the path as it was.
type RoleRule struct {
	Type string `json:"type"`
	Role string `json:"role"`
	Mode string `json:"mode"`
	Root int    `json:"root,omitempty"`
	Path string `json:"path"`
}

// Sequence is a confirmed sequence (ADR 0061 §3): its UID, name and
// state, and its steps in order, each a file of the export by its root
// and path, with its MD5 and role. Added in version 2: a reader that does
// not know it passes over it.
type Sequence struct {
	Type  string             `json:"type"`
	UID   string             `json:"uid"`
	Name  string             `json:"name"`
	State string             `json:"state"`
	Steps []SequenceLineStep `json:"steps"`
}

// SequenceLineStep is one step of a Sequence line.
type SequenceLineStep struct {
	Root int    `json:"root"`
	Path string `json:"path"`
	MD5  string `json:"md5,omitempty"`
	Role string `json:"role,omitempty"`
}

// Pin is a folder or a file pinned to the sidebar, in the owner's order of
// the lines: its target as a root and a path below it, or, with Root 0,
// the path as it was. Added in version 2: a reader that does not know it
// passes over it.
type Pin struct {
	Type  string `json:"type"`
	Kind  string `json:"kind"` // "dir" or "file"
	Root  int    `json:"root,omitempty"`
	Path  string `json:"path"`
	Label string `json:"label,omitempty"` // the owner's name for it
	Icon  string `json:"icon,omitempty"`
	Tint  string `json:"tint,omitempty"`
}

// NsfwFolder is a folder the owner marked NSFW, with everything in it (ADR
// 0079): a root and a path below it, or, with Root 0, the path as it was.
// A file marked itself has the tag NSFW. Added in version 2: a reader that
// does not know it passes over it.
type NsfwFolder struct {
	Type string `json:"type"`
	Root int    `json:"root,omitempty"`
	Path string `json:"path"`
}

// File is one file with something of the owner's. Its path is below its
// root, with / between the parts.
type File struct {
	Type     string `json:"type"`
	Root     int    `json:"root"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	MD5      string `json:"md5,omitempty"`
	Created  int64  `json:"created"`
	Modified int64  `json:"modified"`
	Note     string `json:"note,omitempty"`
	// Description is the owner's own, never a model's. Added in version
	// 2: a reader before it ignores it.
	Description *Description `json:"description,omitempty"`
	Turn        int          `json:"turn,omitempty"`
	Tags        []TagMark    `json:"tags,omitempty"`
	Collections [][2]int     `json:"collections,omitempty"` // [collection ID, place]
	Batch       int          `json:"batch,omitempty"`
	Sources     []Source     `json:"sources,omitempty"`
	Origin      *Origin      `json:"origin,omitempty"`
	Answers     []Answer     `json:"answers,omitempty"`
	// NotAlike are the look-alike groups the file was taken out of, each
	// by its anchor (ADR 0047 §10).
	NotAlike []Anchor `json:"notAlike,omitempty"`
	// NotSequence are the files the owner said are not in one sequence
	// with this one, by Not a sequence or Not a step of this (ADR 0061
	// §3), each pair on the line of its first file. A reader before it
	// ignores it.
	NotSequence []Anchor `json:"notSequence,omitempty"`
	// Faces are the owner's answers for the file's faces and a person tag
	// (ADR 0065 §6); FaceMarks the faces marked not a face or drawn (ADR
	// 0065 §8). Each face is named by its box. A reader before them
	// ignores them.
	Faces     []FaceAnswer `json:"faces,omitempty"`
	FaceMarks []FaceMark   `json:"faceMarks,omitempty"`
	// Unmatched is why an import did not match the file, in a file of the
	// rest (Header.Rest): an api.Unmatched code.
	Unmatched string `json:"unmatched,omitempty"`
}

// TagMark is a tag on a file, written as [tagID, "confirmed"].
type TagMark struct {
	Tag   int
	State string
}

func (m TagMark) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{m.Tag, m.State})
}

func (m *TagMark) UnmarshalJSON(data []byte) error {
	var pair []json.RawMessage
	if err := json.Unmarshal(data, &pair); err != nil || len(pair) != 2 {
		return fmt.Errorf("a tag of a file is [id, state]: %s", data)
	}
	if err := json.Unmarshal(pair[0], &m.Tag); err != nil {
		return err
	}
	return json.Unmarshal(pair[1], &m.State)
}

// Source is a post a file came from.
type Source struct {
	Site         string   `json:"site,omitempty"`
	PostURL      string   `json:"postUrl,omitempty"`
	MediaURL     string   `json:"mediaUrl,omitempty"`
	Author       string   `json:"author,omitempty"`
	AuthorHandle string   `json:"authorHandle,omitempty"`
	Caption      string   `json:"caption,omitempty"`
	Hashtags     []string `json:"hashtags,omitempty"`
	PostedAt     int64    `json:"postedAt,omitempty"`
}

// Origin is where a download came from, as Windows recorded it.
type Origin struct {
	Zone        int    `json:"zone"`
	HostURL     string `json:"hostUrl,omitempty"`
	ReferrerURL string `json:"referrerUrl,omitempty"`
}

// Answer is the owner's answer about this file and another one, named by
// its root, path and MD5.
type Answer struct {
	Root   int    `json:"root"`
	Path   string `json:"path"`
	MD5    string `json:"md5,omitempty"`
	Answer string `json:"answer"`
}

// FaceAnswer is the owner's answer for a face of the file and a tag, by
// the tag's ID in the file: "yes", the face is the tag's person, or "no".
type FaceAnswer struct {
	Tag    int    `json:"tag"`
	Box    Box    `json:"box"`
	Answer string `json:"answer"`
}

// FaceMark is the owner's mark on a face of the file: "not_face" or
// "drawn", with the five points found in a face drawn when any were, and
// when it was made (Unix milliseconds, 0 when not known).
type FaceMark struct {
	Kind   string  `json:"kind"`
	Box    Box     `json:"box"`
	Points []Point `json:"points,omitempty"`
	At     int64   `json:"at,omitempty"`
}

// Anchor is another file, named by its root, path and MD5, as an Answer
// names one.
type Anchor struct {
	Root int    `json:"root"`
	Path string `json:"path"`
	MD5  string `json:"md5,omitempty"`
}

// Line is one line after the header: the one field of its type is set.
// Unknown is a line of a type this version does not know, which a reader
// passes over.
type Line struct {
	Tag        *Tag
	Ignored    *Ignored
	NotSame    *NotSame
	Collection *Collection
	View       *View
	Batch      *Batch
	File       *File
	RoleRule   *RoleRule
	Sequence   *Sequence
	Pin        *Pin
	NsfwFolder *NsfwFolder
	Unknown    string
}

// Writer writes an export a line at a time.
type Writer struct {
	w   *bufio.Writer
	err error
}

func NewWriter(w io.Writer) *Writer { return &Writer{w: bufio.NewWriterSize(w, 1<<16)} }

// Write writes one value as a line. The first error is kept and returned
// by every later call.
func (w *Writer) Write(v any) error {
	if w.err != nil {
		return w.err
	}
	data, err := json.Marshal(v)
	if err == nil {
		_, err = w.w.Write(append(data, '\n'))
	}
	w.err = err
	return err
}

// Flush writes what is buffered.
func (w *Writer) Flush() error {
	if w.err != nil {
		return w.err
	}
	return w.w.Flush()
}

// Reader reads an export a line at a time, after its header.
type Reader struct {
	r    *bufio.Reader
	line int
}

// maxLine is the longest line read: a file with a very long note and many
// sources stays far below it.
const maxLine = 16 << 20

// NewReader reads the header: ErrNotExport when the first line is not one,
// a *NewerError when it is of a newer version.
func NewReader(r io.Reader) (Header, *Reader, error) {
	rd := &Reader{r: bufio.NewReaderSize(r, 1<<16)}
	first, err := rd.next()
	if err != nil {
		return Header{}, nil, ErrNotExport
	}
	var h Header
	if json.Unmarshal(bytes.TrimPrefix(first, []byte("\uFEFF")), &h) != nil || h.Format != Format || h.Version < 1 {
		return Header{}, nil, ErrNotExport
	}
	if h.Version > Version {
		return h, nil, &NewerError{Format: Format, Version: h.Version, Supported: Version}
	}
	return h, rd, nil
}

// next reads one line without its end; io.EOF after the last.
func (r *Reader) next() ([]byte, error) {
	var line []byte
	for {
		part, isPrefix, err := r.r.ReadLine()
		if err != nil {
			if err == io.EOF && len(line) > 0 {
				return line, nil
			}
			return nil, err
		}
		line = append(line, part...)
		if len(line) > maxLine {
			return nil, fmt.Errorf("line %d is longer than %d bytes", r.line+1, maxLine)
		}
		if !isPrefix {
			r.line++
			return line, nil
		}
	}
}

// Next reads the next line; io.EOF after the last. An empty line is
// passed over.
func (r *Reader) Next() (Line, error) {
	for {
		data, err := r.next()
		if err != nil {
			return Line{}, err
		}
		if len(bytes.TrimSpace(data)) == 0 {
			continue
		}
		line, err := decode(data)
		if err != nil {
			return Line{}, fmt.Errorf("line %s: %w", strconv.Itoa(r.line), err)
		}
		return line, nil
	}
}

// decode reads a line by its type.
func decode(data []byte) (Line, error) {
	var head struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return Line{}, err
	}
	var line Line
	into, ok := line.slot(head.Type)
	if !ok {
		return Line{Unknown: head.Type}, nil
	}
	return line, json.Unmarshal(data, into)
}

// slot makes the part of the line a type of line is read into; false for
// a type this version does not know.
func (line *Line) slot(typ string) (any, bool) {
	switch typ {
	case TypeTag:
		return fresh(&line.Tag), true
	case TypeIgnored:
		return fresh(&line.Ignored), true
	case TypeNotSame:
		return fresh(&line.NotSame), true
	case TypeCollection:
		return fresh(&line.Collection), true
	case TypeView:
		return fresh(&line.View), true
	case TypeBatch:
		return fresh(&line.Batch), true
	case TypeFile:
		return fresh(&line.File), true
	case TypeRoleRule:
		return fresh(&line.RoleRule), true
	case TypeSequence:
		return fresh(&line.Sequence), true
	case TypePin:
		return fresh(&line.Pin), true
	case TypeNsfwFolder:
		return fresh(&line.NsfwFolder), true
	}
	return nil, false
}

// fresh points p at a new zero T and returns it.
func fresh[T any](p **T) *T {
	*p = new(T)
	return *p
}
