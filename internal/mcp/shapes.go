package mcp

import "reflib/internal/shape"

// The JSON the tools take and answer (ADR 0028): a public shape, versioned
// by Shape. A file is named by its path from its library folder down,
// under the folder's name ("Refs/cats/a.png"), or by the ref a search gave;
// the drive and the folders above are never sent.

// Shape is the version of the JSON below; a change to it is a new number.
const Shape = shape.Version

// The limits every answer keeps to.
const (
	PageMax       = 100 // files, tags or suggestions on one page
	PageDefault   = 50
	ThumbnailMax  = 512 // the long side of a thumbnail, pixels
	ThumbnailLess = 256
)

// The parts get_file can be asked for, and what a sent list records.
const (
	PartFacts       = "facts"
	PartTags        = "tags"
	PartSuggestions = "suggestions"
	PartDescription = "description"
	PartPalette     = "palette"
	PartMetadata    = "metadata"
	PartSources     = "sources"
	PartNote        = "note"
	PartSequence    = "sequence"
	PartGroup       = "group"
	PartThumbnail   = "thumbnail"
)

// FileParts are the parts get_file gives, in order.
var FileParts = []string{PartTags, PartSuggestions, PartDescription, PartPalette, PartMetadata, PartSources, PartNote, PartSequence, PartGroup}

// ---- arguments ----

type NoArgs struct{}

type SearchArgs struct {
	Query      string `json:"query,omitempty" jsonschema:"the search line: words, \"a phrase\", arm* for words starting so, tag:name (or by the tag's kind: artist:, character:, series:, person:, medium:, subject:, general:, meta:), site:, batch:, kind:image (or video, media, document, text, other), color:#rrggbb, width:, height: and long: (the longer side) in pixels as 1920, >=1920 or 1000..2000, ratio:16:9, orientation:portrait (or landscape, square), sequence:any for steps of one drawing, like:\"a sentence\" to search by meaning, and - before a term to leave it out (not before site:, batch:, kind: or like:, which take none)"`
	Folder     string `json:"folder,omitempty" jsonschema:"search only this folder and below it, as a path such as Refs/poses; the whole library when empty"`
	Sort       string `json:"sort,omitempty" jsonschema:"added (the default, newest first), modified, name, size, or match (the best match first, with words, a colour or a sentence)"`
	Collection string `json:"collection,omitempty" jsonschema:"search only the files of this collection, by its name as list_collections gives it"`
	Offset     int    `json:"offset,omitempty" jsonschema:"how many files to skip"`
	Limit      int    `json:"limit,omitempty" jsonschema:"how many files, at most 100; 50 when not given"`
}

type FileArgs struct {
	File  string   `json:"file" jsonschema:"the file: its path from a search, such as Refs/cats/a.png, or its ref"`
	Parts []string `json:"parts,omitempty" jsonschema:"the parts to send: tags, suggestions, description, palette, metadata, sources, note, sequence (its place among the steps of one drawing), group (the other files shown as one with it, such as a video's subtitles); all when not given"`
}

type ThumbnailArgs struct {
	File string `json:"file" jsonschema:"the file: its path from a search, or its ref"`
	Size int    `json:"size,omitempty" jsonschema:"256 or 512, the long side in pixels; 512 when not given"`
}

type ListTagsArgs struct {
	Kind   string `json:"kind,omitempty" jsonschema:"only tags of this kind: character, series, person, artist, medium, subject, general, meta"`
	Prefix string `json:"prefix,omitempty" jsonschema:"only tags whose name or other name starts so"`
	Query  string `json:"query,omitempty" jsonschema:"only tags on the files of this search line"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty" jsonschema:"how many tags, at most 100; 50 when not given"`
}

type TagArgs struct {
	Name string `json:"name" jsonschema:"the tag's name or one of its other names"`
}

type SimilarArgs struct {
	File  string `json:"file" jsonschema:"the file to start from: its path or its ref"`
	By    string `json:"by,omitempty" jsonschema:"look (the image similarity model, the default), palette (the colours) or layout (where the lines and edges lie, so a sketch finds the finished picture)"`
	Limit int    `json:"limit,omitempty" jsonschema:"how many files, at most 100; 50 when not given"`
}

type SuggestionArgs struct {
	Tag    string `json:"tag,omitempty" jsonschema:"only suggestions of this tag"`
	Query  string `json:"query,omitempty" jsonschema:"only suggestions on the files of this search line"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty" jsonschema:"how many suggestions, at most 100; 50 when not given"`
}

type TagWriteArgs struct {
	Files []string `json:"files" jsonschema:"the files, by path or ref"`
	Tags  []string `json:"tags" jsonschema:"tags the library has, by name or other name; a name it does not have is refused"`
}

type AnswerArgs struct {
	Files  []string `json:"files" jsonschema:"the files, by path or ref"`
	Tag    string   `json:"tag" jsonschema:"the suggested tag"`
	Accept bool     `json:"accept" jsonschema:"true to accept the suggestion, false to reject it"`
}

type CollectionArgs struct {
	Collection string   `json:"collection" jsonschema:"a collection the owner made, by its name as list_collections gives it; a name it does not have is refused"`
	Files      []string `json:"files" jsonschema:"the files, by path or ref"`
}

type DescribeArgs struct {
	Files []string `json:"files" jsonschema:"the files to describe sooner, by path or ref"`
}

// ---- answers: the shared shape (ADR 0062), and what only MCP says ----

type (
	FileRef       = shape.File
	SearchAnswer  = shape.Hits
	FileTag       = shape.FileTag
	Suggested     = shape.Suggested
	Description   = shape.Description
	Swatch        = shape.Swatch
	Sources       = shape.Sources
	Sequence      = shape.Sequence
	FileAnswer    = shape.FileDetail
	TagInfo       = shape.Tag
	TagPage       = shape.Tags
	Related       = shape.Related
	TagAnswer     = shape.TagDetail
	TagLink       = shape.TagLink
	SimilarFile   = shape.SimilarFile
	SimilarAnswer = shape.Similar
	WriteAnswer   = shape.Write
	FolderCount   = shape.FolderCount
	StatusAnswer  = shape.Status
	Collections   = shape.Collections
	CollectionOut = shape.CollectionWrite
	Ready         = shape.Ready
)

type Limits struct {
	Page      int `json:"page"`
	Thumbnail int `json:"thumbnail"`
}

// LibraryInfo is the shared library's part, with what the owner allows
// the assistant.
type LibraryInfo struct {
	shape.Library
	Access string   `json:"access"`
	Tools  []string `json:"tools"`
	Limits Limits   `json:"limits"`
}

// Picture is a thumbnail as get_thumbnail sends it.
type Picture struct {
	File FileRef
	MIME string
	Data []byte
}

type Suggestion struct {
	File       FileRef `json:"file"`
	Tag        string  `json:"tag"`
	Kind       string  `json:"kind"`
	Confidence float64 `json:"confidence"`
}

type SuggestionPage struct {
	Total       int          `json:"total"`
	Offset      int          `json:"offset"`
	Suggestions []Suggestion `json:"suggestions"`
	shape.Unknown
}

type DescribeAnswer struct {
	Queued int `json:"queued"`
}
