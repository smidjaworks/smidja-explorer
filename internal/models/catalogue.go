package models

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	c "reflib/internal/contracts"
	"reflib/internal/platform/program"
)

// The catalogue (ADR 0014, 0047 §16): the models and the runtime pack the
// app offers, built into the app as JSON, as sites.json is, so it works
// offline and every release has one. An installed model keeps its entry as
// installed; a newer catalogue changes what is offered, not what is
// installed.

//go:embed catalogue.json
var builtIn []byte

// catalogueFormat is the shape of catalogue.json this app reads: 2 has
// each entry's description, page and manual, and each licence's page.
const catalogueFormat = 2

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
	ID   string `json:"id"` // stable, with its version: the evidence's model
	Kind string `json:"kind"`
	Name string `json:"name"`
	// ShortName is what a source chip, Found from and Why call the model
	// where it says where something came from (board 60); "" uses Name.
	ShortName string        `json:"short_name,omitempty"`
	Roles     []c.ModelRole `json:"roles"`             // the roles it can take
	Default   bool          `json:"default,omitempty"` // the catalogue's choice for its first role
	Family    string        `json:"family,omitempty"`  // selects the worker's code
	RunsIn    string        `json:"runs_in,omitempty"` // "worker" or "llama-server"; Go later
	Files     []File        `json:"files"`
	Licences  []LicencePart `json:"licences"`
	VRAMMB    int           `json:"vram_mb,omitempty"` // the card's memory it needs, estimated

	// What a person reads of the entry (ADR 0047 §11): About, one to three
	// English sentences on what it is and what it is good at, the text the
	// UI shows when its catalogue has no key models.about.<ID>; Homepage,
	// the model card's page; Manual, how to get its files by hand, beside
	// the folder each goes in (Place).
	About    string `json:"about"`
	Homepage string `json:"homepage"`
	Manual   string `json:"manual"`

	FileKinds  []c.MediaKind                `json:"file_kinds,omitempty"`
	Inputs     []c.ViewKind                 `json:"inputs,omitempty"`
	Load       LoadSpec                     `json:"load"`
	Preprocess map[c.InputKind]c.Preprocess `json:"preprocess,omitempty"`
	Tokenizer  string                       `json:"tokenizer,omitempty"`   // the tokenizer's file, for text
	TextLength int                          `json:"text_length,omitempty"` // the token IDs the text model takes
	Dim        int                          `json:"dim,omitempty"`
	LogitScale float64                      `json:"logit_scale,omitempty"`
	LogitBias  float64                      `json:"logit_bias,omitempty"`
	ReadyRules []ReadyRule                  `json:"ready_rules,omitempty"` // an embedder's, for tags it scores well untaught (ADR 0085)
	Vocabulary VocabularySpec               `json:"vocabulary"`
	Trust      float64                      `json:"trust,omitempty"`
	When       *When                        `json:"when,omitempty"` // the default condition of a conditional role
	Check      CheckSpec                    `json:"check"`
	Server     *ServerSpec                  `json:"server,omitempty"` // a model llama-server runs (ADR 0059 §2)
	Faces      *FaceSpec                    `json:"faces,omitempty"`  // a face detector's or recogniser's part (ADR 0065 §2)

	// System is the system a runtime is built for, by Go's name for it
	// ("windows", "linux"); a model's files are the same on every system
	// and name none, nor does the manifest of a runtime installed before
	// the field came.
	System     string `json:"system,omitempty"`
	Version    string `json:"version,omitempty"`     // a runtime pack's: its folder's name
	OrtVersion string `json:"ort_version,omitempty"` // a runtime pack's ONNX Runtime

	// Verified says where the files' sizes and SHA-256 come from:
	// "downloaded" (hashed from a download, and equal to the host's
	// records) or "published" (the host's records only); Unverified says
	// what was not checked.
	Verified   string `json:"verified"`
	Unverified string `json:"unverified,omitempty"`

	// needsNewer marks a fetched entry this app cannot honour whole: a
	// field it does not know, or a licence whose text it does not hold.
	needsNewer bool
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
	CardURL string `json:"card_url"` // the page of the part's source
	Source  string `json:"source"`
	// LicenceURL is the licence's own page: a standard licence's (Apache's,
	// SPDX's), or the text of a licence of its own, pinned.
	LicenceURL string `json:"licence_url"`
	// Text is where the text is kept, in the entry's folder; it comes from
	// the app's own copy named by Embedded, or from an archive's Extract. A
	// part with both (NVIDIA's) is shown from the app's copy before the
	// download and kept from the archive, the same bytes.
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

