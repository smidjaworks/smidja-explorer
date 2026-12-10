package extensions

import (
	"encoding/json"
	"time"
)

// GivenFile is a file as a hook point gives it: the public File (its facts,
// always given) and the parts the owner granted, each left out when not
// granted or not known.
type GivenFile struct {
	Ref         int64           `json:"ref"`
	Path        string          `json:"path,omitempty"`
	Name        string          `json:"name,omitempty"`
	Folder      string          `json:"folder,omitempty"`
	Kind        string          `json:"kind"`
	Size        int64           `json:"size"`
	Added       time.Time       `json:"added,omitzero"`
	Modified    time.Time       `json:"modified,omitzero"`
	Width       int             `json:"width,omitzero"`
	Height      int             `json:"height,omitzero"`
	Tags        []string        `json:"tags,omitempty"`
	Held        bool            `json:"held,omitzero"`
	MD5         string          `json:"md5,omitempty"`
	Origin      *Origin         `json:"origin,omitempty"`
	Sources     json.RawMessage `json:"sources,omitempty"`
	Sidecars    []Sidecar       `json:"sidecars,omitempty"`
	Metadata    []MetadataPart  `json:"metadata,omitempty"`
	Location    *Location       `json:"location,omitempty"`
	Description *Description    `json:"description,omitempty"`
	Note        string          `json:"note,omitempty"`
	Thumbnail   *Picture        `json:"thumbnail,omitempty"`
	Preview     *Picture        `json:"preview,omitempty"`
	FullPath    string          `json:"fullPath,omitempty"`
	FileURL     string          `json:"fileURL,omitempty"`
}

// Origin is where a file was downloaded from (file.sources).
type Origin struct {
	Host     string `json:"host,omitempty"`
	Referrer string `json:"referrer,omitempty"`
}

// Sidecar is a sidecar file read beside the file (file.sources).
type Sidecar struct {
	Name    string   `json:"name"`
	Site    string   `json:"site,omitempty"`
	PostURL string   `json:"postURL,omitempty"`
	Artist  string   `json:"artist,omitempty"`
	Names   []string `json:"names,omitempty"`
}

// MetadataPart is a part of the file's metadata, its fields as labels and
// values (file.metadata).
type MetadataPart struct {
	Part   string          `json:"part"`
	Fields []MetadataField `json:"fields"`
}

// MetadataField is one label and its value.
type MetadataField struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Location is where a picture was taken (file.location).
type Location struct {
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
	Place string  `json:"place,omitempty"`
}

// Description is the file's description and the model that wrote it
// (file.description).
type Description struct {
	Text  string `json:"text"`
	Model string `json:"model,omitempty"`
}

// Picture is a thumbnail or a preview: its type, size and bytes (base64 in
// JSON).
type Picture struct {
	MIME   string `json:"mime"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Data   []byte `json:"data"`
}

// Folder is a library folder or one under it, with the count of files
// under it.
type Folder struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	Files int    `json:"files,omitzero"`
}

// Claim is what an extension says about a file's source: a site, a post, an
// artist, names, with its confidence from 0 to 1.
type Claim struct {
	Site       string      `json:"site,omitempty"`
	PostURL    string      `json:"postURL,omitempty"`
	MediaURL   string      `json:"mediaURL,omitempty"`
	Artist     string      `json:"artist,omitempty"`
	Names      []ClaimName `json:"names,omitempty"`
	Confidence float64     `json:"confidence"`
	Title      string      `json:"title,omitempty"`
}

// ClaimName is a name a claim gives, with its role (artist, character,
// series, general).
type ClaimName struct {
	Name string `json:"name"`
	Role string `json:"role,omitempty"`
}

// SourceFindRequest is source.find's data: the file and why it is asked
// (asked, background, again).
type SourceFindRequest struct {
	File   GivenFile `json:"file"`
	Reason string    `json:"reason"`
}

// SourceFindReply is source.find's ok: the claims found, and a note.
type SourceFindReply struct {
	Claims []Claim `json:"claims"`
	Note   string  `json:"note,omitempty"`
}
