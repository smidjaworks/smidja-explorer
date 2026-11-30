package models

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"

	c "reflib/internal/contracts"
)

// The catalogue (ADR 0014, 0047 §16): the models and the runtime pack the
// app offers, built into the app as JSON, as sites.json is, so it works
// offline and every release has one. An installed model keeps its entry as
// installed; a newer catalogue changes what is offered, not what is
// installed.

//go:embed catalogue.json
var builtIn []byte

// catalogueFormat is the shape of catalogue.json this app reads.
const catalogueFormat = 1

// The entries' kinds.
const (
	KindModel   = "model"
	KindRuntime = "runtime"
)

// Catalogue is the list of what can be downloaded.
type Catalogue struct {
	Format  int              `json:"format"`
	Version int              `json:"version"` // goes up with every change
	Entries []CatalogueEntry `json:"entries"`
}

// CatalogueEntry is one model or runtime pack: what to download, under which
// licences, and everything particular to a model (ADR 0047 §15).
type CatalogueEntry struct {
	ID       string        `json:"id"` // stable, with its version: the evidence's model
	Kind     string        `json:"kind"`
	Name     string        `json:"name"`
	Roles    []c.ModelRole `json:"roles"`             // the roles it can take
	Default  bool          `json:"default,omitempty"` // the catalogue's choice for its first role
	Family   string        `json:"family,omitempty"`  // selects the worker's code
	RunsIn   string        `json:"runs_in,omitempty"` // "worker"; a server or Go later
	Files    []File        `json:"files"`
	Licences []LicencePart `json:"licences"`
	VRAMMB   int           `json:"vram_mb,omitempty"` // the card's memory it needs, estimated

	FileKinds  []c.MediaKind                `json:"file_kinds,omitempty"`
	Inputs     []c.ViewKind                 `json:"inputs,omitempty"`
	Load       LoadSpec                     `json:"load"`
	Preprocess map[c.InputKind]c.Preprocess `json:"preprocess,omitempty"`
	Tokenizer  string                       `json:"tokenizer,omitempty"`   // the tokenizer's file, for text
	TextLength int                          `json:"text_length,omitempty"` // the token IDs the text model takes
	Dim        int                          `json:"dim,omitempty"`
	LogitScale float64                      `json:"logit_scale,omitempty"`
	LogitBias  float64                      `json:"logit_bias,omitempty"`
	Vocabulary VocabularySpec               `json:"vocabulary"`
	Trust      float64                      `json:"trust,omitempty"`
	When       *When                        `json:"when,omitempty"` // the default condition of a conditional role
	Check      CheckSpec                    `json:"check"`

	Version    string `json:"version,omitempty"`     // a runtime pack's: its folder's name
	OrtVersion string `json:"ort_version,omitempty"` // a runtime pack's ONNX Runtime

	// Verified says where the files' sizes and SHA-256 come from:
	// "downloaded" (hashed from a download, and equal to the host's
	// records) or "published" (the host's records only); Unverified says
	// what was not checked.
	Verified   string `json:"verified"`
	Unverified string `json:"unverified,omitempty"`
}

// File is one download: a model's file, kept under Name in the model's
// folder, or an archive the files in Extract are taken from.
type File struct {
	Name    string    `json:"name"`
	URL     string    `json:"url"`
	Size    int64     `json:"size"`
	SHA256  string    `json:"sha256"`
	Extract []Extract `json:"extract,omitempty"`
}

// Extract is a file taken out of an archive into the pack's folder.
type Extract struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// LicencePart is the terms of one part of an entry (ADR 0047 §11): what
// they are, a plain line on what they allow (a message key), where to read
// them, and their text, kept with the files.
type LicencePart struct {
	Part    string `json:"part"`
	SPDX    string `json:"spdx"`
	Summary string `json:"summary"`
	CardURL string `json:"card_url"`
	Source  string `json:"source"`
	// Text is where the text is kept, in the entry's folder; it comes from
	// the app's own copy named by Embedded, or from an archive's Extract.
	Text     string `json:"text"`
	Embedded string `json:"embedded,omitempty"`
	SHA256   string `json:"sha256"`
}

// LoadSpec is the part of load_model's params a catalogue entry gives.
type LoadSpec struct {
	ImageFile   string `json:"image_file,omitempty"`
	TextFile    string `json:"text_file,omitempty"`
	LabelsFile  string `json:"labels_file,omitempty"`
	ImageOutput string `json:"image_output,omitempty"`
	TextOutput  string `json:"text_output,omitempty"`
	Activation  string `json:"activation,omitempty"`
	MaxBatch    int    `json:"max_batch,omitempty"`
}

// VocabularySpec is how a tagger's names map to the library's kinds of
// tag, and the floors below which nothing is evidence.
type VocabularySpec struct {
	Namespaces map[string]c.TagType `json:"namespaces,omitempty"`
	Ignored    []string             `json:"ignored,omitempty"`
	Thresholds map[string]float32   `json:"thresholds,omitempty"`
	Floor      float32              `json:"floor,omitempty"`
}

// When is a conditional role's default condition (ADR 0047 §3).
type When struct {
	TagType c.TagType `json:"tag_type"`
	TagName string    `json:"tag_name"`
	Min     float64   `json:"min"`
}