// CheckSpec is the known-answer check of an entry (ADR 0047 §1):
// "embedding" or "tags" against the reference Ref in the known answers,
// "faces" or "face_embedding" against a face model's (ADR 0065 §2), or
// "sanity" for a model that has none yet.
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
	// The face models': a detector's faces, a recogniser's vector of the
	// reference face.
	CheckFaces         = "faces"
	CheckFaceEmbedding = "face_embedding"
)

// allowedHosts are the only hosts a catalogue entry may download from.
// SchemeHTTPS is the only scheme a download or a catalogue comes over.
const SchemeHTTPS = "https"

var allowedHosts = []string{
	"huggingface.co", "api.nuget.org", "developer.download.nvidia.com",
	"github.com", "raw.githubusercontent.com", // the releases of llama.cpp and FFmpeg-Builds, and licence texts
}

var sha256Text = regexp.MustCompile(`^[0-9a-f]{64}$`)

// BuiltIn is the catalogue built into the app, as this system is offered it.
func BuiltIn() (Catalogue, error) {
	cat, err := Parse(builtIn)
	return cat.on(program.System()), err
}

// on is the catalogue without the runtimes built for another system than
// the named one.
func (cat Catalogue) on(system string) Catalogue {
	cat.Entries = slices.DeleteFunc(slices.Clone(cat.Entries), func(e CatalogueEntry) bool {
		return e.System != "" && e.System != system
	})
	return cat
}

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

// Pack is the runtime pack the catalogue offers: the GPU pack.
func (cat Catalogue) Pack() (CatalogueEntry, bool) { return cat.runtime(c.RoleRuntime) }

// ServerPack is llama-server's download the catalogue offers (ADR 0059 §2).
func (cat Catalogue) ServerPack() (CatalogueEntry, bool) { return cat.runtime(c.RoleServerRuntime) }

// VideoPack is the ffmpeg the catalogue offers for the videos (ADR 0082).
func (cat Catalogue) VideoPack() (CatalogueEntry, bool) { return cat.runtime(c.RoleVideoRuntime) }

// runtime is the runtime entry of the role.
func (cat Catalogue) runtime(role c.ModelRole) (CatalogueEntry, bool) {
	for _, e := range cat.Entries {
		if e.Kind == KindRuntime && slices.Equal(e.Roles, []c.ModelRole{role}) {
			return e, true
		}
	}
	return CatalogueEntry{}, false
}

// Short is the entry's short name, else its name.
func (e CatalogueEntry) Short() string {
	if e.ShortName != "" {
		return e.ShortName
	}
	return e.Name
}

// Valid says what is wrong with an entry, or nil.
func (e CatalogueEntry) Valid() error {
	switch {
	case e.ID == "" || e.Name == "":
		return errors.New("an entry without its ID or name")
	case !local(e.ID) || strings.ContainsAny(e.ID, `/\:`):
		return fmt.Errorf("the ID %q is not one folder's name", e.ID) // it names the entry's folder
	case e.Kind != KindModel && e.Kind != KindRuntime:
		return fmt.Errorf("%s: kind %q", e.ID, e.Kind)
	case len(e.Files) == 0 || len(e.Licences) == 0:
		return fmt.Errorf("%s: no files or no licence", e.ID)
	}
	for _, check := range []func() error{e.filesValid, e.rolesValid, e.describedValid, e.readyValid} {
		if err := check(); err != nil {
			return fmt.Errorf("%s: %w", e.ID, err)
		}
	}
	return e.serverValid()
}

