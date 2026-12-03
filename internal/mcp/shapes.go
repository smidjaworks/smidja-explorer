package mcp

import "reflib/internal/api"

// The JSON the tools take and answer (ADR 0028): a public shape, versioned
// by Shape. A file is named by its path from its library folder down,
// under the folder's name ("Refs/cats/a.png"), or by the ref a search gave;
// the drive and the folders above are never sent.

// Shape is the version of the JSON below; a change to it is a new number.
const Shape = 1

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
	PartThumbnail   = "thumbnail"
)

// FileParts are the parts get_file gives, in order.
var FileParts = []string{PartTags, PartSuggestions, PartDescription, PartPalette, PartMetadata, PartSources, PartNote}

// ---- arguments ----

type NoArgs struct{}

type SearchArgs struct {
	Query  string `json:"query,omitempty" jsonschema:"the search line: words, \"a phrase\", arm* for words starting so, tag:name (also artist:, character:, series:, meta:), site:, batch:, kind:image, color:#rrggbb, like:\"a sentence\" to search by meaning, and - before a term to leave it out"`
	Folder string `json:"folder,omitempty" jsonschema:"search only this folder and below it, as a path such as Refs/poses; the whole library when empty"`
	Sort   string `json:"sort,omitempty" jsonschema:"added (the default, newest first), modified, name, size, or match (the best match first, with words, a colour or a sentence)"`
	Offset int    `json:"offset,omitempty" jsonschema:"how many files to skip"`
	Limit  int    `json:"limit,omitempty" jsonschema:"how many files, at most 100; 50 when not given"`
}

type FileArgs struct {
	File  string   `json:"file" jsonschema:"the file: its path from a search, such as Refs/cats/a.png, or its ref"`
	Parts []string `json:"parts,omitempty" jsonschema:"the parts to send: tags, suggestions, description, palette, metadata, sources, note; all when not given"`
}

type ThumbnailArgs struct {
	File string `json:"file" jsonschema:"the file: its path from a search, or its ref"`
	Size int    `json:"size,omitempty" jsonschema:"256 or 512, the long side in pixels; 512 when not given"`
}

type ListTagsArgs struct {
	Kind   string `json:"kind,omitempty" jsonschema:"only tags of this kind: general, artist, character, series, meta, medium, rating"`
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
	By    string `json:"by,omitempty" jsonschema:"look (the image similarity model, the default) or palette (the colours)"`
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

type DescribeArgs struct {
	Files []string `json:"files" jsonschema:"the files to describe sooner, by path or ref"`
}

// ---- answers ----

// FileRef is a file as a list names it.
type FileRef struct {
	Ref      int64    `json:"ref"`
	Path     string   `json:"path"`
	Name     string   `json:"name"`
	Folder   string   `json:"folder"`
	Kind     string   `json:"kind"`
	Size     int64    `json:"size"`
	Added    string   `json:"added"`    // RFC 3339
	Modified string   `json:"modified"` // RFC 3339
	Width    int      `json:"width,omitempty"`
	Height   int      `json:"height,omitempty"`
	Tags     []string `json:"tags"`
}

type FolderCount struct {
	Name  string `json:"name"`
	Files int    `json:"files"`
}

// Ready is how much of the library each model has read, as shares of
// the files from 0 to 1.
type Ready struct {
	Vectors      float64 `json:"vectors"`
	Descriptions float64 `json:"descriptions"`
	Palettes     float64 `json:"palettes"`
}

type Limits struct {
	Page      int `json:"page"`
	Thumbnail int `json:"thumbnail"`
}

type LibraryInfo struct {
	App      string        `json:"app"`
	Version  string        `json:"version"`
	Shape    int           `json:"shape"`
	Access   string        `json:"access"`
	Tools    []string      `json:"tools"`
	Limits   Limits        `json:"limits"`
	Folders  []FolderCount `json:"folders"`
	Files    int           `json:"files"`
	Ready    Ready         `json:"ready"`
	TagKinds []string      `json:"tagKinds"`
}

type SearchAnswer struct {
	Total       int       `json:"total"`
	Offset      int       `json:"offset"`
	Files       []FileRef `json:"files"`
	UnknownTags []string  `json:"unknownTags,omitempty"`
}

type FileTag struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	By   string `json:"by"` // "hand" or "accepted"
}

type Suggested struct {
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	Confidence float64  `json:"confidence"`
	Producers  []string `json:"producers"`
}

type Description struct {
	Text   string                 `json:"text"`
	Fields []api.DescriptionField `json:"fields,omitempty"`
	Model  string                 `json:"model,omitempty"`
	State  string                 `json:"state"`
}

type Swatch struct {
	Hex   string  `json:"hex"`
	Share float64 `json:"share"`
}

type Sources struct {
	Origin  string       `json:"origin,omitempty"`
	Posts   []api.Source `json:"posts"`
	Batch   string       `json:"batch,omitempty"`
	Sidecar []string     `json:"sidecar,omitempty"`
}

type FileAnswer struct {
	File        FileRef            `json:"file"`
	Tags        []FileTag          `json:"tags,omitempty"`
	Suggestions []Suggested        `json:"suggestions,omitempty"`
	Description *Description       `json:"description,omitempty"`
	Palette     []Swatch           `json:"palette,omitempty"`
	Metadata    []api.MetadataPart `json:"metadata,omitempty"`
	Sources     *Sources           `json:"sources,omitempty"`
	Note        string             `json:"note,omitempty"`
}

// Picture is a thumbnail as get_thumbnail sends it.
type Picture struct {
	File FileRef
	MIME string
	Data []byte
}

type TagInfo struct {
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Aliases     []string `json:"aliases,omitempty"`
	Description string   `json:"description,omitempty"`
	Uses        int      `json:"uses"`
}

type TagPage struct {
	Total  int       `json:"total"`
	Offset int       `json:"offset"`
	Tags   []TagInfo `json:"tags"`
}

type Related struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Both int    `json:"both"` // files carrying both
}

type TagAnswer struct {
	TagInfo
	Series    []string  `json:"series,omitempty"`
	Related   []Related `json:"related,omitempty"`
	Suggested int       `json:"suggested"`
	// Links are the web pages the owner keeps about the tag (board 111):
	// the owner's words about it, as the description is.
	Links []TagLink `json:"links,omitempty"`
}

// TagLink is a web page about a tag: its address and the owner's title.
type TagLink struct {
	URL   string `json:"url"`
	Title string `json:"title,omitempty"`
}

type SimilarFile struct {
	FileRef
	Likeness float64 `json:"likeness"` // 0 to 1, 1 the same
}

type SimilarAnswer struct {
	By    string        `json:"by"`
	Files []SimilarFile `json:"files"`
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
}

// WriteAnswer is what a write did: the files it changed and the tags.
type WriteAnswer struct {
	Files   int      `json:"files"`
	Tags    []string `json:"tags"`
	Changed int      `json:"changed"`
}

type DescribeAnswer struct {
	Queued int `json:"queued"`
}