// CheckSpec is the known-answer check of an entry (ADR 0047 §1):
// "embedding" or "tags" against the reference Ref in the known answers,
// or "sanity" for a model that has none yet.
type CheckSpec struct {
	Kind      string  `json:"kind,omitempty"`
	Ref       string  `json:"ref,omitempty"`
	MinCosine float64 `json:"min_cosine,omitempty"`
	MinScore  float64 `json:"min_score,omitempty"`
	ScoreTol  float64 `json:"score_tolerance,omitempty"`
	Text      bool    `json:"text,omitempty"` // the phrases too: their token IDs and embeddings
}

// The kinds of check.
const (
	CheckEmbedding = "embedding"
	CheckTags      = "tags"
	CheckSanity    = "sanity"
)

// allowedHosts are the only hosts a catalogue entry may download from.
var allowedHosts = []string{"huggingface.co", "api.nuget.org", "developer.download.nvidia.com"}

var sha256Text = regexp.MustCompile(`^[0-9a-f]{64}$`)

// BuiltIn is the catalogue built into the app.
func BuiltIn() (Catalogue, error) { return Parse(builtIn) }

// Parse reads a catalogue. A format this app does not read is an error;
// an entry that is not whole (a file not pinned by its SHA-256, an address
// on another host) is left out.
func Parse(data []byte) (Catalogue, error) {
	var cat Catalogue
	if err := json.Unmarshal(data, &cat); err != nil {
		return Catalogue{}, fmt.Errorf("the catalogue: %w", err)
	}
	if cat.Format != catalogueFormat {
		return Catalogue{}, fmt.Errorf("the catalogue's format %d is not %d", cat.Format, catalogueFormat)
	}
	cat.Entries = slices.DeleteFunc(cat.Entries, func(e CatalogueEntry) bool { return e.Valid() != nil })
	return cat, nil
}

// Entry is the entry with the ID.
func (cat Catalogue) Entry(id string) (CatalogueEntry, bool) {
	for _, e := range cat.Entries {
		if e.ID == id {
			return e, true
		}
	}
	return CatalogueEntry{}, false
}

// Pack is the runtime pack the catalogue offers.
func (cat Catalogue) Pack() (CatalogueEntry, bool) {
	for _, e := range cat.Entries {
		if e.Kind == KindRuntime {
			return e, true
		}
	}
	return CatalogueEntry{}, false
}

// Valid says what is wrong with an entry, or nil.
func (e CatalogueEntry) Valid() error {
	switch {
	case e.ID == "" || e.Name == "":
		return errors.New("an entry without its ID or name")
	case e.Kind != KindModel && e.Kind != KindRuntime:
		return fmt.Errorf("%s: kind %q", e.ID, e.Kind)
	case len(e.Files) == 0 || len(e.Licences) == 0:
		return fmt.Errorf("%s: no files or no licence", e.ID)
	}
	for _, f := range e.Files {
		if err := f.valid(); err != nil {
			return fmt.Errorf("%s: %w", e.ID, err)
		}
	}
	for _, l := range e.Licences {
		if l.SPDX == "" || l.Text == "" || !sha256Text.MatchString(l.SHA256) {
			return fmt.Errorf("%s: the licence of %s is not whole", e.ID, l.Part)
		}
	}
	return nil
}

// valid says what is wrong with a download, or nil.
func (f File) valid() error {
	u, err := url.Parse(f.URL)
	switch {
	case err != nil || u.Scheme != "https" || !slices.Contains(allowedHosts, u.Hostname()):
		return fmt.Errorf("%s: an address not on the allowed hosts", f.Name)
	case f.Name == "" || f.Size <= 0 || !sha256Text.MatchString(f.SHA256):
		return fmt.Errorf("%s: not pinned by size and SHA-256", f.Name)
	}
	for _, x := range f.Extract {
		if x.From == "" || x.To == "" || x.Size <= 0 || !sha256Text.MatchString(x.SHA256) {
			return fmt.Errorf("%s: %s is not pinned", f.Name, x.To)
		}
	}
	return nil
}

// Supported says whether this app can run the entry: a model the worker
// runs, of images, reading images and text. Any other is shown as needing
// a newer version of the app, and not offered (ADR 0047 §15).
func (e CatalogueEntry) Supported() bool {
	if e.Kind == KindRuntime {
		return true
	}
	if e.RunsIn != "worker" || !slices.Equal(e.FileKinds, []c.MediaKind{c.KindImage}) {
		return false
	}
	for _, in := range e.Inputs {
		if in != c.ViewImage && in != c.ViewText {
			return false
		}
	}
	return len(e.Inputs) > 0
}

// Size is the bytes every download of the entry takes.
func (e CatalogueEntry) Size() int64 {
	var n int64
	for _, f := range e.Files {
		n += f.Size
	}
	return n
}

// Updates fetches a newer catalogue from elsewhere. Where from is the
// owner's decision, still open (the project's repository, an address the
// owner sets, or only with app releases): until it is made, the manager
// has none, and the catalogue is the built-in one alone.
type Updates interface {
	Fetch(ctx context.Context) ([]byte, error)
}

// ErrNoUpdates says the catalogue is not updated from anywhere.
var ErrNoUpdates = errors.New("the catalogue is updated only with the app")

// newer is fetched when it is a catalogue this app reads with a higher
// version than cat; otherwise cat.
func newer(cat Catalogue, fetched []byte) Catalogue {
	next, err := Parse(fetched)
	if err != nil || next.Version <= cat.Version {
		return cat
	}
	return next
}