// filesValid says what is wrong with the entry's downloads and licences,
// or nil.
func (e CatalogueEntry) filesValid() error {
	for _, f := range e.Files {
		if err := f.valid(); err != nil {
			return err
		}
	}
	for _, l := range e.Licences {
		if l.SPDX == "" || !local(l.Text) || !sha256Text.MatchString(l.SHA256) || !page(l.LicenceURL) {
			return fmt.Errorf("the licence of %s is not whole", l.Part)
		}
	}
	return nil
}

// rolesValid says what is wrong with the entry's roles, or nil: a runtime
// has one runtime role (the GPU pack's, llama-server's or the video pack's)
// and a version, a model at least one role, each a producer's.
func (e CatalogueEntry) rolesValid() error {
	if e.Kind == KindRuntime {
		if len(e.Roles) != 1 || !c.IsRuntime(e.Roles[0]) || !local(e.Version) {
			return fmt.Errorf("a runtime with the roles %v", e.Roles)
		}
		return nil
	}
	if e.System != "" {
		return fmt.Errorf("a model for %s alone", e.System)
	}
	if len(e.Roles) == 0 {
		return errors.New("a model with no role")
	}
	for _, r := range e.Roles {
		if producerOf(r) == "" {
			return fmt.Errorf("a role this app does not know: %q", r)
		}
	}
	return nil
}

// valid says what is wrong with a download, or nil.
func (f File) valid() error {
	u, err := url.Parse(f.URL)
	switch {
	case err != nil || u.Scheme != SchemeHTTPS || !slices.Contains(allowedHosts, u.Hostname()):
		return fmt.Errorf("%s: an address not on the allowed hosts", f.Name)
	case f.Name == "" || f.Size <= 0 || !sha256Text.MatchString(f.SHA256):
		return fmt.Errorf("%s: not pinned by size and SHA-256", f.Name)
	case !local(f.Name):
		return fmt.Errorf("%s: a name outside the entry's folder", f.Name)
	}
	for _, x := range f.Extract {
		if x.From == "" || !local(x.To) || x.Size <= 0 || !sha256Text.MatchString(x.SHA256) {
			return fmt.Errorf("%s: %s is not pinned", f.Name, x.To)
		}
	}
	return nil
}

// local says whether a name in an entry stays inside the entry's folder.
func local(name string) bool {
	return name != "" && filepath.IsLocal(filepath.FromSlash(name))
}

// families are the models' families the worker has code for.
var families = []string{"siglip", "danbooru-tagger", familyDetector, familyRecogniser}

// The face models' families (ADR 0065 §2).
const (
	familyDetector   = "yunet"
	familyRecogniser = "arcface"
)

// Supported says whether this app can run the entry: a model of a family
// the worker runs, of images, reading images and text, or one llama-server
// runs with its server part whole (ADR 0059 §2), with nothing in its entry
// the app does not know. Any other is shown as needing a newer version of
// the app, and not offered (ADR 0047 §15, §16).
func (e CatalogueEntry) Supported() bool {
	if e.needsNewer {
		return false
	}
	if e.Kind == KindRuntime || e.Served() {
		return true
	}
	if e.RunsIn != "worker" || !slices.Contains(families, e.Family) || !slices.Equal(e.FileKinds, []c.MediaKind{c.KindImage}) {
		return false
	}
	for _, in := range e.Inputs {
		if in != c.ViewImage && in != c.ViewText {
			return false
		}
	}
	return len(e.Inputs) > 0 && e.facesWhole()
}

// facesWhole says whether a face model's entry has its part whole, and no
// other model has one.
func (e CatalogueEntry) facesWhole() bool {
	switch e.Family {
	case familyDetector:
		return e.Faces != nil && e.Faces.Detects() && e.Preprocess[c.InputImage].Size > 0
	case familyRecogniser:
		return e.Faces != nil && e.Faces.Recognises() && e.Dim > 0
	}
	return e.Faces == nil
}

// Size is the bytes every download of the entry takes.
func (e CatalogueEntry) Size() int64 {
	var n int64
	for _, f := range e.Files {
		n += f.Size
	}
	return n
}
